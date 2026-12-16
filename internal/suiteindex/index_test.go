package suiteindex

import (
	"slices"
	"strings"
	"testing"
)

func TestFormalIndex(t *testing.T) {
	x, err := Load(t.Context(), "../..")
	if err != nil {
		t.Fatal(err)
	}
	runs := map[string]Run{}
	for _, r := range x.Runs {
		runs[r.Name] = r
	}
	daily := runs["regular"]
	if daily.Clients != 3 || !slices.Contains(daily.Resources, "tar") || !slices.Contains(daily.Suites, "managed/client/consistency#regression") || len(daily.Permissions) != 0 {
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
	if len(runs["16-tikv-regression"].Suites) != 2 {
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
	check("meta.directory_tree_rename_visibility", "client/consistency", "regression", "dual.shared-remote.fill-on-write", "regular")
	check("quota.fs_capacity_boundary", "filesystem/management", "integration", "quota-control", "full")
	check("dirstat.basic_delta_matrix", "filesystem/management", "integration", "dirstat-control")
	check("dirstat.basic_delta_matrix", "filesystem/management", "accounting", "dirstat-control", "full", "release")
	// A rule using all profiles still has only one applicable remote_read profile.
	var matches int
	for _, m := range x.Find("cache.remote_read") {
		if strings.HasSuffix(m.Config, "/client/cache.yaml") {
			matches++
		}
	}
	if matches != 1 {
		t.Errorf("got %d client-cache matches for cache.remote_read", matches)
	}
	// Check file membership so adding a Suite to a file doesn't change this test.
	for filter, part := range map[string]string{
		"filesystem": "/managed/filesystem/", "client": "/managed/client/",
		"distributed-cache": "/managed/distributed-cache/", "cluster-specific": "/managed/cluster-specific/",
		"attached": "/suites/attached/", "16-tikv": "/16-tikv.yaml",
		"basic-operations": "/filesystem/basic-operations.yaml", "semantics": "/filesystem/basic-operations.yaml",
		"filesystem-management": "/filesystem/management.yaml",
		"client-cache":          "/client/cache.yaml", "consistency": "/client/consistency.yaml", "recovery": "/client/recovery.yaml",
		"cache-integration": "/distributed-cache/integration.yaml", "cache-member": "/distributed-cache/member.yaml",
		"cache-capacity": "/distributed-cache/capacity.yaml",
	} {
		found := false
		for _, s := range x.Suites {
			want := strings.Contains(s.Config, part)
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
