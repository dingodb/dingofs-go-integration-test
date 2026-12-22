package config

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	attached16Suite = "../../configs/suites/filesystem/existing-mounts.yaml"
	managed16Suite  = "../../configs/suites/cache/member-lifecycle.yaml"
)

func modifiedInventory(t *testing.T, path string, edits map[string]any) string {
	t.Helper()
	return writeEnvFile(t, t.TempDir(), "inventory.yaml", string(editInventory(t, path, edits)))
}

func TestV3RejectsMixedOrUnsafeInventory(t *testing.T) {
	const jointRoot = "remote_cache.isolated.existing.joint.nodes.remote-only-slot"
	for _, tt := range []struct {
		key   string
		value any
		want  string
	}{
		{"clients", map[string]any{}, "clients"},
		{"mode", "attached", "mode"},
		{"managed.lifecycle.cleanup_timeout", "5m", "cleanup_timeout"},
		{"managed.port_range", []float64{1001.5, 3000}, "integer"},
		{"managed.port_range", []int{2000, 1000}, "integration.client.port_range"},
		{"managed.port_range", []int{minio16Port, minio16Port}, "available"},
		{"cleanup_timeout", "5s!", "cleanup_timeout"},
		{"attached.expected_mount", nil, "attached.expected_mount"},
		{"attached.clients.client1.mount", "../borrowed", "attached.clients.client1.mount (line "},
		{"attached.clients.client1.host", "missing", "attached.clients.client1.host"},
		{"managed.hosts", []string{}, "integration.client.hosts"},
		{"minio.s3.s3_endpoint", "http://user:unwanted@store", "minio.s3.s3_endpoint"},
		{"minio.s3.s3_bucketname", "", "minio.s3.s3_bucketname"},
		{"minio.s3.credentials_file", nil, "minio.s3"},
		{"minio.s3.s3_ak", "unwanted", "conflicts"},
		{"managed.work_root", minio16Mount + "/client", "attached.clients.client1.mount"},
		{"hosts.node16.work_root", minio16Mount, "hosts.node16.work_root"},
		{jointRoot, minio16Mount + "/cache", "integration.remote_cache.isolated.existing.joint.nodes.remote-only-slot"},
		{"remote_cache.isolated.ports.joint", []int{minio16Port}, "attached.clients.client1.cache_metrics_port"},
	} {
		t.Run(tt.key, func(t *testing.T) {
			path := modifiedInventory(t, shared16, map[string]any{tt.key: tt.value})
			if err := ValidateInventory(path); err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), path) {
				t.Fatalf("expected %q on %s, got %v", tt.want, path, err)
			}
		})
	}
}

func TestV3SameHostAliasesAndPathBoundary(t *testing.T) {
	edits := map[string]any{"hosts.alias": map[string]string{"address": "other@10.220.32.16"}, "managed.hosts": []string{"alias"}, "managed.work_root": minio16Mount + "/sub"}
	if err := ValidateInventory(modifiedInventory(t, shared16, edits)); err == nil || !strings.Contains(err.Error(), "borrowed mount") {
		t.Fatal(err)
	}
	edits["managed.work_root"] = minio16Mount + "-other"
	if err := ValidateInventory(modifiedInventory(t, shared16, edits)); err != nil {
		t.Fatal(err)
	}
}

func TestV3SelectionNeverChangesMode(t *testing.T) {
	for _, tt := range []struct{ remove, keep, missing, want string }{
		{"managed", attached16Suite, managed16Suite, "integration.client.hosts"},
		{"attached", managed16Suite, attached16Suite, "attached.clients."},
	} {
		path := modifiedInventory(t, shared16, map[string]any{tt.remove: nil, "cleanup_timeout": "4m"})
		cfg, err := LoadSelectionEnvironmentFile(tt.keep, "", "integration", path)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range cfg.Groups {
			if g.Lifecycle.CleanupTimeout != 4*time.Minute {
				t.Errorf("shared timeout lost on %s", g.ID)
			}
		}
		if _, err = LoadSelectionEnvironmentFile(tt.missing, "", "integration", path); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Fatal(err)
		}
	}
	path := modifiedInventory(t, shared16, map[string]any{"managed.lifecycle.health_timeout": "invalid"})
	if err := ValidateInventory(path); err == nil {
		t.Fatal("standalone validation skipped managed timing")
	}
	if _, err := LoadSelectionEnvironmentFile(attached16Suite, "", "integration", path); err != nil {
		t.Fatal(err)
	}
}

