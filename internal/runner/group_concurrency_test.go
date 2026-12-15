package runner

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

type concurrencyDriver struct{ stops int }

type rotatingConcurrencyDriver struct{ starts int }

func (d *rotatingConcurrencyDriver) Start(ctx context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	d.starts++
	return environment.Resource{ID: fmt.Sprintf("client-%d", d.starts), Role: "client1", Path: fmt.Sprintf("/mount/%d", d.starts), Owned: true}, nil
}
func (d *rotatingConcurrencyDriver) Ready(ctx context.Context, r environment.Resource) (environment.Resource, error) {
	return r, nil
}
func (d *rotatingConcurrencyDriver) Stop(ctx context.Context, r environment.Resource) error {
	return nil
}

func TestSafeInconclusiveRemountRefreshesResources(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := environment.GroupSpec{ID: "g", Mode: "managed", WorkRoot: t.TempDir(), RunID: "run", SessionID: "session", OutputDir: t.TempDir(), Clients: []environment.ClientSpec{{Role: "client1"}}}
	session, err := environment.NewManager().Prepare(context.Background(), g, &rotatingConcurrencyDriver{})
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Running(); err != nil {
		t.Fatal(err)
	}
	byRole := map[string]environment.Resource{"client1": session.Resources()[0]}
	if err := session.Restart(context.Background()); err != nil {
		t.Fatal(err)
	}
	task := caseTask{Case: mustCase(t, "data.remount_persistence"), Policy: clientLifecyclePolicy}
	out := caseOutcome{Result: report.CaseResult{Status: report.Inconclusive}}
	afterLifecycleCase(task, &out, byRole, session)
	if out.SafetyErr != nil || byRole["client1"].Path != "/mount/2" {
		t.Fatalf("out=%+v role=%+v", out, byRole["client1"])
	}
	if err := session.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestUnsafeRemountPropagatesSessionReason(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := environment.GroupSpec{ID: "g", Mode: "managed", WorkRoot: t.TempDir(), RunID: "run", SessionID: "session", OutputDir: t.TempDir(), Clients: []environment.ClientSpec{{Role: "client1"}}}
	session, err := environment.NewManager().Prepare(context.Background(), g, &rotatingConcurrencyDriver{})
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Running(); err != nil {
		t.Fatal(err)
	}
	session.HoldCleanup(errors.New("missing stage metrics"))
	task := caseTask{Case: mustCase(t, "data.writeback_restart_recovery"), Policy: clientLifecyclePolicy}
	out := caseOutcome{Result: report.CaseResult{Status: report.Inconclusive}}
	afterLifecycleCase(task, &out, map[string]environment.Resource{"client1": session.Resources()[0]}, session)
	if out.SafetyErr == nil || !strings.Contains(out.SafetyErr.Error(), "missing stage metrics") || !fatalCase(out) {
		t.Fatalf("unsafe state lost: %+v", out)
	}
	_ = session.Close(context.Background())
}

func mustCase(t *testing.T, id string) cases.Case {
	t.Helper()
	s, ok := findCase(id)
	if !ok {
		t.Fatal(id)
	}
	return s
}

func TestPendingCaseReasonIncludesFatalCause(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	out := []caseOutcome{{Started: true, Result: report.CaseResult{ID: "fs.smoke", Status: report.Error, Errors: []string{"helper failed"}}}, {Started: false}}
	reason := pendingCaseReason(context.Background(), out)
	if !strings.Contains(reason, "fs.smoke") || !strings.Contains(reason, "helper failed") {
		t.Fatal(reason)
	}
	out[0].Result.Status = report.CancelledStatus
	out[1] = caseOutcome{Started: true, CleanupErr: errors.New("unconfirmed exit"), Result: report.CaseResult{ID: "data.overwrite"}}
	reason = pendingCaseReason(context.Background(), out)
	if !strings.Contains(reason, "data.overwrite") || !strings.Contains(reason, "unconfirmed exit") {
		t.Fatalf("cancelled sibling masked cleanup failure: %s", reason)
	}
}

func (d *concurrencyDriver) Start(ctx context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	return environment.Resource{ID: "client", Role: "client1", Path: filepath.Join(g.WorkRoot, "mount"), Owned: true}, nil
}
func (d *concurrencyDriver) Ready(ctx context.Context, r environment.Resource) (environment.Resource, error) {
	return r, nil
}
func (d *concurrencyDriver) Stop(ctx context.Context, r environment.Resource) error {
	d.stops++
	return nil
}

func TestGroupParallelCasesKeepReportOrderAndDistinctInstances(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	ids := []string{"fs.smoke", "data.overwrite"}
	tasks := make([]caseTask, len(ids))
	for i, id := range ids {
		s, ok := findCase(id)
		if !ok {
			t.Fatal(id)
		}
		tasks[i] = caseTask{Index: i, Case: s, Policy: policyFor(s), InstanceID: id}
	}
	first := make(chan struct{})
	second := make(chan struct{})
	out, peak := scheduleCases(context.Background(), 2, tasks, func(ctx context.Context, task caseTask) caseOutcome {
		if task.Index == 0 {
			close(first)
			<-second
		} else {
			<-first
			close(second)
		}
		return caseOutcome{Result: report.CaseResult{ID: task.Case.ID, Status: report.Pass}}
	})
	r := report.Report{Cases: []report.CaseResult{pendingCaseResult(ids[0], "g", "not executed"), pendingCaseResult(ids[1], "g", "not executed")}}
	applyCaseOutcomes(&r, 0, "g", "session", t.TempDir(), out, nil, "")
	b, err := json.Marshal(r.Cases[0])
	if err != nil {
		t.Fatal(err)
	}
	var encoded map[string]any
	if err := json.Unmarshal(b, &encoded); err != nil {
		t.Fatal(err)
	}
	if peak != 2 || r.Cases[0].ID != ids[0] || r.Cases[1].ID != ids[1] || r.Cases[0].InstanceID == r.Cases[1].InstanceID || encoded["concurrency_mode"] != "Parallel" || encoded["isolation_reason"] != nil || encoded["concurrency_policy"] != nil || r.Cases[0].RunDuration <= 0 {
		t.Fatalf("peak=%d cases=%+v", peak, r.Cases)
	}
}

func TestGroupFatalCancelsAndDrainsBeforeClose(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	output := t.TempDir()
	driver := &concurrencyDriver{}
	g := environment.GroupSpec{ID: "g", Mode: "managed", WorkRoot: t.TempDir(), RunID: "run", SessionID: "session", OutputDir: output, Clients: []environment.ClientSpec{{Role: "client1"}}}
	session, err := environment.NewManager().Prepare(context.Background(), g, driver)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Running(); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	finished := make(chan struct{})
	tasks := []caseTask{{Index: 0, InstanceID: "a", Policy: parallelPolicy}, {Index: 1, InstanceID: "b", Policy: parallelPolicy}, {Index: 2, InstanceID: "c", Policy: parallelPolicy}}
	out, _ := scheduleCases(context.Background(), 2, tasks, func(ctx context.Context, task caseTask) caseOutcome {
		if task.Index == 0 {
			<-started
			return caseOutcome{Result: report.CaseResult{ID: "fs.smoke", Status: report.Error}}
		}
		if task.Index == 1 {
			close(started)
			<-ctx.Done()
			close(finished)
		}
		return caseOutcome{Result: report.CaseResult{ID: "data.overwrite", Status: report.Pass}}
	})
	r := report.Report{Cases: []report.CaseResult{pendingCaseResult("fs.smoke", "g", "not executed"), pendingCaseResult("data.overwrite", "g", "not executed"), pendingCaseResult("fs.smoke", "g", "not executed")}}
	if !applyCaseOutcomes(&r, 0, "g", "session", output, out, session, "group quarantined") {
		t.Fatal("fatal did not quarantine")
	}
	if err := session.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-finished:
	default:
		t.Fatal("closed before in-flight case drained")
	}
	if session.State() != "Quarantined" || driver.stops != 1 || r.Cases[2].Status != report.Blocked || r.Cases[2].InstanceID != "" {
		t.Fatalf("session=%s stops=%d cases=%+v", session.State(), driver.stops, r.Cases)
	}
}

func TestGroupAssertionFailContinues(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	tasks := []caseTask{{Index: 0, Policy: parallelPolicy}, {Index: 1, Policy: parallelPolicy}}
	out, _ := scheduleCases(context.Background(), 1, tasks, func(ctx context.Context, task caseTask) caseOutcome {
		status := report.Pass
		if task.Index == 0 {
			status = report.Fail
		}
		return caseOutcome{Result: report.CaseResult{Status: status}}
	})
	if !out[1].Started || out[0].Result.Status != report.Fail || out[1].Result.Status != report.Pass {
		t.Fatal(out)
	}
}

func TestApplyCaseOutcomesRetainsUnsupportedCaseID(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r := report.Report{Cases: []report.CaseResult{pendingCaseResult("unknown.case", "g", "not executed")}}
	out := []caseOutcome{{Started: true, Result: report.CaseResult{Status: report.Error, Errors: []string{"unsupported case"}}}}
	applyCaseOutcomes(&r, 0, "g", "session", t.TempDir(), out, nil, "")
	if r.Cases[0].ID != "unknown.case" {
		t.Fatalf("lost selected case ID: %+v", r.Cases[0])
	}
}
