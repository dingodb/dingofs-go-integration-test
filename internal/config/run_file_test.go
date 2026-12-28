package config

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/filesystem"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRunFileMergesEquivalentSessionsAndRejectsDuplicateSelection(t *testing.T) {
	dir := t.TempDir()
	env, err := filepath.Abs("../../configs/environments/40-dingofs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	base := `version: 4
profiles:
  plain: {cache_store: none, enable_cache: false, enable_stage: false, cache_group: "", vfs_data_writeback: false}
environment_profiles:
  basic:
    clients: {client1: {profile: plain}}
suites:
  all: {run_on_profiles: all, cases: [fs.smoke]}
run: {jobs: 1, group_jobs: 1}
`
	for _, name := range []string{"one.yaml", "two.yaml"} {
		body := base
		if name == "two.yaml" {
			body = strings.Replace(base, "cases: [fs.smoke]", "cases: [fs.smoke, data.overwrite]", 1)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	manifest := `version: 1
selections:
  - {config: one.yaml, suite: all}
  - {config: two.yaml, suite: all}
run: {output: output/test, timeout: 1m, seed: 7, group_jobs: 2}
`
	p := filepath.Join(dir, "run.yaml")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(manifest)
	cfg, err := LoadRunFile(p, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 1 || cfg.GroupJobs != 2 || cfg.Seed != 7 || cfg.OutputDir != "output/test" {
		t.Fatal("expected a single batch with Run-level settings")
	}
	batch := cfg.Groups[0]
	if !slices.Equal(batch.Cases, []string{"fs.smoke", "data.overwrite"}) || !slices.Equal(cfg.Required[batch.ID], batch.Cases) || !slices.Equal(cfg.GroupCandidates[batch.ID][0].Cases, batch.Cases) {
		t.Fatalf("invalid batch case selection %v", batch.Cases)
	}
	overlap := cfg.CaseSources(batch.ID, "fs.smoke")
	single := cfg.CaseSources(batch.ID, "data.overwrite")
	if len(overlap) != 2 || len(single) != 1 || overlap[0].Source.Path == overlap[1].Source.Path || single[0] != overlap[1] || single[0].Suite != "all" {
		t.Fatalf("invalid source memberships: %v %v", overlap, single)
	}
	write(strings.Replace(manifest, "output: output/test, ", "", 1))
	if cfg, err := LoadRunFile(p, env); err != nil || cfg.OutputDir != "output/runs" {
		t.Fatalf("default output %q: %v", cfg.OutputDir, err)
	}
	write(strings.Replace(manifest, "suite: all", "group: basic", 1))
	if _, err := LoadRunFile(p, env); err == nil {
		t.Fatal("obsolete group selection accepted")
	}
	write(strings.Replace(manifest, "two.yaml", "one.yaml", 1))
	if _, err := LoadRunFile(p, env); err == nil || !strings.Contains(err.Error(), "duplicate suite") {
		t.Fatalf("duplicate accepted: %v", err)
	}
	write(manifest)
	if _, err := LoadRunFile(p, ""); err == nil {
		t.Fatal("missing environment accepted")
	}
	write(strings.Replace(manifest, "group_jobs: 2", "group_jobs: 5", 1))
	if _, err := LoadRunFile(p, env); err == nil {
		t.Fatal("invalid concurrency accepted")
	}
	write(strings.Replace(manifest, "run: {", "run: {keep_report: true, ", 1))
	if cfg, err := LoadRunFile(p, env); err != nil || !cfg.KeepReport {
		t.Fatalf("run retention: %v", err)
	}
	write(manifest)
	body := strings.Replace(base, "run: {", "run: {keep_report: true, ", 1)
	if err := os.WriteFile(filepath.Join(dir, "two.yaml"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if cfg, err := LoadRunFile(p, env); err != nil || !cfg.KeepReport {
		t.Fatalf("second suite did not protect the merged run: %v", err)
	}
	write(strings.Replace(manifest, "run: {", "run: {type: acceptance, ", 1))
	if _, err := LoadRunFile(p, env); err == nil {
		t.Fatal("retired type accepted")
	}
	write(manifest)
	body = strings.Replace(base, "all: {run_on_profiles", "all: {run: {jobs: 2}, run_on_profiles", 1)
	if err := os.WriteFile(filepath.Join(dir, "two.yaml"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if cfg, err := LoadRunFile(p, env); err != nil || cfg.Jobs != 1 || len(cfg.Groups) != 1 {
		t.Fatalf("merged session must respect the stricter limit: jobs=%d groups=%d err=%v", cfg.Jobs, len(cfg.Groups), err)
	}
}

func TestRegularRunConfigLoads(t *testing.T) {
	cfg, err := LoadRunFile("../../configs/runs/regular.yaml", "../../configs/environments/40-dingofs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) < 2 || cfg.Jobs != 2 || cfg.GroupJobs != 2 {
		t.Fatalf("not a parallel multi-selection run: %+v", cfg)
	}
}

func TestRunBatchEquivalenceAndIsolation(t *testing.T) {
	reuse := caseReusePolicies(cases.Catalog())
	a := environment.GroupSpec{ID: "one", Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1", Profile: "p"}}, Cases: []string{"fs.smoke"}, Profiles: map[string]environment.ProfileSpec{"p": {CacheStore: "none"}}}
	b := a
	b.ID = "two"
	b.Cases = []string{"data.overwrite"}
	b.Profiles = map[string]environment.ProfileSpec{"p": {CacheStore: "none"}, "unused": {CacheStore: "disk"}}
	if !reuse.canShare(a, b) {
		t.Fatal("compatible environments separated")
	}
	b.Clients = []environment.ClientSpec{{Role: "client1", Profile: "same-flags"}}
	b.Profiles = map[string]environment.ProfileSpec{"same-flags": {CacheStore: "none"}}
	if !reuse.canShare(a, b) {
		t.Fatal("identical effective role configurations with different labels separated")
	}
	if a.Clients[0].Profile != "p" || b.Clients[0].Profile != "same-flags" {
		t.Fatal("comparison mutated client profiles")
	}
	b.ConsistencyContract = "other"
	if SameBatchEnvironment(a, b) {
		t.Fatal("different contracts merged")
	}
	b = a
	b.Clients = []environment.ClientSpec{{Role: "client1", Profile: "p", OverrideFlags: map[string]string{"flag": "diff"}}}
	if SameBatchEnvironment(a, b) {
		t.Fatal("runtime overrides ignored")
	}
	b = a
	b.Cases = []string{"data.fsync_crash_recovery"}
	if reuse.canShare(a, b) || !reuse.canShare(b, b) {
		t.Fatal("invalid dedicated-session grouping")
	}
	b.FilesystemLifecycle = &filesystem.Spec{Mode: "create"}
	if reuse.canShare(b, b) {
		t.Fatal("created filesystem shared")
	}
	b = a
	b.CacheResources = map[string]cachegroup.Resource{"test": {Request: cachegroup.Request{Mode: "isolated"}}}
	if reuse.canShare(b, b) {
		t.Fatal("isolated cache resource shared")
	}
}

// Exercise the production batch builder with a synthetic, validated catalog.
// One suite selects tasks 0..749, another selects 500..999 on all six profiles.
func TestRunFileThousandCasesSixProfiles(t *testing.T) {
	catalog := make([]cases.Case, 1000)
	ids := make([]string, len(catalog))
	for i := range catalog {
		ids[i] = fmt.Sprintf("meta.example_%04d", i)
		catalog[i].ID = ids[i]
	}
	policy := caseReusePolicies(catalog)
	out := environment.Config{GroupSources: map[string]environment.GroupSource{}, TaskSources: map[string]map[string][]environment.GroupSource{}, Required: map[string][]string{}, GroupCandidates: map[string][]environment.GroupSpec{}}
	for _, sel := range []struct {
		name string
		ids  []string
	}{{"metadata", ids[:750]}, {"consistency", ids[500:]}} {
		cfg := environment.Config{SuiteSource: environment.ProfileSource{Path: sel.name + ".yaml"}, ProfileExclusions: map[string][]environment.ProfileExclusion{}, Required: map[string][]string{}}
		for i := 0; i < 6; i++ {
			id := fmt.Sprintf("profile-%d", i)
			profile := environment.ProfileSpec{CacheStore: []string{"none", "memory", "disk"}[i/2]}
			if i%2 == 1 {
				profile.CacheGroup = "remote"
			}
			g := environment.GroupSpec{ID: id, Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1", Profile: id}}, Profiles: map[string]environment.ProfileSpec{id: profile}, Cases: sel.ids}
			cfg.Groups = append(cfg.Groups, g)
			cfg.Required[id] = sel.ids
			cfg.ProfileExclusions[id] = []environment.ProfileExclusion{{CaseID: "cache.remote", Reason: "missing remote read support"}}
		}
		mergeSuiteBatches(&out, cfg, sel.name, policy)
	}
	if len(out.Groups) != 6 {
		t.Fatalf("got %d batches", len(out.Groups))
	}
	tasks := 0
	dir := t.TempDir()
	manager := environment.NewManager()
	driver := &batchCountingDriver{}
	for i, g := range out.Groups {
		g.OutputDir, g.SessionID = dir, fmt.Sprintf("batch-%d", i)
		session, err := manager.Prepare(context.Background(), g, driver)
		if err != nil {
			t.Fatal(err)
		}
		if err := session.Running(); err != nil {
			t.Fatal(err)
		}
		tasks += len(g.Cases)
		exclusions := out.ProfileExclusions[g.ID]
		if len(exclusions) != 1 || len(exclusions[0].Sources) != 2 || exclusions[0].Sources[1].Suite != "consistency" {
			t.Fatalf("wrong exclusions: %+v", exclusions)
		}
		if !slices.Equal(g.Cases, ids) || !slices.Equal(out.Required[g.ID], ids) {
			t.Fatal("task loss, duplication or reordering")
		}
		for i, id := range g.Cases {
			expected := 1
			if i >= 500 && i < 750 {
				expected = 2
			}
			if len(out.CaseSources(g.ID, id)) != expected {
				t.Fatalf("incorrect origins for %s", id)
			}
		}
		if err := session.Close(context.Background()); err != nil {
			t.Fatal(err)
		}

	}
	if driver.started != 6 || driver.mounted != 6 || driver.released != 6 {
		t.Fatalf("fake lifecycle: %+v", driver)
	}
	if tasks != 6000 {
		t.Fatalf("got %d tasks", tasks)
	}
}

// Counts the observable prepare/close calls issued by the real environment Manager.
type batchCountingDriver struct{ started, mounted, released int }

func (d *batchCountingDriver) Start(_ context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	d.started++
	return environment.Resource{ID: g.SessionID, Role: c.Role, Owned: true, PID: d.started}, nil
}
func (d *batchCountingDriver) Ready(_ context.Context, r environment.Resource) (environment.Resource, error) {
	d.mounted++
	r.MountID = uint64(d.mounted)
	return r, nil
}
func (d *batchCountingDriver) Stop(_ context.Context, _ environment.Resource) error {
	d.released++
	return nil
}

func TestRunFileRetainsAlternateCandidates(t *testing.T) {
	out := environment.Config{GroupSources: map[string]environment.GroupSource{}, TaskSources: map[string]map[string][]environment.GroupSource{}, Required: map[string][]string{}, GroupCandidates: map[string][]environment.GroupSpec{}}
	reuse := caseReusePolicies(cases.Catalog())
	add := func(suite, alternate string, ids []string) {
		g := environment.GroupSpec{ID: "base", Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1"}}, Cases: ids}
		other := g
		other.SlotID = alternate
		cfg := environment.Config{SuiteSource: environment.ProfileSource{Path: suite + ".yaml"}, Groups: []environment.GroupSpec{g}, GroupCandidates: map[string][]environment.GroupSpec{g.ID: {g, other}}, Required: map[string][]string{g.ID: ids}}
		mergeSuiteBatches(&out, cfg, suite, reuse)
	}
	add("a", "slot2", []string{"fs.smoke"})
	add("b", "slot2", []string{"data.overwrite"})
	add("c", "other", []string{"fs.smoke"})
	if len(out.Groups) != 2 || len(out.Groups[0].Cases) != 2 {
		t.Fatalf("got %d batches", len(out.Groups))
	}
	for _, g := range out.Groups {
		candidates := out.GroupCandidates[g.ID]
		if len(candidates) != 2 || candidates[1].SlotID == "" || candidates[1].ID != g.ID || !slices.Equal(candidates[1].Cases, g.Cases) {
			t.Fatal("lost alternate slot")
		}
	}
}

func TestGlobalIsolatedLifecycleScope(t *testing.T) {
	cfg, err := LoadSelectionEnvironmentFile("../../configs/suites/cache/member.yaml", "", "integration", "../../configs/environments/40-dingofs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	g := cfg.Groups[0]
	if !isolatedLifecycleGroup(g) {
		t.Fatal("expected a client-free isolated pool")
	}
	original := g.CacheResources["subject"]
	for name, change := range map[string]func(*cachegroup.Resource){
		"disk fixture":    func(r *cachegroup.Resource) { r.Request.DiskLayout.Fixture = true },
		"borrowed":        func(r *cachegroup.Resource) { r.Request.Mode = "borrowed" },
		"shared lifetime": func(r *cachegroup.Resource) { r.Request.Scope = "group" },
		"already online":  func(r *cachegroup.Resource) { r.Request.InitialOnline = []string{"member1"} },
		"no inventory":    func(r *cachegroup.Resource) { r.Pool.Nodes = nil },
	} {
		r := original
		change(&r)
		g.CacheResources["subject"] = r
		if isolatedLifecycleGroup(g) {
			t.Errorf("accepted %s", name)
		}
	}
	g.CacheResources["subject"] = original
	g.MutableTestFilesystem = true
	if isolatedLifecycleGroup(g) {
		t.Fatal("accepted mutable filesystem")
	}
}

func TestAutomaticGroupAndCaseBudgets(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ groups, cases int }{{1, 1}, {2, 3}, {4, 4}} {
		raw := editInventory(t, shared40, map[string]any{"integration.concurrency": map[string]int{"max_groups": tc.groups, "max_cases_per_group": tc.cases}})
		env := writeEnvFile(t, dir, fmt.Sprintf("site-%d.yaml", tc.groups), string(raw))
		cfg, err := LoadRunFile("../../configs/runs/regular.yaml", env)
		if err != nil || cfg.GroupJobs != tc.groups || cfg.Jobs != tc.cases {
			t.Fatalf("site %v got %d groups, %d cases: %v", tc, cfg.GroupJobs, cfg.Jobs, err)
		}
		cfg, err = LoadSelectionEnvironmentFile("../../configs/suites/consistency/close-to-open.yaml", "", "close-to-open", env)
		if err != nil || cfg.GroupJobs != tc.groups || cfg.Jobs != 1 {
			t.Fatalf("serial order lost: %d/%d %v", cfg.GroupJobs, cfg.Jobs, err)
		}
	}
	for i, invalid := range []map[string]int{{"max_groups": 1}, {"max_cases_per_group": 2, "max_groups": 5}, {"max_groups": 2, "max_cases_per_group": 0}} {
		raw := editInventory(t, shared40, map[string]any{"integration.concurrency": invalid})
		if _, _, err := readEnvironment(writeEnvFile(t, dir, fmt.Sprintf("invalid-%d.yaml", i), string(raw))); err == nil {
			t.Fatalf("accepted %v", invalid)
		}
	}
}
