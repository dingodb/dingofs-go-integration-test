package executor_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/steptrace"
)

// Use the test Helper's mount-identity fixture but perform the actual reads
// and writes on disk. Corrupt one case's bytes between its write and read.
func TestFailedFromReplaysOnlyFailedInstanceAndRejectsDrift(t *testing.T) {
	dir := t.TempDir()
	mount := filepath.Join(dir, "client1")
	if err := os.Mkdir(mount, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "failed-selection")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", dir)
	config := filepath.Join(dir, "suite.yaml")
	body := fmt.Sprintf(`version: 4
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: %q}}}}
environment_profiles: {borrowed: {clients: {client1: {}}}}
suites:
  integration: {run_on_profiles: all, cases: [fs.smoke, data.overwrite]}
run: {output: %q, jobs: 1, seed: 313}
`, mount, filepath.Join(dir, "out"))
	if err := os.WriteFile(config, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	opts := runner.Options{ConfigPath: config, SuiteName: "integration", HelperPath: bin}
	var injectionErr error
	opts.OnStep = func(s steptrace.Record) {
		if s.CaseID != "fs.smoke" || s.ID != "write-v1" || s.Status != "PASS" {
			return
		}
		path := filepath.Join(posix.Namespace(mount, s.RunID, s.InstanceID), s.Path)
		b, err := os.ReadFile(path)
		if err != nil || len(b) == 0 {
			injectionErr = fmt.Errorf("failed fixture read: %v", err)
			return
		}
		b[0] ^= 1
		injectionErr = os.WriteFile(path, b, 0600)
	}
	original, err := runner.Run(context.Background(), opts)
	if err != nil || injectionErr != nil || len(original.Cases) != 2 || original.Cases[0].Status != report.Fail || original.Cases[1].Status != report.Pass {
		t.Fatalf("original err=%v injection=%v cases=%d errors=%v", err, injectionErr, len(original.Cases), original.Errors)
	}
	opts.OnStep = nil
	opts.FailedFrom = filepath.Join(original.Environment["output"], "report.json")
	replay, err := runner.Run(context.Background(), opts)
	if err != nil || !replay.Passed() || replay.ParentRun != original.RunID || replay.Seed != 313 || len(replay.Cases) != 1 || len(replay.Cases[0].SelectionSources) == 0 || !reflect.DeepEqual(replay.Cases[0].SelectionSources, original.Cases[0].SelectionSources) || replay.Cases[0].ID != "fs.smoke" || replay.Cases[0].InstanceID == original.Cases[0].InstanceID || replay.SelectionScope != "failed-tasks" {
		t.Fatalf("replay err=%v error=%v groups=%+v", err, replay.Errors, replay.Groups)
	}
	if err := os.WriteFile(filepath.Join(mount, ".fixture-mount-id"), []byte("105"), 0600); err != nil {
		t.Fatal(err)
	}
	changed, err := runner.Run(context.Background(), opts)
	if err != nil || changed.Passed() || len(changed.Groups) != 1 || !strings.Contains(strings.Join(changed.Groups[0].Errors, ";"), "original attached mount identity") || len(changed.Cases) != 1 || changed.Cases[0].InstanceID != "" {
		t.Fatalf("unexpected mount-change result err=%v errors=%v groups=%+v", err, changed.Errors, changed.Groups)
	}
	if err := os.WriteFile(config, []byte(strings.Replace(body, "seed: 313", "seed: 314", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	drift, err := runner.Run(context.Background(), opts)
	if err == nil || !strings.Contains(err.Error(), "effective configuration differs") || drift.EnvironmentLock != nil {
		t.Fatalf("configuration drift err=%v", err)
	}
}

func TestFailedFromRecreatesOnlyFailedManagedProfile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "managed-failed-selection")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", dir)
	cfg := filepath.Join(dir, "suite.yaml")
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	suite := fmt.Sprintf(`version: 4
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: %q
  mds: ["127.0.0.1:6700"]
  clients:
    settings: {binary: /fixture/client, work_root: %q}
    instances: {client1: {}}
profiles:
  disk: {cache_store: disk, enable_cache: true, enable_stage: false, cache_group: "", vfs_data_writeback: false}
  off: {cache_store: none, enable_cache: false, enable_stage: false, cache_group: "", vfs_data_writeback: false}
environment_profiles:
  disk: {clients: {client1: {profile: disk}}}
  off: {clients: {client1: {profile: off}}}
suites:
  integration: {run_on_profiles: all, cases: [fs.smoke]}
run: {output: %q, jobs: 1, group_jobs: 1, seed: 17}
`, fixtureDingo(t), dir, filepath.Join(dir, "out"))
	if err := os.WriteFile(cfg, []byte(suite), 0600); err != nil {
		t.Fatal(err)
	}
	driver := &matrixDriver{root: t.TempDir()}
	failOff := true
	engine := runner.Engine{Kind: "fixture", DriverFactory: func(g environment.GroupSpec) environment.Driver {
		driver.fail = failOff && g.Clients[0].Profile == "off"
		return driver
	}}
	o := runner.Options{ConfigPath: cfg, SuiteName: "integration", HelperPath: bin}
	original, err := engine.Run(context.Background(), o)
	if err != nil || len(original.Cases) != 2 || original.Cases[0].Status != report.Pass || original.Cases[1].Status != report.Blocked || len(driver.starts) != 2 {
		t.Fatalf("original err=%v groups=%+v", err, original.Groups)
	}
	failOff = false
	o.FailedFrom = filepath.Join(original.Environment["output"], "report.json")
	replay, err := engine.Run(context.Background(), o)
	if err != nil || !replay.Passed() || len(replay.Cases) != 1 || replay.Cases[0].GroupID != original.Cases[1].GroupID || len(driver.starts) != 3 || len(driver.stops) != 3 || replay.Seed != 17 || replay.ParentRun != original.RunID {
		t.Fatalf("replay err=%v errors=%v starts=%d stops=%d", err, replay.Errors, len(driver.starts), len(driver.stops))
	}
}
