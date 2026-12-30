package external

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

//go:embed workflows.json
var workflowJSON []byte

type attributes map[string]any

func (a attributes) str(k string) string {
	if a[k] == nil {
		return ""
	}
	return fmt.Sprint(a[k])
}
func (a attributes) obj(k string) attributes { m, _ := a[k].(map[string]any); return attributes(m) }
func (a attributes) number(k string, fallback int) int {
	if n, ok := a[k].(float64); ok {
		return int(n)
	}
	return fallback
}

type instruction struct {
	Operation         string
	Parameter, Verify attributes
}
type workflow struct {
	SourceSHA string `json:"source_sha256"`
	Steps     []instruction
	Expected  attributes `json:"expected_failure"`
}
type WorkflowPlan struct {
	SHA256   string
	Source   string
	Issue    string `json:",omitempty"`
	Bindings []string
}

const dingofsPlans = "config/plans/dingofs/"

func injectionSteps(s instruction) []string {
	a := s.Parameter
	if a.str("plan_file") != "" {
		return []string{a.str("plan_file") + "#" + a.str("scene_name")}
	}
	switch s.Operation {
	case "chaos_inject_during_dfs":
		nested := a.obj("inject")
		return []string{nested.str("plan_file") + "#" + nested.str("scene_name"), dingofsPlans + "disconnect_alias.yaml#disconnect_alias"}
	case "disconnect_client_endpoint_connection":
		return []string{dingofsPlans + "disconnect_alias.yaml#disconnect_alias"}
	case "kill_client", "kill_client_during_write":
		signal := "kill"
		if a.str("signal") == "15" {
			signal = "term"
		}
		return []string{dingofsPlans + "managed_client.yaml#managed_client_sig" + signal}
	case "fault_corrupt_local_cache_read":
		return []string{dingofsPlans + "truncate_cache_block.yaml#truncate_cache_block"}
	case "fault_path_loss_during_write":
		scene := "client_test_path_hide"
		if a.str("target_kind") == "remote" {
			scene = "remote_cache_test_path_hide"
		}
		return []string{dingofsPlans + "test_path_fault.yaml#" + scene}
	case "stop_cache":
		return []string{"config/plans/templates/remote_cache_restart.yaml#remote_cache_shrink_" + strings.TrimPrefix(a.str("cache"), "cache")}
	case "set_cache_weight":
		return []string{dingofsPlans + "fixed_cache_weight.yaml#fixed_cache_weight_" + strings.TrimPrefix(a.str("cache"), "cache")}
	case "kill_isolated_cache_during_eviction_write":
		return []string{dingofsPlans + "managed_cache.yaml#managed_cache_sigkill"}
	case "restart_mds", "dur_mds_single_file_history":
		return []string{dingofsPlans + "targeted_mds_restart.yaml#targeted_mds_restart"}
	}
	if strings.HasPrefix(s.Operation, "fault_mds_restart_during_") {
		return []string{dingofsPlans + "targeted_mds_restart.yaml#targeted_mds_restart"}
	}
	return nil
}

func workflowBindings(w *workflow) []string {
	var out []string
	seen := map[string]bool{}
	for i, s := range w.Steps {
		entries := injectionSteps(s)
		if s.Operation == "stop_isolated_cache" {
			for _, next := range w.Steps[i+1:] {
				if next.Operation == "start_isolated_cache" {
					entries = []string{dingofsPlans + "managed_cache.yaml#managed_cache_sigterm"}
					break
				}
			}
		}
		for _, b := range entries {
			if !seen[b] {
				seen[b] = true
				out = append(out, b)
			}
		}
	}
	return out
}

const directoryRestartID = "TC-FAULT-DUR-DIR-01"

// Derive the control only after validating the original reference. Replace
// the fault and wait together so neither is bound to an external action.
func remountControl(p *Plan, w *workflow) error {
	if p.ID != directoryRestartID || len(w.Steps) != 8 || len(p.Steps) != 8 ||
		w.Steps[0].Operation != "mount_clients" || w.Steps[7].Operation != "stop_and_umount_clients" ||
		w.Steps[3].Operation != "restart_mds" || w.Steps[4].Operation != "wait_mds_available" {
		return fmt.Errorf("unexpected directory restart workflow")
	}
	w.Steps[3] = instruction{Operation: "stop_and_umount_clients", Parameter: attributes{
		"clients": w.Steps[0].Parameter["clients"], "require_live": true,
	}}
	w.Steps[4] = w.Steps[0]
	if len(workflowBindings(w)) != 0 {
		return fmt.Errorf("unexpected external action in remount control")
	}
	p.Steps = slices.Clone(p.Steps)
	p.Name = "父目录同步后双客户端正常重挂对照"
	for i, desc := range []string{"确认两个客户端存活并正常卸载", "按原参数重新挂载并核验两个客户端"} {
		step := &p.Steps[3+i]
		step.Operation = w.Steps[3+i].Operation
		step.Description = desc
		step.Checks = []string{step.ID + "-remount-control"}
	}
	return nil
}

