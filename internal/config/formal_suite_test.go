package config

import (
	"dingofs-test/internal/environment"
	"path/filepath"
	"strings"
	"testing"
)

func migratedSuitePath(path string) string {
	if strings.Contains(path, "/suites/40-single-client-modes.yaml") {
		return strings.Replace(path, "/suites/40-single-client-modes.yaml", "/suites/managed/single-client-cache-modes.yaml", 1)
	}
	if strings.Contains(path, "/suites/40-strict-cto.yaml") {
		return strings.Replace(path, "/suites/40-strict-cto.yaml", "/suites/managed/strict-close-to-open.yaml", 1)
	}
	if strings.Contains(path, "/suites/40-") {
		return strings.Replace(path, "/suites/40-", "/suites/managed/", 1)
	}
	return strings.Replace(path, "/suites/16-tikv.yaml", "/suites/attached/16-tikv.yaml", 1)
}
func formalTestEnvironment(path string) string {
	if !strings.Contains(filepath.ToSlash(path), "/configs/suites/") {
		return ""
	}
	name := "40-dingostore.yaml"
	if strings.Contains(filepath.ToSlash(path), "/attached/") {
		name = "16-tikv.yaml"
	} else if filepath.Base(path) == "16-tikv.yaml" {
		name = "16-tikv-managed.yaml"
	} else if strings.HasSuffix(filepath.ToSlash(path), "/filesystem-features.yaml") {
		name = "40-dingostore-same-host.yaml"
	}
	return filepath.Join("..", "..", "configs", "environments", name)
}
func loadFormalGroup(path, group string) (environment.Config, error) {
	path = relocatedCacheGroupPath(path, group)
	return LoadSelectionEnvironmentFile(path, group, "", formalTestEnvironment(path))
}

// Historical coverage assertions follow relocated groups without changing the
// production loader or preserving duplicate definitions in the old file.
func relocatedCacheGroupPath(path, group string) string {
	if strings.HasSuffix(path, "/cross-client-consistency.yaml") && (strings.HasPrefix(group, "writer-reader-p2-") || strings.HasPrefix(group, "writer-reader-writeback") || group == "writer-reader-local-read-on" || group == "writer-reader-remote-reader" || group == "writer-reader-remote-shared") {
		return strings.TrimSuffix(path, "cross-client-consistency.yaml") + "cache-consistency.yaml"
	}
	return path
}

func loadHistoricalSelection(path, suite string, groups []string) (environment.Config, error) {
	if !strings.HasSuffix(path, "/cross-client-consistency.yaml") {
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
	files, err := filepath.Glob("../../configs/suites/*/*.yaml")
	if err != nil || len(files) != 14 {
		t.Fatalf("inventory: %v %v", files, err)
	}
	for _, path := range files {
		if _, err := ValidateFile(path, ""); err == nil {
			t.Errorf("%s accepts missing environment", path)
		}
		if _, err := ValidateFile(path, formalTestEnvironment(path)); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}
