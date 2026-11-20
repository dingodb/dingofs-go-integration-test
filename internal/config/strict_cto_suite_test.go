package config

import (
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestFormerCTOSuiteUsesFinalConsistencyContract(t *testing.T) {
	cfg, err := loadFormalSuite(filepath.Join("..", "..", "configs", "suites", "managed/strict-close-to-open.yaml"), "strict-cto-all")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 4 || len(cfg.Required) != 4 {
		t.Fatalf("strict CTO cache-mode coverage incomplete: %+v", cfg)
	}
	for _, group := range cfg.Groups {
		if group.ConsistencyContract != "final-consistency" || group.ConsistencyWindow != 10*time.Second || !slices.Equal(group.Cases, []string{"data.close_to_open_visibility", "data.close_to_open_overwrite_visibility", "data.close_to_open_shrink_visibility", "data.close_to_open_extend_visibility", "data.close_to_open_append_visibility", "data.close_to_open_chunk_visibility"}) || !slices.Equal(cfg.Required[group.ID], group.Cases) {
			t.Fatalf("final consistency contract incorrect: %+v", group)
		}
	}
}
