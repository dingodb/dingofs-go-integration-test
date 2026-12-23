package runner

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/report"
)

func TestCatalogAuditAndHistoricalRegressionCoordinates(t *testing.T) {
	review := CatalogAudit()
	if review.Invalid != 0 || review.Count != len(cases.Catalog()) || review.Observations != 2 || review.Checks == 0 {
		t.Fatalf("catalog: %d invalid, %d cases, %d diagnostics, %d checks", review.Invalid, review.Count, review.Observations, review.Checks)
	}
	p, err := Plan(t.Context(), Options{DryRun: true, StrictCoverage: true, RunFile: "../../configs/runs/regular.yaml", EnvironmentPath: "../../configs/environments/40-dingofs.yaml"})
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
	o := Options{ConfigPath: "../../configs/suites/cache/capacity.yaml", SuiteName: "privileged-integration", EnvironmentPath: "../../configs/environments/40-dingofs.yaml", DryRun: true}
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
	o.BusinessCases, o.CaseName = []string{o.CaseName}, ""
	if got := replayPlan(o, r); !slices.Equal(got, want) {
		t.Fatalf("single business case lost: %q", got)
	}
	o.BusinessCases = append(o.BusinessCases, "fs.smoke")
	if got := replayPlan(o, r); len(got) != 0 {
		t.Fatalf("replay would broaden business selection: %q", got)
	}
	o.BusinessCases = nil
	r.Cases[0].Status = report.Pass
	if got := replayPlan(o, r); len(got) != 0 {
		t.Fatal("unexpected replay", got)
	}
}

func TestSharedInventoryNeverRunsDiskFixtureOnController(t *testing.T) {
	o := Options{ConfigPath: "../../configs/suites/cache/capacity.yaml", SuiteName: "privileged-integration", EnvironmentPath: "../../configs/environments/40-dingofs.yaml", AllowDiskFixture: true}
	o.BeforeAcquire = func(string, string) error { t.Fatal("acquired lock on wrong host"); return nil }
	if _, err := Plan(t.Context(), o); err == nil || !strings.Contains(err.Error(), "node-local") {
		t.Fatal("online plan must require worker route", err)
	}
	r, err := Run(t.Context(), o)
	if err == nil || !strings.Contains(err.Error(), "node-local") || r.EnvironmentLock != nil || r.Environment["output"] != "" {
		t.Fatal("unsafe direct execution", err)
	}
}

// Compare resolved intent, including the actual client presets and cache
// resources. Matching case IDs and profile labels alone can hide drift.
func TestResolvedSuiteSubsets(t *testing.T) {
	for _, tc := range []struct {
		file, subset string
		parents      []string
	}{
		{"filesystem/existing-mounts", "smoke", []string{"integration"}},
		{"cache/member-lifecycle", "smoke", []string{"integration"}},
		{"cache/fill-policy", "smoke", []string{"integration"}},
		{"consistency/namespace", "smoke", []string{"integration"}},
		{"consistency/namespace", "smoke-io", []string{"integration"}},
		{"consistency/visibility", "cache-smoke", []string{"cache-consistency"}},
		{"consistency/visibility", "regression", []string{"cache-consistency", "cache-layered-read", "cache-refresh"}},
		{"filesystem/file", "regression", []string{"integration", "tools", "namespace-integrity"}},
	} {
		t.Run(tc.file+"/"+tc.subset, func(t *testing.T) {
			scenarios := func(suite string) []PlanItem {
				path := "../../configs/suites/" + tc.file + ".yaml"
				if source := map[string]string{
					"tools": "application/tools", "cache-layered-read": "cache/layered",
					"cache-refresh": "cache/invalidation", "namespace-integrity": "filesystem/namespace",
				}[suite]; source != "" {
					path = "../../configs/suites/" + source + ".yaml"
				}
				t.Helper()
				p, err := Plan(t.Context(), Options{ConfigPath: path, SuiteName: suite, EnvironmentPath: filepath.Join("../..", config.FormalSuiteEnvironment(path)), DryRun: true, StrictCoverage: true})
				if err != nil {
					t.Fatal(err)
				}
				var selected []PlanItem
				for _, item := range p.Items {
					if item.Applicability == "PENDING_PROBE" {
						if item.ScenarioID == "" {
							t.Fatalf("%s missing scenario ID", item.CaseID)
						}
						selected = append(selected, item)
					}
				}
				if len(selected) == 0 {
					t.Fatalf("no selected tasks for %s", suite)
				}
				return selected
			}
			parent := map[string]int{}
			for _, suite := range tc.parents {
				for _, item := range scenarios(suite) {
					parent[item.ScenarioID]++
				}
			}
			for _, item := range scenarios(tc.subset) {
				if parent[item.ScenarioID] == 0 {
					t.Errorf("%s @ %s (%s) missing from %v", item.CaseID, item.EnvironmentProfile, item.ScenarioID, tc.parents)
				} else {
					parent[item.ScenarioID]--
				}
			}
		})
	}
}
