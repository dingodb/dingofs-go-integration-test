package report_test

import (
	"slices"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
	"dingofs-test/internal/testscope"
)

func TestPortalDomainsCoverCatalogOnce(t *testing.T) {
	var history report.History
	domains := history.Portal().Domains
	examples := []struct {
		name, id, module string
	}{
		{"文件系统接口与元数据", "meta.directory_tree_rename_visibility", "namespace"},
		{"数据读写与一致性", "fs.smoke", "io"},
		{"缓存系统", "cache.member_outage_read", "cache-member"},
		{"文件系统管理", "quota.fs_capacity_boundary", "quota-stat"},
		{"应用兼容", "metadata.tar_backup_restore", "tools"},
	}
	if len(domains) != len(examples) {
		t.Fatalf("unexpected domain count: %d", len(domains))
	}
	assigned := map[string]string{}
	for i, domain := range domains {
		want := examples[i]
		if domain.Name != want.name || len(domain.Cases) != len(domain.Modules) || domain.Modules[want.id] != want.module || !slices.Contains(domain.Cases, want.id) {
			t.Errorf("expected domain %d to be %q with case %s", i, want.name, want.id)
		}
		for _, id := range domain.Cases {
			// Check every assignment against the registry as the catalog grows.
			name, module := testscope.Ownership(id)
			if domain.Name != name || domain.Modules[id] != module || module == "" {
				t.Errorf("%s belongs to %s/%s, got %s/%s", id, name, module, domain.Name, domain.Modules[id])
			}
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
