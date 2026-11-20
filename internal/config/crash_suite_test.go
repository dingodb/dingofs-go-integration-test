package config

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestCrashRecoverySuiteFourIsolatedModes(t *testing.T) {
	cfg, e := loadFormalSuite(filepath.Join("..", "..", "configs", "suites", "managed/crash-boundaries.yaml"), "crash-recovery-all")
	if e != nil {
		t.Fatal(e)
	}
	if len(cfg.Groups) != 4 {
		t.Fatalf("groups=%d", len(cfg.Groups))
	}
	seenProfiles := map[string]bool{}
	for _, g := range cfg.Groups {
		if g.Mode != "managed" || g.ConsistencyContract != "final-consistency" || !slices.Equal(g.Cases, []string{"data.fsync_crash_recovery"}) || len(g.Clients) != 2 {
			t.Fatalf("unsafe group: %+v", g)
		}

		for _, c := range g.Clients {
			if c.DummyServerPort != 0 || len(c.PortRange) != 2 || c.PortRange[0] != 12000 || c.PortRange[1] != 12100 {
				t.Fatal("expected runtime port allocation")
			}

		}
		seenProfiles[g.Clients[0].Profile] = true
	}
	for _, p := range []string{"cache-mode-no-cache", "cache-mode-local-disk-cache-on-stage-off-cto", "cache-mode-remote-only-fill-true-cto", "cache-mode-local-disk-cache-writeback-default-suffix"} {
		if !seenProfiles[p] {
			t.Fatalf("mode missing: %s", p)
		}
	}
}
