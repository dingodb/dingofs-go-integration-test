package config

import (
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

func TestManagedSuiteResourceScope(t *testing.T) {
	raw := editInventory(t, shared40, nil)
	var doc struct {
		Version     int            `yaml:"version"`
		Environment map[string]any `yaml:"environment"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	integration := doc.Environment["integration"].(map[string]any)
	delete(integration, "remote_cache")
	minimal := func(name string) string {
		b, err := yaml.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return writeEnvFile(t, t.TempDir(), name, string(b))
	}
	env := minimal("without-cache.yaml")
	const base = "../../configs/suites/"
	if cfg, err := LoadSelectionEnvironmentFile(base+"recovery/writeback.yaml", "", "writeback-limited", env); err != nil || len(cfg.Groups) != 2 || cfg.Timeout != 15*time.Minute {
		t.Fatalf("local writeback should need no remote resources: %v", err)
	}
	if _, err := LoadScopedSelection(base+"recovery/client-crash.yaml", "", "fault", env, func(profile string, _ map[string]string, _ []string) bool {
		return profile == "dual.no-cache.stage-off"
	}); err != nil {
		t.Fatalf("fdatasync-only filter required unused cache: %v", err)
	}
	clients := integration["client"].(map[string]any)
	clients["hosts"] = clients["hosts"].([]any)[:2]
	env = minimal("two-clients.yaml")
	for _, entry := range []struct {
		file, suite string
		timeout     time.Duration
	}{
		{"consistency/namespace", "integration", 120 * time.Minute},
		{"application/tools", "tools", 10 * time.Minute},
	} {
		path := base + entry.file + ".yaml"
		cfg, err := LoadSelectionEnvironmentFile(path, "", entry.suite, env)
		if err != nil || len(cfg.Groups) == 0 || cfg.Timeout != entry.timeout {
			t.Fatalf("%s/%s: %v", entry.file, entry.suite, err)
		}
		g, err := LoadSelectionEnvironmentFile(path, cfg.Groups[0].ID, "", env)
		if err != nil || g.Timeout != cfg.Timeout || g.Jobs != cfg.Jobs || g.GroupJobs != cfg.GroupJobs {
			t.Fatalf("group limits differ: %s, %v", cfg.Groups[0].ID, err)
		}
		// Both dedicated files need exactly two clients.
		if _, err := ValidateFile(path, env); err != nil {
			t.Fatal(err)
		}
		original := clients["hosts"]
		clients["hosts"] = clients["hosts"].([]any)[:1]
		if _, err := ValidateFile(path, minimal("one-client.yaml")); err == nil {
			t.Fatal("suite accepted one client")
		}
		clients["hosts"] = original
	}
	for suite, file := range map[string]string{"multi-reader": "multi-reader", "close-to-open": "close-to-open", "cache-smoke": "cache-visibility"} {
		if _, err := LoadSelectionEnvironmentFile(base+"consistency/"+file+".yaml", "", suite, env); err == nil {
			t.Errorf("%s accepted missing resources", suite)
		}
	}
}

func TestSuiteLocalSettingsValidation(t *testing.T) {
	const src = `version: 4
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/test}}}}
environment_profiles: {existing: {clients: {client1: {}}}}
suites:
  one: {run_on_profiles: all, cases: [fs.smoke], run: {jobs: 2, group_jobs: 1, timeout: 3m}}
  two: {run_on_profiles: all, cases: [fs.smoke]}
run: {timeout: 2m}
`
	load := func(s string) error {
		path := writeEnvFile(t, t.TempDir(), "suite.yaml", s)
		_, err := LoadSuiteFile(path, "one")
		return err
	}
	if err := load(src); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"run: {}", "run: {jobs: 0}", "run: {jobs: 1.5}", "run: {group_jobs: 5}", "run: {timeout: -1s}", "run: {output: /tmp/other}", "environment_profiles_file: missing.yaml"} {
		if err := load(strings.Replace(src, "two: {run_on_profiles: all, cases: [fs.smoke]}", "two: {run_on_profiles: all, cases: [fs.smoke], "+field+"}", 1)); err == nil {
			t.Errorf("invalid sibling accepted: %s", field)
		}
	}
	for _, bad := range []string{"run_on_profiles: [unknown], cases: [fs.smoke]", "run_on_profiles: all, cases: [no.such.case]", "run_on_profiles: all, cases: [fs.smoke, fs.smoke]"} {
		if err := load(strings.Replace(src, "two: {run_on_profiles: all, cases: [fs.smoke]}", "two: {"+bad+"}", 1)); err == nil {
			t.Errorf("invalid sibling accepted: %s", bad)
		}
	}
	if err := load(strings.Replace(src, "timeout: 2m", "timeout: invalid", 1)); err == nil {
		t.Fatal("suite override hid invalid file timeout")
	}
}

func TestBatchCaseOrderOnDisjointProfiles(t *testing.T) {
	const src = `version: 4
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/test}}}}
environment_profiles:
  first: {clients: {client1: {}}}
  second: {clients: {client1: {}}}
suites:
  batch:
    run_on_profiles: all
    cases:
      - {id: fs.smoke, run_on_profiles: [first]}
      - data.overwrite
      - {id: fs.smoke, run_on_profiles: [second]}
run: {timeout: 2m}
`
	cfg, err := Load(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 2 || strings.Join(cfg.Groups[0].Cases, ",") != "fs.smoke,data.overwrite" || strings.Join(cfg.Groups[1].Cases, ",") != "data.overwrite,fs.smoke" {
		t.Fatalf("lost per-profile case order: %v", cfg.Required)
	}
	for _, duplicate := range []string{"[first, second]", "all", "[first]"} {
		if _, err := Load(strings.NewReader(strings.Replace(src, "[second]", duplicate, 1))); err == nil || !strings.Contains(err.Error(), "duplicate case") {
			t.Errorf("overlapping case profiles %s: %v", duplicate, err)
		}
	}
}
