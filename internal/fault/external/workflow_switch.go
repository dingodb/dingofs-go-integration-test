package external

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"dingofs-test/internal/cases"
	"go.yaml.in/yaml/v3"
)

const switchCaseID = "TC-FAULT-EXTERNAL-CHAOS-006"
const switchAlias = "client3_to_mds1_drop"

// Do not infer which endpoint the external firewall plan isolates from its name.
func (e environment) checkSwitchTargets(root string) error {
	var doc struct {
		Targets map[string]struct {
			Host string
			IP   string `yaml:"destination_ip"`
			Port int    `yaml:"destination_port"`
		}
	}
	data, err := os.ReadFile(filepath.Join(root, e.Chaos.Environment))
	if err != nil {
		return err
	}
	if err = yaml.Unmarshal(data, &doc); err != nil {
		return err
	}
	endpoint := doc.Targets["mds_endpoint_1"]
	if len(e.Nodes) != 3 || doc.Targets["client_3"].Host != e.Nodes[2].Host ||
		fmt.Sprintf("%s:%d", endpoint.IP, endpoint.Port) != e.Nodes[0].MDS {
		return errors.New("client3 or MDS1 differs from switch inventory")
	}
	return nil
}

// Keep the original connectivity and recovery checks. Add one phase before
// injection, two between the active observations and one after recovery.
func addSwitchProbes(p *Plan, w *workflow) error {
	if p.ID != switchCaseID || len(w.Steps) != 15 || len(p.Steps) != 15 ||
		!slices.Equal(workflowBindings(w), []string{dingofsPlans + "client3_to_mds1_firewall.yaml#" + switchAlias}) {
		return errors.New("unexpected MDS switch template")
	}
	for i, op := range map[int]string{1: "mount_clients", 4: "chaos_inject", 5: "chaos_status", 6: "verify_mount", 7: "chaos_status", 8: "chaos_recover", 9: "verify_mount"} {
		if w.Steps[i].Operation != op {
			return fmt.Errorf("switch step %d expected %s", i+1, op)
		}
	}
	for _, i := range []int{4, 5, 7, 8} {
		if w.Steps[i].Parameter.str("alias") != switchAlias {
			return errors.New("switch alias mismatch")
		}
	}
	// Scope the functional retry profile to this run's isolated writer.
	w.Steps[1].Parameter["per_client_override_args"] = map[string]any{"fs3": map[string]any{
		"--log_level": "DEBUG", "--vfs_meta_rpc_timeout_ms": 500, "--vfs_meta_rpc_retry_times": 1,
	}}
	p.Steps = slices.Clone(p.Steps)
	for _, s := range []struct {
		index                      int
		phase, client, description string
		seconds                    int
	}{
		{10, "verify", "fs1", "恢复后由独立挂载核对七项变更和对象身份", 90},
		{7, "active", "fs3", "验证其余六项变更、七项终态与备用端点回执", 180},
		{7, "route", "fs3", "单独计时路径解析与 MkDir 请求改道，核对命中增量", 60},
		{4, "prepare", "fs3", "确认原 MDS 端点并保存命名空间基线（fs3 RPC 500ms，重试 1 次）", 90},
	} {
		op := "mds_switch_" + s.phase
		prev := p.Steps[s.index-1].ID
		id := prev + "b"
		if s.phase == "active" {
			id = prev + "c"
		}
		step := cases.StepDefinition{ID: id, After: prev, Operation: op, Description: s.description, Checks: []string{op}}
		p.Steps[s.index].After = step.ID
		p.Steps = slices.Insert(p.Steps, s.index, step)
		w.Steps = slices.Insert(w.Steps, s.index, instruction{Operation: op, Parameter: attributes{"client": s.client, "timeout": float64(s.seconds)}})
	}
	p.Name = "Client3 隔离 MDS1 后请求改道与七项元数据变更"
	return nil
}

func (f *flow) switchProbe(ctx context.Context, role, op string, a attributes) error {
	a = maps.Clone(a)
	if op != "mds_switch_prepare" {
		if f.switchEvidence == nil {
			return errors.New("missing switch baseline")
		}
		a["evidence"] = f.switchEvidence
	}
	var action *faultAction
	if op == "mds_switch_route" || op == "mds_switch_active" {
		active := f.active[switchAlias]
		if active == nil {
			return errors.New("missing active MDS isolation")
		}
		action = &f.j.Actions[active.index]
	}
	res, err := f.rpc(ctx, role, op, a, nil)
	if err != nil {
		return err
	}
	evidence := res.obj("switch_evidence")
	if err := validateSwitchEvidence(op, evidence, f.c.env.Nodes); err != nil {
		return err
	}
	f.observations = attributes{role: evidence}
	if action != nil {
		before := action.Hits
		minimum := before
		if op == "mds_switch_route" {
			minimum++
		}
		if err := f.status(ctx, switchAlias, minimum); err != nil {
			return err
		}
		if op == "mds_switch_route" {
			evidence["hits_before"] = before
			evidence["hits_route"] = action.Hits
		}
		evidence["hits_after"] = action.Hits
	}
	f.switchEvidence = evidence
	return nil
}

// Check the remote receipt before allowing the next step, especially injection.
func validateSwitchEvidence(op string, evidence attributes, nodes []node) error {
	original := evidence.obj("original")
	if len(nodes) != 3 || original.str("endpoint") != nodes[0].MDS || original.str("request_id") == "" ||
		(original.str("api") != "MkDir" && original.str("api") != "BatchMkDir") || evidence.str("parent_inode") == "" {
		return errors.New("missing primary MDS switch evidence")
	}
	if op == "mds_switch_prepare" {
		return nil
	}
	if op != "mds_switch_route" && (evidence["fs3_verified"] != true || (op == "mds_switch_verify" && (evidence["fs1_verified"] != true || evidence["zero_tail"] != true))) {
		return errors.New("missing namespace verification")
	}
	active := evidence.obj("active")
	for _, name := range []string{"mkdir", "create", "unlink", "rmdir", "rename", "overwrite", "truncate"} {
		rpc := active.obj(name)
		if rpc.str("request_id") == "" || rpc.str("endpoint") == nodes[0].MDS ||
			(rpc.str("endpoint") != nodes[1].MDS && rpc.str("endpoint") != nodes[2].MDS) {
			return fmt.Errorf("missing alternate MDS receipt for %s", name)
		}
		if name == "mkdir" && (rpc.str("failed_endpoint") != nodes[0].MDS || (rpc.str("api") != "MkDir" && rpc.str("api") != "BatchMkDir")) {
			return errors.New("missing paired MDS1 transport failure")
		}
		if op == "mds_switch_route" {
			return nil
		}
	}
	return nil
}
