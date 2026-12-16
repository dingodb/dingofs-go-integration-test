package config

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMetadataSingleChangesOnlyReaderFlag(t *testing.T) {
	cfg, err := loadFormalSuite("../../configs/suites/managed/client/consistency.yaml", "metadata-single")
	if err != nil {
		t.Fatal(err)
	}
	flags := []string{"", "DentryCacheTTLS", "InodeAttrTTLS", "AttrCacheTimeoutS", "EntryCacheTimeoutS", "ReaddirCache"}
	if len(cfg.Groups) != len(flags) {
		t.Fatal(len(cfg.Groups))
	}
	var baseline environment.ProfileSpec
	for i, g := range cfg.Groups {
		if len(g.Clients) != 2 || g.Clients[0].Role != "client1" || g.Clients[1].Role != "client2" || g.Clients[0].Profile != "local-writeback-default-suffix" || g.ConsistencyWindow != 10*time.Second || g.ConsistencyContract != "final-consistency" || !slices.Equal(g.Cases, []string{"meta.remote_metadata_matrix", "meta.negative_dentry_create_publish", "meta.negative_dentry_rename_publish"}) {
			t.Fatalf("unexpected comparison %s", g.ID)
		}
		reader := g.Profiles[g.Clients[1].Profile]
		if i == 0 {
			baseline = g.Profiles[g.Clients[0].Profile]
		} else {
			v := reflect.ValueOf(&reader).Elem().FieldByName(flags[i])
			if v.IsNil() || !v.Elem().IsZero() {
				t.Fatalf("%s did not turn off %s", g.ID, flags[i])
			}
			v.SetZero()
		}
		if !reflect.DeepEqual(reader, baseline) || !reflect.DeepEqual(g.Profiles[g.Clients[0].Profile], baseline) {
			t.Fatalf("unexpected data or metadata change %s", g.ID)
		}
	}
}
func TestProfileCoverageUsesBoundRolesAndRealLibraries(t *testing.T) {
	matrix, err := newProfileCoverage("../..")
	if err != nil {
		t.Fatal(err)
	}
	g := groupDocument{Clients: map[string]clientDocument{"client1": {Profile: "local-and-remote-cache"}, "client2": {Profile: "no-cache"}}}
	if err = matrix.record(g, []string{"cache.layered_read"}, "file", "suite", "s"); err != nil {
		t.Fatal(err)
	}
	if !matrix.uses["local-and-remote-cache"]["cache.layered_read"] || len(matrix.uses["no-cache"]) != 0 {
		t.Fatal("unbound client credited")
	}
	md, err := RenderSuiteCoverageMarkdown("../..")
	if err != nil {
		t.Fatal(err)
	}
	_, tail, found := strings.Cut(string(md), "### 远程缓存组合\n")
	table, details, ok := strings.Cut(tail, "### 各预设适用的 Case\n")
	if !found || !ok || strings.Count(table, "(#preset-") != 14 || strings.Count(table, " — |") != 10 {
		t.Fatal("expected 14 defined remote settings and explicit gaps")
	}
	details, _, _ = strings.Cut(details, "\n## Group 明细")
	for id := range matrix.profiles {
		if strings.Count(details, "id=\"preset-"+id+"\"") != 1 {
			t.Error("missing or duplicate preset", id)
		}
	}
	for _, id := range []string{"cache.layered_read", "cache.joint_remote_node_read", "cache.joint_remote_writeback_pending_restart", "cache.joint_remote_writeback_flushed_restart"} {
		if !strings.Contains(details, id) {
			t.Error("missing case", id)
		}
	}
}
func TestWritebackFaultSuiteIsolation(t *testing.T) {
	cfg, err := loadFormalSuite("../../configs/suites/managed/distributed-cache/integration.yaml", "writeback-recovery")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 2 || cfg.Groups[0].ID == cfg.Groups[1].ID {
		t.Fatal("fault sessions must be independent")
	}
	for _, g := range cfg.Groups {
		if len(g.Cases) != 1 || len(g.Clients) != 1 || g.Clients[0].Profile != "remote-writeback" || g.CacheResources["subject"].Request.Mode != "isolated" {
			t.Fatal("unexpected fault session", g.ID)
		}
		tc, ok := cases.Lookup(g.Cases[0])
		if !ok || !tc.Execution.ProcessFault() || !slices.Contains(tc.Execution.Capabilities, "client.remount") {
			t.Fatal("missing lifecycle requirements", g.ID)
		}
	}
}
