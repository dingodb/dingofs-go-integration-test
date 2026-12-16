package config

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const poolSuite = "../../configs/suites/managed/distributed-cache/member.yaml"
const examplePool = `version: 3
environment:
  id: sample
  driver: dingofs
  hosts:
    n1: {address: tester@192.0.2.1}
    n2: {address: tester@192.0.2.2}
  mds: ["192.0.2.1:6910"]
  dingo_binary: /opt/bin/dingo
  workers:
    n1: {work_root: /data/worker, dingo_binary: /opt/bin/dingo}
  remote_cache:
    cluster_id: example
    binary: /opt/bin/dingo-cache
    isolated_defaults:
      host: n1
      listen_ip: 192.0.2.1
      work_root: /test
    isolated_pools:
      member-tests:
        group_prefix: demo-cache
        ports: [51381, 51399, 51382]
`

func poolFixture(t *testing.T, changes map[string]any) string {
	t.Helper()
	path := writeEnvFile(t, t.TempDir(), "sample.yaml", examplePool)
	if len(changes) == 0 {
		return path
	}
	return modifiedInventory(t, path, changes)
}

const poolKey = "remote_cache.isolated_pools.member-tests."

func TestPoolBindingsMatchExplicitNodes(t *testing.T) {
	path := poolFixture(t, nil)
	nodes := map[string]any{}
	for i, port := range []int{51381, 51399, 51382} {
		id := fmt.Sprintf("%02d", i+1)
		nodes["member-tests-"+id] = map[string]any{"host": "n1", "listen_ip": "192.0.2.1", "listen_port": port, "work_root": "/test/member-tests/" + id}
	}
	explicit := poolFixture(t, map[string]any{"remote_cache.isolated_defaults": nil, poolKey + "ports": nil, poolKey + "nodes": nodes})
	compact, err := LoadSelectionEnvironmentFile(poolSuite, "", "integration", path)
	if err != nil {
		t.Fatal(err)
	}
	full, err := LoadSelectionEnvironmentFile(poolSuite, "", "integration", explicit)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(compact.CachePools, full.CachePools) || !reflect.DeepEqual(compact.Groups, full.Groups) {
		t.Fatal("expanded resource binding changed")
	}
	if compact.EnvironmentSource.SHA256 == full.EnvironmentSource.SHA256 {
		t.Fatal("input provenance lost")
	}
	allow := WorkerResources{Pools: []string{"member-tests"}}
	forNode := func(path string) []byte {
		data, _, _, err := ProjectWorker(path, "n1", allow)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if !bytes.Equal(forNode(path), forNode(explicit)) {
		t.Fatal("expanded worker snapshots differ")
	}
}

func TestPoolOverrideIsLocalAndCannotChangeWorkerOwnership(t *testing.T) {
	path := poolFixture(t, map[string]any{
		poolKey + "work_root": "/pool",
		poolKey + "overrides": map[string]any{"02": map[string]string{"host": "n2", "listen_ip": "192.0.2.2", "work_root": "/disk2/cache"}},
	})
	s, err := InspectInventory(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []PoolNodeSummary{
		{"member-tests-01", "n1", "192.0.2.1", 51381, "/pool/01"},
		{"member-tests-02", "n2", "192.0.2.2", 51399, "/disk2/cache"},
		{"member-tests-03", "n1", "192.0.2.1", 51382, "/pool/03"},
	}
	if !slices.Equal(s.Nodes["member-tests"], want) {
		t.Fatal(s.Nodes)
	}
	if _, _, _, err = ProjectWorker(path, "n1", WorkerResources{Pools: []string{"member-tests"}}); err == nil || !strings.Contains(err.Error(), "does not own") {
		t.Fatal(err)
	}
}

func TestPoolValidation(t *testing.T) {
	for _, tc := range []struct {
		key   string
		value any
		want  string
	}{
		{"nodes", map[string]any{}, "exactly one"},
		{"ports", nil, "exactly one"},
		{"ports", []int{}, "at least one"},
		{"ports", []int{51231, 51231}, "share an endpoint"},
		{"ports", []int{65536}, "65535"},
		{"ports", []float64{51380.5}, "integer"},
		{"host", "undefined", "declared host"},
		{"host", "n2", "switching hosts"},
		{"listen_ip", "tester@example", "IP address"},
		{"work_root", "/data/../other", "absolute path"},
		{"node_ids", []string{"n1"}, "one per port"},
		{"node_ids", []string{"n1", "n1", "n2"}, "duplicate node ID"},
		{"node_ids", []string{"n2", "n1", "n3"}, "sorted"},
		{"overrides", map[string]any{"2": map[string]string{"host": "n1"}}, "index"},
		{"overrides", map[string]any{"04": map[string]string{"host": "n1"}}, "index"},
		{"overrides", map[string]any{"02": map[string]int{"listen_port": 50000}}, "unknown field"},
		{"overrides", map[string]any{"02": map[string]string{"work_root": "/test/member-tests/01/sub"}}, "overlapping work roots"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			path := poolFixture(t, map[string]any{poolKey + tc.key: tc.value})
			if err := ValidateInventory(path); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%s: %v", tc.key, err)
			}
		})
	}
	path := poolFixture(t, map[string]any{poolKey + "ports": []int{51001}})
	if _, err := LoadSelectionEnvironmentFile(poolSuite, "", "integration", path); err == nil || !strings.Contains(err.Error(), "requires 3 members, 1 available") {
		t.Fatal(err)
	}
	path = poolFixture(t, map[string]any{poolKey + "overrides": map[string]any{"02": map[string]string{"work_root": "/borrowed/test"}}, "attached": map[string]any{"expected_mount": map[string]string{"source": "DingoFS:demo", "root": "/"}, "clients": map[string]any{"client1": map[string]string{"host": "n1", "mount": "/borrowed"}}}})
	if err := ValidateInventory(path); err == nil || !strings.Contains(err.Error(), ".overrides.02.work_root") {
		t.Fatal(err)
	}
}

