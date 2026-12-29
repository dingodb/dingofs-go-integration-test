package config

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const simpleCache = `version: 3
environment:
  id: lab50
  driver: dingofs
  hosts:
    n1: {address: tester@192.0.2.1}
    n2: {address: tester@192.0.2.2}
  mds: ["192.0.2.1:6910"]
  dingo_binary: /opt/bin/dingo
  workers:
    n1: {work_root: /data/worker, dingo_binary: /opt/bin/dingo}
    n2: {work_root: /data/worker, dingo_binary: /opt/bin/dingo}
  remote_cache:
    binary: /opt/bin/dingo-cache
    borrowed:
      group: demo-shared
      members: ["192.0.2.1:50020", "192.0.2.2:50020"]
    isolated:
      host: n1
      listen_ip: 192.0.2.1
      work_root: /data/cache
      ports:
        members: [52003, 52001, 52002]
        joint: [52004]
        capacity: [52005]
`

func cacheInventory(t *testing.T) string {
	t.Helper()
	return writeEnvFile(t, t.TempDir(), "demo.yaml", simpleCache)
}

func TestIsolatedCacheInventory(t *testing.T) {
	path := cacheInventory(t)
	f, err := checkedInventory(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.CacheGroupBindings["shared"] != "demo-shared" || f.CacheGroups["demo-shared"].Ownership != "borrowed" {
		t.Fatal("shared binding lost")
	}
	info, err := InspectInventory(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, ports := range map[string][]int{memberPool: {52003, 52001, 52002}, jointPool: {52004}, capacityPool: {52005}} {
		purpose := purposeOf(name)
		if p := f.CachePools[name]; p.ClusterID != "lab50" || p.GroupPrefix != "test-lab50-"+purpose || len(info.Nodes[name]) != len(ports) {
			t.Fatal(name, p)
		}
		for i, port := range ports {
			suffix := []string{"01", "02", "03"}[i]
			want := PoolNodeSummary{purpose + "-" + suffix, "n1", "192.0.2.1", port, "/data/cache/" + purpose + "/" + suffix}
			if got := info.Nodes[name][i]; got != want {
				t.Fatal(got, want)
			}
		}
	}
	change := modifiedInventory(t, path, map[string]any{"remote_cache.isolated.ports.members": []int{52001, 52003, 52002}})
	if diff, err := DiffInventories(path, change); err != nil || len(diff) == 0 || !strings.HasPrefix(diff[0], "! environment.remote_cache.isolated.ports.members") {
		t.Fatal(diff, err)
	}
	data, _, _, err := ProjectWorker(path, "n1", WorkerResources{Pools: []string{capacityPool}})
	if err != nil || bytes.Contains(data, []byte("demo-shared")) || bytes.Contains(data, []byte("52004")) || !bytes.Contains(data, []byte("/data/cache/capacity/01")) {
		t.Fatal("worker received incorrect resources", err)
	}
	if _, _, _, err = ProjectWorker(path, "n2", WorkerResources{Pools: []string{capacityPool}}); err == nil || !strings.Contains(err.Error(), "does not own") {
		t.Fatal(err)
	}
	if _, _, _, err = ProjectWorker(path, "n1", WorkerResources{Pools: []string{jointPool, remoteOnlyPool}}); err == nil {
		t.Fatal("aliased the same worker pool twice")
	}
}

func TestIsolatedCacheCompatibility(t *testing.T) {
	path := cacheInventory(t)
	a, err := LoadSelectionEnvironmentFile(poolSuite, "", "integration", path)
	if err != nil {
		t.Fatal(err)
	}
	advanced := modifiedInventory(t, path, map[string]any{
		"remote_cache.isolated": nil, "remote_cache.borrowed": nil, "remote_cache.cluster_id": "lab50",
		"remote_cache.bindings":          map[string]string{"shared": "demo-shared"},
		"remote_cache.borrowed_groups":   map[string]any{"demo-shared": map[string]any{"expected_members": []string{"192.0.2.1:50020", "192.0.2.2:50020"}}},
		"remote_cache.isolated_defaults": map[string]string{"host": "n1", "listen_ip": "192.0.2.1"},
		"remote_cache.isolated_pools": map[string]any{
			memberPool: map[string]any{"group_prefix": "test-lab50-members", "nodes": map[string]any{
				"members-01": map[string]any{"work_root": "/data/cache/members/01", "listen_port": 52003},
				"members-02": map[string]any{"work_root": "/data/cache/members/02", "listen_port": 52001},
				"members-03": map[string]any{"work_root": "/data/cache/members/03", "listen_port": 52002},
			}},
		},
	})
	b, err := LoadSelectionEnvironmentFile(poolSuite, "", "integration", advanced)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a.CachePools[memberPool], b.CachePools[memberPool]) || !reflect.DeepEqual(a.CacheGroups, b.CacheGroups) || !reflect.DeepEqual(a.Groups, b.Groups) {
		t.Fatal("compact and explicit resources differ")
	}
	for _, test := range []struct{ path, pool, prefix, first, dir string }{
		{shared16, remoteOnlyPool, "go-auto-tikv-remote-only", "remote-only-slot", "/mnt/disk3/go-auto/16-tikv/integration/cache/joint/remote-only-slot"},
		{shared40, capacityPool, "go-auto-cache-capacity-20261111", "capacity-tests-slot1", "/home/dingofs/dingofs-test/cache-capacity-20261111/slot1"},
	} {
		f, err := checkedInventory(test.path)
		if err != nil {
			t.Fatal(err)
		}
		p := f.CachePools[test.pool]
		if p.GroupPrefix != test.prefix || !slices.Equal(p.Nodes, []string{test.first}) || f.CacheNodes[test.first].WorkRoot != test.dir || !slices.Equal(f.CachePools[memberPool].Nodes, []string{"slot1", "slot2", "slot3"}) {
			t.Fatalf("existing resources changed: %s", test.path)
		}
	}
}

func TestIsolatedCacheValidation(t *testing.T) {
	path := cacheInventory(t)
	const m = "remote_cache.isolated."
	for _, tc := range []struct {
		field string
		value any
		want  string
	}{
		{m + "ports.joint", []int{52003}, "already reserved"},
		{m + "ports.members", []int{51000, 51000}, "already reserved"},
		{m + "ports.joint", []int{50020}, "share endpoint"},
		{m + "ports.capacity", []int{}, "at least one"},
		{m + "ports.other", []int{53000}, "unknown purpose"},
		{m + "ports.members", []any{52001.2}, "integer"},
		{m + "ports.members", []int{1023}, "[1024,65535]"},
		{m + "work_root", nil, "work_root"},
		{m + "work_root", "/", "clean absolute"},
		{m + "host", "other", "declared host"},
		{m + "listen_ip", "not-an-ip", "IP address"},
		{m + "existing", map[string]any{"other": map[string]any{}}, "missing corresponding ports"},
		{m + "existing", map[string]any{"members": map[string]any{"group_prefix": "old", "nodes": map[string]string{"slot": "/x"}}}, "one node"},
		{m + "existing", map[string]any{"joint": map[string]string{"pool": memberPool}}, "does not match"},
		{"remote_cache.borrowed.members", []string{}, "at least one"},
		{"remote_cache.borrowed.members", []string{"not-an-ip:50020"}, "invalid IP"},
		{"remote_cache.borrowed.members", []string{"192.0.2.1:51000", "192.0.2.1:51000"}, "duplicate endpoint"},
		{"remote_cache.bindings", map[string]string{"shared": "another"}, "already declared"},
		{"remote_cache.borrowed_groups", map[string]any{"demo-shared": map[string]any{}}, "already declared"},
		{"remote_cache.isolated_pools", map[string]any{memberPool: map[string]any{"group_prefix": "also", "host": "n1", "work_root": "/z", "listen_ip": "192.0.2.1", "ports": []int{52200}}}, "already declared"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			got := ValidateInventory(modifiedInventory(t, path, map[string]any{tc.field: tc.value}))
			if got == nil || !strings.Contains(got.Error(), tc.want) {
				t.Fatalf("expected %s, got %v", tc.want, got)
			}
		})
	}
	only := modifiedInventory(t, path, map[string]any{"remote_cache.isolated": nil, "remote_cache.binary": nil})
	if err := ValidateInventory(only); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSelectionEnvironmentFile(poolSuite, "", "integration", only); err == nil || !strings.Contains(err.Error(), "remote_cache.isolated.ports.members") {
		t.Fatal(err)
	}
}

