package runner

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/json"
	"testing"
	"time"
)

// Existing registered-case fixtures use the embedded catalog.
func findCase(id string) (cases.Case, bool) { return cases.Lookup(id) }
func pendingCaseResult(id, groupID, reason string) report.CaseResult {
	return pendingFor(nil, id, groupID, reason)
}
func finishUnscheduledSteps(ctx context.Context, runID string, selected []report.CaseResult, preflightReason string) {
	finishPendingSteps(ctx, nil, runID, selected, preflightReason)
}

func TestPatternMatrixReportsExecutionContract(t *testing.T) {
	result := pendingCaseResult("io.random_sequential_pattern_matrix", "group-a", "not executed")
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var metadata struct {
		Contract string `json:"case_contract_sha256"`
	}
	if err := json.Unmarshal(raw, &metadata); err != nil {
		t.Fatal(err)
	}
	if len(metadata.Contract) != 64 || metadata.Contract == result.CaseDefinitionSHA256 {
		t.Fatalf("expected a separate execution contract digest, got %q", metadata.Contract)
	}
}

func TestPendingCaseResultIncludesCaseDefinitionMetadata(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	testCase, ok := cases.Lookup("data.unlink_recreate_visibility")
	if !ok {
		t.Fatal("case missing")
	}
	result := pendingCaseResult(testCase.Definition.ID, "group-a", "not executed")
	if result.ID != testCase.Definition.ID || result.GroupID != "group-a" || result.Status != report.Inconclusive || len(result.Errors) != 1 || result.Errors[0] != "not executed" {
		t.Fatalf("unexpected pending result: %+v", result)
	}
	assertCaseMetadata(t, result.CaseName, result.CaseDefinitionVersion, result.CaseDefinitionSHA256, testCase)
}

func TestCaseDefinitionMetadataSurvivesSingleStartupFailure(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	testCase, ok := cases.Lookup("fs.smoke")
	if !ok {
		t.Fatal("case missing")
	}
	result, _, _ := runCase(context.Background(), "/missing/dingofs-test", executor.RemoteEndpoint{}, executor.StartSpec{InstanceID: "i", SessionID: "s", Mount: t.TempDir(), OutputDir: t.TempDir()}, testCase, 1)
	assertCaseMetadata(t, result.CaseName, result.CaseDefinitionVersion, result.CaseDefinitionSHA256, testCase)
}

func TestCaseDefinitionMetadataSurvivesDualStartupFailure(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	testCase, ok := cases.Lookup("data.overwrite_visibility")
	if !ok {
		t.Fatal("case missing")
	}
	spec := executor.StartSpec{InstanceID: "i", SessionID: "s", Mount: t.TempDir(), OutputDir: t.TempDir()}
	result, _, _ := runDualCase(context.Background(), "/missing/dingofs-test", executor.RemoteEndpoint{}, executor.RemoteEndpoint{}, spec, spec, testCase, 1, 0, "close-to-open", nil, time.Second, "")
	assertCaseMetadata(t, result.CaseName, result.CaseDefinitionVersion, result.CaseDefinitionSHA256, testCase)
}

func assertCaseMetadata(t *testing.T, name string, version int, digest string, testCase cases.Case) {
	t.Helper()
	if name != testCase.Definition.Name || version != testCase.Definition.Version || digest != testCase.DefinitionDigest {
		t.Fatalf("metadata=(%q,%d,%q) case=%+v", name, version, digest, testCase)
	}
}

func TestCaseDefinitionSnapshotIsIndependentOfLaterChanges(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	testCase, _ := cases.Lookup("meta.rename_visibility")
	var result report.CaseResult
	addCaseMetadata(&result, testCase)
	original := result.DefinitionSnapshot.Steps[0].Checks[0]
	testCase.Definition.Steps[0].Checks[0] = "changed"
	testCase.Definition.Parameters["source"] = "changed"
	if result.DefinitionSnapshot.Steps[0].Checks[0] != original || result.DefinitionSnapshot.Parameters["source"] == "changed" || len(result.DefinitionSnapshot.Operations) != 0 {
		t.Fatal("snapshot aliases live definition")
	}
}

func TestCaseDefinitionSnapshotSavesCheckExpectations(t *testing.T) {
	step := cases.StepDefinition{ID: "read", Checks: []string{"overlap"}, Expectations: map[string]string{"overlap": "读回最终内容"}}
	testCase := cases.Case{Definition: cases.CaseDefinition{Steps: []cases.StepDefinition{step}}}
	var result report.CaseResult
	addCaseMetadata(&result, testCase)
	step.Expectations["overlap"] = "updated wording"
	snap := result.DefinitionSnapshot.Steps[0]
	if snap.Expectations["overlap"] != "读回最终内容" {
		t.Fatalf("missing expected condition in snapshot: %+v", snap)
	}
}

func TestSnapshotPreservesRegisteredClientRequirements(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	c, _ := cases.Lookup("data.fsync_crash_recovery")
	var result report.CaseResult
	addCaseMetadata(&result, c)
	snapshot := result.DefinitionSnapshot.Execution
	if snapshot == nil || snapshot.Clients.Mode != "writer-reader" || !snapshot.Clients.IndependentMounts || !snapshot.Clients.SameFilesystem || len(snapshot.Capabilities) != 2 {
		t.Fatalf("missing registered requirements: %+v", snapshot)
	}
	c.Execution.Capabilities[0] = "mutated"
	c.Execution.ConsistencyContracts[0] = "mutated"
	if snapshot.Capabilities[0] == "mutated" || snapshot.ConsistencyContracts[0] == "mutated" || len(snapshot.ConsistencyContracts) != 1 || snapshot.ConsistencyContracts[0] != "final-consistency" {
		t.Fatal("execution snapshot aliases live contract")
	}
}

func TestSnapshotPreservesRegisteredCacheMembers(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	c, _ := cases.Lookup("cache_node.member_list")
	var result report.CaseResult
	addCaseMetadata(&result, c)
	snapshot := result.DefinitionSnapshot.Execution
	if snapshot == nil || len(snapshot.CacheMembers) != 3 || snapshot.CacheMembers[2] != "member3" {
		t.Fatalf("cache members missing from snapshot: %+v", snapshot)
	}
	c.Execution.CacheMembers[0] = "mutated"
	if snapshot.CacheMembers[0] != "member1" {
		t.Fatal("cache member snapshot aliases live contract")
	}
}
