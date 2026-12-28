package regression

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func TestReleaseIsFrozenSubsetOfFull(t *testing.T) {
	const environment = "../../configs/environments/40-dingofs.yaml"
	full, err := Build(t.Context(), "../../configs/runs/full.yaml", environment)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Build(t.Context(), "../../configs/runs/release.yaml", environment)
	if err != nil {
		t.Fatal(err)
	}
	checkPlanSources(t, p)
	for _, plan := range []Plan{full, p} {
		checkPhaseOne(t, plan)
	}

	policy, err := os.ReadFile("../../configs/runs/release.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := full.CheckReleaseScope(policy); err != nil {
		t.Fatal(err)
	}
	for _, plan := range []Plan{full, p} {
		dir := t.TempDir()
		if err := plan.saveReleaseInputs(dir); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"full.yaml", "release.yaml"} {
			data, err := os.ReadFile(filepath.Join(dir, "inputs", name))
			if err != nil || digest(data) != p.Hashes[filepath.Join(filepath.Dir(p.RunFile), name)] {
				t.Fatalf("snapshot %s: %v", name, err)
			}
		}
	}
	originalScene := full.Batches[0].Tasks[0].ScenarioID
	full.Batches[0].Tasks[0].ScenarioID = "other"
	if full.CheckReleaseScope(policy) == nil {
		t.Fatal("accepted drift with stale digest")
	}
	full.Batches[0].Tasks[0].ScenarioID = originalScene
	if p.Release == nil || p.Release.Source != full.RunFile || p.MatrixSHA256 != full.matrixDigest() {
		t.Fatal("release must pin the reviewed full matrix")
	}
	var required []Batch
	var excluded []Task
	for _, b := range full.Batches {
		if len(b.Tasks) != 0 && b.Tasks[0].Disposition == requiredTask {
			required = append(required, b)
			continue
		}
		for _, v := range b.Tasks {
			if v.Disposition != gapTask && v.Disposition != diagnosticTask {
				t.Fatalf("release dropped %s/%s", b.Suite, v.Case)
			}
			excluded = append(excluded, v)
		}
	}
	if !reflect.DeepEqual(p.Batches, required) || !slices.Equal(p.Release.Excluded, excluded) || p.Tasks+len(excluded) != full.Tasks {
		t.Fatal("release batches and exclusions do not partition the full plan")
	}
	if p.Scenarios < 247 || p.Assertions != p.Scenarios || p.Observations != 0 || p.Tasks < 271 || p.Unique < 134 || p.Unsupported != 0 {
		t.Fatal("unexpected release scope", p.Tasks, p.Unique, p.Scenarios)
	}
	if p.Release.Gaps != 7 || p.Release.Diagnostics != 8 || len(excluded) != 15 {
		t.Fatal("unexpected release exclusions", p.Release.Gaps, p.Release.Diagnostics, len(excluded))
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
	original := p.Batches[0].Tasks[0].ScenarioID
	p.Batches[0].Tasks[0].ScenarioID = "changed"
	if p.matrixDigest() == before {
		t.Fatal("scenario drift undetected")
	}
	p.Batches[0].Tasks[0].ScenarioID = original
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

func TestHistoricalReleasePolicies(t *testing.T) {
	entries, err := historicalReleases.ReadDir("releasehistory")
	if err != nil || len(entries) == 0 {
		t.Fatalf("missing release history: %v", err)
	}
	for _, entry := range entries {
		data, err := historicalReleases.ReadFile("releasehistory/" + entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		doc, err := decodeManifest(data, false)
		if err != nil || doc.Release == nil || doc.Release.Matrix+".yaml" != entry.Name() {
			t.Fatalf("invalid history %s: %v", entry.Name(), err)
		}
		if (Plan{MatrixSHA256: doc.Release.Matrix}).MatchesHistoricalRelease() {
			t.Fatal("accepted digest without matching plan")
		}
	}
}

// Both release and full must execute the same 31 items. Match by ID to
// prevent replacing a missing mode or case with a duplicate.
func checkPhaseOne(t *testing.T, plan Plan) {
	t.Helper()
	matrix := map[string]map[string]bool{}
	expiry := map[string]bool{}
	for _, b := range plan.Batches {
		switch b.Suite {
		case "cto-matrix":
			if b.CTOMode != "auto" || b.options().CTOMode != "auto" {
				t.Fatal("CTO mode lost in regression batch")
			}
			for _, v := range b.Tasks {
				if matrix[v.Profile] == nil {
					matrix[v.Profile] = map[string]bool{}
				}
				if matrix[v.Profile][v.Case] {
					t.Fatal("duplicate CTO item", v)
				}
				matrix[v.Profile][v.Case] = true
			}
		case "cache-expiry":
			if b.Route != "same-host" || b.CTOMode != "" {
				t.Fatal("incorrect expiry route or CTO mode")
			}
			for _, v := range b.Tasks {
				if expiry[v.Case] {
					t.Fatal("duplicate expiry item", v)
				}
				expiry[v.Case] = true
			}
		case "cache-smoke", "close-to-open":
			t.Fatalf("independent suite selected in main regression: %s", b.Suite)
		default:
			if b.CTOMode != "" {
				t.Fatal("unrelated suite inherited CTO mode", b.Suite)
			}
		}
	}
	if len(matrix) != 4 || len(expiry) != 3 {
		t.Fatal(matrix, expiry)
	}
	for _, profile := range []string{"single.cto.direct", "dual.cto.direct", "single.cto.cached", "dual.cto.cached"} {
		ids := matrix[profile]
		if len(ids) != 7 {
			t.Fatal(profile, ids)
		}
		for _, id := range []string{"data.close_to_open_visibility", "data.close_to_open_overwrite_visibility", "data.close_to_open_shrink_visibility", "data.close_to_open_extend_visibility", "data.close_to_open_append_visibility", "data.close_to_open_chunk_visibility", "data.overwrite_reopen_visibility"} {
			if !ids[id] {
				t.Fatal(profile, id)
			}
		}
	}
	for _, id := range []string{"metadata.ctime_cross_client", "meta.rename_visibility", "data.chunk_cache_matrix"} {
		if !expiry[id] {
			t.Fatal(id)
		}
	}
}
