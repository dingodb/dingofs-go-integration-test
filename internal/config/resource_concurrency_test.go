package config

import (
	"path/filepath"
	"testing"
)

func TestResourceConcurrencyPilotsUseExistingIndependentResources(t *testing.T) {
	root := filepath.Join("..", "runner", "testdata", "resource-concurrency")
	for _, name := range []string{"clients", "cache"} {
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
			if name == "clients" {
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
			} else {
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
