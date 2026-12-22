package config

import (
	"dingofs-test/internal/environment"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func migratedSuitePath(path string) string {
	if strings.Contains(path, "/suites/40-single-client-modes.yaml") {
		return strings.Replace(path, "/suites/40-single-client-modes.yaml", "/suites/cache/read-path.yaml", 1)
	}
	if strings.Contains(path, "/suites/40-strict-cto.yaml") {
		return strings.Replace(path, "/suites/40-strict-cto.yaml", "/suites/consistency/namespace.yaml", 1)
	}
	if strings.Contains(path, "/suites/40-") {
		return strings.Replace(path, "/suites/40-", "/suites/", 1)
	}
	return strings.Replace(path, "/suites/16-tikv.yaml", "/suites/filesystem/existing-mounts.yaml", 1)
}
func formalTestEnvironment(path string) string {
	if !strings.Contains(filepath.ToSlash(path), "/configs/suites/") {
		return ""
	}
	return filepath.Join("../..", FormalSuiteEnvironment(path))
}
func loadFormalGroup(path, group string) (environment.Config, error) {
	path = relocatedCacheGroupPath(path, group)
	return LoadSelectionEnvironmentFile(path, group, "", formalTestEnvironment(path))
}

// Historical cross-client selections also included two writeback recovery groups.
func relocatedCacheGroupPath(path, group string) string {
	name, _, _ := strings.Cut(group, "--")
	if strings.HasSuffix(path, "/consistency/namespace.yaml") {
		switch name {
		case "cache-smoke", "cache-consistency", "regression":
			return filepath.Join(filepath.Dir(path), "visibility.yaml")
		case "close-to-open", "multi-reader":
			return filepath.Join(filepath.Dir(path), name+".yaml")
		}
	}
	if strings.HasSuffix(path, "/recovery/writeback.yaml") && name == "fault" {
		return filepath.Join(filepath.Dir(path), "client-crash.yaml")
	}
	if strings.HasSuffix(path, "/consistency/namespace.yaml") && strings.HasPrefix(group, "integration--dual.local-writeback.all-suffixes--") {
		return filepath.Join(filepath.Dir(path), "..", "recovery", "writeback.yaml")
	}
	return path
}

func loadHistoricalSelection(path, suite string, groups []string) (environment.Config, error) {
	if !strings.HasSuffix(path, "/consistency/namespace.yaml") && !strings.HasSuffix(path, "/recovery/writeback.yaml") && !strings.HasSuffix(path, "/filesystem/existing-mounts.yaml") {
		return loadFormalSuite(path, suite)
	}
	var out environment.Config
	for i, name := range groups {
		cfg, err := loadFormalGroup(path, name)
		if err != nil {
			return out, err
		}
		if i == 0 {
			out = cfg
			out.Groups = nil
			out.Required = map[string][]string{}
		}
		out.Groups = append(out.Groups, cfg.Groups...)
		out.Required[name] = cfg.Required[name]
	}
	return out, nil
}
func loadFormalSuite(path, suite string) (environment.Config, error) {
	return LoadSelectionEnvironmentFile(path, "", suite, formalTestEnvironment(path))
}
func TestFormalSuitesRequireExplicitEnvironment(t *testing.T) {
	files, err := FormalSuiteFiles("../..")
	if err != nil {
		t.Fatal(err)
	}
	// New files join the validation loop without replacing a reviewed suite.
	for _, name := range []string{
		"filesystem/existing-mounts.yaml", "cache/member-lifecycle.yaml",
		"cache/capacity.yaml", "cache/fill-policy.yaml",
		"cache/member.yaml", "cache/read-path.yaml",
		"cache/invalidation.yaml", "cache/layered.yaml",
		"consistency/namespace.yaml", "management/subdir.yaml",
		"filesystem/file.yaml", "recovery/writeback.yaml",
	} {
		if !slices.Contains(files, filepath.Join("../../configs/suites", name)) {
			t.Errorf("missing reviewed suite file %s", name)
		}
	}
	for _, path := range files {
		if _, err := ValidateFile(path, ""); err == nil {
			t.Errorf("%s accepts missing environment", path)
		}
		if cfg, err := ValidateFile(path, formalTestEnvironment(path)); err != nil {
			t.Errorf("%s: %v", path, err)
		} else if cfg.OutputDir != "output/runs" {
			t.Errorf("%s: unexpected artifact parent %q", path, cfg.OutputDir)
		}
	}
}

func TestFormalSuiteInventoryIgnoresHiddenFiles(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"attached/latest.yaml", "managed/latest.yaml", "managed/client/latest.yaml", "filesystem/latest.yaml",
		"managed/.old.yaml", ".archive/old.yaml", "managed/.archive/old.yaml", ".archive/2026-12-14/managed/old.yaml",
		"managed/client/.hidden.yaml", "managed/client/.archive/old.yaml", "managed/client/extra/ignored.yaml",
	} {
		path := filepath.Join(root, "configs", "suites", name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	files, err := FormalSuiteFiles(root)
	want := []string{"attached/latest.yaml", "filesystem/latest.yaml", "managed/client/latest.yaml", "managed/latest.yaml"}
	for i, name := range want {
		want[i] = filepath.Join(root, "configs/suites", name)
	}
	if err != nil || !slices.Equal(files, want) {
		t.Fatalf("files=%v err=%v", files, err)
	}
}

func TestConsolidatedFileToolsSelections(t *testing.T) {
	rsync := []string{"metadata.rsync_incremental", "metadata.rsync_small_file_dataset"}
	tar := []string{"metadata.tar_backup_restore"}
	cfg, err := loadFormalSuite("../../configs/suites/application/tools.yaml", "tools")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 1 || !slices.Equal(cfg.Groups[0].Cases, slices.Concat(rsync, tar)) {
		t.Errorf("unexpected tools selection: %v", cfg.Required)
	}
}

func TestClientCacheFormalInventory(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "configs", "suites", "managed", "client")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"cache.yaml", "cache-refresh.yaml", "cache-layered-read.yaml", "cache-read-path.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
		files, err := FormalSuiteFiles(root)
		switch i {
		case 0:
			if err != nil || len(files) != 1 || files[0] != filepath.Join(dir, "cache.yaml") {
				t.Fatal(files, err)
			}
		case 1, 2:
			if err == nil {
				t.Fatalf("incomplete split accepted: %v", files)
			}
		case 3:
			if err != nil || len(files) != 3 || slices.Contains(files, filepath.Join(dir, "cache.yaml")) {
				t.Fatal(files, err)
			}
		}
	}
}
