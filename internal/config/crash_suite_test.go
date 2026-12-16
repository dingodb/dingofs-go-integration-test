package config

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestCrashRecoverySuiteFourIsolatedModes(t *testing.T) {
	cfg, e := loadFormalSuite(filepath.Join("..", "..", "configs", "suites", "managed/client/recovery.yaml"), "fault")
	if e != nil {
		t.Fatal(e)
	}
	if len(cfg.Groups) != 5 {
		t.Fatalf("groups=%d", len(cfg.Groups))
	}
	seenProfiles := map[string]bool{}
	for _, g := range cfg.Groups {
		if slices.Equal(g.Cases, []string{"data.fdatasync_open_crash_recovery"}) {
			if cfg.GroupSources[g.ID].EnvironmentProfile != "dual.no-cache.stage-off" {
				t.Fatal("fdatasync requires stage-off")
			}
			continue
		}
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
	for _, p := range []string{"no-cache", "local-read-cache-stage-off", "shared-remote-fill-on-write", "local-writeback-default-suffix"} {
		if !seenProfiles[p] {
			t.Fatalf("mode missing: %s", p)
		}
	}
}
