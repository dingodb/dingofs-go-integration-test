package runner

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"dingofs-test/internal/cases"
)

func TestConcurrencyPolicySeparatesModeFromIsolationReason(t *testing.T) {
	tests := []struct {
		id   string
		want string
	}{
		{"fs.smoke", `{"mode":"Parallel"}`},
		{"cache.no_cache_read", `{"mode":"RunAlone","reason":"SharedObservation"}`},
		{"data.remount_persistence", `{"mode":"RunAlone","reason":"ClientLifecycle"}`},
		{"cache.member_outage_read", `{"mode":"RunAlone","reason":"CacheLifecycle"}`},
		{"meta.readdir_pagination_large_dir", `{"mode":"RunAlone","reason":"MetadataLoad"}`},
	}
	for _, tt := range tests {
		testCase, ok := cases.Lookup(tt.id)
		if !ok {
			t.Fatal(tt.id)
		}
		got, err := json.Marshal(policyFor(testCase))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != tt.want {
			t.Errorf("%s: policy=%v want=%s", tt.id, got, tt.want)
		}
	}
}

func TestPolicyForCatalog(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	wants := map[string]casePolicy{
		"data.disjoint_pwrite":              parallelPolicy,
		"meta.readdir_mutation":             parallelPolicy,
		"meta.readdir_pagination_large_dir": metadataLoadPolicy,
		"data.manifest_first_read":          metadataLoadPolicy,

		"data.multi_reader_visibility": parallelPolicy,
		"data.sparse_seek_write":       parallelPolicy,
		"data.unlink_open_fd":          parallelPolicy,

		"cache.member_outage_overwrite_visibility":      cacheLifecyclePolicy,
		"cache.member_outage_read":                      cacheLifecyclePolicy,
		"mount_subdir.remount_persistence":              clientLifecyclePolicy,
		"data.close_only_crash_diagnostic":              clientLifecyclePolicy,
		"data.open_unsynced_crash_diagnostic":           clientLifecyclePolicy,
		"fs.smoke":                                      parallelPolicy,
		"data.overwrite":                                parallelPolicy,
		"data.fsync_crash_recovery":                     clientLifecyclePolicy,
		"data.fdatasync_open_crash_recovery":            clientLifecyclePolicy,
		"data.remount_persistence":                      clientLifecyclePolicy,
		"data.writeback_restart_recovery":               clientLifecyclePolicy,
		"data.random_overwrite_remount":                 clientLifecyclePolicy,
		"data.random_overwrite_drained":                 clientLifecyclePolicy,
		"data.writeback_remote_persistence":             clientLifecyclePolicy,
		"data.chunk_boundary_partial_overwrite":         clientLifecyclePolicy,
		"data.writeback_stale_stage_no_replay":          clientLifecyclePolicy,
		"data.generation_invalidation_matrix":           clientLifecyclePolicy,
		"data.generation_first_open":                    clientLifecyclePolicy,
		"io.random_reopen_hot":                          clientLifecyclePolicy,
		"io.random_reopen_cold":                         clientLifecyclePolicy,
		"io.random_reopen_quiet":                        clientLifecyclePolicy,
		"data.held_reopen_first":                        clientLifecyclePolicy,
		"data.fsync_open_sample":                        clientLifecyclePolicy,
		"data.writeback_close_history":                  clientLifecyclePolicy,
		"data.reopen_sample":                            clientLifecyclePolicy,
		"data.reopen_quiet":                             clientLifecyclePolicy,
		"data.two_writer_truncate_append":               clientLifecyclePolicy,
		"data.remote_cache_overwrite_visibility":        sharedObservationPolicy,
		"data.chunk_remote_first":                       sharedObservationPolicy,
		"data.remote_shared_cache_overwrite_visibility": sharedObservationPolicy,
		"meta.remote_cache_rename_overwrite_atomicity":  sharedObservationPolicy,
		"meta.swap_local":                               sharedObservationPolicy,
		"meta.swap_layered":                             sharedObservationPolicy,
		"data.append_visibility":                        parallelPolicy,
		"data.fsync_visibility":                         parallelPolicy,
		"data.close_to_open_visibility":                 parallelPolicy,
		"data.overwrite_visibility":                     parallelPolicy,
		"data.unlink_recreate_visibility":               parallelPolicy,
		"data.truncate_append_visibility":               parallelPolicy,
		"data.truncate_visibility":                      parallelPolicy,
		"data.truncate_extend_zero_fill":                parallelPolicy,
		"meta.negative_dentry_create_publish":           parallelPolicy,
		"meta.single_dir_create_visibility":             parallelPolicy,
		"meta.directory_tree_rename_visibility":         parallelPolicy,
		"meta.deep_path_functionality":                  parallelPolicy,
		"meta.rename_visibility":                        parallelPolicy,
		"meta.rename_overwrite_atomicity":               parallelPolicy,
		"meta.batch_namespace_visibility":               parallelPolicy,
		"meta.rename_recreate_old_visibility":           parallelPolicy,
		"meta.negative_dentry_rename_publish":           parallelPolicy,
	}
	for _, testCase := range cases.Catalog() {
		want, ok := wants[testCase.ID]
		if !ok {
			want = unreviewedPolicy
			if _, registered := registeredPolicy(testCase); registered {
				switch {
				case testCase.Execution.JointMode != "", strings.HasPrefix(testCase.ID, "cache_node."):
					want = cacheLifecyclePolicy
				case strings.HasPrefix(testCase.ID, "cache."):
					want = sharedObservationPolicy
				}
			}
		}
		if got := policyFor(testCase); got != want {
			t.Errorf("%s: got %v, want %v", testCase.ID, got, want)
		}
	}
}

