package regression

import (
	"context"
	"testing"
	"time"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func TestReleaseIsFrozenSubsetOfFull(t *testing.T) {
	p, err := Build(t.Context(), "../../configs/runs/release.yaml", "../../configs/environments/40-dingostore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if p.Tasks != 259 || p.Unique != 127 || p.Unsupported != 0 || p.Release == nil || p.Release.Gaps != 7 || p.Release.Diagnostics != 8 || len(p.Release.Excluded) != 15 {
		t.Fatal("unexpected gate", p.Tasks, p.Unique, p.Release)
	}
	if p.Hashes[p.Release.Source] == "" || p.Hashes[p.RunFile] == "" {
		t.Fatal("source not pinned")
	}
	for _, b := range p.Batches {
		for _, v := range b.Tasks {
			if v.Unsupported != "" || v.Disposition != requiredTask || v.Contract == "" || v.Definition == "" {
				t.Fatal("non-assertable task in release", v)
			}
		}
	}
	before := p.matrixDigest()
	profile := p.Batches[0].Tasks[0].Profile
	p.Batches[0].Tasks[0].Profile += "changed"
	if p.matrixDigest() == before {
		t.Fatal("profile drift undetected")
	}
	p.Batches[0].Tasks[0].Profile = profile
	p.Batches[0].Tasks[0].Contract = "unknown"
	if p.matrixDigest() == before {
		t.Fatal("changed contract undetected")
	}
}

func TestReleaseRequiresExecutedPassAndConfirmedRelease(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   report.Status
		executed bool
		cleanup  string
		exit     int
	}{
		{"passed", report.Pass, true, "ready", 0},
		{"no evidence", report.Pass, false, "ready", 3},
		{"missing release", report.Pass, true, "", 2},
		{"unknown release", report.Pass, true, "unverified", 2},
		{"interrupted", report.Pass, true, "interrupted", 2},
		{"missing lease", report.Pass, true, "not-acquired", 2},
		{"observed", report.Observed, true, "ready", 3},
		{"timeout", report.Timeout, true, "ready", 2},
		{"failed", report.Fail, true, "ready", 1},
		{"blocked", report.Blocked, false, "not-started", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testEngine(t).state
			s.Plan.Release = &ReleaseScope{}
			s.Ended = time.Now()
			s.Attempts = []Attempt{{Batch: 1, Kind: "initial", Started: s.Ended, Ended: s.Ended, Indices: []int{0, 1}, Cleanup: tc.cleanup, Results: []Result{{Status: tc.status, Executed: tc.executed}, {Status: report.Pass, Executed: true}}}}
			if got := s.summary(); got.ExitCode != tc.exit || got.First[tc.status] < 1 || got.FirstExecuted == 0 {
				t.Fatalf("gate %+v", got)
			}
		})
	}
}

func TestChildCannotRewriteCheckListOrClaimAnotherLease(t *testing.T) {
	for _, name := range []string{"unsubstantiated-failure", "rewritten", "dropped-step", "cross-run", "digest", "slot-session", "owner", "missing-mount", "observation-as-pass", "wrong-identity"} {
		t.Run(name, func(t *testing.T) {
			e := testEngine(t)
			e.run = func(ctx context.Context, o runner.Options) (report.Report, error) {
				r := child(o)
				r.Cases = []report.CaseResult{pass(r, "g", "local"), pass(r, "g2", "remote")}
				c := &r.Cases[0]
				switch name {
				case "unsubstantiated-failure":
					c.Status = report.Fail
				case "rewritten":
					c.Required = []string{"fabricated"}
					c.Checks = []report.CheckResult{{Key: "fabricated", Passed: true}}
					for i := range c.StepExecutions {
						c.StepExecutions[i].Checks = nil
						c.StepExecutions[i].Results = nil
					}
				case "dropped-step":
					c.StepExecutions = c.StepExecutions[:len(c.StepExecutions)-1]
				case "cross-run":
					c.StepExecutions[0].RunID = "other"
				case "digest":
					c.CaseContractSHA256 = "changed"
				case "slot-session":
					r.Groups[0].SessionID = "other"
				case "owner":
					r.EnvironmentLock.Owner.RunID = "other"
				case "missing-mount":
					r.Groups[0].ClientLifecycle = &report.ClientLifecycleCounts{ReadyMounts: 1}
				case "observation-as-pass":
					c.Diagnostic = &report.CrashDiagnostic{Completed: true}
				case "wrong-identity":
					c.StepExecutions[0].InstanceID = "other"
				}
				return r, nil
			}
			if err := e.runBatches(t.Context()); err != nil {
				t.Fatal(err)
			}
			e.state.Ended = time.Now()
			if x := e.state.summary(); x.ExitCode != 2 {
				t.Fatalf("bad evidence accepted: %+v", x)
			}
		})
	}
}
