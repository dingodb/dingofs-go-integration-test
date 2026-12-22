package config

import (
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestFormerCTOSuiteUsesFinalConsistencyContract(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "suites", "consistency/close-to-open.yaml")
	if _, err := loadFormalSuite(path, "strict-cto-all"); err == nil {
		t.Fatal("retired suite name accepted")
	}
	cfg, err := loadFormalSuite(path, "close-to-open")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 5 || len(cfg.Required) != 5 {
		t.Fatalf("strict CTO cache-mode coverage incomplete: %+v", cfg)
	}
	for _, group := range cfg.Groups {
		if group.ConsistencyContract != "final-consistency" || group.ConsistencyWindow != 10*time.Second || !slices.Equal(group.Cases, []string{"data.close_to_open_visibility", "data.close_to_open_overwrite_visibility", "data.close_to_open_shrink_visibility", "data.close_to_open_extend_visibility", "data.close_to_open_append_visibility", "data.close_to_open_chunk_visibility", "data.overwrite_reopen_visibility"}) || !slices.Equal(cfg.Required[group.ID], group.Cases) {
			t.Fatalf("final consistency contract incorrect: %+v", group)
		}
	}
}

func TestReopenAcrossFiveCacheModes(t *testing.T) {
	cfg, err := loadFormalSuite("../../configs/suites/consistency/close-to-open.yaml", "close-to-open")
	if err != nil {
		t.Fatal(err)
	}
	var profiles []string
	for _, g := range cfg.Groups {
		if g.ConsistencyContract != "final-consistency" || g.ConsistencyWindow != 10*time.Second || !slices.Contains(g.Cases, "data.overwrite_reopen_visibility") || len(g.Clients) != 2 {
			t.Fatalf("unexpected reopen task %s", g.ID)
		}
		profiles = append(profiles, cfg.GroupSources[g.ID].EnvironmentProfile)
	}
	if !slices.Equal(profiles, []string{"dual.no-cache.stage-on", "dual.local-read.stage-off", "dual.shared-remote.fill-on-write", "dual.local-writeback.default-suffix", "dual.layered-cache"}) {
		t.Fatalf("reopen profiles: %v", profiles)
	}
}
