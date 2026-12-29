package config

import (
	"testing"

	"dingofs-test/internal/drivers/dingofs"
)

func TestPublicationReadsProfiles(t *testing.T) {
	cfg, err := loadFormalSuite("../../configs/suites/consistency/publication-reads.yaml", "publication-reads")
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{
		"cache_store": "disk", "enable_cache": "true", "enable_stage": "true", "cache_group": "", "fill_group_cache": "false",
		"vfs_data_writeback": "true", "vfs_data_writeback_suffix": "", "fuse_enable_direct_io": "false",
		"fuse_enable_keep_cache": "false", "fuse_attr_cache_timeout_s": "0", "fuse_entry_cache_timeout_s": "0",
		"fuse_enable_readdir_cache": "false", "vfs_prefetch_blocks": "0",
	}
	var count, clients int
	for _, g := range cfg.Groups {
		count += len(g.Cases)
		for _, client := range g.Clients {
			flags := dingofs.ProfileFlags(g.Profiles[client.Profile])
			if len(g.Cases) != 1 || g.Cases[0] != "data.writeback_close_history" {
				if _, ok := flags["vfs_prefetch_blocks"]; ok {
					t.Errorf("unrequested prefetch override for %s", g.ID)
				}
				continue
			}
			clients++
			for key, want := range expected {
				if got, ok := flags[key]; !ok || got != want {
					t.Errorf("%s %s %s=%q, want explicit %q", g.ID, client.Role, key, got, want)
				}
			}
		}
	}
	if clients != 3 || count != 6 {
		t.Fatalf("selected %d combinations and %d history clients", count, clients)
	}
}