func prepareWorkflows(plans []Plan, root string) error {
	return prepareWorkflowPlans(plans, root, Selection{})
}

func prepareWorkflowPlans(plans []Plan, root string, selection Selection) error {
	control := selection.RemountControl
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(workflowJSON, &raw); err != nil {
		return err
	}
	files := map[string][]byte{}
	for i := range plans {
		p := &plans[i]
		ref := p.Reference
		if ref == nil {
			continue
		}
		w := new(workflow)
		if err := json.Unmarshal(raw[p.ID], w); err != nil {
			return fmt.Errorf("workflow %s: %w", p.ID, err)
		}
		if w.SourceSHA != ref.SHA256 || len(w.Steps) != len(p.Steps) {
			return fmt.Errorf("workflow source drift: %s", p.ID)
		}
		for j, s := range w.Steps {
			if s.Operation != p.Steps[j].Operation {
				return fmt.Errorf("step drift %s/%d", p.ID, j+1)
			}
		}
		if profile, ok := p.storage(); ok {
			p.Filesystem, p.S3Endpoint, p.S3Bucket = profile.Name, profile.Endpoint, profile.Bucket
		}
		switch {
		case p.machineRestart():
			p.Blocked = noReboot
		case ref.Mode == "validation":
			p.Blocked = "real_execution_enabled=false"
		case ref.ChaosProfile == "tikv_fault":
			p.Blocked = "missing chaos profile tikv_fault"
		case ref.FilesystemProfile != "default" && p.env.profiles()[ref.FilesystemProfile].Name == "":
			p.Blocked = "requires isolated S3 profile " + ref.FilesystemProfile
		}
		if control {
			if err := remountControl(p, w); err != nil {
				return err
			}
		}
		if selection.MDSSwitch {
			if err := p.env.checkSwitchTargets(root); err != nil {
				return err
			}
			if err := addSwitchProbes(p, w); err != nil {
				return err
			}
		}
		bindings := workflowBindings(w)
		h := sha256.New()
		h.Write([]byte("workflow-drain-v1\x00")) // Recovery requires the same worker fencing protocol.
		switch p.ID {
		case "TC-FAULT-MDS-003", "TC-FAULT-MDS-004", "TC-FAULT-CONSISTENCY-011", "TC-FAULT-CONSISTENCY-012", "TC-FAULT-CONSISTENCY-013":
			h.Write([]byte("per-client-restart-gate-v1\x00"))
		case "TC-FAULT-CACHE-CLUSTER-002", "TC-FAULT-CACHE-CLUSTER-005":
			h.Write([]byte("weight-delta-lock-v1\x00"))
		case "TC-FAULT-CACHE-FAULT-02":
			h.Write([]byte("same-inode-v1\x00"))
		case "TC-FAULT-CONSISTENCY-009":
			h.Write([]byte("directory-manifest-v2-recovery-xattr\x00"))
		case directoryRestartID, "TC-FAULT-DUR-DIR-01-EXT":
			h.Write([]byte("directory-identity-xattr-v2\x00"))
			if control {
				h.Write([]byte("remount-control-v1\x00"))
			}
		case "TC-FAULT-CACHE-FAULT-03":
			h.Write([]byte("continuous-reader-v1\x00"))
		}
		if selection.MDSSwitch {
			h.Write([]byte("mds-switch-v2-rpc500-retry1\x00"))
		}
		h.Write(raw[p.ID])
		for _, b := range bindings {
			file, name, ok := strings.Cut(b, "#")
			if !ok || !strings.HasPrefix(file, "config/plans/") || filepath.Clean(file) != file {
				return fmt.Errorf("invalid binding %s", b)
			}
			if files[file] == nil {
				data, err := os.ReadFile(filepath.Join(root, file))
				if err != nil {
					return err
				}
				files[file] = data
			}
			var doc struct {
				Plan []struct{ Scene struct{ Name string } }
			}
			if err := yaml.Unmarshal(files[file], &doc); err != nil {
				return err
			}
			n := 0
			for _, v := range doc.Plan {
				if v.Scene.Name == name {
					n++
				}
			}
			if n != 1 {
				return fmt.Errorf("missing or duplicate scene: %s", b)
			}
			h.Write([]byte(b))
			h.Write(files[file])
		}
		p.Workflow = &WorkflowPlan{Source: ref.Source, SHA256: fmt.Sprintf("%x", h.Sum(nil)), Issue: w.Expected.str("issue"), Bindings: bindings}
		p.workflow = w
		p.Scene = ref.Bindings
		p.Target = ref.Source
		if control {
			p.Scene = "directory-remount-control"
			p.Target = "fs1,fs2"
			p.ContractDigest = p.Workflow.SHA256
		}
		p.Writer, p.Reader = "", ""
		if selection.MDSSwitch {
			p.Scene = "mds-switch-client3"
			p.ContractDigest = p.Workflow.SHA256
			p.Writer, p.Reader = p.env.Nodes[2].Host, p.env.Nodes[0].Host
		}
	}
	return nil
}
