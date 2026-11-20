package config

import (
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestFortyVisibilityRunsCasesOncePerEffectiveClientConfiguration(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "suites", "managed/cross-client-consistency.yaml")
	wantCases := []string{
		"meta.rename_recreate_old_visibility",
		"meta.batch_namespace_visibility",
		"meta.directory_tree_rename_visibility",
		"data.append_visibility",
		"data.truncate_append_visibility",
	}
	for _, tc := range []struct {
		group, writerProfile, readerProfile string
		writerPort, readerPort              int
	}{
		{"writer-reader-baseline", "cache-mode-no-cache", "cache-mode-no-cache", 0, 0},
	} {
		t.Run(tc.group, func(t *testing.T) {
			cfg, err := loadFormalGroup(path, tc.group)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Groups) != 1 {
				t.Fatalf("want one client lifecycle for five cases, got %d", len(cfg.Groups))
			}
			group := cfg.Groups[0]
			for _, id := range wantCases {
				if !slices.Contains(group.Cases, id) || !slices.Contains(cfg.Required[group.ID], id) {
					t.Fatalf("visibility case %s missing: cases=%v required=%v", id, group.Cases, cfg.Required[group.ID])
				}
			}
			if len(group.Clients) != 2 || group.Clients[0].Profile != tc.readerProfile || group.Clients[1].Profile != tc.writerProfile || group.Clients[0].DummyServerPort != tc.readerPort || group.Clients[1].DummyServerPort != tc.writerPort {
				t.Fatalf("effective client configuration changed: %+v", group.Clients)
			}
			if cfg.Timeout != 120*time.Minute {
				t.Fatalf("cross-client matrix run timeout = %s, want 120m", cfg.Timeout)
			}
		})
	}
}
