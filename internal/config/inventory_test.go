package config

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const (
	shared40      = "../../configs/environments/40-dingofs.yaml"
	shared16      = "../../configs/environments/16-tikv.yaml"
	minio16FS     = "dingofs-devtest16-minio-bj"
	minio16Mount  = "/home/sunjj/dingofs-minio-bj"
	minio16Config = "/home/sunjj/.local/share/dingofs-devtest/minio-bj/client.conf"
	minio16Port   = 10863
)

func TestOneSharedInventoryPerCluster(t *testing.T) {
	entries, err := os.ReadDir(filepath.Dir(shared40))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, entry := range entries {
		name := entry.Name()
		if name == StorageFilename || entry.IsDir() || strings.HasPrefix(name, ".") || (filepath.Ext(name) != ".yaml" && filepath.Ext(name) != ".yml") {
			continue
		}
		path := filepath.Join(filepath.Dir(shared40), name)
		file, _, err := readEnvironment(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = validateInventory(file); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		id := file.Environment.ID
		if old := seen[id]; old != "" {
			t.Errorf("duplicate inventory for %s in %s and %s", id, old, name)
		}
		seen[id] = name
	}
	if seen["40-dingofs"] != filepath.Base(shared40) || seen["16-tikv"] != filepath.Base(shared16) {
		t.Fatalf("missing reference cluster: %v", seen)
	}
}

func TestInventoryOwnershipAndPlacement(t *testing.T) {
	const root = "../../configs/suites/"
	attached, err := LoadSelectionEnvironmentFile(root+"filesystem/existing-mounts.yaml", "", "integration", shared16)
	if err != nil {
		t.Fatal(err)
	}
	if len(attached.CachePools) != 0 || len(attached.CacheGroups) != 0 {
		t.Fatal("borrowed mounts gained cache resources")
	}
	for _, g := range attached.Groups {
		if g.Mode != "attached" || g.DingoBinary != "" || g.ClientBinary != "" || g.FilesystemLifecycle != nil || g.ExpectedMountSource != "DingoFS:"+minio16FS || g.ExpectedMountRoot != "/" {
			t.Fatal("mount identity or ownership changed")
		}
		for _, c := range g.Clients {
			if c.Mount != minio16Mount || c.ConfigFile != minio16Config || c.CacheMetricsPort != minio16Port || c.Role == "client2" && c.HostName != "node17" {
				t.Fatal("attached endpoint mismatch")
			}
		}
	}
	for _, tc := range []struct{ path, env, host string }{
		{"cache/member-lifecycle.yaml", shared16, "node16"},
		{"management/subdir.yaml", shared40, "node40"},
	} {
		cfg, err := LoadSelectionEnvironmentFile(root+tc.path, "", "integration", tc.env)
		if err != nil {
			t.Fatal(err)
		}
		if tc.env == shared16 && !reflect.DeepEqual(cfg.EnvironmentLock, attached.EnvironmentLock) {
			t.Fatal("16 lost shared lock")
		}
		for _, g := range cfg.Groups {
			if tc.env == shared16 && len(g.Clients) > 0 && (g.Filesystem != minio16FS || g.FilesystemLifecycle == nil || g.FilesystemLifecycle.Mode != "existing") {
				t.Fatalf("%s must use the dedicated MinIO filesystem", g.ID)
			}
			for _, c := range g.Clients {
				if g.Mode != "managed" || c.HostName != tc.host || c.Host == "" || c.Mount != "" || c.ConfigFile != "" || c.CacheMetricsPort != 0 {
					t.Fatalf("%s: incorrect role binding", g.ID)
				}
			}
		}
	}
}

// Mutations are field-based so a formatting change cannot disable a test.
func expandedFixture(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var n yaml.Node
	if err = yaml.Unmarshal(raw, &n); err != nil {
		t.Fatal(err)
	}
	env := mappingValue(n.Content[0], "environment")
	if mappingValue(env, "deployment_ref") == nil {
		return raw
	}
	if err = expandDeployment(env, path); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err = enc.Encode(&n); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func editInventory(t *testing.T, path string, edits map[string]any) []byte {
	t.Helper()
	raw := expandedFixture(t, path)
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	// Keep temporary mutation fixtures self-contained, including legacy inline MinIO tests.
	if integration, ok := doc["environment"].(map[string]any)["integration"].(map[string]any); ok {
		if name, ok := integration["storage"].(string); ok {
			data, err := os.ReadFile(filepath.Join(filepath.Dir(path), StorageFilename))
			if err != nil {
				t.Fatal(err)
			}
			var stores map[string]any
			if err := yaml.Unmarshal(data, &stores); err != nil {
				t.Fatal(err)
			}
			integration["minio"] = stores[name]
			delete(integration, "storage")
		}
	}
	for key, value := range edits {
		keys := strings.Split("environment."+key, ".")
		if doc["version"] == 4 {
			switch keys[1] {
			case "managed":
				keys[1] = "client"
				if key == "managed.work_root" {
					keys = []string{"environment", "client", "paths", "work_root"}
				}
			}
			switch keys[1] {
			case "client", "remote_cache", "minio", "mds", "filesystem", "dingo_binary":
				keys = append([]string{"environment", "integration"}, keys[1:]...)
			}
		}
		parent := doc
		for _, part := range keys[:len(keys)-1] {
			child, ok := parent[part].(map[string]any)
			if !ok {
				t.Fatalf("missing parent %s in %s", part, key)
			}
			parent = child
		}
		last := keys[len(keys)-1]
		if reflect.DeepEqual(parent[last], value) {
			t.Fatal("mutation did not change", key)
		}
		if value == nil {
			delete(parent, last)
		} else {
			parent[last] = value
		}
	}
	result, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestSharedInventoryChecksUnselectedResources(t *testing.T) {
	for _, tc := range []struct {
		key   string
		value any
		want  string
	}{
		{"mds", []string{"10.220.32.42:70000"}, "MDS"},
		{"remote_cache.isolated.ports.members", []int{50020, 51232, 51233}, "share endpoint"},
		{"managed.hosts", []string{"node40", "node41", "node40"}, "duplicate host"},
		{"managed.hosts", []string{"node40", "node41", "missing"}, "unknown"},
		{"hosts.node40.ssh_port", 70000, "ssh_port"},
		{"clients", map[string]any{"instances": map[string]any{}}, "clients"},
		{"remote_cache.isolated.host", "missing", "declared host"},
	} {
		raw := editInventory(t, shared40, map[string]any{tc.key: tc.value})
		path := writeEnvFile(t, t.TempDir(), "bad.yaml", string(raw))
		if err := ValidateInventory(path); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.key, err)
		}
	}
}

func TestWorkerProjectionIsLocalAndRestricted(t *testing.T) {
	credential := filepath.Join(t.TempDir(), "controller-only")
	if err := os.WriteFile(credential, []byte("fixture-only\n"), 0600); err != nil {
		t.Fatal(err)
	}
	raw := editInventory(t, shared40, map[string]any{
		"hosts.node40.ssh_password_file": credential,

		"managed.base_config": "/home/dingofs/dingofs-test/config/changed.conf",
	})
	path := writeEnvFile(t, t.TempDir(), "private.yaml", string(raw))
	clients := WorkerResources{Clients: []string{"client1", "client2"}, Bindings: []string{"shared"}}
	disk := WorkerResources{Pools: []string{"capacity-tests"}}
	for _, res := range []WorkerResources{clients, disk} {
		data, root, _, err := ProjectWorker(path, "node40", res)
		if err != nil || root != "/home/dingofs/dingofs-test" {
			t.Fatal("projection", err)
		}
		for _, bad := range []string{"ssh_", "hosts:", "controller-only", "controller-locks", "lock:", "member-tests", "lifecycle-tests", "/home/sunjj"} {
			if bytes.Contains(data, []byte(bad)) {
				t.Errorf("worker received forbidden field %s", bad)
			}
		}
		projected, _, err := decodeEnvironment(bytes.NewReader(data), "worker.yaml")
		if err != nil {
			t.Fatal(err)
		}
		if projected.Environment.Lifecycle.CleanupTimeout != "5m" {
			t.Fatal("worker lost cleanup budget")
		}
		if len(res.Clients) > 0 {
			if len(projected.Clients) != 2 || projected.Clients["client1"].Host != "" || len(projected.CachePools) != 0 || len(projected.CacheGroups) != 1 || !strings.HasSuffix(projected.Environment.ClientBaseConfig, "changed.conf") {
				t.Fatal("client projection changed")
			}
		} else if len(projected.Clients) > 0 || projected.Environment.Filesystem != nil || len(projected.CacheGroups) > 0 || len(projected.CachePools) != 1 || projected.CacheNodes["capacity-tests-slot1"].Host != "" || *projected.CacheNodes["capacity-tests-slot1"].ListenPort != 51241 {
			t.Fatal("disk projection changed")
		}
	}
	for _, res := range []WorkerResources{{}, {Clients: []string{"client2"}}, {Pools: []string{"unknown"}}, {Clients: []string{"client1"}, Bindings: []string{"unknown"}}} {
		if _, _, _, err := ProjectWorker(path, "node40", res); err == nil {
			t.Fatal("accepted invalid worker resource")
		}
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	env := doc["environment"].(map[string]any)
	workers := env["workers"].(map[string]any)
	workers["node41"] = workers["node40"]
	other, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path = writeEnvFile(t, t.TempDir(), "misplaced.yaml", string(other))
	if _, _, _, err := ProjectWorker(path, "node41", disk); err == nil || !strings.Contains(err.Error(), "does not own") {
		t.Fatal("worker received another host's disk", err)
	}
}

func TestRunSequenceSharedEnvironment(t *testing.T) {
	seq, ids, err := LoadRunSequence("../../configs/runs/client/integration.yaml")
	if err != nil || len(seq) != 4 || seq[0].Environment != shared16 || seq[1].Environment != shared16 || len(ids) != 90 {
		t.Fatal("16 regression scope", err)
	}
	bad := writeEnvFile(t, t.TempDir(), "run.yaml", "version: 2\nenvironment: common.yaml\nselections: [{config: suite.yaml, suite: smoke, environment: other.yaml}]\n")
	if _, _, err := LoadRunSequence(bad); err == nil || !strings.Contains(err.Error(), "cannot override") {
		t.Fatal("ambiguous inventory", err)
	}
}

func TestInvalidWorkerBindings(t *testing.T) {
	for _, invalid := range []map[string]string{{"client-control": "node41"}, {"bad role": "node40"}} {
		env := modifiedInventory(t, shared40, map[string]any{"worker_bindings": invalid})
		if _, err := ReadRoutingInventory(env); err == nil || !strings.Contains(err.Error(), "worker_bindings") {
			t.Errorf("invalid binding %v: %v", invalid, err)
		}
	}
}
