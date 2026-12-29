package config

import (
	"testing"

	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cases"
)

func TestCacheDataExpiryIsolation(t *testing.T) {
	cfg, err := LoadSelectionEnvironmentFile("../../configs/suites/cache/expiry.yaml", "", "cache-data-expiry", "../../configs/environments/40-dingofs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 2 {
		t.Fatalf("groups=%d", len(cfg.Groups))
	}
	for _, g := range cfg.Groups {
		if g.Mode != "managed" || len(g.Cases) != 1 || len(g.Clients) != 1 {
			t.Fatalf("invalid managed group %s", g.ID)
		}
		tc, _ := cases.Lookup(g.Cases[0])
		if len(applicability.Missing(tc, g)) > 0 {
			t.Fatal("missing capabilities", tc.ID)
		}
		switch tc.ID {
		case "cache.local_expire_refill":
			if len(g.CacheResources) != 0 || applicability.CacheReadProfileMismatch(tc.Execution, g) != "" {
				t.Fatal("local case requires a dedicated cache")
			}
			g.Clients[0].PortRange = nil
			g.Clients[0].DummyServerPort = 0
			if applicability.CacheReadProfileMismatch(tc.Execution, g) == "" {
				t.Fatal("missing managed API accepted")
			}
		case "cache.joint_remote_expire_refill":
			if err := validateCacheCase(tc, g); err != nil {
				t.Fatal(err)
			}
			for key, r := range g.CacheResources {
				r.Request.Mode = "borrowed"
				g.CacheResources[key] = r
				if validateCacheCase(tc, g) == nil {
					t.Fatal("borrowed group accepted")
				}
				r.Request.Mode = "isolated"
				r.Request.Members = []string{"member1", "member2"}
				g.CacheResources[key] = r
				if validateCacheCase(tc, g) == nil {
					t.Fatal("additional member accepted")
				}
			}
		default:
			t.Fatal("unexpected case", tc.ID)
		}
	}
}