func TestV3PortBudgetIncludesBorrowedEndpoints(t *testing.T) {
	for _, hi := range []int{minio16Port + 1, minio16Port + 2} {
		path := modifiedInventory(t, shared16, map[string]any{"managed.port_range": []int{minio16Port - 1, hi}})
		cfg, err := LoadSelectionEnvironmentFile("../../configs/suites/consistency/convergence.yaml", "", "integration", path)
		if hi == minio16Port+1 {
			if err == nil || !strings.Contains(err.Error(), "requires 3 ports, 2 available") {
				t.Fatal(err)
			}
		} else {
			if err != nil {
				t.Fatal(err)
			}
			for _, g := range cfg.Groups {
				for _, c := range g.Clients {
					if !slices.Contains(c.ReservedPorts, minio16Port) {
						t.Fatal("missing borrowed port on", c.HostName)
					}
				}
			}
		}
	}
}

func TestV3WorkerOnlyReceivesRequiredPortExclusions(t *testing.T) {
	path := modifiedInventory(t, shared40, map[string]any{
		"attached": map[string]any{"expected_mount": map[string]string{"source": "DingoFS:demo", "root": "/"}, "clients": map[string]any{"client1": map[string]any{"host": "node40", "mount": "/borrowed", "cache_metrics_port": 12001}}},
	})
	data, _, _, err := ProjectWorker(path, "node40", WorkerResources{Clients: []string{"client1"}})
	if err != nil {
		t.Fatal(err)
	}
	file, _, err := decodeEnvironment(bytes.NewReader(data), "snapshot.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(file.Environment.ClientRuntime.Ports.Exclude, []int{12001}) || bytes.Contains(data, []byte("/borrowed")) || bytes.Contains(data, []byte("attached")) {
		t.Fatal("unexpected worker projection")
	}
}

func TestV2AndV3BindSameBorrowedMounts(t *testing.T) {
	const base = `
environment:
  id: example
  driver: dingofs
  hosts:
    a: {address: user@192.0.2.1}
    b: {address: user@192.0.2.2}
`
	const mounts = `
      client1: {host: a, mount: /mnt/demo}
      client2: {host: b, mount: /mnt/demo}
`
	v2 := writeEnvFile(t, t.TempDir(), "old.yaml", "version: 2"+base+`  clients:
    settings:
      lifecycle: {cleanup_timeout: 3m}
    expected_mount: {source: "DingoFS:demo", root: /}
    attached:`+mounts)
	v3 := writeEnvFile(t, t.TempDir(), "new.yaml", "version: 3"+base+`  cleanup_timeout: 3m
  attached:
    expected_mount: {source: "DingoFS:demo", root: /}
    clients:`+mounts)
	old, err := LoadSelectionEnvironmentFile(attached16Suite, "", "smoke", v2)
	if err != nil {
		t.Fatal(err)
	}
	current, err := LoadSelectionEnvironmentFile(attached16Suite, "", "smoke", v3)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(old.Groups, current.Groups) || old.EnvironmentSource.SHA256 == current.EnvironmentSource.SHA256 {
		t.Fatal("bindings changed or input provenance lost")
	}
}

func TestV3CacheOnlyAndAbsentClientSections(t *testing.T) {
	cache := func(profile string, _ map[string]string, _ []string) bool { return profile == "cache-members" }
	for _, edits := range []map[string]any{
		{"attached": nil, "managed": nil, "filesystem": nil, "cleanup_timeout": nil},
		{"managed.port_range": []int{10}, "managed.lifecycle.health_timeout": "invalid"},
	} {
		path := modifiedInventory(t, shared16, edits)
		cfg, err := LoadScopedSelection(managed16Suite, "", "integration", path, cache)
		if err != nil || len(cfg.Groups) == 0 {
			t.Fatal(err)
		}
		for _, g := range cfg.Groups {
			if len(g.Clients) != 0 || len(g.CacheResources) == 0 {
				t.Fatal("cache-only suite acquired clients or lost cache resources")
			}
		}
		if _, ok := edits["attached"]; ok {
			if err := ValidateInventory(path); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadSelectionEnvironmentFile(attached16Suite, "", "smoke", path); err == nil || !strings.Contains(err.Error(), "attached.clients.") {
				t.Fatal(err)
			}
		}
	}
}

func TestV3StrictInputKeepsFieldLocations(t *testing.T) {
	for _, tc := range []struct{ field, want string }{
		{"managed: null", "environment.managed (line 5)"},
		{"managed: {hosts: bad-secret-scalar}", "environment.managed.hosts (line 5)"},
		{"managed: {lifecycle: {cleanup_timeout: 1m}}", "environment.managed.lifecycle.cleanup_timeout (line 5)"},
		{"id: other", "duplicate YAML key"},
		{"hosts: &bad {}", "anchors"},
	} {
		path := writeEnvFile(t, t.TempDir(), "bad.yaml", "version: 3\nenvironment:\n  id: demo\n  driver: dingofs\n  "+tc.field+"\n")
		if err := ValidateInventory(path); err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "bad-secret-scalar") {
			t.Errorf("%s: %v", tc.want, err)
		}
	}
}
