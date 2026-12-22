package config

import (
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

func TestConsistencySuiteBoundary(t *testing.T) {
	env := "../../configs/environments/40-dingofs-DingoStore.yaml"
	cfg, err := LoadRunFile("../../configs/runs/regular.yaml", env)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, src := range cfg.GroupSources {
		seen[src.Group] = true
	}
	for _, name := range []string{"integration--dual.no-cache.stage-on", "cache-smoke--dual.local-read.stage-off", "cache-smoke--dual.writer-no-cache.reader-shared-remote", "cache-smoke--dual.shared-remote.fill-on-write", "cache-smoke--dual.local-writeback.default-suffix", "integration--dual.no-cache.reader-vfs-dentry-off", "integration--dual.no-cache.reader-vfs-inode-attr-off", "integration--dual.no-cache.reader-fuse-metadata-off"} {
		if !seen[name] {
			t.Errorf("regular run lost %s", name)
		}
	}
}

func TestCacheConsistencySelectionsAndSessionBoundaries(t *testing.T) {
	const path = "../../configs/suites/consistency/namespace.yaml"
	type task struct{ setup, id string }
	members := map[string]map[task]bool{}
	for suite, want := range map[string]int{"smoke": 12, "integration": 40} {
		var cfg environment.Config
		var err error
		if suite == "smoke" {
			cfg, err = loadFormalSuite("../../configs/suites/consistency/visibility.yaml", "cache-smoke")
		} else {
			cfg, err = LoadRunFile("../../configs/runs/cache-consistency.yaml", formalTestEnvironment(path))
		}
		if err != nil {
			t.Fatal(err)
		}
		seen := map[task]bool{}
		members[suite] = seen
		for _, g := range cfg.Groups {
			setup := cfg.GroupSources[g.ID].EnvironmentProfile
			if setup == "" {
				t.Fatal("missing configuration provenance", g.ID)
			}
			for _, id := range g.Cases {
				k := task{setup, id}
				if seen[k] {
					t.Fatal("duplicated case/environment pair", k)
				}
				seen[k] = true
				if cases.RequiresFreshClientSession(id) && len(g.Cases) != 1 {
					t.Fatalf("dedicated case %s shares batch %s", id, g.ID)
				}
			}
		}
		if len(seen) != want {
			t.Fatalf("%s has %d case/environment pairs, want %d", suite, len(seen), want)
		}
	}
	for k := range members["smoke"] {
		if !members["integration"][k] {
			t.Fatalf("integration lost ordinary task %+v", k)
		}
	}
	for _, setup := range []string{"dual.local-read.stage-off", "dual.shared-remote.fill-on-write", "dual.local-writeback.default-suffix"} {
		for _, id := range []string{"data.sparse_seek_write", "data.disjoint_pwrite", "meta.readdir_mutation"} {
			if !members["integration"][task{setup, id}] {
				t.Fatalf("integration lost %s@%s", id, setup)
			}
		}
	}
	if _, err := loadFormalSuite(path, "cache-cross-client-regular-all"); err == nil {
		t.Fatal("accepted retired cache suite")
	}
	if cfg, err := loadFormalSuite("../../configs/suites/consistency/multi-reader.yaml", "multi-reader"); err != nil || len(cfg.Groups) != 1 {
		t.Fatalf("three-client suite: %v", err)
	}
}
