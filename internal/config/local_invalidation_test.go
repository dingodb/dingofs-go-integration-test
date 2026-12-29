package config

import (
	"slices"
	"testing"

	"dingofs-test/internal/cases"
)

func TestLocalHotRegularSelection(t *testing.T) {
	const batch = "cache-local-invalidation--single.local-read.stage-on"
	want := []string{"cache.local_hot_overwrite", "cache.local_hot_append", "cache.local_hot_truncate", "cache.local_hot_unlink_recreate", "cache.local_hot_rename_recreate"}
	suite, err := loadFormalGroup("../../configs/suites/cache/local-invalidation.yaml", batch)
	if err != nil {
		t.Fatal(err)
	}
	if len(suite.Groups) != 1 || !slices.Equal(suite.Groups[0].Cases, want) || !slices.Equal(suite.Required[batch], want) {
		t.Fatalf("unexpected local read selection: %v", suite.Required[batch])
	}
	run, err := LoadRunFile("../../configs/runs/regular.yaml", "../../configs/environments/40-dingofs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var selected []string
	for _, g := range run.Groups {
		for _, id := range g.Cases {
			if !cases.IsLocalHotCase(id) {
				continue
			}
			selected = append(selected, id)
			if len(g.Clients) != 1 || g.Clients[0].Role != "client1" || g.Mode != "managed" {
				t.Fatalf("invalid hot cache topology: %s", g.ID)
			}
			p := g.Profiles[g.Clients[0].Profile]
			if p.CacheStore != "disk" || !p.EnableCache || !p.EnableStage || p.CacheGroup != "" || p.Writeback || p.FillGroupCache == nil || *p.FillGroupCache {
				t.Fatalf("unexpected local hot profile: %+v", p)
			}
		}
	}
	slices.Sort(want)
	slices.Sort(selected)
	if !slices.Equal(selected, want) {
		t.Fatalf("regular local hot cases: %v", selected)
	}
}
