package suiteindex

import (
	"path"
	"slices"
	"strings"
	"testing"
)

func TestFormalIndex(t *testing.T) {
	x, err := Load(t.Context(), "../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range x.Suites {
		switch s.Label() {
		case "consistency/namespace#smoke", "filesystem/existing-mounts#integration", "data/overwrite#smoke":
			if s.Topic != "" || s.Goal != "" {
				t.Errorf("subset in topic navigation: %s", s.Label())
			}
		case "consistency/close-to-open#close-to-open":
			if s.Topic != "consistency" || !strings.Contains(s.Goal, "关闭重开") {
				t.Errorf("incorrect topic or description: %+v", s)
			}
		}
	}
	runs := map[string]Run{}
	if len(x.DevRuns) != 9 || len(x.Runs) != 22 {
		t.Fatalf("unexpected regular/dev runs: %d/%d", len(x.Runs), len(x.DevRuns))
	}
	for _, r := range append(append(x.Runs, x.DevRuns...), x.CacheMatrices...) {
		if _, ok := runs[r.Name]; ok || r.File != "configs/runs/"+r.Name+".yaml" {
			t.Fatalf("invalid or duplicate run %s", r.Name)
		}

		runs[r.Name] = r
	}
	if runs["client/p0"].Version != 1 || runs["fault/process-fault"].Version != 1 || runs["fault/worker-process-fault"].Version != 3 || runs["cache/consistency"].Version != 1 || runs["cache/observation"].Version != 1 {
		t.Fatal("missing nested manifests")
	}
	for name, tasks := range map[string]int{"io/p0": 123, "io/full": 140, "metadata/p0": 141, "metadata/full": 151, "selftest/extended": 57, "selftest/regression": 52, "startup/smoke": 6, "startup/regression": 16, "startup/full": 24, "startup/recovery": 3} {
		if runs[name].Tasks != tasks {
			t.Errorf("%s tasks = %d, want %d", name, runs[name].Tasks, tasks)
		}
	}
	supplement := runs["client/supplement"]
	if supplement.Matrix == nil || supplement.Matrix.Targets != 15 || supplement.Matrix.Covered != 11 || supplement.Tasks != 4 {
		t.Fatalf("wrong supplement: %+v", supplement)
	}
	for id, want := range map[string]bool{"cache.layered_read": false, "data.overwrite_reopen_visibility": false, "metadata.cross_client_manifest_10k": true} {
		found := false
		for _, match := range x.Find(id) {
			found = found || slices.Contains(match.Runs, "client/supplement")
		}
		if found != want {
			t.Fatalf("wrong supplement membership for %s: %v", id, found)
		}
	}
	daily := runs["regular"]
	if daily.Clients != 3 || !slices.Contains(daily.Resources, "tar") || !slices.Contains(daily.Suites, "consistency/visibility#regression") || len(daily.Permissions) != 0 {
		t.Fatalf("merged daily sources or requirements: %+v", daily)
	}
	for _, permission := range []string{"--allow-disk-fixture", "--allow-filesystem-control", "--allow-process-fault"} {
		if !slices.Contains(runs["full"].Permissions, permission) {
			t.Errorf("missing %s", permission)
		}
	}
	if runs["full"].Unsupported == 0 || runs["full"].Observations == 0 || runs["release"].Unsupported != 0 || runs["release"].Observations != 0 {
		t.Fatal("lost release exclusions")
	}
	if len(runs["client/integration"].Suites) != 4 {
		t.Fatal("attached/managed files collapsed")
	}
	check := func(id, file, suite, profile string, want ...string) {
		t.Helper()
		for _, m := range x.Find(id) {
			if strings.HasSuffix(m.Config, "/"+file+".yaml") && m.Suite == suite && m.Profile == profile {
				if !slices.Equal(m.Runs, want) {
					t.Errorf("%+v, want runs %v", m, want)
				}
				return
			}
		}
		t.Errorf("no match for %s in %s#%s@%s", id, file, suite, profile)
	}
	check("meta.directory_tree_rename_visibility", "consistency/visibility", "regression", "dual.shared-remote.fill-on-write", "regular")
	check("quota.fs_capacity_boundary", "management/quota", "integration", "quota-control", "full")
	check("dirstat.basic_delta_matrix", "management/dirstat", "accounting", "dirstat-control", "full", "release")
	// A rule using all profiles still has only one applicable remote_read profile.
	var matches int
	for _, m := range x.Find("cache.remote_read") {
		if strings.HasSuffix(m.Config, "/cache/read-path.yaml") {
			matches++
		}
	}
	if matches != 1 {
		t.Errorf("got %d client-cache matches for cache.remote_read", matches)
	}
	// Check file membership so adding a Suite to a file doesn't change this test.
	for filter, part := range map[string]string{
		"filesystem":       "/filesystem/",
		"attached":         "/suites/filesystem/existing-mounts.yaml",
		"basic-operations": "/filesystem/file.yaml", "semantics": "/filesystem/file.yaml",
		"quota":           "/management/quota.yaml",
		"cache-read-path": "/cache/read-path.yaml", "consistency": "/consistency/namespace.yaml", "recovery": "/recovery/writeback.yaml",
		"cache-integration": "/cache/fill-policy.yaml", "cache-member": "/cache/member.yaml",
		"cache-capacity": "/cache/capacity.yaml",
	} {
		found := false
		for _, s := range x.Suites {
			want := strings.Contains(s.Config, part)
			switch filter {
			case "filesystem":
				want = want || s.Domain == "application" || s.Name == "continuous" || s.Name == "joint-publication"
			case "basic-operations", "semantics":
				want = want || s.Domain == "filesystem" && slices.Contains([]string{"permission.yaml", "namespace.yaml", "attribute.yaml"}, path.Base(s.Config)) || s.Name == "tools" || s.Name == "continuous"
			case "consistency":
				want = want || s.Name == "data-transitions" || s.Domain == "consistency" && slices.Contains([]string{"multi-reader", "close-to-open", "metadata-cache", "metadata-single", "regression", "cache-consistency", "cache-smoke"}, s.Name)
			case "recovery":
				want = want && s.Name != "recovery" || slices.Contains([]string{"client-crash.yaml", "crash-diagnostics.yaml"}, path.Base(s.Config))
			case "cache-integration":
				want = want || s.Name == "remote-metadata" || slices.Contains([]string{"fallback.yaml", "eviction.yaml", "isolation.yaml", "cache-restart.yaml"}, path.Base(s.Config))
			}
			found = found || want
			if s.MatchesDomain(filter) != want {
				t.Errorf("--domain %s for %s: want match=%t", filter, s.Config, want)
			}
		}
		if !found {
			t.Errorf("no indexed file for %s", part)
		}
	}
	for _, s := range x.Suites {
		if !s.MatchesDomain("") || s.MatchesDomain("unknown") {
			t.Errorf("unexpected default or unknown domain match for %s", s.Config)
		}
	}
}

