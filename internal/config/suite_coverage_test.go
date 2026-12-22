package config

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

func TestSuiteCoverageDeterministicAndComplete(t *testing.T) {
	a, err := RenderSuiteCoverageMarkdown("../..")
	if err != nil {
		t.Fatal(err)
	}
	b, err := RenderSuiteCoverageMarkdown("../..")
	if err != nil || !bytes.Equal(a, b) {
		t.Fatalf("nondeterministic output: %v", err)
	}
	for _, want := range []string{"| `data.multi_reader_visibility` | 已选择 |", "consistency/convergence.yaml/integration--three-clients", "| `client1` | no-cache |", "final-consistency", "## Case 覆盖索引"} {
		if !strings.Contains(string(a), want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestSuiteCoverageWithoutEnvironment(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "configs", "suites", "managed")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "example.yaml")
	raw := `version: 3
case_sets: {base: [fs.smoke]}
groups:
  local:
    case_sets: [base]
    cases: [data.overwrite]
    clients: {client1: {}}
  second:
    cases: [fs.smoke]
    clients: {client1: {}}
suites: {regular: {groups: [second, local]}}
`
	for _, tc := range []struct{ from, to string }{
		{"", ""}, {"[base]", "[missing]"}, {"[data.overwrite]", "[fs.smoke]"},
		{"[data.overwrite]", "[unknown.case]"}, {"[second, local]", "[missing]"}, {"[second, local]", "[local, local]"},
	} {
		input := raw
		if tc.from != "" {
			input = strings.Replace(raw, tc.from, tc.to, 1)
		}
		if err := os.WriteFile(path, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		content, err := RenderSuiteCoverageMarkdown(root)
		if tc.from != "" {
			if err == nil {
				t.Errorf("accepted %s", input)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		summary, rest, found := strings.Cut(string(content), "\n## Suite 总览\n")
		if !found || !strings.Contains(summary, "- `cache.remote_read`\n") || strings.Contains(summary, "- `fs.smoke`\n") {
			t.Fatal("summary should list unselected cases before the suite overview")
		}
		overview, rest, found := strings.Cut(rest, "\n## Group 明细\n")
		if !found || !strings.Contains(overview, "| `managed/example.yaml` | [regular](#suite-1) | 2 | 3 |") {
			t.Fatal("suite overview should link to the selection and count shared cases in each group")
		}
		detail, index, found := strings.Cut(rest, "\n## Case 覆盖索引\n")
		if !found || !strings.Contains(index, "| `fs.smoke` | 已选择 | [managed/example.yaml/local](#group-1)<br>[managed/example.yaml/second](#group-2) |") {
			t.Fatal("expected the case-to-group index after the group details")
		}
		for _, want := range []string{
			`<a id="suite-1"></a>`, "[second](#group-2)<br>[local](#group-1)",
			`<a id="group-1"></a>`, `<a id="group-2"></a>`,
			"| `fs.smoke` |\n| `data.overwrite` |",
		} {
			if !strings.Contains(detail, want) {
				t.Errorf("group details missing %q", want)
			}
		}
	}
}

func TestSuiteCoverageDetectsStaleAndMissingOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "coverage.md")
	if err := UpdateSuiteCoverageMarkdown("../..", path, true); err == nil {
		t.Fatal("missing output accepted")
	}
	if err := UpdateSuiteCoverageMarkdown("../..", path, false); err != nil {
		t.Fatal(err)
	}
	if err := UpdateSuiteCoverageMarkdown("../..", path, true); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("stale"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := UpdateSuiteCoverageMarkdown("../..", path, true); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("stale output accepted: %v", err)
	}
}

func TestSuiteCoverageRejectsEmptyRoot(t *testing.T) {
	if _, err := RenderSuiteCoverageMarkdown(t.TempDir()); err == nil {
		t.Fatal("empty suite inventory accepted")
	}
}

func TestSuiteCoverageRejectsInvalidDocumentWithoutGroups(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "configs", "suites", "managed")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "invalid.yaml"), []byte("version: 3\ngroups: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := RenderSuiteCoverageMarkdown(root); err == nil {
		t.Fatal("invalid document without groups accepted")
	}
}

