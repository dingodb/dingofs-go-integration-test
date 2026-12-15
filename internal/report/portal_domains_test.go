package report_test

import (
	"slices"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
)

func TestPortalDomainsCoverCatalogOnce(t *testing.T) {
	var history report.History
	domains := history.Portal().Domains
	examples := []struct{ name, id string }{
		{"文件操作与工具", "fs.smoke"},
		{"跨客户端一致性", "meta.directory_tree_rename_visibility"},
		{"缓存读写", "data.chunk_cache_matrix"},
		{"持久性与恢复", "cache.member_outage_read"},
		{"缓存节点管理", "cache_node.member_list"},
		{"文件系统管理", "mount_subdir.remount_persistence"},
	}
	if len(domains) != len(examples) {
		t.Fatalf("unexpected domain count: %d", len(domains))
	}
	assigned := map[string]string{}
	for i, domain := range domains {
		want := examples[i]
		if domain.Name != want.name || !slices.Contains(domain.Cases, want.id) {
			t.Errorf("expected domain %d to be %q with case %s", i, want.name, want.id)
		}
		for _, id := range domain.Cases {
			if other, exists := assigned[id]; exists {
				t.Errorf("%s assigned to both %q and %q", id, other, domain.Name)
			}
			assigned[id] = domain.Name
		}
	}
	for _, c := range cases.Catalog() {
		if _, ok := assigned[c.ID]; !ok {
			t.Errorf("missing portal domain for %s", c.ID)
		}
		delete(assigned, c.ID)
	}
	for id := range assigned {
		t.Errorf("unknown case in portal domain: %s", id)
	}
}
