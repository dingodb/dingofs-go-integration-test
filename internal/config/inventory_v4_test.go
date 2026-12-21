package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV4DirectDevMDS(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DINGOFS_CREDENTIALS_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "minio.yaml"), []byte("s3_ak: fixture\ns3_sk: fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	// Keep credentials outside the directory scanned for public inventories.
	sites := t.TempDir()
	execution := writeEnvFile(t, sites, "exec.yaml", string(editInventory(t, shared40, map[string]any{"dev.client.hosts": []string{"node40"}})))
	digest := strings.Repeat("a", 64)
	build := func() (*DevTarget, error) {
		return NewDevBuildTarget(execution, "", "", digest, strings.Repeat("b", 64))
	}
	if _, err := build(); err == nil || !strings.Contains(err.Error(), "no registered") {
		t.Fatalf("missing MDS: %v", err)
	}
	service := editInventory(t, shared16, nil)
	writeEnvFile(t, sites, "service.yaml", string(service))
	target, err := build()
	if err != nil {
		t.Fatal(err)
	}
	if target.Service.ID != "cluster16" || target.MDS != "10.220.32.16:6910" || target.Worker != "node40" || target.WorkRoot != "/tmp/go-auto/dev/client" || bytes.Contains(target.snapshot, []byte("client-gn-auto")) {
		t.Fatal("wrong development projection")
	}
	cfg, err := target.Load("../../configs/suites/managed/distributed-cache/integration.yaml", "smoke", execution, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) == 0 {
		t.Fatal("no groups")
	}
	for _, g := range cfg.Groups {
		if g.MDS[0] != target.MDS || g.FilesystemLifecycle.Mode != "create" || len(g.CacheResources) != 1 || g.Clients[0].PortRange[0] != 13000 {
			t.Fatal("unexpected dev bindings")
		}
		for _, r := range g.CacheResources {
			if r.Request.Mode != "isolated" || r.Borrowed != nil || r.Pool.ClusterID != "cluster16" || r.Pool.Nodes[0].BinarySHA256 != target.CacheSHA256 {
				t.Fatal("cache not isolated on developer MDS")
			}
		}
	}
	if _, err := NewDevTarget(execution, "node41", digest); err == nil {
		t.Fatal("used integration host")
	}
	writeEnvFile(t, sites, "duplicate.yaml", string(service))
	if _, err := build(); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("duplicate MDS: %v", err)
	}
}

func TestV4DevIsolation(t *testing.T) {
	for key, value := range map[string]any{
		"dev.mds": "16-tikv", "dev.mds_target": "16-tikv", "dev.filesystem.mode": "existing",
		"dev.client.hosts": []string{"unknown"}, "dev.remote_cache.port": 13000,
		"dev.remote_cache.work_root": "/home/dingofs/mount_dingofs/sub", "dev.remote_cache.borrowed": "client-gn-auto",
	} {
		path := modifiedInventory(t, shared40, map[string]any{key: value})
		if _, err := ReadDevModes(path); err == nil {
			t.Errorf("accepted %s", key)
		}
	}
}

func TestV4DevOnlySiteSelectsAddress(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DINGOFS_CREDENTIALS_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "minio.yaml"), []byte("s3_ak: fixture\ns3_sk: fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	sites := t.TempDir()
	execution := writeEnvFile(t, sites, "exec.yaml", string(editInventory(t, shared16, map[string]any{"integration": nil, "attached": nil, "dev.mds": "10.220.32.42:26900"})))
	writeEnvFile(t, sites, "service.yaml", string(editInventory(t, shared40, nil)))
	target, err := NewDevTarget(execution, "", strings.Repeat("c", 64))
	if err != nil {
		t.Fatal(err)
	}
	if target.Service.ID != "cluster40" || target.MDS != "10.220.32.42:26900" || target.ID != "cluster16" {
		t.Fatal("dev.mds was ignored")
	}
}

func TestV4RemoteCacheCompatibility(t *testing.T) {
	raw, err := os.ReadFile(shared40)
	if err != nil {
		t.Fatal(err)
	}
	const key = "    remote_cache:\n"
	if strings.Count(string(raw), key) != 2 {
		t.Fatal("expected remote_cache in dev and integration")
	}
	legacy := strings.ReplaceAll(string(raw), key, "    cache:\n")
	legacy = strings.ReplaceAll(legacy, "templates/remote-cache.conf", "templates/cache.conf")
	doc, _, err := decodeEnvironment(strings.NewReader(legacy), shared40)
	if err != nil {
		t.Fatal(err)
	}
	if doc.dev.Cache == nil || doc.dev.Cache.Host != "node40" || len(doc.CacheNodes) == 0 {
		t.Fatal("legacy cache settings lost")
	}
	if err := validateInventory(doc); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{"dev", "integration"} {
		marker := "  " + scope + ":\n"
		conflict := strings.Replace(string(raw), marker, marker+"    cache: {}\n", 1)
		if _, _, err := decodeEnvironment(strings.NewReader(conflict), shared40); err == nil || !strings.Contains(err.Error(), scope+".cache conflicts") {
			t.Fatalf("%s conflict: %v", scope, err)
		}
	}
}
