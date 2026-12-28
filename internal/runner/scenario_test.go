package runner

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/config"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

// A serialization change must be deliberate: old report IDs live beyond
// the lifetime of any single suite or client release.
func TestScenarioV1Compatibility(t *testing.T) {
	g := environment.GroupSpec{Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1"}}}
	const want = "v1-b4f1de4a0f9c71674e240090e3e6c11dea232489f1d0e44d51f16f2b475f16fb"
	if got := scenarioID(environment.Config{}, g, "fs.smoke"); got != want {
		t.Fatalf("scenario v1 encoding changed: %s", got)
	}
}

func TestScenarioPhysicalPlacementAndAliases(t *testing.T) {
	cfg := environment.Config{}
	g := environment.GroupSpec{ID: "group", Mode: "managed", SlotID: "slot1", ConsistencyContract: "final-consistency", ConsistencyWindow: 10 * time.Second,
		Clients:  []environment.ClientSpec{{Role: "client1", Host: "owner@server-one", Profile: "a"}, {Role: "client2", Host: "server-two", Profile: "b"}},
		Profiles: map[string]environment.ProfileSpec{"a": {CacheStore: "none"}, "b": {CacheStore: "disk", EnableStage: true, CacheGroup: "first"}}}
	const id = "data.fsync_visibility"
	want := scenarioID(cfg, g, id)
	if !regexp.MustCompile("^v1-[0-9a-f]{64}$").MatchString(want) {
		t.Fatal("unversioned scenario")
	}
	g.ID, g.SlotID = "another", "slot2"
	g.Clients[0].Mount = "/elsewhere"
	g.Clients[0].Host, g.Clients[1].Host = "new@host-a", "new@host-b"
	g.Clients[0].SSHPort = 2200
	g.Clients[0].OverrideFlags = map[string]string{"secret": "sensitive", "log_level": "debug"}
	g.Clients[1].Profile = "alias"
	g.Profiles["alias"] = environment.ProfileSpec{CacheStore: "disk", EnableStage: true, CacheGroup: "second"}
	slices.Reverse(g.Clients)
	if got := scenarioID(cfg, g, id); got != want {
		t.Fatal("physical slot, order or profile label changed the scenario")
	}
	if scenarioID(cfg, g, "meta.rename_visibility") == want {
		t.Fatal("case omitted")
	}
	g.Clients[0].Host = "other@host-a"
	if scenarioID(cfg, g, id) == want {
		t.Fatal("same-host and cross-host scenarios merged")
	}
	g.Clients[0].Host = "host-b"
	g.Clients[0].OverrideFlags = map[string]string{"fuse_enable_keep_cache": "false"}
	if scenarioID(cfg, g, id) == want {
		t.Fatal("reader override omitted")
	}
	g.Clients[0].OverrideFlags = nil
	g.Clients[0].SubdirSourceRole, g.Clients[0].Subdir = "client1", "child"
	subdir := scenarioID(cfg, g, id)
	g.Clients[0].Subdir = "prefix/child"
	if subdir == want || scenarioID(cfg, g, id) == subdir {
		t.Fatal("subdirectory mount depth omitted")
	}
	g.Clients[0].SubdirSourceRole, g.Clients[0].Subdir = "", ""
	g.ConsistencyWindow++
	if scenarioID(cfg, g, id) == want {
		t.Fatal("visibility window omitted")
	}
	g.ConsistencyWindow--
	g.Profiles["alias"] = environment.ProfileSpec{CacheStore: "disk", EnableStage: true, CacheGroup: "second", Writeback: true}
	if scenarioID(cfg, g, id) == want {
		t.Fatal("writeback change omitted")
	}
}

func TestScenarioCacheLayoutAndCandidateIdentity(t *testing.T) {
	const id = "cache_node.free_space_threshold_10pct"
	resource := cachegroup.Resource{
		Request: cachegroup.Request{
			Mode: "isolated", Scope: "case", Members: []string{"member1"},
			DiskLayout: cachegroup.DiskLayout{Fixture: true, FreeSpaceRatio: .1, Directories: []cachegroup.DiskDirectory{{Path: "/a"}}},
		},
		Pool: cachegroup.Pool{Nodes: []cachegroup.Node{{Host: "server", ListenPort: 50100}}},
	}
	g := environment.GroupSpec{ID: "cache", Mode: "managed", CacheResources: map[string]cachegroup.Resource{"subject": resource}, Cases: []string{id}}
	cfg := environment.Config{Groups: []environment.GroupSpec{g}}
	first := setupPlanItem(cfg, g, id, "PENDING_PROBE")
	if !first.RequiresIsolation || first.Observation {
		t.Fatal("disk fixture policy")
	}
	g.SlotID = "second"
	resource.Pool.Nodes[0].Host = "other"
	resource.Request.DiskLayout.Directories[0].Path = "/b"
	g.CacheResources = map[string]cachegroup.Resource{"alias": resource}
	second := setupPlanItem(cfg, g, id, "READY")
	c := report.CaseResult{GroupID: g.ID, ID: id}
	setCaseSources(&c, cfg, g)
	if c.BusinessDomain != "缓存系统" || c.BusinessModule != "cache-capacity" {
		t.Fatal("missing ownership", c.BusinessModule)
	}
	if c.ScenarioID != first.ScenarioID || c.ScenarioID != second.ScenarioID {
		t.Fatal("candidate or execution changed identity")
	}
	resource.Request.DiskLayout.FreeSpaceRatio = .05
	g.CacheResources["alias"] = resource
	if scenarioID(cfg, g, id) == first.ScenarioID {
		t.Fatal("disk fixture threshold omitted")
	}
	resource.Request.DiskLayout.FreeSpaceRatio = .1
	resource.Request.InitialOnline = []string{"member1"}
	g.CacheResources["alias"] = resource
	if scenarioID(cfg, g, id) == first.ScenarioID {
		t.Fatal("initial cache membership omitted")
	}
}

func TestScenarioBorrowedCacheIsNotAnExclusiveResource(t *testing.T) {
	g := environment.GroupSpec{ID: "shared", Mode: "managed", Clients: []environment.ClientSpec{
		{Role: "client1", Profile: "writer"}, {Role: "client2", Profile: "reader"},
	}, Profiles: map[string]environment.ProfileSpec{
		"writer": {CacheGroup: "group1"}, "reader": {CacheGroup: "group1"},
	}}
	cfg := environment.Config{}
	item := setupPlanItem(cfg, g, "data.close_to_open_visibility", "READY")
	if item.RequiresIsolation {
		t.Fatal("borrowing an existing group must not by itself require isolation")
	}
	g.Profiles["reader"] = environment.ProfileSpec{CacheGroup: "group2"}
	if scenarioID(cfg, g, item.CaseID) == item.ScenarioID {
		t.Fatal("separate cache groups merged")
	}
}

func TestScenarioMetadataInOfflinePlan(t *testing.T) {
	const base = "../../configs"
	opts := Options{DryRun: true, ConfigPath: base + "/suites/recovery/crash-diagnostics.yaml", SuiteName: "diagnostics", EnvironmentPath: base + "/environments/40-dingofs.yaml"}
	worker, _, _, err := config.ProjectWorker(opts.EnvironmentPath, "node40", config.WorkerResources{Clients: []string{"client1", "client2"}, Bindings: []string{"shared"}})
	if err != nil {
		t.Fatal(err)
	}
	opts.WorkerSnapshot = worker
	p, err := Plan(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if p.Seed != 1 || len(p.Items) != 8 {
		t.Fatal("diagnostic plan scope")
	}
	for _, i := range p.Items {
		if !i.Observation || !i.RequiresIsolation || i.ScenarioID == "" || p.ScenarioIDs[i.GroupID][i.CaseID] != i.ScenarioID {
			t.Fatalf("diagnostic metadata missing for %s", i.CaseID)
		}
	}
	opts.ConfigPath = filepath.Join(base, "suites/management/quota.yaml")
	opts.WorkerSnapshot = nil
	opts.SuiteName, opts.EnvironmentProfile, opts.AllowFilesystemControl = "integration", "quota-control", true
	p, err = Plan(t.Context(), opts)
	if err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatal("expected preflight capability error")
	}
	list, err := config.ListFile(opts.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, g := range list.Selections[opts.SuiteName] {
		if g.EnvironmentProfile != opts.EnvironmentProfile {
			continue
		}
		for _, id := range g.Cases {
			if p.ScenarioIDs[g.Session][id] == "" {
				t.Fatalf("unsupported task lacks scenario %s/%s", g.Session, id)
			}
			found++
		}
	}
	if found != 5 {
		t.Fatal("expected quota coverage")
	}
}

func TestScenarioOfflineAndUnstartedRun(t *testing.T) {
	o := controlOptions(t, false, "ordinary")
	o.DryRun = true
	p, err := Plan(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Items) != 1 || p.Items[0].RequiresIsolation || p.Items[0].Observation {
		t.Fatal("ordinary case must stay eligible")
	}
	t.Chdir(t.TempDir())
	o.DryRun = false
	engine := Engine{DriverFactory: func(environment.GroupSpec) environment.Driver { return &configReportDriver{} }}
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _ := engine.Run(t.Context(), o)
	if len(r.Cases) != 1 || r.Cases[0].ScenarioID == "" || r.Cases[0].ScenarioID != p.Items[0].ScenarioID {
		t.Fatal("plan and execution must agree before case dispatch")
	}
	raw, err := json.Marshal(r.Cases[0])
	if err != nil || !strings.Contains(string(raw), `"scenario_id":"v1-`) {
		t.Fatal("scenario absent in JSON")
	}
}

func TestScenarioSeparatesClientAndMemberStartup(t *testing.T) {
	nodes := []cachegroup.Node{{Host: "server"}}
	g := environment.GroupSpec{Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1"}}, CacheResources: map[string]cachegroup.Resource{
		"subject": {Request: cachegroup.Request{Mode: "isolated", Scope: "group", Members: []string{"member1"}}, Pool: cachegroup.Pool{Nodes: nodes}},
	}}
	id := func() string { return scenarioID(environment.Config{}, g, "cache.joint_remote_repeated_hit") }
	legacy := id()
	seen := map[string]bool{}
	modes := []string{"conf", "args", "mixed"}
	for _, client := range modes {
		for _, member := range modes {
			g.Clients[0].Startup.Launcher, g.Clients[0].Startup.Mode = "dingo", client
			nodes[0].Startup.Launcher, nodes[0].Startup.Mode = "dingo", member
			key := id()
			if seen[key] || (key == legacy) != (client == "conf" && member == "conf") {
				t.Fatalf("unexpected identity for client %s member %s: %s", client, member, key)
			}
			seen[key] = true
		}
	}
	g.Clients[0].Startup.Launcher = "binary"
	if seen[id()] {
		t.Fatal("binary control merged with CLI startup")
	}
}

func TestScenarioCTOLaunchFlags(t *testing.T) {
	cfg := environment.Config{}
	const id = "data.close_to_open_visibility"
	g := environment.GroupSpec{Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1", Profile: "test"}}, Profiles: map[string]environment.ProfileSpec{"test": {}}}
	base := scenarioID(cfg, g, id)
	on, off := true, false
	seen := map[string]bool{base: true}
	for _, tc := range []struct {
		key, val string
		p        environment.ProfileSpec
	}{
		{"fuse_enable_direct_io", "true", environment.ProfileSpec{DirectIO: &on}},
		{"fuse_enable_keep_cache", "false", environment.ProfileSpec{KeepCache: &off}},
		{"vfs_meta_warmup_small_file_enable", "false", environment.ProfileSpec{WarmupSmallFile: &off}},
	} {
		g.Profiles["test"] = environment.ProfileSpec{}
		g.Clients[0].OverrideFlags = map[string]string{tc.key: tc.val}
		override := scenarioID(cfg, g, id)
		if seen[override] {
			t.Fatalf("scenario collision for %s", tc.key)
		}
		seen[override] = true
		g.Profiles["test"] = tc.p
		g.Clients[0].OverrideFlags = nil
		if scenarioID(cfg, g, id) != override {
			t.Fatalf("profile and equivalent override differ for %s", tc.key)
		}
	}
}
