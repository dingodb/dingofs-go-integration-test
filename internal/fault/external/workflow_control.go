package external

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dingofs-test/internal/report"
	"go.yaml.in/yaml/v3"
)

type faultAction struct {
	Alias, Plan, Scene, ExecutionID, Status string
	StartedAt                               time.Time
	ActiveAt, RecoveryStartedAt             time.Time `json:",omitzero"`
	FinishedAt                              time.Time
	Hits                                    int
}
type activeAction struct {
	index int
	tool  *client
	stop  func()
}
type flow struct {
	writebackStarted bool
	crashEvidence    attributes
	switchEvidence   attributes
	observations     attributes
	reader           *continuousReader
	j                *journal
	c                *client
	cancel           context.CancelCauseFunc
	active           map[string]*activeAction
	checks           map[string]string
	writeSizes       map[string]int64
	fixtures         map[string]attributes
	opened           map[string]bool
	restoring        bool

	remote func(context.Context, string, string, attributes, attributes) (attributes, error)
}

func (f *flow) toolFor(binding string) (*client, error) {
	if !slices.Contains(f.j.Plan.Workflow.Bindings, binding) {
		return nil, fmt.Errorf("undeclared fault %s", binding)
	}
	file, name, _ := strings.Cut(binding, "#")
	tool := *f.c
	tool.id = ""
	tool.scenario = Case{ID: f.j.Plan.ID, Plan: file, Scene: name, HighRisk: true}
	return &tool, nil
}
func (f *flow) configure(tool *client, target string, values attributes) error {
	if target == "" {
		return nil
	}
	path, err := tool.env.identityInventory(tool.root, false, false, f.j.Plan.ID)
	if err != nil {
		return err
	}
	defer os.Remove(path)
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var doc map[string]any
	if err = yaml.Unmarshal(b, &doc); err != nil {
		return err
	}
	targets, ok := doc["targets"].(map[string]any)
	if !ok {
		return fmt.Errorf("missing inventory")
	}
	// Preserve the integer type required by the chaos catalog when encoding SSH JSON as YAML.
	for _, key := range []string{"pid", "start_ticks"} {
		if n, ok := values[key].(float64); ok {
			if n < 1 || n != float64(int64(n)) {
				return fmt.Errorf("invalid managed process %s", key)
			}
			values[key] = int64(n)
		}
	}
	targets[target] = values
	b, err = yaml.Marshal(doc)
	if err != nil {
		return err
	}
	// Keep credentials out of reports. Status and recovery use persisted specs.
	temp, err := os.CreateTemp("", "workflow-inventory-*.yaml")
	if err != nil {
		return err
	}
	tool.inventory = temp.Name()
	if _, err = temp.Write(b); err != nil {
		temp.Close()
		os.Remove(temp.Name())
		return err
	}
	return temp.Close()
}
func (f *flow) inject(ctx context.Context, alias, binding, vars, target string, values attributes) error {
	if alias == "" || f.active[alias] != nil {
		return fmt.Errorf("invalid duplicate alias %q", alias)
	}
	t, err := f.toolFor(binding)
	if err != nil {
		return err
	}
	if err = f.configure(t, target, values); err != nil {
		return err
	}
	if t.inventory != "" {
		defer os.Remove(t.inventory)
	}
	t.variables = vars
	if err = t.precheck(ctx); err != nil {
		return err
	}
	j := f.j
	n := len(j.Actions)
	a := faultAction{Alias: alias, Plan: t.scenario.Plan, Scene: t.scenario.Scene, StartedAt: time.Now().UTC(), Status: "injecting"}
	j.Actions = append(j.Actions, a)
	if err = j.save(); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	x := &activeAction{index: n, tool: t}
	f.active[alias] = x
	err = t.transition(context.WithoutCancel(ctx), "inject", "active")
	j.Actions[n].ExecutionID = t.id
	if err != nil {
		return err
	}
	x.stop = t.renew(f.cancel)
	j.Actions[n].Status = "active"
	j.Actions[n].ActiveAt = time.Now().UTC()
	return j.save()
}
func (f *flow) status(ctx context.Context, alias string, minHits int) error {
	a := f.active[alias]
	if a == nil {
		return fmt.Errorf("no active fault %q", alias)
	}
	r, err := a.tool.call(ctx, "status")
	if err != nil {
		return err
	}
	if !a.tool.owns(r.execution) || r.ID != a.tool.id || r.Status != "active" || r.Observed != "active" {
		return fmt.Errorf("unconfirmed fault %s", alias)
	}
	hits := 0
	for _, task := range r.Tasks {
		hits += task.State.Hits
	}
	f.j.Actions[a.index].Hits = hits
	if hits < minHits {
		return fmt.Errorf("fault %s hit %d times, need %d", alias, hits, minHits)
	}
	return nil
}
func recoverAction(ctx context.Context, t *client, a *faultAction) error {
	if a.ExecutionID == "" {
		items, err := t.list(ctx)
		if err != nil {
			return err
		}
		for _, item := range items {
			if t.owns(item) && item.Status != "recovered" {
				if a.ExecutionID != "" {
					return fmt.Errorf("ambiguous fault owner")
				}
				a.ExecutionID = item.ID
			}
		}
		if a.ExecutionID == "" {
			return fmt.Errorf("cannot reconcile %s", a.Alias)
		}
	}
	t.id = a.ExecutionID
	if err := t.transition(ctx, "recover", "recovered"); err != nil {
		return err
	}
	a.Status = "recovered"
	a.FinishedAt = time.Now().UTC()
	return nil
}
func (f *flow) recover(ctx context.Context, alias string) error {
	a := f.active[alias]
	if a == nil {
		return fmt.Errorf("unknown fault %q", alias)
	}
	action := &f.j.Actions[a.index]
	if action.RecoveryStartedAt.IsZero() {
		action.RecoveryStartedAt = time.Now().UTC()
		// Publishing progress must never block recovery on a failed write.
		// The mandatory save after the transition persists the timestamp too.
		_ = f.j.save()
	}
	var restore attributes
	if action.Scene == "remote_cache_test_path_hide" && action.ExecutionID != "" {
		var err error
		restore, err = f.rpc(ctx, "fs1", "prepare_cache_restore", attributes{"execution": action.ExecutionID}, nil)
		if err != nil {
			return err
		}
	}
	if a.stop != nil {
		a.stop()
		a.stop = nil
	}
	if err := recoverAction(ctx, a.tool, &f.j.Actions[a.index]); err != nil {
		return err
	}
	delete(f.active, alias)
	if err := f.j.save(); err != nil {
		return err
	}
	if restore != nil {
		_, err := f.rpc(ctx, "fs1", "verify_cache_restore", restore, nil)
		return err
	}
	return nil
}
func (f *flow) once(ctx context.Context, binding, variables string, steps, seconds int, afterStart func() error) error {
	tool, err := f.toolFor(binding)
	if err != nil {
		return err
	}
	tool.variables = variables
	n := len(f.j.Actions)
	f.j.Actions = append(f.j.Actions, faultAction{Plan: tool.scenario.Plan, Scene: tool.scenario.Scene, Status: "running", StartedAt: time.Now().UTC()})
	if err = f.j.save(); err != nil {
		return err
	}
	wait, err := tool.startOneShot(ctx, steps, seconds)
	if err != nil {
		return err
	}
	// A failed workload signal must never prevent the tool from restoring the instance.
	var signalErr error
	if afterStart != nil {
		signalErr = afterStart()
	}
	err = wait()
	health, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()
	check := tool.env.checkMetadataRoles(health)
	if err == nil && check == nil {
		f.j.Actions[n].Status = "completed"
		f.j.Actions[n].FinishedAt = time.Now().UTC()
	}
	return errors.Join(signalErr, err, check, f.j.save())
}
func (f *flow) cleanup(ctx context.Context) error {
	// The killed client's saved configuration can point only to the lost alias.
	// Restore connectivity before attempting a replacement mount on failure.
	for i, a := range f.j.Actions {
		if a.Scene == "mds_alias_249_loss" {
			if x := f.active[a.Alias]; x != nil && x.index == i {
				if err := f.recover(ctx, a.Alias); err != nil {
					return err
				}
			}
		}
	}
	var failures []error
	for i := len(f.j.Actions) - 1; i >= 0; i-- {
		a := f.j.Actions[i]
		if a.Status == "running" {
			failures = append(failures, fmt.Errorf("unverified restart %s", a.Scene))
			continue
		}
		if a.Status == "recovered" || a.Status == "completed" {
			continue
		}
		if x := f.active[a.Alias]; x != nil && x.index == i {
			if strings.HasPrefix(a.Scene, "managed_") {
				failures = append(failures, f.restoreManaged(ctx, a.Alias))
			}
			failures = append(failures, f.recover(ctx, a.Alias))
		} else {
			failures = append(failures, fmt.Errorf("unresolved action %s", a.Alias))
		}
	}
	if err := errors.Join(failures...); err != nil {
		return err // Keep managed resources for reconciliation.
	}
	return nil
}
func (j *journal) runWorkflow(parent context.Context, c *client, marker string) (err error) {
	if j.Plan.workflow == nil || j.Plan.Blocked != "" {
		return fmt.Errorf("unavailable workflow")
	}
	if err = report.AtomicWrite(filepath.Dir(marker), filepath.Base(marker), []byte(j.dir+"\n")); err != nil {
		return err
	}
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	f := &flow{j: j, c: c, cancel: cancel, active: map[string]*activeAction{}, checks: map[string]string{}, fixtures: map[string]attributes{}, opened: map[string]bool{}}
	f.remote = f.ssh
	defer func() {
		restore, stop := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Minute)
		defer stop()
		err = f.endReader(err)
		j.HoldReason = holdReason(err)
		// Recover the injected fault even on failure. Keep the run-specific
		// cache and files available for review until explicit recovery.
		if err != nil && f.writebackStarted {
			j.HoldReason = writebackHold
		}
		f.restoring = true
		fence := f.freeze(restore)
		cleanup := errors.Join(fence, f.cleanup(restore))
		f.sampleLogs(restore)
		if cleanup == nil && j.HoldReason == stageHold {
			// Cancellation must still restore the fault, but must not start
			// destructive stage cleanup or authorize more work.
			stageCtx, done := context.WithTimeout(ctx, 10*time.Minute)
			defer done()
			cleanup = f.drain(stageCtx, false)
		} else if cleanup == nil {
			cleanup = f.drain(restore, false)
		}
		err = errors.Join(err, context.Cause(ctx), cleanup)
		if cleanup != nil {
			return
		}
		state, e := c.status(restore)
		if e != nil || len(state.Unresolved) > 0 || state.OwnerRunID != c.run || state.SharedPending != "" ||
			(j.HoldReason == stageHold && !f.stageOwner(state)) {
			err = errors.Join(err, e, fmt.Errorf("workflow cleanup unverified"))
			return
		}
		j.WorkflowReleased = true
		if e = j.save(); e == nil {
			e = os.Remove(marker)
		}
		err = errors.Join(err, e)
	}()
	return f.run(ctx)
}
func (f *flow) run(ctx context.Context) error {
	j := f.j
	for i, s := range j.Plan.workflow.Steps {
		if err := ctx.Err(); err != nil {
			return err
		}
		step := j.Plan.Steps[i]
		ev := event{At: time.Now().UTC(), Phase: "workload", Action: "intent", StepID: step.ID, Check: step.Checks[0]}
		j.Events = append(j.Events, ev)
		if err := j.save(); err != nil {
			return err
		}
		if s.Operation == "stop_and_umount" || s.Operation == "stop_and_umount_clients" {
			final := true
			for _, later := range j.Plan.workflow.Steps[i+1:] {
				switch later.Operation {
				case "mount_client", "mount_clients", "mount_client_expect_fail", "s3_mount_or_io_expect_error":
					final = false
				}
			}
			if final {
				s.Parameter = maps.Clone(s.Parameter)
				if s.Parameter == nil {
					s.Parameter = attributes{}
				}
				s.Parameter["remove_data"] = true
			}
		}
		f.observations = nil
		err := f.step(ctx, s)
		ev.Observations = f.observations
		ev.At = time.Now().UTC()
		ev.Action = "result"
		if err != nil {
			ev.Error = err.Error()
		}
		j.Events = append(j.Events, ev)
		if failure := j.ledger.Bool(ev.Check, true, err == nil); failure != nil && err == nil {
			err = failure
		}
		if err = errors.Join(err, j.save()); err != nil {
			return fmt.Errorf("%s %s: %w", step.ID, s.Operation, err)
		}
	}
	return nil
}
func (c *client) resumeWorkflow(ctx context.Context, p Plan, j *journal, items []execution) error {
	for i := len(j.Actions) - 1; i >= 0; i-- {
		a := &j.Actions[i]
		if a.Status == "completed" || a.Status == "recovered" {
			continue
		}
		if a.Status == "running" || !slices.Contains(p.Workflow.Bindings, a.Plan+"#"+a.Scene) {
			return fmt.Errorf("unverified restart or binding")
		}
		t := *c
		t.scenario = Case{ID: p.ID, Plan: a.Plan, Scene: a.Scene, HighRisk: true}
		if a.ExecutionID != "" && !slices.ContainsFunc(items, func(e execution) bool { return t.owns(e) && e.ID == a.ExecutionID }) {
			return fmt.Errorf("cannot verify ownership")
		}
		if err := recoverAction(ctx, &t, a); err != nil {
			return err
		}
		if err := j.save(); err != nil {
			return err
		}
	}
	if !j.WorkflowReleased {
		if j.Status != "failed" {
			return fmt.Errorf("client cleanup unconfirmed, retaining marker")
		}
		f := flow{j: j, c: c, opened: map[string]bool{"fs1": true, "fs2": true, "fs3": true}}
		f.remote = f.ssh
		if err := f.freeze(ctx); err != nil {
			return err
		}
		// Explicit, owner-checked recovery acknowledges the evidence hold.
		err := f.drain(ctx, true)
		if err != nil {
			return err
		}
		j.WorkflowReleased = true
		if err := j.save(); err != nil {
			return err
		}
	}
	state, err := c.status(ctx)
	if err != nil {
		return err
	}
	if len(state.Unresolved) > 0 || state.OwnerRunID != c.run || state.SharedPending != "" {
		return fmt.Errorf("unresolved workflow")
	}
	return os.Remove(c.marker())
}
