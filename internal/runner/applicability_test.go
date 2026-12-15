package runner

import (
	"context"
	"dingofs-test/internal/report"
	"os"
	"path/filepath"
	"testing"
)

func TestUnsupportedGroupNeedsNoHelperOrMount(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	input := `version: 3
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /missing/writer}, client2: {mount: /missing/reader}}}}
groups:
  recovery:
    clients:
      client1: {}
      client2: {}
    cases: [data.remount_persistence, data.fsync_crash_recovery]
run: {output: ` + dir + `/out, timeout: 10s}
`
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	o := Options{ConfigPath: path, GroupName: "recovery"}
	p, err := Plan(context.Background(), o)
	if err != nil || len(p.Items) != 2 || p.EnvironmentLock != nil || p.Preparation != nil || len(p.GroupResources) > 0 {
		t.Fatalf("plan: %+v %v", p, err)
	}
	for _, item := range p.Items {
		if item.Applicability != "SKIP" || len(item.Missing) == 0 {
			t.Fatal(item)
		}
	}
	r, err := Run(context.Background(), o)
	if err != nil || len(r.Cases) != 2 || len(r.Groups) != 1 {
		t.Fatalf("run: %+v %v", r, err)
	}
	for _, c := range r.Cases {
		if c.Status != report.Skip {
			t.Fatal(c)
		}
	}
	if r.Groups[0].PrepareCount != 0 || r.ExitCode() != 3 || r.SuiteComplete || r.EnvironmentLock != nil || r.Preparation != nil || r.Groups[0].Scheduling != nil {
		t.Fatal(r)
	}
}

func TestMixedPlanRetainsSkipWhenApplicableMountFails(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "config.yaml")
	input := `version: 3
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /missing/writer}, client2: {mount: /missing/reader}}}}
groups:
  mixed:
    clients:
      client1: {}
      client2: {}
    cases: [data.remount_persistence, data.overwrite_visibility]
run: {timeout: 10s}
`
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := Plan(context.Background(), Options{ConfigPath: path, GroupName: "mixed", HelperPath: "/missing/helper"})
	if err == nil || len(p.Items) != 2 || p.Items[0].Applicability != "SKIP" || p.Items[1].Applicability != "BLOCKED" {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestApplyOutcomesPreservesInterleavedSkips(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r := report.Report{Cases: []report.CaseResult{
		{ID: "skip-first", Status: report.Skip, SkipReason: "unsupported"},
		{ID: "run", Status: report.Inconclusive},
		{ID: "skip-last", Status: report.Skip, SkipReason: "unsupported"},
	}}
	outcomes := make([]caseOutcome, 3)
	outcomes[1] = caseOutcome{Started: true, Result: report.CaseResult{Status: report.Pass}}
	applyCaseOutcomes(&r, 0, "group", "session", t.TempDir(), outcomes, nil, "")
	if r.Cases[0].Status != report.Skip || r.Cases[1].ID != "run" || r.Cases[1].Status != report.Pass || r.Cases[2].SkipReason != "unsupported" {
		t.Fatal(r.Cases)
	}
}
