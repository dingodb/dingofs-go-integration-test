package executor_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func TestSetupSuitePlanAndReport(t *testing.T) {
	dir := t.TempDir()
	mount := filepath.Join(dir, "client1")
	if err := os.Mkdir(mount, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "setup-suite")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", dir)
	input := fmt.Sprintf(`version: 4
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: %q}}}}
environment_profiles:
  first: {clients: {client1: {}}}
  second: {clients: {client1: {}}}
suites:
  integration:
    coverage_rules:
      - profiles: [second, first]
        cases: [data.overwrite]
      - profiles: all
        cases: [fs.smoke]
run: {output: %q}
`, mount, filepath.Join(dir, "out"))
	cfg := filepath.Join(dir, "suite.yaml")
	if err := os.WriteFile(cfg, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	opts := runner.Options{ConfigPath: cfg, SuiteName: "integration", CaseName: "fs.smoke", HelperPath: bin}
	plan, err := (runner.Engine{}).Plan(context.Background(), opts)
	if err != nil || len(plan.Items) != 2 {
		t.Fatalf("plan: %v %+v", err, plan.Items)
	}
	r, err := runner.Run(context.Background(), opts)
	if err != nil || !r.Passed() {
		t.Fatalf("run: %v %+v", err, r.Errors)
	}
	raw, err := os.ReadFile(filepath.Join(r.Environment["output"], "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved report.Report
	if err = json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.SuiteComplete || saved.SelectionScope != "suite-case" || plan.SelectionScope != "suite-case" || len(saved.Cases) != 2 {
		t.Fatal(saved.Cases)
	}
	for i, setup := range []string{"second", "first"} {
		item, c := plan.Items[i], saved.Cases[i]
		if c.ID != "fs.smoke" || item.CaseID != c.ID || item.EnvironmentProfile != setup || item.Suite != "integration" || c.Suite != item.Suite || c.EnvironmentProfile != setup || c.GroupID != item.GroupID || c.SessionID == "" || c.InstanceID == "" || len(c.StepExecutions) != 3 {
			t.Fatalf("plan %+v, report %+v", item, c)
		}
	}
	if saved.Cases[0].SessionID == saved.Cases[1].SessionID || saved.Cases[0].InstanceID == saved.Cases[1].InstanceID {
		t.Fatal("selections unexpectedly shared a session or case instance")
	}
	t.Run("tag and profile share the execution and reporting path", func(t *testing.T) {
		opts.CaseName, opts.Tag, opts.EnvironmentProfile = "", "read-write", "second"
		filtered, err := runner.Run(context.Background(), opts)
		if err != nil || !filtered.Passed() || filtered.SuiteComplete || filtered.SelectionScope != "suite-filter" {
			t.Fatalf("filtered run failed or counted as complete: %+v %v", filtered, err)
		}
		if len(filtered.Cases) != 1 || filtered.Cases[0].ID != "fs.smoke" || filtered.Cases[0].EnvironmentProfile != "second" || filtered.SuiteFilters == nil || filtered.SuiteFilters.Tag != "read-write" {
			t.Fatalf("incorrect task or filter provenance: %+v", filtered)
		}
	})
}