func TestPolicyVersionChangeIsExclusive(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	s, ok := cases.Lookup("fs.smoke")
	if !ok {
		t.Fatal("missing smoke")
	}
	s.Definition.Version++
	if got := policyFor(s); got != unreviewedPolicy {
		t.Fatalf("new version policy=%v", got)
	}
}

func TestInvalidPolicyFallsBackToUnreviewed(t *testing.T) {
	key := policyKey{id: "test.invalid-policy", version: 1}
	casePolicies[key] = casePolicy{Mode: parallelMode, Reason: sharedObservationReason}
	t.Cleanup(func() { delete(casePolicies, key) })

	testCase := cases.Case{ID: key.id}
	testCase.Definition.Version = key.version
	if got := policyFor(testCase); got != unreviewedPolicy {
		t.Fatalf("invalid policy=%v, want=%v", got, unreviewedPolicy)
	}
}

func TestPolicyCatalogSync(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, s := range cases.Catalog() {
		if _, ok := registeredPolicy(s); !ok && (!s.Reusable() || policyFor(s) != unreviewedPolicy) {
			t.Errorf("unreviewed catalog entry %s v%d", s.ID, s.Definition.Version)
		}
	}
}

func TestCatalogAuditRequiresReviewForCustomWorkflows(t *testing.T) {
	raw, err := os.ReadFile("../cases/definitions/data/overwrite_visibility.yaml")
	if err != nil {
		t.Fatal(err)
	}
	raw = []byte(strings.Replace(string(raw), "data.overwrite_visibility", "data.audit_example", 1))
	catalog, err := cases.LoadCatalog(fstest.MapFS{"definitions/data/audit_example.yaml": {Data: raw}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	c := catalog[0]
	if !c.Reusable() || policyFor(c) != unreviewedPolicy || groupCaseIsolated(c) {
		t.Fatalf("new case must run alone within and across groups: %+v", policyFor(c))
	}
	if review := auditCatalog(catalog); review.Invalid != 0 || review.Unreviewed != 1 {
		t.Fatalf("unexpected reusable action audit: %+v", review)
	}
	custom, ok := cases.Lookup("data.remount_persistence")
	if !ok || custom.Reusable() {
		t.Fatal("expected a dedicated workflow")
	}
	custom.Definition.Version++
	review := auditCatalog([]cases.Case{custom})
	if review.Invalid != 1 || !slices.Contains(review.Cases[0].Problems, "missing concurrency review entry") {
		t.Fatalf("unregistered custom workflow accepted: %+v", review)
	}
}

func TestCaseIsolationCannotElevatePrivileges(t *testing.T) {
	raw, err := os.ReadFile("../cases/definitions/fs/smoke.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		isolation       string
		fresh, parallel bool
	}{
		{"shared", false, true}, {"exclusive", false, false}, {"fresh", true, false},
	} {
		c := mustCase(t, "fs.smoke")
		c.Definition, err = cases.ParseDefinition("smoke.yaml", append([]byte("isolation: "+tc.isolation+"\n"), raw...))
		if err != nil || c.Definition.FreshClientSession != tc.fresh || (policyFor(c).Mode == parallelMode) != tc.parallel {
			t.Fatalf("%s: fresh=%v policy=%v err=%v", tc.isolation, c.Definition.FreshClientSession, policyFor(c), err)
		}
		c.ID = "future.unreviewed"
		if policyFor(c) != unreviewedPolicy {
			t.Fatal("unreviewed definition granted concurrency")
		}
	}
	for _, prefix := range []string{"isolation: invalid\n", "isolation: shared\nfresh_client_session: true\n"} {
		if _, err = cases.ParseDefinition("smoke.yaml", append([]byte(prefix), raw...)); err == nil {
			t.Fatal("invalid isolation accepted")
		}
	}
}
