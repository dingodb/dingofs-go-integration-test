package config

import "testing"

func TestConsistencySuiteBoundary(t *testing.T) {
	base := "../../configs/suites/managed/"
	env := "../../configs/environments/40-dingostore.yaml"
	for _, name := range []string{"writer-reader-p2-local-read", "writer-reader-p2-remote-shared", "writer-reader-p2-writeback", "writer-reader-local-read-on", "writer-reader-remote-reader", "writer-reader-remote-shared", "writer-reader-writeback", "writer-reader-writeback-restart-recovery", "writer-reader-writeback-remote-persistence"} {
		if _, err := LoadSelectionEnvironmentFile(base+"cross-client-consistency.yaml", name, "", env); err == nil {
			t.Fatalf("cache group still defined in cross-client file: %s", name)
		}
		if _, err := LoadSelectionEnvironmentFile(base+"cache-consistency.yaml", name, "", env); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := LoadRunFile("../../configs/runs/regular.yaml", env)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, src := range cfg.GroupSources {
		seen[src.Group] = true
	}
	for _, name := range []string{"writer-reader-baseline", "writer-reader-local-read-on", "writer-reader-remote-reader", "writer-reader-remote-shared", "writer-reader-writeback", "writer-reader-vfs-dentry-off", "writer-reader-vfs-inode-off", "writer-reader-fuse-off"} {
		if !seen[name] {
			t.Errorf("regular run lost %s", name)
		}
	}
}
