package executor_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/steptrace"
)

func TestOverwriteReopenFailureReport(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	dir := t.TempDir()
	shared, reader := filepath.Join(dir, "client1"), filepath.Join(dir, "client2")
	if err := os.Mkdir(shared, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(shared, reader); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(t.TempDir(), "reopen.yaml")
	def := fmt.Sprintf(`version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: %s}
      client2: {mount: %s}
groups:
  reopen:
    clients:
      client1: {}
      client2: {}
    consistency_contract: final-consistency
    consistency_window: 10s
    cases: [data.overwrite_reopen_visibility]
run:
  output: %s
`, shared, reader, t.TempDir())
	if err := os.WriteFile(config, []byte(def), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var removed bool
	result, err := runner.Run(context.Background(), runner.Options{
		ConfigPath: config, GroupName: "reopen", HelperPath: bin, Timeout: time.Minute,
		OnStep: func(s steptrace.Record) {
			if s.ID == "overwrite-v2" && s.Status == "PASS" {
				path := filepath.Join(posix.Namespace(shared, s.RunID, s.InstanceID), "payload")
				if err := os.Remove(path); err != nil {
					t.Errorf("remove overwritten payload: %v", err)
				} else {
					removed = true
				}
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(result.Environment["output"], "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved report.Report
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if !removed || len(saved.Cases) != 1 || saved.Cases[0].Status != report.Fail {
		t.Fatalf("removed=%t reported cases=%+v", removed, saved.Cases)
	}
	steps := saved.Cases[0].StepExecutions
	want := []struct{ id, status string }{
		{"open-read-v1", "PASS"}, {"overwrite-v2", "PASS"},
		{"reopen-after-window", "FAIL"}, {"verify-v2", "NOT_RUN"},
	}
	if len(steps) != len(want) {
		t.Fatalf("step count = %d, want %d", len(steps), len(want))
	}
	for i, w := range want {
		if steps[i].ID != w.id || steps[i].Status != w.status {
			t.Fatalf("step %d = %s %s, want %s %s", i, steps[i].ID, steps[i].Status, w.id, w.status)
		}
	}
	checks := steps[2].Results
	if len(checks) != 1 || checks[0].Key != "reopened" || checks[0].Passed || checks[0].Actual != strconv.Itoa(int(syscall.ENOENT)) {
		t.Fatalf("reopen checks = %+v", checks)
	}
	if len(steps[3].Results) != 0 || len(steps[3].HelperEvents) != 0 {
		t.Fatalf("unexpected work in skipped verification: %+v", steps[3])
	}
}