func TestMatrixRunIndex(t *testing.T) {
	x, err := Load(t.Context(), "../..")
	rows := x.CacheMatrices
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{"cache/all": "", "cache/pr": "smoke", "cache/daily": "regular", "cache/full": "full", "cache/release": "release"}
	for _, r := range rows {
		baseline, ok := expected[r.Name]
		if !ok || r.File != "configs/runs/"+r.Name+".yaml" || r.Version != 4 || r.Matrix == nil {
			t.Fatalf("invalid or duplicate matrix entry %+v", r)
		}
		delete(expected, r.Name)
		if baseline != "" {
			baseline = "configs/runs/" + baseline + ".yaml"
		}
		wantClients := 2
		if r.Name == "cache/full" || r.Name == "cache/release" || r.Name == "cache/all" {
			wantClients = 3
		}
		if r.Matrix.Baseline != baseline ||
			r.Tasks != r.Matrix.Targets-r.Matrix.Covered || r.Tasks != r.Scenarios || r.Tasks == 0 || r.Mounts < 2*r.Batches || r.Mounts > wantClients*r.Batches ||
			!slices.Contains(r.Resources, "shared") || r.Clients != wantClients || len(r.Suites) == 0 {
			t.Fatalf("invalid coverage or resources for %s: %+v %+v", r.Name, r, r.Matrix)
		}
	}
	if len(expected) > 0 {
		t.Fatalf("missing matrix runs: %v", expected)
	}
}

func TestClientCacheDiscovery(t *testing.T) {
	for _, filter := range []string{"client-cache", "cache"} {
		for _, name := range []string{"cache-read-path", "cache-refresh", "cache-layered-read", "cache-file-io"} {
			s := Suite{Config: managedPrefix + "client/" + name + ".yaml", Name: name, Domain: "client"}
			if s.MatchesDomain(filter) != (name != "cache-file-io") {
				t.Errorf("unexpected --domain %s result for %s", filter, name)
			}
		}
	}
}
