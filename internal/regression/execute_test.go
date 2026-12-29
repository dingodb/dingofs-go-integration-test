package regression

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/payload"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/steptrace"
)

func testEngine(t *testing.T) *engine {
	t.Helper()
	b := Batch{Config: "suite.yaml", Suite: "integration", Digest: "digest", Tasks: []Task{
		{TaskRef: runner.TaskRef{Group: "g", Case: "fs.smoke"}, Profile: "local"},
		{TaskRef: runner.TaskRef{Group: "g2", Case: "fs.smoke"}, Profile: "remote"},
	}}
	p := Plan{EnvironmentID: "test", Tasks: 2, Unique: 1, Pairs: 2, Batches: []Batch{b}, lock: envlock.Spec{ID: "test", Directory: t.TempDir()}}
	id := runner.ID()
	dir := filepath.Join(t.TempDir(), id)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return &engine{state: &State{Version: 1, ID: id, Plan: p, Fingerprint: p.Fingerprint(), Binary: "test"}, log: io.Discard, db: &store{dir: dir}}
}
func child(o runner.Options) report.Report {
	id := runner.ID()
	return report.Report{Groups: []report.GroupResult{{GroupID: "g", SessionID: "g", State: "Closed"}, {GroupID: "g2", SessionID: "g2", State: "Closed"}}, RunInfo: report.RunInfo{ExecutionID: o.ExecutionID, Batch: o.Batch}, RunID: id, RunnerSHA256: "test", SelectionDigest: o.ExpectedDigest, SuiteName: o.SuiteName, EnvironmentLock: &envlock.State{Owner: envlock.Owner{RunID: id}, EnvironmentID: "test", Status: "ready"}, FinishedAt: time.Now().UTC()}
}
func pass(r report.Report, g, p string) report.CaseResult {
	tc, _ := cases.Lookup("fs.smoke")
	c := report.CaseResult{ID: tc.ID, GroupID: g, SessionID: g, EnvironmentProfile: p, InstanceID: "instance-" + g, Status: report.Pass, CaseDefinitionVersion: tc.Definition.Version, CaseContractSHA256: tc.ContractDigest, CaseDefinitionSHA256: tc.DefinitionDigest, Required: tc.Spec.Required}
	c.WorkloadSeed = payload.WorkloadSeed(r.Seed, c.GroupID, c.ID)
	c.ClientWindowStart, c.ClientWindowEnd = r.FinishedAt.Add(-time.Second), r.FinishedAt
	for i := range tc.Definition.Steps {
		st := steptrace.Record{Identity: steptrace.Identity{RunID: r.RunID, GroupID: g, CaseID: tc.ID, InstanceID: c.InstanceID, SessionID: g}, Info: tc.Definition.StepInfo(i), Status: "PASS", StartedAt: r.FinishedAt, At: r.FinishedAt}
		for _, k := range st.Checks {
			st.Results = append(st.Results, steptrace.Check{Key: k, Passed: true})
			c.Checks = append(c.Checks, report.CheckResult{Key: k, Passed: true})
		}
		c.StepExecutions = append(c.StepExecutions, st)
	}
	return c
}
func TestRetryOnlyTransientAfterCleanRelease(t *testing.T) {
	e := testEngine(t)
	e.state.Plan.Retries = 1
	n := 0
	e.run = func(ctx context.Context, o runner.Options) (report.Report, error) {
		n++
		r := child(o)
		if n == 1 {
			r.Groups[1].SlotID = "s2"
			r.Cases = []report.CaseResult{pass(r, "g", "local"), {GroupID: "g2", ID: "fs.smoke", EnvironmentProfile: "remote", Status: report.Blocked, Errors: []string{"cache preparation: cache member query failed: context deadline exceeded"}}}
		} else {
			if !slices.Equal(o.ResumeTasks, []runner.TaskRef{{Group: "g2", Case: "fs.smoke", Slot: "s2"}}) {
				t.Fatalf("wrong retry %+v", o.ResumeTasks)
			}
			r.Cases = []report.CaseResult{pass(r, "g2", "remote")}
		}
		return r, nil
	}
	if err := e.runBatches(t.Context()); err != nil {
		t.Fatal(err)
	}
	x := e.state.summary()
	if n != 2 || x.ExecutedCases != 1 || x.ExecutedPairs != 2 || x.ExecutedTasks != 2 || x.Recovered != 1 || x.Tasks[1].First != report.Blocked || x.Tasks[1].Verdict != report.Pass {
		t.Fatalf("incorrect summary %+v", x)
	}
	if err := e.runBatches(t.Context()); err != nil || n != 2 {
		t.Fatal("replayed success")
	}
}

