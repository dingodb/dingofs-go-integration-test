package runner

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestStepJournalDurableStartDuringBlockedWork(t *testing.T) {
	tc, _ := cases.Lookup("fs.smoke")
	ledger, _ := check.New(tc.Spec)
	spec := executor.StartSpec{OutputDir: t.TempDir(), RunID: "run", InstanceID: "instance", SessionID: "session"}
	ctx, j, err := newStepJournal(context.Background(), spec, tc, ledger)
	if err != nil {
		t.Fatal(err)
	}
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- steptrace.Run(ctx, steptrace.Info{ID: "write"}, func(context.Context) error { close(entered); <-release; return nil })
	}()
	<-entered
	b, readErr := os.ReadFile(filepath.Join(spec.OutputDir, "instance-steps.jsonl"))
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	r := report.CaseResult{Status: report.Pass}
	j.finish(ctx, &r, true)
	var rec steptrace.Record
	if readErr != nil || json.Unmarshal(b, &rec) != nil || rec.Status != "START" || rec.CaseID != "fs.smoke" || rec.InstanceID != "instance" {
		t.Fatalf("read=%v data=%s", readErr, b)
	}
	if r.Status == report.Pass {
		t.Fatal("passed with missing planned steps")
	}
}
func TestHelperSetupFailureMarksStepsNotRun(t *testing.T) {
	tc, _ := cases.Lookup("fs.smoke")
	spec := executor.StartSpec{OutputDir: t.TempDir(), InstanceID: "instance", ActorID: "client1"}
	r, _, _ := runCase(context.Background(), "/no/such/helper", executor.RemoteEndpoint{}, spec, tc, 1)
	if r.Status != report.Error || len(r.StepExecutions) != len(tc.Definition.Steps) || r.StepJournal == "" {
		t.Fatal(r)
	}
	for _, rec := range r.StepExecutions {
		if rec.Status != "NOT_RUN" {
			t.Fatal(rec)
		}
	}
}

func TestStepJournalLostCompletionMakesCaseError(t *testing.T) {
	tc, _ := cases.Lookup("fs.smoke")
	ledger, _ := check.New(tc.Spec)
	spec := executor.StartSpec{OutputDir: t.TempDir(), InstanceID: "case-instance"}
	var terminal []steptrace.Record
	ctx := withStepHook(context.Background(), func(s steptrace.Record) { terminal = append(terminal, s) })
	ctx, j, err := newStepJournal(ctx, spec, tc, ledger)
	if err != nil {
		t.Fatal(err)
	}
	steps := tc.Definition.Steps
	if err := steptrace.Run(ctx, steptrace.Info{ID: steps[0].ID}, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	err = steptrace.Run(ctx, steptrace.Info{ID: steps[1].ID}, func(context.Context) error { return j.file.Close() })
	if err == nil {
		t.Fatal("lost completion write was ignored")
	}
	if err := steptrace.NotRun(ctx, tc.Definition.StepInfo(2), "stopped after journal error"); err == nil {
		t.Fatal("lost NOT_RUN write was ignored")
	}
	r := report.CaseResult{Status: report.Pass}
	j.finish(ctx, &r, true)
	if r.Status != report.Error || r.StepExecutions[1].Status != "UNKNOWN" || r.StepExecutions[2].Status != "NOT_RUN" {
		t.Fatal(r)
	}
	var statuses []string
	for _, rec := range terminal {
		statuses = append(statuses, rec.Status)
	}
	if !slices.Equal(statuses, []string{"START", "PASS", "START", "UNKNOWN", "NOT_RUN"}) {
		t.Fatal("terminal notifications", statuses)
	}
	content, err := os.ReadFile(filepath.Join(spec.OutputDir, r.StepJournal))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	var last steptrace.Record
	if len(lines) != 3 || json.Unmarshal([]byte(lines[2]), &last) != nil || last.Status != "START" || last.ID != steps[1].ID {
		t.Fatalf("unexpected durable evidence: %s", content)
	}

}

func TestPreflightFailureReportsOnlySelectedUndispatchedSteps(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	var terminal []steptrace.Record
	r, err := Run(context.Background(), Options{Mount: t.TempDir(), OutputDir: t.TempDir(), HelperPath: "/no/such/dingofs-test-helper", OnStep: func(s steptrace.Record) { terminal = append(terminal, s) }})
	if err == nil || len(r.Cases) != 1 {
		t.Fatal(err, r)
	}
	c := r.Cases[0]
	if len(c.StepExecutions) != len(c.DefinitionSnapshot.Steps) || len(terminal) != len(c.StepExecutions) {
		t.Fatalf("steps=%+v terminal=%v", c.StepExecutions, terminal)
	}
	for i, s := range c.StepExecutions {
		if s.Status != "NOT_RUN" || s.Index != i+1 || s.Total != len(c.DefinitionSnapshot.Steps) || s.ID != c.DefinitionSnapshot.Steps[i].ID || s.RunID != r.RunID || s.Detail == "" || !s.StartedAt.IsZero() {
			t.Fatal(s)
		}
	}
	if c.InstanceID != "" || c.StepJournal != "" {
		t.Fatal("unexpected execution identity or journal", c)
	}
	raw, err := os.ReadFile(filepath.Join(r.Environment["output"], "report.json"))
	var saved report.Report
	if err != nil || json.Unmarshal(raw, &saved) != nil || len(saved.Cases[0].StepExecutions) != len(terminal) {
		t.Fatal(err, string(raw))
	}
}

func TestFinalUnscheduledStepsPreserveStartedCasesAndInitialSelection(t *testing.T) {
	pending := pendingCaseResult("fs.smoke", "g", "cancelled while queued")
	if len(pending.StepExecutions) != 0 {
		t.Fatal("selection snapshot marked final")
	}
	started := pending
	started.InstanceID = "was-dispatched"
	results := []report.CaseResult{pending, started}
	var events []steptrace.Record
	ctx := withStepHook(context.Background(), func(s steptrace.Record) { events = append(events, s) })
	finishUnscheduledSteps(ctx, "run", results, "")
	finishUnscheduledSteps(ctx, "run", results, "")
	if len(events) != len(pending.DefinitionSnapshot.Steps) || len(results[1].StepExecutions) != 0 {
		t.Fatal(events, results)
	}
	for _, event := range events {
		if event.Status != "NOT_RUN" || event.Detail != "cancelled while queued" {
			t.Fatal(event)
		}
	}
}

func TestAssignedInstanceRoleValidationWritesNotRunJournal(t *testing.T) {
	tc, _ := cases.Lookup("fs.smoke")
	dir := t.TempDir()
	var terminal []steptrace.Record
	ctx := withStepHook(context.Background(), func(s steptrace.Record) { terminal = append(terminal, s) })
	task := caseTask{Case: tc, InstanceID: "selected-instance"}
	g := environment.GroupSpec{ID: "g", SessionID: "session", Clients: []environment.ClientSpec{{Role: "client1"}}}
	out := executeGroupCase(ctx, task, environment.Config{}, g, nil, Options{}, dir, "run", 1, nil)
	c := out.Result
	if c.Status != report.Error || c.InstanceID != task.InstanceID || c.StepJournal == "" || len(terminal) != len(tc.Definition.Steps) || len(c.StepExecutions) != len(terminal) {
		t.Fatal(c, terminal)
	}
	for _, s := range terminal {
		if s.Status != "NOT_RUN" || s.InstanceID != c.InstanceID || !strings.Contains(s.Detail, "missing prepared role") {
			t.Fatal(s)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, c.StepJournal)); err != nil {
		t.Fatal(err)
	}
}
