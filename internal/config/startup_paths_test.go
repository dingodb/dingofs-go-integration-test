package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartupPathsFromInventory(t *testing.T) {
	const suite = "../../configs/suites/cache/startup-compatibility.yaml"
	for _, tt := range []struct{ inventory, path string }{
		{shared16, "/home/sunjj/pkg/dingofs_main/dingo"},
		{shared40, "/home/dingofs/pkg/dingo"},
	} {
		cfg, err := LoadSelectionEnvironmentFile(suite, "", "startup-compatibility", tt.inventory)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Groups) == 0 {
			t.Fatal("no groups")
		}
		for _, g := range cfg.Groups {
			if len(g.Clients) != 1 || g.Clients[0].Startup.CLI != tt.path {
				t.Fatalf("%s client must use %s", g.ID, tt.path)
			}
			nodes := g.CacheResources["subject"].Pool.Nodes
			if len(nodes) == 0 || nodes[0].Startup.CLI != tt.path {
				t.Fatalf("%s cache must use %s", g.ID, tt.path)
			}
		}
	}
}

func TestWorkerInheritsHostDingo(t *testing.T) {
	raw := editInventory(t, shared40, map[string]any{"hosts.node40.dingo_binary": "/opt/worker/bin/dingo"})
	path := writeEnvFile(t, t.TempDir(), "paths.yaml", string(raw))
	f, _, err := readEnvironment(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = validateInventory(f); err != nil {
		t.Fatal(err)
	}
	if f.Environment.Workers["node40"].DingoBinary != "/opt/worker/bin/dingo" || f.Environment.dingoForHost("node41") != "/home/dingofs/pkg/dingo" {
		t.Fatal("worker or default path lost")
	}
}

func TestInitDiscoversDingoOnce(t *testing.T) {
	dir := t.TempDir()
	cli := filepath.Join(dir, "dingo")
	if err := os.WriteFile(cli, []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	raw, err := InventoryTemplate("demo", "managed")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	path := writeEnvFile(t, t.TempDir(), "init.yaml", string(raw))
	f, _, err := readEnvironment(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Environment.DingoBinary != cli {
		t.Fatalf("got %q", f.Environment.DingoBinary)
	}
}