func TestIsolationAndPermissions(t *testing.T) {
	e := testEngine(t)
	s := e.state
	b := s.Plan.Batches[0]
	b.Fault = true
	s.Plan.Batches = append(s.Plan.Batches, b, s.Plan.Batches[0])
	s.Plan.Retries = 2
	calls := 0
	e.run = func(ctx context.Context, o runner.Options) (report.Report, error) {
		calls++
		r := child(o)
		r.EnvironmentLock.Status = "quarantined"
		r.CleanupErrors = []string{"mount retained"}
		r.Cases = []report.CaseResult{pass(r, "g", "local"), {GroupID: "g2", ID: "fs.smoke", EnvironmentProfile: "remote", Status: report.Blocked, Errors: []string{"cache preparation: context deadline exceeded"}}}
		return r, nil
	}
	if err := e.runBatches(t.Context()); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || s.summary().CleanupProblems != 1 || !strings.Contains(s.latest(2)[0].Reason, "allow-process-fault") || !strings.Contains(s.latest(3)[0].Reason, "unverified") {
		t.Fatal("unsafe dispatch or authorization")
	}
}
func TestFinalReportReconciliation(t *testing.T) {
	e := testEngine(t)
	s := e.state
	r := child(runner.Options{Batch: 1, SuiteName: "integration", ExecutionID: s.ID, ExpectedDigest: "digest"})
	c := pass(r, "g2", "remote")
	c.Status = report.Fail
	c.StepExecutions[0].Status = "FAIL"
	c.StepExecutions[0].Detail = "target operation failed"
	r.Cases = []report.CaseResult{pass(r, "g", "local"), c}
	data, _ := json.Marshal(r)
	path := filepath.Join(e.db.dir, "child.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	s.Attempts = []Attempt{{Batch: 1, Indices: []int{0, 1}, RunID: r.RunID, Path: path}}
	if err := e.reconcile(); err != nil {
		t.Fatal(err)
	}
	loaded, err := e.db.load()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending(loaded.Plan.Batches[0], loaded.latest(1), false)) != 0 || loaded.summary().ExitCode != 1 {
		t.Fatal("failed checkpoint import")
	}
	e.request = Request{Resume: s.ID, RetryFailed: true}
	e.run = func(ctx context.Context, o runner.Options) (report.Report, error) {
		if len(o.ResumeTasks) != 1 || o.ResumeTasks[0].Group != "g2" {
			t.Fatal("passed task replayed")
		}
		r := child(o)
		r.Cases = []report.CaseResult{pass(r, "g2", "remote")}
		return r, nil
	}
	if err = e.runBatches(t.Context()); err != nil {
		t.Fatal(err)
	}
	if x := s.summary(); x.ExitCode != 1 || x.Tasks[1].Last != report.Pass || x.NewFailures != 1 {
		t.Fatal("retry erased failure")
	}
}
func TestRejectCorruptCheckpointAndConcurrentResume(t *testing.T) {
	t.Chdir(t.TempDir())
	db, err := open("")
	if err != nil {
		t.Fatal(err)
	}
	defer db.lock.Close()
	if _, err = open(filepath.Base(db.dir)); err == nil {
		t.Fatal("concurrent resume allowed")
	}
	if _, err = open("../escape"); err == nil {
		t.Fatal("invalid id accepted")
	}
	if err = report.AtomicWrite(db.dir, "state.json", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if _, err = db.load(); err == nil {
		t.Fatal("bad checkpoint accepted")
	}
}
func TestFailureRequiresMatchingObservation(t *testing.T) {
	ctx, err := report.LoadContext("../../configs/ci/cluster40-known-issues.yaml")
	if err != nil {
		t.Fatal(err)
	}
	r := report.Report{Context: ctx}
	c := report.CaseResult{ID: "meta.directory_tree_rename_visibility", EnvironmentProfile: "dual.no-cache.stage-on", Status: report.Fail, StepExecutions: []steptrace.Record{{Info: steptrace.Info{ID: "verify-rename"}, Status: "FAIL"}}, Observations: []report.VisibilityObservation{{Phase: "rename", PathMismatches: []string{"old-tree:still-present"}}}}
	if len(r.Matches(c)) != 1 {
		t.Fatal("missing known issue")
	}
	c.Observations[0].PathMismatches = append(c.Observations[0].PathMismatches, "new-tree:missing")
	if len(r.Matches(c)) != 0 {
		t.Fatal("new failure hidden")
	}
}

func TestReviewEvidenceAndExitCodes(t *testing.T) {
	for _, tc := range []struct {
		name                                         string
		missingSteps, noLease, writeError, cancelled bool
		want                                         int
	}{
		{"no steps", true, false, false, false, 2}, {"no lock", false, true, false, false, 2}, {"lost evidence", false, false, true, false, 2}, {"cancelled", false, false, false, true, 130}, {"success", false, false, false, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := testEngine(t)
			s := e.state
			r := child(runner.Options{ExecutionID: s.ID, Batch: 1, SuiteName: "integration", ExpectedDigest: "digest"})
			r.Cases = []report.CaseResult{pass(r, "g", "local"), pass(r, "g2", "remote")}
			if tc.missingSteps {
				r.Cases[0].StepExecutions = nil
			}
			if tc.noLease {
				r.EnvironmentLock = nil
			}
			if tc.writeError {
				r.Errors = []string{"cannot save journal"}
				r.Cases[1].Status = report.Inconclusive
			}
			a := Attempt{Batch: 1, Indices: []int{0, 1}}
			s.record(&a, r, nil)
			s.Attempts = []Attempt{a}
			if tc.writeError {
				s.Attempts = append(s.Attempts, Attempt{Batch: 1, Ended: time.Now(), Indices: []int{1}, Results: []Result{{Status: report.Pass, Executed: true}}})
			}
			s.Cancelled = tc.cancelled
			s.Ended = time.Now()
			if x := s.summary(); x.ExitCode != tc.want {
				t.Fatalf("exit %d expected %d", x.ExitCode, tc.want)
			}
		})
	}
}
func TestRetryAuthorizationSurvivesBlockedRecheck(t *testing.T) {
	s := testEngine(t).state
	for _, status := range []report.Status{report.Fail, report.Blocked} {
		s.Attempts = append(s.Attempts, Attempt{Batch: 1, Indices: []int{0, 1}, Ended: time.Now(), Results: []Result{{Status: status}, {Status: report.Pass}}})
	}
	x := s.summary()
	if x.ExitCode != 2 || x.NewFailures != 1 || x.Latest[report.Blocked] != 1 || len(pending(s.Plan.Batches[0], s.latest(1), false)) != 0 {
		t.Fatal("lost original failure, missing blocker or implicit retry")
	}
}
func TestRetryClassification(t *testing.T) {
	for _, tc := range []struct {
		msg, instance string
		started, want bool
	}{
		{"cache preparation: cache member query failed: context deadline exceeded", "reserved", false, true},
		{"cache case failed: cache preparation: connection refused", "reserved", false, true},
		{"client runtime allocation: connection reset by peer", "", false, true},
		{"cache preparation: connection refused", "reserved", true, false},
		{"cache preparation: cleanup: context deadline exceeded", "reserved", false, false},
		{"cache case failed: operation timeout", "reserved", false, false},
		{"group preparation failed: permission denied", "", false, false},
	} {
		c := report.CaseResult{Status: report.Blocked, Errors: []string{tc.msg}, InstanceID: tc.instance}
		if tc.started {
			c.StepExecutions = []steptrace.Record{{StartedAt: time.Now(), Status: "BLOCKED"}}
		}
		if startupFailure(c) != tc.want {
			t.Fatalf("wrong retry decision %+v", tc)
		}
	}
}

