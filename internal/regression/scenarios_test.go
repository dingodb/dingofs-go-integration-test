package regression

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func TestScenarioRollupDoesNotRelaxRelease(t *testing.T) {
	e := testEngine(t)
	s := e.state
	s.Plan.Release = &ReleaseScope{}
	for i := range s.Plan.Batches[0].Tasks {
		s.Plan.Batches[0].Tasks[i].ScenarioID = "v1-same"
	}
	s.Plan.countScenarios()
	now := time.Now()
	s.Ended = now
	add := func(idx int, kind string, r Result) {
		s.Attempts = append(s.Attempts, Attempt{Batch: 1, Started: now, Ended: now, Kind: kind, Cleanup: "ready", Indices: []int{idx}, Results: []Result{r}})
	}
	add(0, "initial", Result{Status: report.Pass, Executed: true})
	if x := s.summary(); x.ExitCode == 0 || x.Scenarios.Unresolved != 1 || x.Scenarios.Total != 1 || x.Scenarios.Statuses[report.Pending] != 1 {
		t.Fatal(x)
	}
	add(1, "initial", Result{Status: report.Blocked})
	if x := s.summary(); x.ExitCode == 0 || x.Scenarios.Statuses[report.Blocked] != 1 || x.Scenarios.Executions != 1 {
		t.Fatal(x)
	}
	add(1, "retry", Result{Status: report.Fail, Executed: true, Known: "D-1", Reason: "<script>alert(1)</script>"})
	add(1, "resume", Result{Status: report.Pass, Executed: true})
	x := s.summary()
	q := x.Scenarios
	if x.ExitCode != 1 || x.Tasks[1].Attempts != 3 || q.PlannedItems != 2 || q.Total != 1 || q.ExtraItems != 1 ||
		q.KnownFailures != 1 || q.NewFailures != 0 || q.FirstStatuses[report.Blocked] != 1 || q.LatestStatuses[report.Pass] != 1 ||
		q.Statuses[report.Fail] != 1 || q.Executions != 3 || q.AutoRetries != 1 || q.ManualRetests != 1 || q.FirstExecutions != 1 {
		t.Fatal(x)
	}
	if err := s.publish(e.db.dir); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(e.db.dir, "report.html"))
	if err != nil || !strings.Contains(string(raw), "100.00%") || !strings.Contains(string(raw), "执行详情") || strings.Contains(string(raw), "<script>") {
		t.Fatalf("bad standalone HTML: %v", err)
	}
	h, err := report.ScanHistory(e.db.dir, time.Now())
	if err != nil || len(h.Portal().Reviews) != 1 || !reflect.DeepEqual(h.Portal().Reviews[0].Scenarios, q) {
		t.Fatalf("portal summary mismatch %v %v", err, h.Warnings)
	}
	s.Attempts = s.Attempts[:1]
	add(1, "initial", Result{Status: report.Pass, Executed: true})
	if x := s.summary(); x.ExitCode != 0 || x.ExecutedTasks != 2 || x.Scenarios.Statuses[report.Pass] != 1 {
		t.Fatal(x)
	}
	s.Attempts[1].Cleanup = "unverified"
	if x := s.summary(); x.ExitCode == 0 || x.CleanupProblems != 1 || x.Scenarios.Statuses[report.Pass] != 1 {
		t.Fatal(x)
	}
}

func TestRejectScenarioEvidenceDrift(t *testing.T) {
	for _, id := range []string{"", "wrong", "expected"} {
		s := testEngine(t).state
		b := &s.Plan.Batches[0]
		b.Tasks[0].ScenarioID = "expected"
		a := &Attempt{Batch: 1, Indices: []int{0}}
		r := child(runner.Options{ExecutionID: s.ID, Batch: 1, ExpectedDigest: b.Digest, SuiteName: b.Suite})
		c := pass(r, "g", "local")
		c.ScenarioID = id
		r.Cases = []report.CaseResult{c}
		s.record(a, r, nil)
		if id == "expected" {
			if a.Results[0].Status != report.Pass || a.EvidenceError {
				t.Fatal(a)
			}
		} else if a.Results[0].Status != report.Error || !a.EvidenceError {
			t.Fatal(a)
		}
	}
}

func TestDiagnosticOnlyRates(t *testing.T) {
	e := testEngine(t)
	s := e.state
	s.Ended = time.Now()
	for i := range s.Plan.Batches[0].Tasks {
		task := &s.Plan.Batches[0].Tasks[i]
		task.ScenarioID = task.Profile
		task.Disposition = diagnosticTask
	}
	if err := s.publish(e.db.dir); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(e.db.dir, "report.html"))
	if err != nil || strings.Count(string(raw), "<strong>—</strong>") != 2 || strings.Contains(string(raw), "NaN") {
		t.Fatalf("invalid zero denominator %v", err)
	}
}
