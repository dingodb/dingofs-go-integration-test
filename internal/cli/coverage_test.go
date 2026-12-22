package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/runner"
)

func testSelection(t *testing.T, want int, args ...string) (runner.PlanReport, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := Main(context.Background(), args, &stdout, &stderr); code != want {
		t.Fatalf("%s exit %d want %d: %s", args, code, want, &stderr)
	}
	var plan runner.PlanReport
	if args[0] == "plan" && want == 0 {
		if err := json.Unmarshal(stdout.Bytes(), &plan); err != nil {
			t.Fatal(err)
		}
	}
	return plan, stderr.String()
}

func TestStrictCoverageRejectsMissingRoleEvenWhenAnotherProfileMatches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "suite.yaml")
	raw := `version: 4
environment:
  mode: attached
  driver: dingofs
  clients:
    instances: {client1: {mount: /never-mounted/1}, client2: {mount: /never-mounted/2}}
environment_profiles:
  single: {clients: {client1: {}}}
  pair: {clients: {client1: {}, client2: {}}}
suites:
  smoke: {run_on_profiles: all, cases: [data.fsync_visibility]}
`
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"plan", "--dry-run", "--config", path, "--suite", "smoke"}
	plan, _ := testSelection(t, 0, args...)
	if plan.DryRun.SelectedTasks != 1 || plan.DryRun.InapplicableTasks != 1 {
		t.Fatalf("wrong totals: %+v", plan.DryRun)
	}
	_, msg := testSelection(t, 2, append(args, "--strict-coverage")...)
	if !strings.Contains(msg, "smoke--single") || !strings.Contains(msg, "role.client2") {
		t.Fatal(msg)
	}
}

