package runner

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
)

func TestCatalogAuditAndHistoricalRegressionCoordinates(t *testing.T) {
	review := CatalogAudit()
	if review.Invalid != 0 || review.Count != len(cases.Catalog()) || review.Observations != 2 || review.Checks == 0 {
		t.Fatalf("catalog: %d invalid, %d cases, %d diagnostics, %d checks", review.Invalid, review.Count, review.Observations, review.Checks)
	}
	p, err := Plan(t.Context(), Options{DryRun: true, StrictCoverage: true, RunFile: "../../configs/runs/regular.yaml", EnvironmentPath: "../../configs/environments/40-dingostore.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	pairs := map[[2]string]int{}
	for _, v := range p.Items {
		if v.Applicability == "PENDING_PROBE" {
			pairs[[2]string{v.CaseID, v.EnvironmentProfile}]++
		}
	}
	for _, key := range [][2]string{
		{"meta.rename_recreate_old_visibility", "dual.no-cache.stage-on"},
		{"meta.batch_namespace_visibility", "dual.no-cache.stage-on"},
		{"meta.directory_tree_rename_visibility", "dual.no-cache.stage-on"},
		{"meta.directory_tree_rename_visibility", "dual.shared-remote.fill-on-write"},
		{"data.write_during_read_consistency", "dual.no-cache.stage-off"},
		{"metadata.tar_backup_restore", "dual.no-cache.stage-off"},
	} {
		if pairs[key] != 1 {
			t.Errorf("historical failure %v selected %d times", key, pairs[key])
		}
	}
}

func TestDiskAuthorizationBeforeRunDirectoryAndAcquire(t *testing.T) {
	o := Options{ConfigPath: "../../configs/suites/managed/cache-capacity.yaml", SuiteName: "privileged-integration", EnvironmentPath: "../../configs/environments/40-dingostore-capacity-local.yaml", DryRun: true}
	plan, err := Plan(t.Context(), o)
	if err != nil || !plan.UsesDiskFixture {
		t.Fatal("missing offline disk preflight", err)
	}
	o.DryRun = false
	o.BeforeAcquire = func(string, string) error { t.Fatal("reached lease acquisition"); return nil }
	r, err := Run(t.Context(), o)
	if err == nil || !strings.Contains(err.Error(), "--allow-disk-fixture") || r.Environment["output"] != "" || r.EnvironmentLock != nil || r.ExitCode() != 2 {
		t.Fatal("unauthorized disk run", err)
	}
}

func TestReplayPlanOnlyUsesSelectionOptions(t *testing.T) {
	o := Options{ConfigPath: "suite with space.yaml", EnvironmentPath: "test.yaml", SuiteName: "integration", CaseName: "metadata.tar_backup_restore", ClientProfiles: map[string]string{"client2": "y", "client1": "x"}, AllowDiskFixture: true, AllowProcessFault: true, AllowFilesystemControl: true, Upgrade: true, CommandArgs: []string{"--allow-process-fault", "secret"}}
	r := report.Report{Environment: map[string]string{"output": "/home/test run"}, Cases: []report.CaseResult{{Status: report.Fail}}}
	want := []string{"plan", "--dry-run", "--failed-from", filepath.Join(r.Environment["output"], "report.json"), "--config", o.ConfigPath, "--suite", o.SuiteName, "--client-profile", "client1=x", "--client-profile", "client2=y", "--environment", o.EnvironmentPath, "--case", o.CaseName}
	if got := replayPlan(o, r); !slices.Equal(got, want) {
		t.Fatalf("replay includes untrusted args or lost filters: %q", got)
	}
	r.Cases[0].Status = report.Pass
	if got := replayPlan(o, r); len(got) != 0 {
		t.Fatal("unexpected replay", got)
	}
}
