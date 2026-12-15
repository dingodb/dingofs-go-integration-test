package applicability

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"slices"
	"testing"
)

func TestCapabilitiesAndRoles(t *testing.T) {
	for _, tc := range []struct {
		id, mode string
		roles    []string
		missing  []string
	}{
		{"data.remount_persistence", "attached", []string{"client1", "client2"}, []string{"client.remount"}},
		{"data.fsync_crash_recovery", "attached", []string{"client1", "client2"}, []string{"client.crash", "client.remount"}},
		{"data.remount_persistence", "managed", []string{"client1", "client2"}, nil},
		{"data.overwrite_visibility", "managed", []string{"client1"}, []string{"role.client2"}},
		{"fs.smoke", "attached", []string{"client1"}, nil},
		{"cache.remote_read", "attached", []string{"client1"}, []string{"cache.observe"}},
	} {
		c, _ := cases.Lookup(tc.id)
		g := environment.GroupSpec{Mode: tc.mode}
		for _, role := range tc.roles {
			g.Clients = append(g.Clients, environment.ClientSpec{Role: role})
		}
		if got := Missing(c, g); !slices.Equal(got, tc.missing) {
			t.Errorf("%s/%s: %v want %v", tc.id, tc.mode, got, tc.missing)
		}
	}
}
func TestCatalogDeclaresPrivilegedCapabilities(t *testing.T) {
	for id, cap := range map[string]string{
		"data.remount_persistence": "client.remount",
		"cache.remote_read":        "cache.observe",
		"cache_node.member_delete": "cache.member.control",
	} {
		c, ok := cases.Lookup(id)
		if !ok || !slices.Contains(c.Execution.Capabilities, cap) {
			t.Errorf("%s missing %s", id, cap)
		}
	}
	for _, c := range cases.Catalog() {
		if cases.CrashBoundary(c.ID) != "" && !slices.Contains(c.Execution.Capabilities, "client.crash") {
			t.Error(c.ID)
		}
	}
}

func TestRemoteAndMultiLifecycleCapabilities(t *testing.T) {
	crash, _ := cases.Lookup("data.fsync_crash_recovery")
	remount, _ := cases.Lookup("data.remount_persistence")
	g := environment.GroupSpec{Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1", Host: "node-a"}, {Role: "client2", Host: "node-b"}}}
	if !slices.Contains(Missing(crash, g), "client.crash") {
		t.Fatal("remote crash falsely supported")
	}
	if len(Missing(remount, g)) != 0 {
		t.Fatal("remote graceful remount unavailable")
	}
	g.Clients[0].Host = ""
	if slices.Contains(Missing(crash, g), "client.crash") {
		t.Fatal("local writer with remote reader must support crash recovery")
	}
	g.Clients = append(g.Clients, environment.ClientSpec{Role: "client3", Host: "node-c"})
	if !slices.Contains(Missing(remount, g), "client.remount") {
		t.Fatal("multi group restart would affect unrelated readers")
	}
}

func TestCacheMemberCapabilitiesAreIndependentOfClientMode(t *testing.T) {
	c, ok := cases.Lookup("cache_node.member_delete")
	if !ok {
		t.Fatal("case missing")
	}
	g := environment.GroupSpec{CacheResources: map[string]cachegroup.Resource{"subject": {Request: cachegroup.Request{Mode: "isolated", Members: []string{"member1", "member2"}}}}}
	if got := Missing(c, g); len(got) != 0 {
		t.Fatalf("pure cache case missing %v", got)
	}
	g.Mode = "attached"
	if got := Missing(c, g); len(got) != 0 {
		t.Fatalf("client mode changed cache capability: %v", got)
	}
	g.CacheResources["subject"] = cachegroup.Resource{Request: cachegroup.Request{Mode: "borrowed"}}
	if got := Missing(c, g); !slices.Contains(got, "cache.member.control") {
		t.Fatalf("borrowed granted control: %v", got)
	}
	g.CacheResources["subject"] = cachegroup.Resource{Request: cachegroup.Request{Mode: "isolated", Members: []string{"member1"}}}
	if got := Missing(c, g); !slices.Contains(got, "cache.member.member2") {
		t.Fatalf("missing member not detected: %v", got)
	}
}

func TestCacheDiskFixtureCapabilityRequiresFixtureResource(t *testing.T) {
	c, ok := cases.Lookup("cache_node.free_space_threshold_10pct")
	if !ok {
		t.Fatal("threshold case missing")
	}
	g := environment.GroupSpec{CacheResources: map[string]cachegroup.Resource{"subject": {Request: cachegroup.Request{Mode: "isolated", Members: []string{"member1"}}}}}
	if got := Missing(c, g); !slices.Contains(got, "cache.disk-fixture") {
		t.Fatalf("ordinary resource granted fixture capability: %v", got)
	}
	r := g.CacheResources["subject"]
	r.Request.DiskLayout = cachegroup.DiskLayout{Directories: []cachegroup.DiskDirectory{{Index: 0}}, FreeSpaceRatio: .10, Fixture: true}
	g.CacheResources["subject"] = r
	if got := Missing(c, g); len(got) != 0 {
		t.Fatalf("fixture resource unsupported: %v", got)
	}
}

func TestAttachedCacheObservationRequiresMeasuringClient(t *testing.T) {
	g := environment.GroupSpec{Mode: "attached", Clients: []environment.ClientSpec{
		{Role: "client1", CacheMetricsPort: 10062}, {Role: "client2"},
	}}
	single, _ := cases.Lookup("cache.remote_read")
	dual, _ := cases.Lookup("data.remote_cache_overwrite_visibility")
	if len(Missing(single, g)) != 0 || !slices.Contains(Missing(dual, g), "cache.observe") {
		t.Fatal("cache observation must come from the client performing the read")
	}
	g.Clients[1].CacheMetricsPort = 10062
	if len(Missing(dual, g)) != 0 {
		t.Fatal("reader metrics should enable attached cache observation")
	}
}

func TestCachePathUsesBoundFieldsRatherThanPresetName(t *testing.T) {
	c, ok := cases.Lookup("cache.remote_writeback_read")
	if !ok {
		t.Fatal("case missing")
	}
	fill, suffix := false, ""
	g := environment.GroupSpec{
		Mode:    "managed",
		Clients: []environment.ClientSpec{{Role: "client1", Profile: "another-product-preset"}},
		Profiles: map[string]environment.ProfileSpec{"another-product-preset": {
			CacheStore: "none", CacheGroup: "example", EnableStage: true, Writeback: true, FillGroupCache: &fill, WritebackSuffix: &suffix,
		}},
	}
	if why := CacheReadProfileMismatch(c.Execution, g); why != "" {
		t.Fatalf("compatible renamed preset rejected: %s", why)
	}
	p := g.Profiles["another-product-preset"]
	p.Writeback = false
	g.Profiles["another-product-preset"] = p
	if why := CacheReadProfileMismatch(c.Execution, g); why == "" {
		t.Fatal("writeback test ran without writeback")
	}
}