func TestPoolNumberingAndWorkerOrdering(t *testing.T) {
	ports := make([]int, 101)
	for i := range ports {
		ports[i] = 52000 + i
	}
	path := poolFixture(t, map[string]any{poolKey + "ports": ports})
	data, _, _, err := ProjectWorker(path, "n1", WorkerResources{Pools: []string{"member-tests"}})
	if err != nil {
		t.Fatal(err)
	}
	worker, _, err := decodeEnvironment(bytes.NewReader(data), "worker")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range worker.CachePools["member-tests"].Nodes {
		if id != fmt.Sprintf("member-tests-%02d", i+1) || *worker.CacheNodes[id].ListenPort != ports[i] {
			t.Fatalf("worker slot %d was remapped to %s", i, id)
		}
	}
}

func TestPoolDiffAndImmutableIdentity(t *testing.T) {
	a := poolFixture(t, nil)
	for _, tc := range []struct {
		ports []int
		warn  bool
	}{
		{[]int{51381, 51398, 51382}, false},
		{[]int{51381, 51399, 51382, 51383}, false},
		{[]int{51399, 51381, 51382}, true},
		{[]int{51381, 51382}, true},
	} {
		b := poolFixture(t, map[string]any{poolKey + "ports": tc.ports})
		changes, err := DiffInventories(a, b)
		if err != nil || len(changes) == 0 || strings.HasPrefix(changes[0], "!") != tc.warn {
			t.Fatal(tc.ports, changes, err)
		}
	}
	v2 := writeEnvFile(t, t.TempDir(), "v2.yaml", strings.Replace(examplePool, "version: 3", "version: 2", 1))
	if err := ValidateInventory(v2); err == nil {
		t.Fatal("compact syntax accepted outside v3")
	}
}

func TestPoolDiffUsesListenerAndPort(t *testing.T) {
	// Different machines can use the same service port. Moving one reserved
	// endpoint is significant, comparing an unchanged inventory is not.
	twoHosts := func(index string) string {
		return poolFixture(t, map[string]any{
			poolKey + "ports": []int{51381, 51381},
			poolKey + "overrides": map[string]any{index: map[string]string{
				"host": "n2", "listen_ip": "192.0.2.2",
			}},
		})
	}
	a := twoHosts("02")
	if changes, err := DiffInventories(a, a); err != nil || len(changes) != 0 {
		t.Fatalf("identical inventory: %v %v", changes, err)
	}
	if changes, err := DiffInventories(a, twoHosts("01")); err != nil || len(changes) == 0 || !strings.HasPrefix(changes[0], "!") {
		t.Fatalf("endpoints switched: %v %v", changes, err)
	}
}