func TestNormalConsistencyTwentyScenariosSelected(t *testing.T) {

	const env = "../../configs/environments/40-dingofs-DingoStore.yaml"
	scenarios := []struct{ group, id string }{
		{"triple.local-writeback.all-suffixes", "data.writeback_stale_stage_no_replay"},
		{"triple.local-writeback.default-suffix", "data.generation_invalidation_matrix"},
		{"dual.local-writeback.default-suffix", "data.writeback_rename_publish"},
		{"triple.local-writeback.default-suffix", "data.writeback_rename_held_fd"},
		{"dual.local-writeback.default-suffix", "data.fsync_visibility"},
		{"dual.local-writeback.default-suffix", "data.serial_strict_matrix"},
		{"dual.shared-remote.fill-on-write", "data.remote_shared_cache_overwrite_visibility"},
		{"dual.shared-remote.fill-on-write", "meta.directory_tree_rename_visibility"},
		{"triple.local-writeback.default-suffix", "data.chunk_cache_matrix"},
		{"dual.local-writeback.default-suffix", "data.size_transition_matrix"},
		{"triple.local-writeback.default-suffix", "data.two_writer_truncate_append"},
		{"triple.local-writeback.default-suffix", "data.writeback_recreate_inode"},
		{"dual.local-writeback.default-suffix", "meta.rename_overwrite_atomicity"},
		{"dual.shared-remote.fill-on-write", "data.serial_strict_matrix"},
		{"dual.shared-remote.fill-on-write", "meta.remote_metadata_matrix"},
		{"dual.local-read.stage-off", "data.overwrite_visibility"},
		{"triple.local-read.stage-off", "data.chunk_cache_matrix"},
		{"dual.local-read.stage-off", "data.serial_strict_matrix"},
		{"triple.layered-cache", "data.generation_invalidation_matrix"},
		{"dual.no-cache.stage-off", "data.size_transition_matrix"},
	}
	cfg, err := LoadRunFile("../../configs/runs/cache-consistency.yaml", env)
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range scenarios {
		matches := 0
		for _, g := range cfg.Groups {
			if cfg.GroupSources[g.ID].EnvironmentProfile == scenario.group && slices.Contains(g.Cases, scenario.id) {
				matches++
			}
		}
		if matches != 1 {
			t.Fatalf("%s@%s: expected one task, found %d", scenario.id, scenario.group, matches)
		}
	}
}

func TestFilesystemFeaturesOwnsMountAndControlCases(t *testing.T) {
	const root = "../../configs/suites/management/"
	const env = "../../configs/environments/40-dingofs-DingoStore.yaml"
	groups := []struct {
		name, contract, readerSubdir string
		roles                        []string
		cases                        []string
	}{
		{"subdir-scope", "final-consistency", "scope", []string{"client1", "client2"}, []string{"mount_subdir.bidirectional_visibility", "mount_subdir.remount_persistence"}},
		{"subdir-nested", "final-consistency", "nested/scope", []string{"client1", "client2"}, []string{"mount_subdir.nested_mapping", "mount_subdir.rename_boundary_visibility"}},
		{"quota-control", "", "", []string{"client1"}, []string{"quota.fs_capacity_boundary", "quota.fs_inode_boundary", "quota.subdir_capacity_inode_matrix", "quota.mutation_reclaim_matrix", "quota.cross_directory_move_accounting"}},
		{"dirstat-control", "", "", []string{"client1"}, []string{"dirstat.basic_delta_matrix", "dirstat.rename_accounting", "dirstat.recursive_reconcile"}},
		{"warmup-control", "", "", []string{"client1"}, []string{"warmup.directory_filelist_matrix"}},
		{"trash-control", "", "", []string{"client1"}, []string{"trash.delete_restore_integrity"}},
	}
	seen := map[string]bool{}
	for _, expected := range groups {
		topic, _, _ := strings.Cut(expected.name, "-")
		suite := "integration"
		if topic == "dirstat" {
			suite = "accounting"
		}
		cfg, err := LoadSelectionEnvironmentFile(root+topic+".yaml", suite+"--"+expected.name, "", env)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Groups) != 1 || !reflect.DeepEqual(cfg.Groups[0].Cases, expected.cases) || cfg.Groups[0].ConsistencyContract != expected.contract {
			t.Fatalf("%s: unexpected selection: %+v", expected.name, cfg.Groups)
		}
		var roles []string
		for _, client := range cfg.Groups[0].Clients {
			roles = append(roles, client.Role)
			if client.Role == "client2" && client.Subdir != expected.readerSubdir {
				t.Fatalf("%s: reader subdir=%q", expected.name, client.Subdir)
			}
		}
		if !reflect.DeepEqual(roles, expected.roles) {
			t.Fatalf("%s: roles=%v", expected.name, roles)
		}
		for _, id := range expected.cases {
			if seen[id] {
				t.Fatalf("duplicate case %s", id)
			}
			seen[id] = true
		}
		if strings.HasSuffix(expected.name, "-control") && (cfg.Groups[0].MutableTestFilesystem || cfg.Groups[0].DingoBinary == "") {
			t.Fatal("control inventory must not grant mutable permission")
		}
	}
	if len(groups) != 6 || len(seen) != 14 {
		t.Fatalf("groups=%d unique cases=%d", len(groups), len(seen))
	}
	total := 0
	for _, topic := range []string{"subdir", "quota", "dirstat", "warmup", "trash"} {
		suite := "integration"
		if topic == "dirstat" {
			suite = "accounting"
		}
		cfg, err := LoadSelectionEnvironmentFile(root+topic+".yaml", "", suite, env)
		if err != nil {
			t.Fatal(err)
		}
		total += len(cfg.Groups)
		for _, group := range cfg.Groups {
			for _, id := range group.Cases {
				if !seen[id] {
					t.Fatalf("unexpected suite case %s", id)
				}
			}
		}
	}
	if total != len(groups) {
		t.Fatalf("got %d groups", total)
	}
}

