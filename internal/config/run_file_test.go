package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunFileLoadsNamespacedSelectionsAndRejectsDuplicates(t *testing.T) {
	dir := t.TempDir()
	env, err := filepath.Abs("../../configs/environments/40-dingostore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	base := `version: 3
profiles:
  plain: {cache_store: none, enable_cache: false, enable_stage: false, cache_group: "", vfs_data_writeback: false}
groups:
  basic:
    clients: {client1: {profile: plain}}
    cases: [fs.smoke]
suites:
  all: {groups: [basic]}
run: {jobs: 1, group_jobs: 1}
`
	for _, name := range []string{"one.yaml", "two.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(base), 0600); err != nil {
			t.Fatal(err)
		}
	}
	manifest := `version: 1
selections:
  - {config: one.yaml, suite: all}
  - {config: two.yaml, group: basic}
run: {output: output/test, timeout: 1m, seed: 7, group_jobs: 2}
`
	p := filepath.Join(dir, "run.yaml")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(manifest)
	cfg, err := LoadRunFile(p, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 2 || cfg.Groups[0].ID == cfg.Groups[1].ID || cfg.GroupJobs != 2 || cfg.Seed != 7 || len(cfg.GroupSources) != 2 {
		t.Fatalf("bad merged config: %+v", cfg)
	}
	for _, g := range cfg.Groups {
		if len(cfg.Required[g.ID]) != 1 || cfg.GroupSources[g.ID].Group != "basic" {
			t.Fatalf("lost provenance/requirements: %+v", g)
		}
	}
	write(strings.Replace(manifest, "two.yaml", "one.yaml", 1))
	if _, err := LoadRunFile(p, env); err == nil || !strings.Contains(err.Error(), "duplicate group") {
		t.Fatalf("duplicate accepted: %v", err)
	}
	write(manifest)
	if _, err := LoadRunFile(p, ""); err == nil {
		t.Fatal("missing environment accepted")
	}
	write(strings.Replace(manifest, "group_jobs: 2", "group_jobs: 5", 1))
	if _, err := LoadRunFile(p, env); err == nil {
		t.Fatal("invalid concurrency accepted")
	}
}

func TestRegularRunConfigLoads(t *testing.T) {
	cfg, err := LoadRunFile("../../configs/runs/regular.yaml", "../../configs/environments/40-dingostore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) < 2 || cfg.Jobs != 2 || cfg.GroupJobs != 2 {
		t.Fatalf("not a parallel multi-selection run: %+v", cfg)
	}
}
