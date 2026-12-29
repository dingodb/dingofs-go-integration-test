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

func TestBasicIOProfiles(t *testing.T) {
	const plain = "single.no-cache.stage-off"
	profiles := map[string][]string{
		"io.sequential_write_random_read": {plain, "single.local-read.stage-on", "single.local-writeback.all-suffixes"},
		"io.random_write_random_read":     {plain, "single.local-read.stage-on", "single.local-writeback.all-suffixes", "single.shared-remote.fill-on-write"},
		"io.sequential_mixed":             {plain, "single.local-read.stage-on", "single.local-writeback.all-suffixes"},
		"io.random_mixed":                 {plain, "single.local-read.stage-on", "single.local-writeback.all-suffixes", "single.shared-remote.fill-on-write", "single.layered-cache"},
	}
	for _, regular := range []bool{true, false} {
		o := Options{DryRun: true, StrictCoverage: true, EnvironmentPath: "../../configs/environments/40-dingofs.yaml"}
		if regular {
			o.RunFile = "../../configs/runs/regular.yaml"
		} else {
			o.ConfigPath, o.SuiteName = "../../configs/suites/data/basic-io.yaml", "basic-io"
		}
		p, err := Plan(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string][]string{}
		for _, item := range p.Items {
			if item.Applicability == "PENDING_PROBE" && (!regular || cases.IsBasicIO(item.CaseID)) {
				got[item.CaseID] = append(got[item.CaseID], item.EnvironmentProfile)
			}
		}
		if len(got) != len(profiles) {
			t.Fatalf("regular=%t: %v", regular, got)
		}
		for id, want := range profiles {
			if regular {
				want = []string{plain}
			}
			slices.Sort(want)
			slices.Sort(got[id])
			if !slices.Equal(got[id], want) {
				t.Errorf("%s regular=%t: got %v, want %v", id, regular, got[id], want)
			}
		}
	}
}

func TestClientIOProfiles(t *testing.T) {
	const dual, triple = "dual.no-cache.stage-off", "triple.no-cache.stage-off"
	reopen := []string{dual, "dual.local-read.stage-off", "dual.local-writeback.all-suffixes", "dual.shared-remote.fill-on-write", "dual.layered-cache"}
	mixed := []string{triple, "triple.local-writeback.all-suffixes"}
	all := map[string][]string{
		"io.random_reopen_hot": reopen, "io.random_reopen_cold": reopen, "io.random_reopen_quiet": reopen,
		"io.mixed_files_direct": mixed, "io.mixed_partitions": mixed,
		"io.rotate_direct": {triple, "triple.local-writeback.all-suffixes", "triple.local-read.stage-off", "triple.shared-remote.fill-on-write"},
	}
	daily := map[string][]string{
		"io.random_reopen_hot": {dual}, "io.random_reopen_cold": {dual}, "io.random_reopen_quiet": {dual}, "io.mixed_files_direct": {triple},
	}
	for _, regular := range []bool{false, true} {
		o := Options{DryRun: true, StrictCoverage: true, EnvironmentPath: "../../configs/environments/40-dingofs.yaml"}
		expected := all
		if regular {
			o.RunFile = "../../configs/runs/regular.yaml"
			expected = daily
		} else {
			o.ConfigPath, o.SuiteName = "../../configs/suites/data/client-io.yaml", "client-io"
		}
		p, err := Plan(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string][]string{}
		groups := map[string]bool{}
		for _, item := range p.Items {
			if item.Applicability != "PENDING_PROBE" || regular && all[item.CaseID] == nil {
				continue
			}
			got[item.CaseID] = append(got[item.CaseID], item.EnvironmentProfile)
			if strings.HasPrefix(item.CaseID, "io.random_reopen_") {
				if groups[item.GroupID] || item.GroupID == "" {
					t.Fatalf("reopen cases share session %s", item.GroupID)
				}
				groups[item.GroupID] = true
			}
		}
		if len(got) != len(expected) {
			t.Fatalf("regular=%t: %v", regular, got)
		}
		for id, want := range expected {
			slices.Sort(want)
			slices.Sort(got[id])
			if !slices.Equal(want, got[id]) {
				t.Errorf("regular=%t %s got %v want %v", regular, id, got[id], want)
			}
		}
	}
}

func TestRequestSizeProfiles(t *testing.T) {
	for suite, prefix := range map[string]string{"request-size": "io.request_sizes_", "large-requests": "io.large_requests_"} {
		p, err := Plan(t.Context(), Options{DryRun: true, StrictCoverage: true, EnvironmentPath: "../../configs/environments/40-dingofs.yaml", ConfigPath: "../../configs/suites/data/request-size.yaml", SuiteName: suite})
		if err != nil {
			t.Fatal(err)
		}
		want := map[[2]string]bool{}
		for _, role := range []string{"single", "triple"} {
			for _, profile := range []string{".no-cache.stage-off", ".local-writeback.all-suffixes", ".shared-remote.fill-on-write"} {
				want[[2]string{prefix + role, role + profile}] = true
			}
		}
		for _, item := range p.Items {
			if item.Applicability != "PENDING_PROBE" {
				continue
			}
			pair := [2]string{item.CaseID, item.EnvironmentProfile}
			if !want[pair] {
				t.Errorf("unexpected selection %v", pair)
			}
			delete(want, pair)
		}
		if len(want) != 0 {
			t.Errorf("missing selections %v", want)
		}
	}
}

