package config

import (
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/drivers/dingofs"
)

func TestStrictCTOMatrix(t *testing.T) {
	const path = "../../configs/suites/consistency/cto-matrix.yaml"
	matrix, err := loadFormalSuite(path, "cto-matrix")
	if err != nil {
		t.Fatal(err)
	}
	if len(matrix.Groups) != 4 {
		t.Fatalf("groups = %d", len(matrix.Groups))
	}
	cross, err := loadFormalSuite("../../configs/suites/consistency/close-to-open.yaml", "close-to-open")
	if err != nil {
		t.Fatal(err)
	}
	ids := cross.Groups[0].Cases
	if len(ids) != 7 {
		t.Fatal(ids)
	}
	expected := map[string]string{
		"fuse_enable_direct_io": "true", "fuse_enable_keep_cache": "false",
		"fuse_attr_cache_timeout_s": "0", "fuse_entry_cache_timeout_s": "0",
		"vfs_meta_inode_attr_ttl_s": "0", "vfs_meta_dentry_cache_ttl_s": "0",
		"vfs_meta_chunk_fresh_time_s": "0", "vfs_meta_warmup_small_file_enable": "false",
	}
	seen := map[string]bool{}
	for _, g := range matrix.Groups {
		if seen[g.ID] || !slices.Equal(g.Cases, ids) {
			t.Fatalf("unexpected case set %s %v", g.ID, g.Cases)
		}
		seen[g.ID] = true
		single := strings.Contains(g.ID, "--single.")
		want := 2
		if single {
			want = 1
		}
		if len(g.Clients) != want || g.SameClientCTO != single {
			t.Fatalf("%s: invalid physical clients", g.ID)
		}
		for _, c := range g.Clients {
			p := g.Profiles[c.Profile]
			flags := dingofs.ProfileFlags(p)
			direct := strings.HasSuffix(g.ID, ".direct")
			if p.EnableCache == direct || p.Writeback {
				t.Fatalf("%s: unexpected cache settings", g.ID)
			}
			for key, val := range expected {
				v, ok := flags[key]
				if direct != ok || direct && val != v {
					t.Fatalf("%s %s %s=%q", g.ID, c.Role, key, v)
				}
			}
		}
		for _, id := range ids {
			c, ok := g.LookupCase(id)
			if !ok || c.Execution.Validate() != nil || c.Execution.Contract() != cases.CloseToOpen || c.PublicationWindow() != 0 || len(applicability.Missing(c, g)) != 0 || len(c.Execution.RequiredRoles()) != want || c.Execution.Clients.IndependentMounts == single {
				t.Fatalf("%s %s: %+v", g.ID, id, c.Execution)
			}
			if single {
				g.SameClientCTO = false
				original, _ := g.LookupCase(id)
				if !slices.Contains(applicability.Missing(original, g), "role.client2") {
					t.Fatalf("missing reader accepted for %s", id)
				}
				g.SameClientCTO = true
			}
		}
	}
	base, err := loadFormalSuite(path, "cto-baseline")
	if err != nil {
		t.Fatal(err)
	}
	if len(base.Groups) != 1 || !slices.Equal(base.Groups[0].Cases, append(slices.Clone(ids), "data.truncate_open_fd_visibility", "data.write_during_read_consistency")) || len(base.Groups[0].Clients) != 2 {
		t.Fatal("baseline must include both FD controls")
	}
	for _, id := range base.Groups[0].Cases[7:] {
		c, _ := base.Groups[0].LookupCase(id)
		if _, e := c.BindSameMountCTO(); e == nil {
			t.Fatalf("single-client binding accepted for %s", id)
		}
	}
}

func TestCacheExpirySuiteIsSeparate(t *testing.T) {
	cfg, err := loadFormalSuite("../../configs/suites/consistency/cache-expiry.yaml", "cache-expiry")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"metadata.ctime_cross_client": cases.InodeTTLFlag, "meta.rename_visibility": cases.DentryTTLFlag, "data.chunk_cache_matrix": cases.ChunkTTLFlag}
	for _, g := range cfg.Groups {
		for _, id := range g.Cases {
			c, ok := g.LookupCase(id)
			if !ok || g.SameClientCTO || c.Execution.Contract() != cases.CacheExpiry || !slices.Contains(cases.CacheFlags(id), want[id]) || len(g.Clients) != len(c.Execution.RequiredRoles()) {
				t.Fatalf("wrong expiry binding %s %s", g.ID, id)
			}
			delete(want, id)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing expiry cases: %v", want)
	}
}
