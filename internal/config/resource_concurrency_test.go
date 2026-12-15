package config

import (
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestResourceConcurrencyPilotsUseExistingIndependentResources(t *testing.T) {
	root := filepath.Join("..", "runner", "testdata", "resource-concurrency")
	for _, name := range []string{"clients", "data-metadata", "cache"} {
		t.Run(name, func(t *testing.T) {
			cfg, err := LoadSelectionEnvironmentFile(filepath.Join(root, name+".yaml"), "", "pilot", filepath.Join(root, "environment.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Groups) != 2 || cfg.GroupJobs != 2 || cfg.Jobs != 1 {
				t.Fatalf("unexpected pilot capacity: %+v", cfg)
			}
			a, b := cfg.Groups[0], cfg.Groups[1]
			if a.Mode != "managed" || b.Mode != "managed" {
				t.Fatal("environment default not inherited")
			}
			switch name {
			case "clients":
				if len(a.Clients) != 1 || len(b.Clients) != 1 || a.Clients[0].ID != "client1" || b.Clients[0].ID != "client1" || len(a.Clients[0].PortRange) != 2 || len(b.Clients[0].PortRange) != 2 {
					t.Fatal("client groups must instantiate the canonical template with allocated ports")
				}
				for _, g := range cfg.Groups {
					for _, p := range g.Profiles {
						if p.CacheGroup != "" {
							t.Fatal("client pilot must not silently share a cache service")
						}
					}
				}
			case "data-metadata":
				want := map[string][]string{
					"pilot--data":     {"data.append_visibility", "data.overwrite_visibility", "data.truncate_visibility"},
					"pilot--metadata": {"meta.single_dir_create_visibility", "meta.rename_visibility", "meta.rename_recreate_old_visibility"},
				}
				for _, g := range cfg.Groups {
					if len(g.Clients) != 2 || g.ConsistencyWindow != 10*time.Second || g.ConsistencyContract != "final-consistency" ||
						!slices.Equal(g.Cases, want[g.ID]) || len(g.Cases) == 0 {
						t.Fatalf("unexpected visibility group %s: %v", g.ID, g.Cases)
					}
					delete(want, g.ID)
				}
			case "cache":
				if len(a.Clients)+len(b.Clients) != 0 {
					t.Fatal("pure cache pilot mounted clients")
				}
				x, y := a.CacheResources["subject"], b.CacheResources["subject"]
				if x.Pool.Name == y.Pool.Name || x.Pool.Nodes[0].ID == y.Pool.Nodes[0].ID || x.Pool.Nodes[0].ListenPort == y.Pool.Nodes[0].ListenPort || x.Pool.Nodes[0].WorkRoot == y.Pool.Nodes[0].WorkRoot {
					t.Fatal("cache pools overlap")
				}
				if x.Request.Scope != "case" || y.Request.Scope != "case" {
					t.Fatal("cache case session isolation changed")
				}
			}
		})
	}
}