func TestFilePatternProfiles(t *testing.T) {
	const single = "single.no-cache.stage-off"
	want := map[string][]string{
		"io.random_write_sequential_read": {single, "single.local-read.stage-on", "single.local-writeback.all-suffixes", "single.shared-remote.fill-on-write", "single.layered-cache"},
		"io.random_write_peer_read":       {"dual.no-cache.stage-off", "dual.local-read.stage-off", "dual.local-writeback.all-suffixes", "dual.shared-remote.fill-on-write", "dual.layered-cache"},
		"io.parallel_files_single":        {single, "single.local-read.stage-on", "single.local-writeback.all-suffixes", "single.shared-remote.fill-on-write"},
		"io.parallel_files_triple":        {"triple.no-cache.stage-off", "triple.local-read.stage-off", "triple.local-writeback.all-suffixes", "triple.shared-remote.fill-on-write"},
	}
	for _, daily := range []bool{false, true} {
		o := Options{DryRun: true, StrictCoverage: true, EnvironmentPath: "../../configs/environments/40-dingofs.yaml"}
		expected := want
		if daily {
			o.RunFile = "../../configs/runs/regular.yaml"
			expected = map[string][]string{"io.random_write_sequential_read": {single}}
		} else {
			o.ConfigPath = "../../configs/suites/data/file-patterns.yaml"
			o.SuiteName = "file-patterns"
		}
		p, err := Plan(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string][]string{}
		for _, item := range p.Items {
			if item.Applicability == "PENDING_PROBE" && (!daily || want[item.CaseID] != nil) {
				got[item.CaseID] = append(got[item.CaseID], item.EnvironmentProfile)
			}
		}
		if len(got) != len(expected) {
			t.Fatalf("daily=%t selected %v", daily, got)
		}
		for id, profiles := range expected {
			slices.Sort(profiles)
			slices.Sort(got[id])
			if !slices.Equal(profiles, got[id]) {
				t.Errorf("daily=%t %s got %v want %v", daily, id, got[id], profiles)
			}
		}
	}
}

func TestBoundaryIOProfiles(t *testing.T) {
	want := map[string][]string{
		"data.chunk_remote_first":        {"triple.shared-remote.fill-on-write"},
		"data.size_boundary_transitions": {"dual.no-cache.stage-off", "dual.local-read.stage-off", "dual.local-writeback.all-suffixes", "dual.shared-remote.fill-on-write", "dual.layered-cache"},
		"data.truncate_append_handoff":   {"dual.no-cache.stage-off", "dual.local-read.stage-off", "dual.local-writeback.all-suffixes", "dual.shared-remote.fill-on-write", "dual.cto.direct"},
	}
	p, err := Plan(t.Context(), Options{DryRun: true, StrictCoverage: true, EnvironmentPath: "../../configs/environments/40-dingofs.yaml", ConfigPath: "../../configs/suites/data/boundary-io.yaml", SuiteName: "boundary-io"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, item := range p.Items {
		if item.Applicability == "PENDING_PROBE" {
			got[item.CaseID] = append(got[item.CaseID], item.EnvironmentProfile)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for id, profiles := range want {
		slices.Sort(profiles)
		slices.Sort(got[id])
		if !slices.Equal(profiles, got[id]) {
			t.Errorf("%s got %v want %v", id, got[id], profiles)
		}
	}
}

func TestRandomMutationProfiles(t *testing.T) {
	p, e := Plan(t.Context(), Options{DryRun: true, StrictCoverage: true, EnvironmentPath: "../../configs/environments/40-dingofs.yaml", ConfigPath: "../../configs/suites/data/random-mutation.yaml", SuiteName: "random-mutation"})
	if e != nil {
		t.Fatal(e)
	}
	const n, w = "dual.no-cache.stage-off", "dual.local-writeback.all-suffixes"
	want := map[string][]string{cases.SeededTruncateMix: {n, w}, cases.RandomOverwriteRemount: {n, w}, cases.RandomOverwriteDrained: {w}}
	got := map[string][]string{}
	for _, v := range p.Items {
		if v.Applicability == "PENDING_PROBE" {
			got[v.CaseID] = append(got[v.CaseID], v.EnvironmentProfile)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("selected %v", got)
	}
	for id, profiles := range want {
		slices.Sort(profiles)
		slices.Sort(got[id])
		if !slices.Equal(got[id], profiles) {
			t.Errorf("%s got %v want %v", id, got[id], profiles)
		}
	}
}