func TestStrictCoverageProtectsNamedCacheProfiles(t *testing.T) {
	const header = `version: 4
profiles:
  disk: {cache_store: disk, enable_cache: true, enable_stage: true, cache_group: '', fill_group_cache: false, vfs_data_writeback: false}
  none: {cache_store: none, enable_cache: false, enable_stage: true, cache_group: '', fill_group_cache: false, vfs_data_writeback: false}
environment_profiles:
  local: {clients: {client1: {profile: disk}}}
  disabled: {clients: {client1: {profile: none}}}
suites:
  smoke:
`
	legacy := `    run_on_profiles: all
    cases:
    - fs.smoke
    - {id: cache.local_disk_read, run_on_profiles: all, required_profiles: [local]}
`
	rules := `    coverage_rules:
      - profiles: all
        cases: [fs.smoke]
      - profiles: all
        required_profiles: [local]
        cases: [cache.local_disk_read]
`
	for name, selection := range map[string]string{"legacy": legacy, "coverage_rules": rules, "matrix": strings.Replace(rules, "coverage_rules:", "matrix:", 1)} {
		t.Run(name, func(t *testing.T) {
			raw := header + selection
			path := filepath.Join(t.TempDir(), "cache.yaml")
			args := []string{"plan", "--dry-run", "--config", path, "--environment", "../../configs/environments/dedicated/local-fault.yaml", "--suite", "smoke"}
			for _, bad := range []bool{false, true} {
				content := raw
				if bad {
					content = strings.Replace(raw, "[local]", "[local, disabled]", 1)
				}
				if err := os.WriteFile(path, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
				p, _ := testSelection(t, 0, args...)
				if p.DryRun.SelectedTasks != 3 || p.DryRun.InapplicableTasks != 1 {
					t.Fatalf("wrong totals: %+v", p.DryRun)
				}
				strict := append(args, "--strict-coverage")
				if !bad {
					testSelection(t, 0, strict...)
					continue
				}
				_, msg := testSelection(t, 2, strict...)
				if !strings.Contains(msg, "smoke--disabled/cache.local_disk_read") {
					t.Fatal(msg)
				}
			}
		})
	}
}

func TestFaultPlanAndMissingRunAuthorization(t *testing.T) {
	locks := filepath.Join(t.TempDir(), "locks")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", locks)
	args := []string{"--run-file", "../../configs/runs/process-fault.yaml", "--environment", "../../configs/environments/dedicated/local-fault.yaml", "--strict-coverage"}
	plan, _ := testSelection(t, 0, append([]string{"plan", "--dry-run"}, args...)...)
	if !plan.StrictCoverage || len(plan.ProcessFaultCases) != 4 || plan.DryRun.SelectedTasks != 7 || plan.DryRun.Batches != 7 {
		t.Fatalf("tasks=%+v faults=%v", plan.DryRun, plan.ProcessFaultCases)
	}
	_, msg := testSelection(t, 2, append([]string{"run"}, args...)...)
	if !strings.Contains(msg, "--allow-process-fault") || !strings.Contains(msg, "cache.member_outage_overwrite_visibility") {
		t.Fatal(msg)
	}
	if _, err := os.Stat(locks); !os.IsNotExist(err) {
		t.Fatalf("unauthorized run touched environment: %v", err)
	}
	args[3] = "../../configs/environments/40-dingofs-DingoStore.yaml"
	_, msg = testSelection(t, 2, append([]string{"plan", "--dry-run"}, args...)...)
	if !strings.Contains(msg, "client.crash") {
		t.Fatal(msg)
	}
}

func TestFaultAuthorizationCheckedBeforeStartingFirstSelection(t *testing.T) {
	// A local temporary sequence keeps this test fully offline even on regression.
	dir := t.TempDir()
	env, err := filepath.Abs("../../configs/environments/dedicated/local-fault.yaml")
	if err != nil {
		t.Fatal(err)
	}
	suite, err := filepath.Abs("../../configs/suites/cache/fill-policy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "sequence.yaml")
	content := "version: 2\nselections:\n"
	for _, name := range []string{"smoke", "fault"} {
		if name == "fault" {
			suite = filepath.Join(filepath.Dir(suite), "fallback.yaml")
		}
		content += "  - {config: " + suite + ", environment: " + env + ", suite: " + name + "}\n"
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGOFS_ENV_LOCK_DIR", filepath.Join(dir, "locks"))
	_, msg := testSelection(t, 2, "run", "--run-file", path)
	if !strings.Contains(msg, "selection 2 requires --allow-process-fault") || strings.Contains(msg, "running selection") {
		t.Fatal(msg)
	}
}

func TestCompleteRegressionPlansUseTheirDeclaredResources(t *testing.T) {
	regular, _ := testSelection(t, 0, "plan", "--dry-run", "--strict-coverage", "--run-file", "../../configs/runs/regular.yaml", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml")
	if s := regular.DryRun; s == nil || s.SelectedTasks != 75 || s.Batches != 21 || s.EstimatedInitialMounts != 32 || s.InapplicableTasks != 89 || len(regular.ProcessFaultCases) > 0 {
		t.Fatalf("unexpected daily plan: %+v, faults %v", s, regular.ProcessFaultCases)
	}
	var stdout, stderr bytes.Buffer
	args := []string{"plan", "--dry-run", "--strict-coverage", "--run-file", "../../configs/runs/16-tikv-regression.yaml"}
	if code := Main(context.Background(), args, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, &stderr)
	}
	var seq struct {
		Batches []struct{ Plan runner.PlanReport }
		DryRun  *runner.DryRunSummary `json:"dry_run"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &seq); err != nil {
		t.Fatal(err)
	}
	if len(seq.Batches) != 4 || seq.DryRun == nil || seq.DryRun.SelectedTasks != 90 || seq.DryRun.Batches != 24 || seq.DryRun.EstimatedInitialMounts != 26 {
		t.Fatalf("unexpected mixed plan: %+v", seq.DryRun)
	}
	attached, managed := seq.Batches[0].Plan, seq.Batches[1].Plan
	if attached.DryRun.EstimatedInitialMounts != 0 || len(attached.ProcessFaultCases) != 0 || len(managed.ProcessFaultCases) != 4 || !attached.StrictCoverage || !managed.StrictCoverage {
		t.Fatalf("attached faults %v, managed faults %v", attached.ProcessFaultCases, managed.ProcessFaultCases)
	}
}

func TestDeveloperSmokeSelection(t *testing.T) {
	args := []string{"plan", "--dry-run", "--mount", "/never-mounted"}
	smoke, _ := testSelection(t, 0, append(args, "--suite", "smoke")...)
	if smoke.SelectionScope != "mount" || smoke.SuiteName != "smoke" || len(smoke.Items) != 2 || smoke.Items[0].CaseID != "fs.smoke" || smoke.Items[1].CaseID != "data.overwrite" || smoke.DryRun.Batches != 1 || smoke.DryRun.EstimatedInitialMounts != 0 || len(smoke.ProcessFaultCases) != 0 {
		t.Fatalf("unexpected developer smoke selection: %+v", smoke.DryRun)
	}
	original, _ := testSelection(t, 0, args...)
	if len(original.Items) != 1 || original.Items[0].CaseID != "fs.smoke" {
		t.Fatal("default mount selection changed")
	}
	for _, flags := range [][]string{
		{"--suite", "integration"}, {"--suite", "smoke", "--case", "fs.smoke"},
		{"--suite", "smoke", "--strict-coverage"}, {"--suite", "smoke", "--allow-process-fault"},
		{"--suite", "smoke", "--allow-filesystem-control"}, {"--suite", "smoke", "--environment-profile", "remote"},
		{"--case", "data.remount_persistence"},
	} {
		testSelection(t, 2, append(args, flags...)...)
	}
}

func TestManagedSmokeRun(t *testing.T) {
	p, _ := testSelection(t, 0, "plan", "--dry-run", "--strict-coverage", "--run-file", "../../configs/runs/smoke.yaml", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml")
	if p.DryRun.SelectedTasks != 14 || p.DryRun.UniqueCases != 9 || p.DryRun.Batches != 5 || p.DryRun.EstimatedInitialMounts != 10 || len(p.ProcessFaultCases) > 0 {
		t.Fatalf("unexpected managed smoke plan: %+v", p.DryRun)
	}
	for _, item := range p.Items {
		if item.Suite != "smoke" && item.Suite != "cache-smoke" {
			t.Fatalf("unexpected selection %+v", item)
		}
	}
}

func TestCoverageRulesKeepIsolatedSessionsWhenFiltering(t *testing.T) {
	base := []string{"plan", "--dry-run", "--config", "../../configs/suites/cache/fill-policy.yaml", "--suite", "integration", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml"}
	for _, tt := range []struct {
		profile string
		count   int
	}{
		{"single.isolated-remote.fill-on-write", 8},
		{"single.isolated-remote.fill-on-read", 1},
		{"single.isolated-remote.writeback", 1},
	} {
		plan, _ := testSelection(t, 0, append(base, "--environment-profile", tt.profile)...)
		if plan.DryRun.SelectedTasks != tt.count || plan.DryRun.Batches != tt.count || len(plan.Items) != tt.count {
			t.Errorf("%s: expected %d isolated cases, got %+v", tt.profile, tt.count, plan.DryRun)
		}
		for _, item := range plan.Items {
			if item.EnvironmentProfile != tt.profile || item.GroupID != "integration--"+tt.profile+"--"+item.CaseID {
				t.Errorf("unexpected session %s/%s", item.GroupID, item.CaseID)
			}
		}
	}
}
