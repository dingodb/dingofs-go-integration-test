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
		return strings.Replace(path, "/suites/40-single-client-modes.yaml", "/suites/managed/client/cache.yaml", 1)
	}
	if strings.Contains(path, "/suites/40-strict-cto.yaml") {
		return strings.Replace(path, "/suites/40-strict-cto.yaml", "/suites/managed/client/consistency.yaml", 1)
	}
	if strings.Contains(path, "/suites/40-") {
		return strings.Replace(path, "/suites/40-", "/suites/managed/", 1)
	}
	return strings.Replace(path, "/suites/16-tikv.yaml", "/suites/attached/filesystem.yaml", 1)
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
	if strings.HasSuffix(path, "/consistency.yaml") && strings.HasPrefix(group, "integration--dual.local-writeback.all-suffixes--") {
		return filepath.Join(filepath.Dir(path), "recovery.yaml")
	}
	return path
}

func loadHistoricalSelection(path, suite string, groups []string) (environment.Config, error) {
	if !strings.HasSuffix(path, "/consistency.yaml") && !strings.HasSuffix(path, "/recovery.yaml") && !strings.HasSuffix(path, "/attached/filesystem.yaml") {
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
		"attached/filesystem.yaml", "managed/cluster-specific/16-tikv.yaml",
		"managed/distributed-cache/capacity.yaml", "managed/distributed-cache/integration.yaml",
		"managed/distributed-cache/member.yaml", "managed/client/cache.yaml",
		"managed/client/consistency.yaml", "managed/filesystem/management.yaml",
		"managed/filesystem/basic-operations.yaml", "managed/client/recovery.yaml",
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
		"attached/latest.yaml", "managed/latest.yaml", "managed/client/latest.yaml", "managed/filesystem/latest.yaml",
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
	want := []string{"attached/latest.yaml", "managed/client/latest.yaml", "managed/filesystem/latest.yaml", "managed/latest.yaml"}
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
	cfg, err := loadFormalSuite("../../configs/suites/managed/filesystem/basic-operations.yaml", "tools")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 1 || !slices.Equal(cfg.Groups[0].Cases, slices.Concat(rsync, tar)) {
		t.Errorf("unexpected tools selection: %v", cfg.Required)
	}
}
