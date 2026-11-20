package executor_test

import (
	"context"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAttachedRunnerWithRealHelper(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	bin, _ := os.Executable()
	r, err := runner.Run(context.Background(), runner.Options{Mount: t.TempDir(), OutputDir: t.TempDir(), HelperPath: bin, Timeout: 3 * time.Second})
	if err != nil || !r.Passed() {
		t.Fatalf("report=%+v err=%v", r, err)
	}
	if _, err = os.Stat(r.Environment["output"] + "/report.json"); err != nil {
		t.Fatal(err)
	}
}

func TestAttachedMixedCapabilitySkipsWithRealHelper(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	t.Setenv("DINGOFS_TEST_FIXTURE_DINGOFS", "1")
	bin, _ := os.Executable()
	dir := t.TempDir()
	path := filepath.Join(dir, "mixed.yaml")
	input := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: ` + t.TempDir() + `}
groups:
  mixed:
    clients:
      client1: {}
    cases: [data.remount_persistence, fs.smoke, data.fsync_crash_recovery]
suites:
  shared:
    groups: [mixed]
run: {output: ` + dir + `/results, timeout: 10s}
`
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := runner.Run(context.Background(), runner.Options{ConfigPath: path, SuiteName: "shared", HelperPath: bin})
	if err != nil || len(r.Cases) != 3 || r.ExitCode() != 0 || r.SuiteComplete {
		t.Fatalf("%+v %v", r, err)
	}
	if r.Cases[0].Status != report.Skip || r.Cases[1].Status != report.Pass || r.Cases[2].Status != report.Skip {
		t.Fatal(r.Cases)
	}
	if r.Cases[0].MissingCapabilities[0] != "client.remount" || r.Groups[0].PrepareCount != 1 || r.Groups[0].CloseCount != 1 {
		t.Fatal(r)
	}
	b, err := os.ReadFile(filepath.Join(r.Environment["output"], "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved report.Report
	if err = json.Unmarshal(b, &saved); err != nil || saved.SuiteComplete || saved.ExitCode() != 0 {
		t.Fatalf("saved %+v %v", saved, err)
	}
}