func TestInodeMetadataIOOwnsMetadataAndXattrCases(t *testing.T) {
	const suite = "../../configs/suites/filesystem/file.yaml"
	const env = "../../configs/environments/40-dingofs-DingoStore.yaml"
	groups := []struct {
		name  string
		cases []string
		roles []string
	}{
		{"inode-data-io", []string{"data.write_during_read_consistency", "data.rename_open_fd_persistence", "data.truncate_open_fd_visibility", "data.hardlink_open_fd_lifecycle", "io.block_size_integrity_matrix", "io.random_sequential_pattern_matrix"}, []string{"client1", "client2"}},
		{"inode-metadata", []string{"metadata.ctime_cross_client", "metadata.mtime_cross_client", "metadata.directory_attr_roundtrip", "metadata.rename_overwrite_identity", "metadata.unlink_recreate_identity", "metadata.readdir_stat_manifest_consistency", "metadata.three_client_convergence", "metadata.permission_change_visibility"}, []string{"client1", "client2", "client3"}},
		{"inode-xattr", []string{"xattr.rename_preservation", "xattr.cross_directory_move_preservation", "xattr.truncate_preservation", "xattr.hardlink_inode_sharing"}, []string{"client1", "client2"}},
		{"cross-client-core", []string{"metadata.cross_client_manifest_10k", "data.hardlink_inode_coherence", "data.symlink_semantics"}, []string{"client1", "client2"}},
		{"xattr-local", []string{"xattr.lifecycle_matrix", "xattr.namespace_mutation_matrix", "xattr.unlink_recreate_isolation", "xattr.large_value_boundary"}, []string{"client1"}},
		{"xattr-cross-client", []string{"xattr.cross_client_visibility"}, []string{"client1", "client2"}},
	}
	seen := map[string]bool{}
	for _, expected := range groups {
		t.Run(expected.name, func(t *testing.T) {
			cfg, err := LoadSelectionEnvironmentFile(suite, "integration--"+map[int]string{1: "single.no-cache.stage-off", 2: "dual.no-cache.stage-off", 3: "triple.no-cache.stage-off"}[len(expected.roles)], "", env)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Groups) != 1 || !containsAllIDs(cfg.Groups[0].Cases, expected.cases) {
				t.Fatalf("unexpected selection: %+v", cfg.Groups)
			}
			roles := make([]string, 0, len(cfg.Groups[0].Clients))
			for _, client := range cfg.Groups[0].Clients {
				roles = append(roles, client.Role)
			}
			sort.Strings(roles)
			if !reflect.DeepEqual(roles, expected.roles) {
				t.Fatalf("roles=%v", roles)
			}
			for _, id := range expected.cases {
				if seen[id] {
					t.Fatalf("duplicate case %s", id)
				}
				seen[id] = true
			}
		})
	}
	if len(groups) != 6 || len(seen) != 26 {
		t.Fatalf("groups=%d unique cases=%d", len(groups), len(seen))
	}
	cfg, err := LoadSelectionEnvironmentFile(suite, "", "integration", env)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 3 {
		t.Fatalf("suite groups=%d", len(cfg.Groups))
	}
}

