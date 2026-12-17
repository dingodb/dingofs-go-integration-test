package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMinIOInventoryKeepsExistingFilesystem(t *testing.T) {
	for _, path := range []string{shared16, shared40} {
		info, err := InspectInventory(path)
		if err != nil || info.MinIO == nil || info.MinIO.Endpoint == "" || info.MinIO.Bucket == "" {
			t.Fatalf("missing MinIO inventory in %s: %v", path, err)
		}
	}
	path := modifiedInventory(t, shared40, map[string]any{"minio.s3.credentials_file": "missing-private-file"})
	cfg, err := LoadSelectionEnvironmentFile("../../configs/suites/managed/client/consistency.yaml", "", "smoke", path)
	if err != nil {
		t.Fatal(err)
	}
	fs := cfg.Groups[0].FilesystemLifecycle
	if fs == nil || fs.Mode != "existing" || fs.S3 != nil {
		t.Fatal("existing filesystem acquired creation settings")
	}
	worker, _, _, err := ProjectWorker(path, "node40", WorkerResources{Clients: []string{"client1"}})
	if err != nil || bytes.Contains(worker, []byte("minio")) || bytes.Contains(worker, []byte("missing-private-file")) {
		t.Fatal("unexpected worker configuration", err)
	}
}

func TestMinIOCredentialsForCreate(t *testing.T) {
	for _, inline := range []bool{false, true} {
		dir := t.TempDir()
		edits := map[string]any{
			"filesystem":                map[string]string{"mode": "create", "name_prefix": "test"},
			"minio.s3.s3_endpoint":      "http://example.test:9000",
			"minio.s3.s3_bucketname":    "test-bucket",
			"minio.s3.credentials_file": "private.yaml",
		}
		if inline {
			edits["minio.s3.credentials_file"] = nil
			edits["minio.s3.s3_ak"], edits["minio.s3.s3_sk"] = "fixture-ak", "fixture-sk"
		} else {
			writeEnvFile(t, dir, "private.yaml", "s3_ak: fixture-ak\ns3_sk: fixture-sk\n")
		}
		path := writeEnvFile(t, dir, "env.yaml", string(editInventory(t, shared16, edits)))
		info, err := InspectInventory(path)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := LoadSelectionEnvironmentFile(managed16Suite, "", "smoke", path)
		if err != nil {
			t.Fatal(err)
		}
		s3 := cfg.Groups[0].FilesystemLifecycle.S3
		if s3 == nil || s3.Endpoint != "http://example.test:9000" || s3.Bucket != "test-bucket" || s3.AccessKey != "fixture-ak" || s3.SecretKey != "fixture-sk" {
			t.Fatal("MinIO settings were not bound to the create policy")
		}
		raw, err := json.Marshal([]any{cfg.Groups, info, info.Summary()})
		if err != nil || bytes.Contains(raw, []byte("fixture-")) || bytes.Contains(raw, []byte("private.yaml")) {
			t.Fatal("unsafe MinIO output", err)
		}
	}
}

func TestMinIOCredentialsOnlyRequiredForSelectedCreate(t *testing.T) {
	dir := t.TempDir()
	edits := map[string]any{
		"filesystem":                map[string]string{"mode": "create", "name_prefix": "test"},
		"minio.s3.credentials_file": "private.yaml",
	}
	path := writeEnvFile(t, dir, "env.yaml", string(editInventory(t, shared16, edits)))
	if _, err := LoadSelectionEnvironmentFile(attached16Suite, "", "smoke", path); err != nil {
		t.Fatal(err)
	}
	cache := func(p string, _ map[string]string, _ []string) bool { return p == "cache-members" }
	if _, err := LoadScopedSelection(managed16Suite, "", "integration", path, cache); err != nil {
		t.Fatal(err)
	}
	reject := func() {
		t.Helper()
		err := ValidateInventory(path)
		if err == nil || !strings.Contains(err.Error(), "minio.s3.credentials_file") || strings.Contains(err.Error(), "private.yaml") || strings.Contains(err.Error(), "fixture-") {
			t.Fatal("expected a safe credential diagnostic", err)
		}
	}
	reject()
	writeEnvFile(t, dir, "private.yaml", "s3_ak: fixture-ak\ns3_sk: [fixture-sk]\n")
	reject()
	keys := writeEnvFile(t, dir, "private.yaml", "s3_ak: fixture-ak\ns3_sk: fixture-sk\n")
	if err := os.Chmod(keys, 0644); err != nil {
		t.Fatal(err)
	}
	reject()
	other := modifiedInventory(t, path, map[string]any{
		"filesystem.s3": map[string]string{"endpoint": "http://other", "bucket": "other", "access_key": "other-ak", "secret_key": "other-sk"},
	})
	cfg, err := LoadSelectionEnvironmentFile(managed16Suite, "", "smoke", other)
	if err != nil || cfg.Groups[0].FilesystemLifecycle.S3.Endpoint != "http://other" {
		t.Fatal("explicit filesystem.s3 overridden", err)
	}
}

func TestMinIOFileRelativeToReferencedInventory(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "configs", "environments")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	writeEnvFile(t, dir, "keys.yaml", "s3_ak: fixture-ak\ns3_sk: fixture-sk\n")
	writeEnvFile(t, dir, "env.yaml", string(editInventory(t, shared16, map[string]any{
		"filesystem":                map[string]string{"mode": "create", "name_prefix": "test"},
		"minio.s3.credentials_file": "keys.yaml",
	})))
	suite := writeEnvFile(t, root, "suite.yaml", `version: 3
environment_file: configs/environments/env.yaml
profiles:
  local: {cache_store: none, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  dev:
    clients: {client1: {profile: local}}
    cases: [fs.smoke]
`)
	cfg, err := LoadGroupFile(suite, "dev")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.EnvironmentSource.Path != "configs/environments/env.yaml" || cfg.Groups[0].FilesystemLifecycle.S3.SecretKey != "fixture-sk" {
		t.Fatal("relative environment reference or its credential binding was lost")
	}
}