func TestRecoveryRechecksOuterLease(t *testing.T) {
	s := testEngine(t).state
	spec := s.Plan.lock
	lease, err := envlock.Acquire(t.Context(), spec, envlock.Owner{RunID: "outer"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = lease.Close(false, "fixture"); err != nil {
		t.Fatal(err)
	}
	s.Attempts = []Attempt{{Batch: 1, LockOwner: "outer", Cleanup: "ready"}}
	if err = s.verifyController(); err == nil || s.Attempts[0].Cleanup != "unverified" {
		t.Fatal("stale controller lease appeared safe")
	}
}

func TestDeletedPathsAreNewFailures(t *testing.T) {
	ctx, err := report.LoadContext("../../configs/ci/cluster40-known-issues.yaml")
	if err != nil {
		t.Fatal(err)
	}
	r := report.Report{Context: ctx}
	c := report.CaseResult{ID: "meta.batch_namespace_visibility", EnvironmentProfile: "dual.no-cache.stage-on", Status: report.Fail, StepExecutions: []steptrace.Record{{Info: steptrace.Info{ID: "verify-mutate"}, Status: "FAIL"}}, Observations: []report.VisibilityObservation{{Phase: "mutate"}}}
	for _, paths := range [][]string{{"original-31:still-present"}, {"original-00:still-present", "original-16:still-present"}} {
		c.Observations[0].PathMismatches = paths
		if len(r.Matches(c)) != 0 {
			t.Fatal("deletion classified as a rename issue")
		}
	}
}

func TestReconcileRejectsMissingChecksAndTracksCancelledChild(t *testing.T) {
	for _, name := range []string{"cancelled", "missing", "failed", "duplicate", "bad-step", "bad-step-check"} {
		t.Run(name, func(t *testing.T) {
			e := testEngine(t)
			s := e.state
			r := child(runner.Options{ExecutionID: s.ID, Batch: 1, SuiteName: "integration", ExpectedDigest: "digest"})
			r.Cases = []report.CaseResult{pass(r, "g", "local"), pass(r, "g2", "remote")}
			first := &r.Cases[0]
			switch name {
			case "cancelled":
				r.Cancelled = true
			case "missing":
				first.Checks = nil
			case "failed":
				first.Checks[0].Passed = false
			case "bad-step":
				first.StepExecutions[0].Status = "ERROR"
			case "bad-step-check":
				first.StepExecutions[0].Results = []steptrace.Check{{Key: "required", Passed: false}}
			case "duplicate":
				first.Required = append(first.Required, "second")
				first.Checks = append(first.Checks, first.Checks[0])
			}
			file := filepath.Join(e.db.dir, "child.json")
			data, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(file, data, 0600); err != nil {
				t.Fatal(err)
			}
			s.Attempts = []Attempt{{Batch: 1, RunID: r.RunID, Indices: []int{0, 1}, Path: file}}
			if err = e.reconcile(); err != nil {
				t.Fatal(err)
			}
			saved, err := e.db.load()
			if err != nil {
				t.Fatal(err)
			}
			saved.Ended = time.Now()
			x := saved.summary()
			if name == "cancelled" {
				if x.ExitCode != 130 || !saved.Attempts[0].Cancelled {
					t.Fatal("lost cancellation")
				}
			} else if x.ExitCode != 2 || x.Tasks[0].Verdict != report.Error || x.Tasks[1].Verdict != report.Pass {
				t.Fatal("invalid evidence accepted")
			}
		})
	}
}

func TestPrivilegedFixtureOnlyWithGrant(t *testing.T) {
	e := testEngine(t)
	s := e.state
	s.Plan.Batches[0].DiskFixture = true
	n := 0
	e.run = func(ctx context.Context, o runner.Options) (report.Report, error) {
		n++
		r := child(o)
		r.Cases = []report.CaseResult{pass(r, "g", "local"), pass(r, "g2", "remote")}
		return r, nil
	}
	e.request.Options.AllowFilesystemControl = true
	e.request.Options.AllowProcessFault = true
	if err := e.runBatches(t.Context()); err != nil || n != 0 || s.latest(1)[0].Reason != "requires --allow-disk-fixture" {
		t.Fatalf("implicit disk permission %v", err)
	}
	e.request.AllowDiskFixture = true
	e.request.Resume = s.ID
	if err := e.runBatches(t.Context()); err != nil || n != 1 {
		t.Fatalf("explicit grant failed %v", err)
	}
}

func TestResumedCancellationDoesNotOverrideNewOutcome(t *testing.T) {
	e := testEngine(t)
	s := e.state
	r := child(runner.Options{ExecutionID: s.ID, Batch: 1, SuiteName: "integration", ExpectedDigest: "digest"})
	r.Cases = []report.CaseResult{pass(r, "g", "local"), pass(r, "g2", "remote")}
	r.Cases[1].Status = report.CancelledStatus
	r.Cancelled = true
	s.Attempts = []Attempt{{Batch: 1, Indices: []int{0, 1}}}
	s.record(&s.Attempts[0], r, nil)
	if s.summary().ExitCode != 130 {
		t.Fatal("cancelled child not reported")
	}
	e.request.Resume = s.ID
	e.run = func(ctx context.Context, o runner.Options) (report.Report, error) {
		if len(o.ResumeTasks) != 1 || o.ResumeTasks[0].Group != "g2" {
			t.Fatal("completed task replayed")
		}
		r := child(o)
		r.Cases = []report.CaseResult{pass(r, "g2", "remote")}
		return r, nil
	}
	if err := e.runBatches(t.Context()); err != nil {
		t.Fatal(err)
	}
	s.Ended = time.Now()
	if s.summary().ExitCode != 0 || !s.Attempts[0].Cancelled {
		t.Fatal("lost cancellation history or stale current cancellation")
	}
}
