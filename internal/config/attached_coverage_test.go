package config

import (
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cases"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"encoding/json"
	"strings"
)

func TestAttached16SelectsRunnableCasesForItsDeclaredContracts(t *testing.T) {
	const path = "../../configs/suites/attached/16-tikv.yaml"
	cfg, err := loadFormalSuite(path, "integration")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range cfg.Groups {
		for _, id := range g.Cases {
			c, ok := cases.Lookup(id)
			if !ok || len(applicability.Missing(c, g)) > 0 {
				t.Fatalf("%s/%s: incompatible", g.ID, id)
			}
		}
	}
	local, err := loadFormalGroup(path, "integration--single-client")
	if err != nil {
		t.Fatal(err)
	}
	pair, err := loadFormalGroup(path, "integration--cross-client")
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

}

func TestAttached16LargeMetadataGroupHasCleanupBudget(t *testing.T) {
	cfg, err := loadFormalGroup("../../configs/suites/attached/16-tikv.yaml", "integration--cross-client")
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Groups[0].Lifecycle.CleanupTimeout; got < 5*time.Minute {
		t.Fatalf("cross-node-metadata cleanup timeout = %s, want at least 5m", got)
	}
}

// The fixture captures the v3 suite's individual case and role-profile pairs.
func TestTikvSuiteMigrationCoverage(t *testing.T) {
	raw, err := os.ReadFile("testdata/16-tikv-coverage.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string][]string
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"attached", "managed"} {
		path := attached16Suite
		if mode == "managed" {
			path = managed16Suite
		}
		list, err := ListFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(list.Suites) != 2 || len(list.Suites["smoke"]) == 0 || len(list.Suites["integration"]) == 0 {
			t.Fatalf("%s: expected only smoke and integration, got %v", mode, list.Suites)
		}
		cfg, err := loadFormalSuite(path, "integration")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, g := range cfg.Groups {
			for _, id := range g.Cases {
				got = append(got, id+"@"+cfg.GroupSources[g.ID].EnvironmentProfile)
			}
		}
		slices.Sort(got)
		if want := expected[mode+"/integration"]; !reflect.DeepEqual(got, want) {
			t.Fatalf("%s integration: got %v; expected %v", mode, got, want)
		}
		for key, tasks := range expected {
			if !strings.HasPrefix(key, mode+"/") {
				continue
			}
			for _, task := range tasks {
				if !slices.Contains(got, task) {
					t.Errorf("integration lost %s task %s", key, task)
				}
			}
		}
	}
}

func TestAttached16CrossNodeSuiteUsesFinalTenSecondBoundary(t *testing.T) {
	const path = "../../configs/suites/attached/16-tikv.yaml"
	cfg, err := loadFormalGroup(path, "integration--cross-client")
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
	managed, err := loadFormalSuite("../../configs/suites/managed/client/consistency.yaml", "close-to-open")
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
		"testdata/16-tikv-remote-cache-observation.yaml", "", "integration",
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
