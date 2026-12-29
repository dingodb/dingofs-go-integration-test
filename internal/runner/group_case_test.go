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

func TestRemountDispatchIsIndependentOfScheduling(t *testing.T) {
	task := caseTask{Case: cases.Case{ID: "data.future_remount"}, Policy: clientLifecyclePolicy}
	task.Case.Execution.Clients.Mode = cases.WriterReader
	if usesRemountRunner(task) {
		t.Fatal("exclusive scheduling alone enabled remount")
	}
	task.Case.Execution.Capabilities = []string{"client.remount"}
	task.Policy = unreviewedPolicy
	if !usesRemountRunner(task) {
		t.Fatal("declared remount capability lost")
	}
}

func TestCatalogLifecyclePolicyRoutesToRemountRunner(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, testCase := range cases.Catalog() {
		task := caseTask{Case: testCase, Policy: policyFor(testCase)}
		jointRemount := testCase.Execution.JointMode != "" && slices.Contains(testCase.Execution.Capabilities, "client.remount")
		// These measurements require an independent session but keep their
		// mounts throughout the read or publication history.
		freshOnly := slices.Contains([]string{
			"io.random_reopen_hot", "io.random_reopen_cold", "io.random_reopen_quiet",
			"data.reopen_quiet", "data.reopen_sample", cases.HeldReopenFirst, cases.FsyncOpenSample,
			"data.writeback_close_history",
		}, testCase.ID)
		if freshOnly && (!testCase.Definition.FreshClientSession || task.Policy != clientLifecyclePolicy || slices.Contains(testCase.Execution.Capabilities, "client.remount")) {
			t.Errorf("%s: expected fresh session without remount capability", testCase.ID)
		}
		if got, want := usesRemountRunner(task), jointRemount || !freshOnly && task.Policy == clientLifecyclePolicy && testCase.Execution.Clients.Mode != cases.WriterReaders; got != want {
			t.Errorf("%s: remount runner=%t, want=%t", testCase.ID, got, want)
		}
		if task.Policy == clientLifecyclePolicy && testCase.Execution.Clients.Mode != cases.WriterReader && testCase.ID != "data.writeback_stale_stage_no_replay" && testCase.ID != "data.generation_invalidation_matrix" && testCase.ID != "data.generation_first_open" && testCase.ID != "data.two_writer_truncate_append" && testCase.ID != "data.writeback_close_history" {
			t.Errorf("%s: lifecycle case must use writer-reader-client remount runner", testCase.ID)
		}
	}
}