func TestCacheCapacityTopologyGroupsByResourceConfiguration(t *testing.T) {
	const suite = "../../configs/suites/cache/capacity.yaml"
	const env = "../../configs/environments/40-dingofs-DingoStore.yaml"
	scenarios := []struct {
		group          string
		cases          []string
		capacities     []int64
		freeSpaceRatio float64
	}{
		{"directories", []string{"cache_node.multi_cache_dirs_initialization", "cache_node.multi_dir_independent_status"}, []int64{0, 0}, 0},
		{"capacity", []string{"cache_node.multi_dir_size_ratio_initialization", "cache_node.capacity_ratio_configuration"}, []int64{10240, 20480}, 0},
		{"threshold-10pct", []string{"cache_node.free_space_threshold_10pct"}, []int64{0}, 0.10},
		{"threshold-5pct", []string{"cache_node.free_space_threshold_5pct"}, []int64{0}, 0.05},
	}
	reviewed := map[string]bool{}
	for _, scenario := range scenarios {
		for _, id := range scenario.cases {
			reviewed[id] = true
		}
	}
	for _, scenario := range scenarios {
		t.Run(scenario.group, func(t *testing.T) {
			entry := "integration"
			fixture := scenario.freeSpaceRatio > 0
			if fixture {
				entry = "privileged-integration"
			}
			cfg, err := LoadSelectionEnvironmentFile(suite, entry+"--"+scenario.group, "", env)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Groups) != 1 {
				t.Fatalf("unexpected selection: %+v", cfg.Groups)
			}
			// Ordinary layouts can gain cases. Keep the reviewed cases in order
			// and require explicit review of every privileged selection.
			var selected []string
			for _, id := range cfg.Groups[0].Cases {
				if fixture || reviewed[id] {
					selected = append(selected, id)
				}
			}
			if !slices.Equal(selected, scenario.cases) {
				t.Fatalf("selected %v, want %v", selected, scenario.cases)
			}
			req := cfg.Groups[0].CacheResources["subject"].Request
			if req.Mode != "isolated" || req.Pool != "capacity-tests" || req.Scope != "case" ||
				!slices.Equal(req.Members, []string{"member1"}) || len(req.InitialOnline) != 0 ||
				req.DiskLayout.Fixture != fixture || req.DiskLayout.FreeSpaceRatio != scenario.freeSpaceRatio {
				t.Fatalf("resource=%+v", req)
			}
			var capacities []int64
			for _, directory := range req.DiskLayout.Directories {
				capacities = append(capacities, directory.CapacityBytes)
			}
			if !reflect.DeepEqual(capacities, scenario.capacities) {
				t.Fatalf("capacities=%v want=%v", capacities, scenario.capacities)
			}
		})
	}
	for suiteName, want := range map[string][]string{
		"integration":            {"directories", "capacity"},
		"privileged-integration": {"threshold-10pct", "threshold-5pct"},
	} {
		cfg, err := LoadSelectionEnvironmentFile(suite, "", suiteName, env)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.ProfileSources) != 1 || cfg.ProfileSources[0].Path != "../../profiles/topologies/cache-capacity.yaml" {
			t.Fatalf("%s: unexpected capacity profile sources: %v", suiteName, cfg.ProfileSources)
		}
		var got []string
		for _, group := range cfg.Groups {
			got = append(got, cfg.GroupSources[group.ID].EnvironmentProfile)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s groups=%v want=%v", suiteName, got, want)
		}
	}
}

func containsAllIDs(ids, required []string) bool {
	for _, id := range required {
		if !slices.Contains(ids, id) {
			return false
		}
	}
	return true
}

func TestReferenceEnvironmentSurvivesSuiteMove(t *testing.T) {
	p := filepath.Join(t.TempDir(), "renamed.yaml")
	if err := os.WriteFile(p, []byte("reference_environment: 16-TiKV.yaml\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := FormalSuiteEnvironment(p); got != "configs/environments/16-TiKV.yaml" {
		t.Fatal(got)
	}
	if validReferenceEnvironment("../private.yaml") {
		t.Fatal("path escapes inventory directory")
	}
}