func TestIsolatedCacheLegacyAlias(t *testing.T) {
	current := cacheInventory(t)
	legacy := writeEnvFile(t, t.TempDir(), "legacy.yaml", strings.Replace(simpleCache, "    isolated:", "    managed:", 1))
	var previous InventorySummary
	var worker []byte
	for _, tc := range []struct{ path, key string }{
		{current, "remote_cache.isolated"},
		{legacy, "remote_cache.managed"},
	} {
		info, err := InspectInventory(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		data, _, _, err := ProjectWorker(tc.path, "n1", WorkerResources{Pools: []string{capacityPool}})
		if err != nil {
			t.Fatal(err)
		}
		if worker != nil && (!bytes.Equal(worker, data) || !reflect.DeepEqual(previous, info)) {
			t.Fatal("cache alias changed inventory or worker resources")
		}
		previous, worker = info, data

		// Diagnostics should point to the key the operator actually wrote.
		bad := modifiedInventory(t, tc.path, map[string]any{tc.key + ".ports.members": []int{52003, 52003}})
		if err := ValidateInventory(bad); err == nil || !strings.Contains(err.Error(), tc.key+".ports.members (line ") {
			t.Fatalf("unexpected diagnostic for %s: %v", tc.key, err)
		}
		short := modifiedInventory(t, tc.path, map[string]any{tc.key + ".ports.members": []int{52003}})
		report, err := InspectInventorySelection(short, InventoryInit{Config: poolSuite, Suite: "integration"})
		if err != nil || report.Check == nil || !strings.Contains(report.Summary(), tc.key+".ports.members") {
			t.Fatalf("missing source field in capability summary: %v %v", report.Check, err)
		}
		if _, err = LoadSelectionEnvironmentFile(poolSuite, "", "integration", short); err == nil || !strings.Contains(err.Error(), tc.key+".ports.members") {
			t.Fatalf("missing source field in suite diagnostic: %v", err)
		}
	}

	// Both names designate the entire section, even for disjoint purposes.
	mixed := modifiedInventory(t, current, map[string]any{
		"remote_cache.isolated.ports.joint": nil,
		"remote_cache.managed":              map[string]any{"host": "n2", "listen_ip": "192.0.2.2", "work_root": "/other", "ports": map[string][]int{"joint": {53001}}},
	})
	if err := ValidateInventory(mixed); err == nil || !strings.Contains(err.Error(), "remote_cache.managed") || !strings.Contains(err.Error(), "remote_cache.isolated") {
		t.Fatalf("ambiguous cache inventory accepted or wrong diagnostic: %v", err)
	}
}
