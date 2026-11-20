package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestUnifiedSelectionOrderOutputAndErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.yaml")
	body := unifiedAttached + `suites:
  regular: {groups: [other, baseline], output: /tmp/suite-results}
`
	body = strings.Replace(body, "run:", "  other:\n    clients: {client1: {mount: /mnt/other}}\n    cases: [fs.smoke]\nrun:", 1)
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadSuiteFile(path, "regular")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SuiteName != "regular" || cfg.GroupName != "" || len(cfg.Groups) != 2 || cfg.Groups[0].ID != "other" || cfg.Groups[1].ID != "baseline" || cfg.OutputDir != "/tmp/suite-results" {
		t.Fatalf("wrong suite selection: %+v", cfg)
	}
	cfg, err = LoadGroupFile(path, "baseline")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GroupName != "baseline" || cfg.SuiteName != "" || cfg.OutputDir != "/tmp/results" || len(cfg.Required) != 1 || !reflect.DeepEqual(cfg.Required["baseline"], []string{"fs.smoke", "data.overwrite"}) {
		t.Fatalf("wrong group selection: %+v", cfg)
	}
	for _, names := range [][2]string{{"", ""}, {"baseline", "regular"}, {"missing", ""}, {"", "missing"}} {
		if _, err := LoadSelectionFile(path, names[0], names[1]); err == nil {
			t.Fatalf("accepted selection %v", names)
		}
	}
	// A group does not have to belong to a suite, and no suite is required.
	if err := os.WriteFile(path, []byte(unifiedAttached), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadGroupFile(path, "baseline"); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSelectionFile(path, "", ""); err == nil {
		t.Fatal("implicitly selected a singleton")
	}
}

func TestUnifiedEnvironmentReference(t *testing.T) {
	root := t.TempDir()
	envDir := filepath.Join(root, "configs", "environments")
	suiteDir := filepath.Join(root, "configs", "suites")
	for _, dir := range []string{envDir, suiteDir} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	env := filepath.Join(envDir, "test.yaml")
	if err := os.WriteFile(env, []byte("version: 1\nenvironment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/test}}}}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(suiteDir, "test.yaml")
	body := strings.Replace(unifiedAttached, "environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/test}}}}", "environment_file: ../environments/test.yaml", 1)
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(body)
	cfg, err := LoadGroupFile(path, "baseline")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.EnvironmentSource.SHA256) != 64 || len(cfg.SuiteSource.SHA256) != 64 {
		t.Fatalf("missing source hashes: %+v", cfg)
	}
	for _, bad := range []string{
		body + "environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/test}}}}\n",
		body + "cache_groups: {}\n",
		strings.Replace(body, "../environments/test.yaml", "/tmp/test.yaml", 1),
		strings.Replace(unifiedAttached, "environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/test}}}}\n", "", 1),
	} {
		write(bad)
		if _, err := LoadGroupFile(path, "baseline"); err == nil {
			t.Fatalf("accepted invalid environment: %s", bad)
		}
	}
	outside := filepath.Join(root, "outside.yaml")
	if err := os.WriteFile(outside, []byte("version: 1\nenvironment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/test}}}}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(envDir, "escape.yaml")); err != nil {
		t.Fatal(err)
	}
	write(strings.Replace(body, "test.yaml", "escape.yaml", 1))
	if _, err := LoadGroupFile(path, "baseline"); err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("escape accepted: %v", err)
	}
}
