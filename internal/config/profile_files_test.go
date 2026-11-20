package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFileImportsProfile(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "configs", "suites"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "profiles"), 0755); err != nil {
		t.Fatal(err)
	}
	profile := `version: 1
profiles:
  test:local-read-on:
    cache_store: disk
    enable_cache: true
    enable_stage: false
    cache_group: ""
    vfs_data_writeback: false
`
	if err := os.WriteFile(filepath.Join(root, "profiles", "shared.yaml"), []byte(profile), 0644); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(root, "configs", "suites", "test.yaml")
	content := strings.Replace(valid, `profiles:
  test:local-read-on:
    cache_store: disk
    enable_cache: true
    enable_stage: false
    cache_group: ""
    vfs_data_writeback: false`, "profile_files: [../../profiles/shared.yaml]", 1)
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Groups[0].Profiles["test:local-read-on"].EnableCache {
		t.Fatal("imported profile missing")
	}
	if len(cfg.ProfileSources) != 1 || cfg.ProfileSources[0].Path != "../../profiles/shared.yaml" || len(cfg.ProfileSources[0].SHA256) != 64 {
		t.Fatalf("source evidence: %+v", cfg.ProfileSources)
	}
	if _, err := Load(strings.NewReader(content)); err == nil {
		t.Fatal("reader load accepted path-dependent import")
	}
	link := filepath.Join(root, "config-link.yaml")
	if err := os.Symlink(configPath, link); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(link); err != nil {
		t.Fatalf("symlinked config: %v", err)
	}
	inline := strings.Replace(valid, "profiles:\n", "profile_files: []\nprofiles:\n", 1)
	if _, err := Load(strings.NewReader(inline)); err != nil {
		t.Fatalf("empty imports with inline profile: %v", err)
	}
	badGroup := strings.Replace(profile, "cache_group: \"\"", "cache_group: missing", 1)
	if err := os.WriteFile(filepath.Join(root, "profiles", "bad-group.yaml"), []byte(badGroup), 0644); err != nil {
		t.Fatal(err)
	}
	badContent := strings.Replace(content, "shared.yaml", "bad-group.yaml", 1)
	if err := os.WriteFile(configPath, []byte(badContent), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(configPath); err == nil || !strings.Contains(err.Error(), "undeclared cache group") {
		t.Fatalf("invalid imported cache group: %v", err)
	}

	for _, tc := range []struct{ name, ref, body string }{
		{"missing", "../../profiles/missing.yaml", profile},
		{"absolute", filepath.Join(root, "profiles", "shared.yaml"), profile},
		{"traversal", "../../outside.yaml", profile},
		{"unknown", "../../profiles/bad.yaml", profile + "extra: true\n"},
		{"multidocument", "../../profiles/bad.yaml", profile + "---\nversion: 1\n"},
		{"duplicate key", "../../profiles/bad.yaml", profile + "profiles: {}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.ref == "../../profiles/bad.yaml" {
				if err := os.WriteFile(filepath.Join(root, "profiles", "bad.yaml"), []byte(tc.body), 0644); err != nil {
					t.Fatal(err)
				}
			}
			bad := strings.Replace(content, "../../profiles/shared.yaml", tc.ref, 1)
			if err := os.WriteFile(configPath, []byte(bad), 0644); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadFile(configPath); err == nil {
				t.Fatal("accepted invalid import")
			}
		})
	}
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	duplicate := strings.Replace(content, "profile_files:", "profiles:\n  test:local-read-on:\n    cache_store: disk\n    enable_cache: true\n    enable_stage: false\n    cache_group: \"\"\n    vfs_data_writeback: false\nprofile_files:", 1)
	if err := os.WriteFile(configPath, []byte(duplicate), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(configPath); err == nil || !strings.Contains(err.Error(), "duplicate profile") {
		t.Fatalf("duplicate accepted: %v", err)
	}
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, "outside.yaml")
	if err := os.WriteFile(outside, []byte(profile), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "profiles", "escape.yaml")); err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(content, "shared.yaml", "escape.yaml", 1)
	if err := os.WriteFile(configPath, []byte(bad), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(configPath); err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("symlink escape accepted: %v", err)
	}
}

func TestLoadFileRejectsDuplicateImportedNames(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "profiles"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "configs"), 0755); err != nil {
		t.Fatal(err)
	}
	body := `version: 1
profiles:
  test:local-read-on:
    cache_store: disk
    enable_cache: true
    enable_stage: false
    cache_group: ""
    vfs_data_writeback: false
`
	for _, name := range []string{"a.yaml", "b.yaml"} {
		if err := os.WriteFile(filepath.Join(root, "profiles", name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	configPath := filepath.Join(root, "configs", "test.yaml")
	config := strings.Replace(valid, body[strings.Index(body, "profiles:\n"):], "profile_files: [../profiles/a.yaml, ../profiles/b.yaml]\n", 1)
	if err := os.WriteFile(configPath, []byte(config), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadFile(configPath)
	if err == nil || !strings.Contains(err.Error(), "a.yaml") || !strings.Contains(err.Error(), "b.yaml") {
		t.Fatalf("expected both sources: %v", err)
	}
}
