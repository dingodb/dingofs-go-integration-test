package runner

import (
	"dingofs-test/internal/cases"
	"slices"
	"testing"
)

func TestRemountExecutionSurvivesPolicyVersionFallback(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	testCase, ok := cases.Lookup("data.remount_persistence")
	if !ok {
		t.Fatal("missing remount case")
	}
	testCase.Definition.Version++
	task := caseTask{Case: testCase, Policy: policyFor(testCase)}
	if task.Policy != unreviewedPolicy || !usesRemountRunner(task) {
		t.Fatalf("upgraded remount routed incorrectly: policy=%v", task.Policy)
	}
}

func TestNewLifecyclePolicyRoutesToRemountRunner(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	key := policyKey{id: "data.future_remount", version: 1}
	casePolicies[key] = clientLifecyclePolicy
	defer delete(casePolicies, key)
	task := caseTask{Case: cases.Case{ID: key.id}, Policy: clientLifecyclePolicy}
	if !usesRemountRunner(task) {
		t.Fatal("lifecycle policy did not route through remount runner")
	}
}

func TestCatalogLifecyclePolicyRoutesToRemountRunner(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, testCase := range cases.Catalog() {
		task := caseTask{Case: testCase, Policy: policyFor(testCase)}
		jointRemount := testCase.Execution.JointMode != "" && slices.Contains(testCase.Execution.Capabilities, "client.remount")
		if got, want := usesRemountRunner(task), jointRemount || task.Policy == clientLifecyclePolicy && testCase.Execution.Clients.Mode != cases.WriterReaders; got != want {
			t.Errorf("%s: remount runner=%t, lifecycle policy=%t", testCase.ID, got, want)
		}
		if task.Policy == clientLifecyclePolicy && testCase.Execution.Clients.Mode != cases.WriterReader && testCase.ID != "data.writeback_stale_stage_no_replay" && testCase.ID != "data.generation_invalidation_matrix" && testCase.ID != "data.two_writer_truncate_append" {
			t.Errorf("%s: lifecycle case must use writer-reader-client remount runner", testCase.ID)
		}
	}
}
