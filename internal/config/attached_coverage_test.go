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
	const path = "../../configs/suites/filesystem/existing-mounts.yaml"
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
	if local.Groups[0].ExpectedMountSource != "DingoFS:"+minio16FS || pair.Groups[0].ExpectedMountSource != "DingoFS:"+minio16FS {
		t.Fatal("local and cross-node attached groups must validate the user-selected filesystem")
	}
	if len(clients) != 2 || clients[0].ID != "client1" || clients[0].HostName != "node16" || clients[0].Host != "sunjj@10.220.32.16" || clients[1].ID != "client2" || clients[1].HostName != "node17" || clients[1].Host != "sunjj@10.220.32.17" {
		t.Fatalf("attached pair must use user-selected node16/node17 endpoints: %+v", clients)
	}

}

func TestAttached16LargeMetadataGroupHasCleanupBudget(t *testing.T) {
	cfg, err := loadFormalGroup("../../configs/suites/filesystem/existing-mounts.yaml", "integration--cross-client")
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
		wantSuites := 2
		if mode == "attached" {
			wantSuites++
			if len(list.Suites["quick"]) == 0 {
				t.Fatal("missing shared quick suite")
			}
		}
		if len(list.Suites) != wantSuites || len(list.Suites["smoke"]) == 0 || len(list.Suites["integration"]) == 0 {
			t.Fatalf("%s: unexpected public selections, got %v", mode, list.Suites)
		}
		var got []string
		seq, _, err := LoadRunSequence("../../configs/runs/16-tikv-regression.yaml")
		if err != nil {
			t.Fatal(err)
		}
		for _, selection := range seq {
			if (selection.Config == attached16Suite) != (mode == "attached") {
				continue
			}
			cfg, err := LoadSelectionEnvironmentFile(selection.Config, "", selection.Suite, selection.Environment)
			if err != nil {
				t.Fatal(err)
			}
			for _, g := range cfg.Groups {
				for _, id := range g.Cases {
					if len(selection.Cases) > 0 && !slices.Contains(selection.Cases, id) {
						continue
					}
					got = append(got, id+"@"+cfg.GroupSources[g.ID].EnvironmentProfile)
				}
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
	const path = "../../configs/suites/filesystem/existing-mounts.yaml"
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
	managed, err := loadFormalSuite("../../configs/suites/consistency/close-to-open.yaml", "close-to-open")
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
		"../../configs/environments/16-TiKV.yaml",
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
			if client.CacheMetricsPort != minio16Port {
				t.Fatalf("%s lost the environment metrics port", client.Role)
			}
		}
	}
}
