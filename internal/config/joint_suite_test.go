package config

import (
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"maps"
	"strings"
	"testing"
)

func TestJointNormalRejectsUnownedOrUnreadyCache(t *testing.T) {
	cfg, err := LoadSelectionEnvironmentFile("../../configs/suites/managed/distributed-cache/integration.yaml", "integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read", "", "../../configs/environments/40-dingostore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	tc, _ := cases.Lookup("cache.joint_remote_fill_write_read")
	for _, kind := range []string{"attached", "borrowed", "case-scope", "not-online", "wrong-profile"} {
		t.Run(kind, func(t *testing.T) {
			g := cfg.Groups[0]
			g.CacheResources = maps.Clone(g.CacheResources)
			g.Profiles = maps.Clone(g.Profiles)
			if kind == "attached" {
				g.Mode = "attached"
			}
			for name, r := range g.CacheResources {
				switch kind {
				case "borrowed":
					r.Request.Mode = "borrowed"
				case "case-scope":
					r.Request.Scope = "case"
				case "not-online":
					r.Request.InitialOnline = nil
				}
				g.CacheResources[name] = r
			}
			if kind == "wrong-profile" {
				g.Profiles[g.Clients[0].Profile] = environment.ProfileSpec{CacheStore: "disk"}
			}
			if err := validateCacheCase(tc, g); err == nil {
				t.Fatal("invalid joint configuration accepted")
			}
		})
	}
}

func TestJointNormalTenSelected(t *testing.T) {
	cfg, err := LoadSelectionEnvironmentFile("../../configs/suites/managed/distributed-cache/integration.yaml", "", "integration", "../../configs/environments/40-dingostore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 10 {
		t.Fatalf("groups=%d", len(cfg.Groups))
	}
	seen := map[string]bool{}
	for _, g := range cfg.Groups {
		if len(g.Cases) != 1 || !strings.HasPrefix(g.Cases[0], "cache.joint_remote_") || seen[g.Cases[0]] {
			t.Fatalf("wrong selection: %+v", g)
		}
		seen[g.Cases[0]] = true
		c, _ := cases.Lookup(g.Cases[0])
		if missing := applicability.Missing(c, g); len(missing) != 0 {
			t.Fatalf("%s missing %v", c.ID, missing)
		}
	}
}
