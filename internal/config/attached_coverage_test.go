package config

import (
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cases"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

func TestAttached16SelectsRunnableCasesForItsDeclaredContracts(t *testing.T) {
	const path = "../../configs/suites/attached/16-tikv.yaml"
	wantGroups := []string{
		"local-basic",
		"local-filesystem-features",
		"cross-node-visibility",
		"cross-node-file-operations",
		"cross-node-filesystem-semantics",
		"cross-node-metadata",
		"cross-node-inode-metadata",
		"cross-node-xattr",
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Groups map[string]struct {
			Cases []string `yaml:"cases"`
		} `yaml:"groups"`
		Suites map[string]struct {
			Groups []string `yaml:"groups"`
		} `yaml:"suites"`
	}
	if err = yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if got := append([]string{"local-basic", "local-filesystem-features"}, doc.Suites["tikv-cross-node"].Groups...); !reflect.DeepEqual(got, wantGroups) {
		t.Fatalf("tikv-attached-all groups = %v, want %v", got, wantGroups)
	}

	selected := map[string]string{}
	for _, groupName := range wantGroups {
		groupDoc, ok := doc.Groups[groupName]
		if !ok {
			t.Errorf("suite references missing group %s", groupName)
			continue
		}
		cfg, loadErr := loadFormalGroup(path, groupName)
		if loadErr != nil {
			t.Errorf("load group %s: %v", groupName, loadErr)
			continue
		}
		group := cfg.Groups[0]
		for _, id := range groupDoc.Cases {
			testCase, ok := cases.Lookup(id)
			if !ok {
				t.Errorf("unknown case %s", id)
				continue
			}
			if missing := applicability.Missing(testCase, group); len(missing) != 0 {
				t.Errorf("%s/%s is not runnable: %v", groupName, id, missing)
			}
			selected[id] = groupName
		}
	}

	local, err := loadFormalGroup(path, "local-basic")
	if err != nil {
		t.Fatal(err)
	}
	pair, err := loadFormalGroup(path, "cross-node-visibility")
	if err != nil {
		t.Fatal(err)
	}
	clients := pair.Groups[0].Clients
	if local.Groups[0].ExpectedMountSource != "DingoFS:dingofs-main-auto" || pair.Groups[0].ExpectedMountSource != "DingoFS:dingofs-main-auto" {
		t.Fatal("local and cross-node attached groups must validate the user-selected filesystem")
	}
	if len(clients) != 2 || clients[0].ID != "client1" || clients[0].HostName != "node16" || clients[0].Host != "sunjj@10.220.32.16" || clients[1].ID != "client2" || clients[1].HostName != "node17" || clients[1].Host != "sunjj@10.220.32.17" {
		t.Fatalf("attached pair must use user-selected node16/node17 endpoints: %+v", clients)
	}
	if len(selected) == 0 {
		t.Fatal("Attached suites select no runnable cases")
	}
	// Attached suites are a validated selection, not every capability-compatible
	// case. Newly migrated former CTO cases are eligible but not yet live-validated.

}

func TestAttached16LargeMetadataGroupHasCleanupBudget(t *testing.T) {
	cfg, err := loadFormalGroup("../../configs/suites/attached/16-tikv.yaml", "cross-node-metadata")
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Groups[0].Lifecycle.CleanupTimeout; got < 5*time.Minute {
		t.Fatalf("cross-node-metadata cleanup timeout = %s, want at least 5m", got)
	}
}

func TestAttached16KeepsFocusedSuites(t *testing.T) {
	const path = "../../configs/suites/attached/16-tikv.yaml"
	for name, want := range map[string][]string{
		"cross-node-inode-xattr":     {"cross-node-inode-metadata", "cross-node-xattr"},
		"tikv-local":                 {"local-basic", "local-filesystem-features"},
		"tikv-cross-node":            {"cross-node-visibility", "cross-node-file-operations", "cross-node-filesystem-semantics", "cross-node-metadata", "cross-node-inode-metadata", "cross-node-xattr"},
		"cross-node-file-operations": {"cross-node-file-operations", "cross-node-filesystem-semantics"},
	} {
		cfg, err := loadFormalSuite(path, name)
		if err != nil {
			t.Errorf("load suite %s: %v", name, err)
			continue
		}
		var got []string
		for _, group := range cfg.Groups {
			got = append(got, group.ID)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("suite %s groups = %v, want %v", name, got, want)
		}
	}
}

func TestAttached16CrossNodeSuiteUsesFinalTenSecondBoundary(t *testing.T) {
	const path = "../../configs/suites/attached/16-tikv.yaml"
	cfg, err := loadFormalSuite(path, "tikv-cross-node")
	if err != nil {
		t.Fatal(err)
	}
	for _, group := range cfg.Groups {
		if group.ConsistencyContract != "final-consistency" || group.ConsistencyWindow != 10*time.Second {
			t.Errorf("group %s contract/window = %s/%s", group.ID, group.ConsistencyContract, group.ConsistencyWindow)
		}
		for _, id := range group.Cases {
			testCase, ok := cases.Lookup(id)
			if !ok || !slices.Contains(testCase.Execution.ConsistencyContracts, "final-consistency") {
				t.Errorf("Attached group %s selects non-bounded case %s", group.ID, id)
			}

		}
	}
	managed, err := loadFormalSuite("../../configs/suites/managed/strict-close-to-open.yaml", "strict-cto-all")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, group := range managed.Groups {
		found = found || slices.Contains(group.Cases, "data.close_to_open_overwrite_visibility")
	}
	if !found {
		t.Fatal("Managed strict suite lost data.close_to_open_overwrite_visibility")
	}
}

func TestAttached16RemoteCacheObservationSuite(t *testing.T) {
	cfg, err := LoadSelectionEnvironmentFile(
		"../../configs/experiments/16-tikv-remote-cache-observation.yaml", "", "remote-cache-observation",
		"../../configs/environments/16-tikv.yaml",
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 2 {
		t.Fatalf("got %d groups", len(cfg.Groups))
	}
	for _, group := range cfg.Groups {
		if len(group.Cases) != 1 || len(group.CacheMetricsServers) != 2 {
			t.Fatalf("unexpected cases or server endpoints for %s", group.ID)
		}
		testCase, ok := cases.Lookup(group.Cases[0])
		if !ok || len(applicability.Missing(testCase, group)) > 0 {
			t.Fatalf("%s is not eligible for Attached cache observation", group.ID)
		}
		for _, client := range group.Clients {
			if client.CacheMetricsPort != 10062 {
				t.Fatalf("%s lost the environment metrics port", client.Role)
			}
		}
	}
}
