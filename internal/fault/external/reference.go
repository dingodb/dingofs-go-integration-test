package external

import (
	"bytes"
	"context"
	"dingofs-test/internal/report"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const referenceRevision = "0b6204d87de15086e92bc9e9309d4f609ba04abd"

//go:embed reference.py
var referenceScript string

// Reference binds the ordered ledger checks to a versioned workload, including
// step parameters, verify rules, shared fragments and suite finalizers.
type Reference struct {
	Source, SHA256, Mode, FilesystemProfile, ChaosProfile, Bindings string
}
type referenceRequest struct {
	Profiles                                                  map[string]storageProfile
	Root, Tool, User, Filesystem, WorkRoot                    string
	Hosts, MDS                                                []string
	Cases                                                     []Case
	Owner, Run, Inventory, State, Catalog, Identity, Progress string
}
type referenceStep struct {
	Index    int
	Name     string
	Passed   bool
	Duration float64
	Started  int64
}
type referenceResponse struct {
	Error             string
	Blocked           map[string]string
	Validated         int
	Started, Released bool
	Results           []referenceStep
}

func (r referenceRequest) call(ctx context.Context) (referenceResponse, error) {
	var res referenceResponse
	snapshot, err := legacySnapshot(ctx, r.Root)
	if err != nil {
		return res, err
	}
	defer os.RemoveAll(snapshot)
	r.Root = snapshot
	data, err := json.Marshal(r)
	if err != nil {
		return res, err
	}
	cmd := exec.CommandContext(ctx, "python3", "-B", "-c", referenceScript)
	cmd.Stdin = bytes.NewReader(data)
	cmd.WaitDelay = 3 * time.Second
	if r.Run != "" {
		// Give Python finalizers time to recover faults on Ctrl-C.
		cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
		cmd.WaitDelay = 5 * time.Minute
	}
	output, err := cmd.Output()
	if err != nil {
		return res, fmt.Errorf("reference executor (check Python dependencies): %w", err)
	}
	if err = json.Unmarshal(output, &res); err != nil {
		return res, fmt.Errorf("invalid reference result")
	}
	if res.Error != "" {
		return res, errors.New(res.Error)
	}
	return res, nil
}

func requestFor(e environment, root, tool string) referenceRequest {
	r := referenceRequest{Profiles: e.profiles(), Root: root, Tool: tool, User: e.SSHUser, Filesystem: e.Filesystem, WorkRoot: e.WorkRoot, Owner: owner, Identity: e.identity, State: e.executionState()}
	for _, n := range e.Nodes {
		r.Hosts = append(r.Hosts, n.Host)
		r.MDS = append(r.MDS, n.MDS)
	}
	return r
}

// Legacy workflows alone use the original pinned Git tree. Read the commit,
// never files from the developer's working directory or a separate worktree.
func verifyReference(ctx context.Context, root string) error {
	if err := exec.CommandContext(ctx, "git", "--no-replace-objects", "-C", root, "cat-file", "-e", referenceRevision+"^{commit}").Run(); err != nil {
		return fmt.Errorf("legacy fault cases require original project commit %s at %s: %w", referenceRevision, root, err)
	}
	return nil
}

func legacySnapshot(ctx context.Context, root string) (string, error) {
	dir, err := os.MkdirTemp("", "legacy-workflow-*")
	if err != nil {
		return "", err
	}
	data, err := exec.CommandContext(ctx, "git", "--no-replace-objects", "-C", root, "archive", "--format=tar", referenceRevision, "src", "scripts", "conf", "template", "testcases/fault_test_cases").Output()
	if err == nil {
		unpack := exec.CommandContext(ctx, "tar", "-xf", "-", "-C", dir)
		unpack.Stdin = bytes.NewReader(data)
		err = unpack.Run()
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", fmt.Errorf("extract pinned legacy workflows: %w", err)
	}
	return dir, nil
}

func prepareReferences(ctx context.Context, plans []Plan, tool string) error {
	var selected []Case
	for _, p := range plans {
		if p.Reference != nil {
			selected = append(selected, p.Case)
		}
	}
	if len(selected) == 0 {
		return nil
	}
	root := os.Getenv("DINGOFS_FAULT_REFERENCE_PATH")
	if root == "" {
		root = "../auto/dingofs-integration-test"
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("set DINGOFS_FAULT_REFERENCE_PATH: %w", err)
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	if err = verifyReference(ctx, root); err != nil {
		return err
	}
	r := requestFor(plans[0].env, root, tool)
	r.Cases = selected
	result, err := r.call(ctx)
	if err != nil {
		return err
	}
	if result.Validated != len(selected) {
		return fmt.Errorf("incomplete reference validation")
	}
	for i := range plans {
		p := &plans[i]
		if p.Reference == nil {
			continue
		}
		p.referenceRoot = root
		if profile, ok := p.storage(); ok {
			p.Filesystem, p.S3Endpoint, p.S3Bucket = profile.Name, profile.Endpoint, profile.Bucket
		}
		p.Blocked = result.Blocked[p.ID]
		if p.Case.machineRestart() {
			p.Blocked = noReboot
		}
		p.Target = p.Reference.Source
		p.Writer, p.Reader = "", ""
		p.Scene = p.Reference.Bindings
	}
	return nil
}

const noReboot = "env79: machine reboot excluded"

func (c Case) machineRestart() bool {
	if c.ID == "TC-FAULT-DUR-NODE-01" || strings.Contains(c.Plan, "reboot") || strings.Contains(c.Scene, "reboot") {
		return true
	}
	r := c.Reference
	return r != nil && (r.ChaosProfile == "node_fault" || strings.HasPrefix(r.Source, "external_chaos/host/") || strings.Contains(r.Bindings, "reboot"))
}

func (p Plan) checkReference() error {
	if p.Case.machineRestart() {
		return fmt.Errorf("%s: %s", p.ID, noReboot)
	}
	if p.Blocked != "" {
		return fmt.Errorf("%s: %s", p.ID, p.Blocked)
	}
	_, supported := p.storage()
	if p.Reference != nil && (!p.HighRisk || p.Reference.Mode != "reference" || p.referenceRoot == "" && p.workflow == nil || p.Reference.FilesystemProfile != "default" && !supported || p.env.Chaos.Runtime == "") {
		return fmt.Errorf("%s: reference not ready for env79", p.ID)
	}
	return nil
}

// The pause target does not exist until start_isolated_cache binds a fresh
// UUID. The pinned workflow must precheck that UUID before it can inject.
func (p Plan) isolatedPause() bool {
	return p.Reference != nil && p.ID == "TC-FAULT-EXTERNAL-CHAOS-034" && p.Reference.Bindings == "config/plans/dingofs/cache_process_pause.yaml#remote_cache_member_pause"
}

// These resources only exist after the reference workload creates them.
// Require the exact case/binding and the precheck immediately before injection.
func (p Plan) runtimeTarget() bool {
	if p.crashManifest() && !p.mdsCrash() {
		return true // The managed target is bound after mounting this run's writer.
	}
	if p.isolatedPause() {
		return true
	}
	if p.Reference == nil || len(p.Steps) < 7 || p.Steps[0].Operation != "setup_test_disk" ||
		p.Steps[5].Operation != "chaos_precheck" || p.Steps[6].Operation != "chaos_inject" {
		return false
	}
	const base = "config/plans/dingofs/client_local_cache_disk_"
	switch p.ID {
	case "TC-FAULT-DUR-DISK-01":
		return p.Reference.Bindings == base+"fill.yaml#client_local_cache_enospc"
	case "TC-FAULT-DUR-DISK-01-EIO":
		return p.Reference.Bindings == base+"eio.yaml#client_local_cache_eio"
	case "TC-FAULT-DUR-DISK-01-RO":
		return p.Reference.Bindings == base+"readonly.yaml#client_local_cache_readonly"
	}
	return false
}

func (p Plan) scenes() []Case {
	if p.Reference == nil {
		return []Case{p.Case}
	}
	var scenes []Case
	for _, binding := range strings.Split(p.Reference.Bindings, " | ") {
		if plan, scene, ok := strings.Cut(binding, "#"); ok {
			scenes = append(scenes, Case{ID: p.ID, Plan: plan, Scene: scene, HighRisk: true})
		}
	}
	return scenes
}

func (j *journal) runReference(ctx context.Context, c *client, marker string) error {
	p := j.Plan
	if err := verifyReference(ctx, p.referenceRoot); err != nil {
		return err
	}
	r := requestFor(c.env, p.referenceRoot, c.root)
	r.Cases = []Case{p.Case}
	r.Run = c.run
	r.Progress = filepath.Join(j.dir, "reference-steps.jsonl")
	dir, err := os.MkdirTemp("", "go-auto-fault-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	r.Catalog = dir
	if err = c.cacheCatalog(dir); err != nil {
		return err
	}
	if err = c.networkCatalog(dir); err != nil {
		return err
	}
	if err = os.Symlink(filepath.Join(c.root, c.env.Chaos.Catalog, "custom.yaml"), filepath.Join(dir, "custom.yaml")); err != nil {
		return err
	}
	_, dedicated := p.storage()
	r.Inventory, err = c.env.identityInventory(c.root, true, dedicated, p.ID)
	if err != nil {
		return err
	}
	defer os.Remove(r.Inventory)
	if err = report.AtomicWrite(filepath.Dir(marker), filepath.Base(marker), []byte(j.dir+"\n")); err != nil {
		return err
	}
	res, runErr := r.call(ctx)
	if res.Error != "" && !res.Started {
		return errors.Join(runErr, os.Remove(marker))
	}
	if p.rolling() {
		if err := c.env.checkMetadataRoles(context.WithoutCancel(ctx)); err != nil {
			res.Released = false
			runErr = errors.Join(runErr, err)
		}
	}
	j.ReferenceReleased = res.Released
	err = errors.Join(runErr, j.referenceResults(res.Results))
	if !res.Released {
		return errors.Join(err, fmt.Errorf("reference cleanup not confirmed, retaining marker"))
	}
	state, probeErr := c.status(ctx)
	if probeErr != nil || state.OwnerRunID != c.run || len(state.Unresolved) != 0 || state.SharedPending != "" {
		return errors.Join(err, probeErr, fmt.Errorf("unconfirmed reference recovery, retaining marker"))
	}
	if saveErr := j.save(); saveErr != nil {
		return errors.Join(err, saveErr)
	}
	return errors.Join(err, os.Remove(marker))
}

func (j *journal) referenceResults(results []referenceStep) error {
	for i, result := range results {
		if i >= len(j.Plan.Steps) || result.Index != i+1 || j.Plan.Steps[i].Operation != result.Name {
			return fmt.Errorf("unexpected reference step %d", i+1)
		}
		step := j.Plan.Steps[i]
		key := step.Checks[0]
		start := time.Unix(0, result.Started).UTC()
		ev := event{At: start, Phase: "workload", Action: "intent", StepID: step.ID, Check: key}
		j.Events = append(j.Events, ev)
		ev.At, ev.Action = start.Add(time.Duration(result.Duration*float64(time.Second))), "result"
		err := j.ledger.Bool(key, true, result.Passed)
		if err != nil {
			ev.Error = err.Error()
		}
		j.Events = append(j.Events, ev)
		if err != nil {
			return fmt.Errorf("reference step %d %s: %w", i+1, step.Operation, err)
		}
	}
	if len(results) != len(j.Plan.Steps) {
		return fmt.Errorf("incomplete reference steps %d/%d", len(results), len(j.Plan.Steps))
	}
	return nil
}

// Reconcile only this run's explicit bindings. A double cache shrink must
// restore cache2 before cache1, independent of the order returned by list.
func (c *client) recoverReference(ctx context.Context, p Plan, items []execution) error {
	scenes := p.scenes()
	byScene := map[string]execution{}
	for _, item := range items {
		if item.Owner != owner || item.OwnerRun != c.run {
			continue
		}
		if _, seen := byScene[item.Scene]; seen || item.ID == "" {
			return fmt.Errorf("ambiguous execution for %s", item.Scene)
		}
		byScene[item.Scene] = item
	}
	if len(byScene) == 0 {
		return fmt.Errorf("no external executions for %s, verify reference resources", c.run)
	}
	var probes []client
	for i := len(scenes) - 1; i >= 0; i-- {
		item, ok := byScene[scenes[i].Scene]
		if !ok {
			continue
		}
		delete(byScene, item.Scene)
		if item.Status == "recovered" && (item.Observed == "recovered" || item.Observed == "inactive") {
			continue
		}
		probe := *c
		probe.scenario, probe.id = scenes[i], item.ID
		probes = append(probes, probe)
	}
	if len(byScene) > 0 {
		return fmt.Errorf("unrecognized execution for %s", c.run)
	}
	for _, probe := range probes {
		if p.runtimeTarget() {
			// Recovery uses the saved isolated member or test device.
			// A fresh precheck would no longer have the ephemeral variable.
			if err := probe.transition(ctx, "recover", "recovered"); err != nil {
				return err
			}
			continue
		}
		if err := probe.recover(ctx); err != nil {
			return err
		}
	}
	return nil
}
