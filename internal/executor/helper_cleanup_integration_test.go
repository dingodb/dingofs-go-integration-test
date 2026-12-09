package executor_test

import (
	"bufio"
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// These fixtures keep runner, supervisor, helper and target I/O real. Only
// the close response is delayed to model a slow filesystem cleanup boundary.
func runHelperCleanupFixture(t *testing.T, budget string, delays map[string]string, readerUnavailable, cancelOnClose bool) (report.Report, *remountDriver, string) {
	t.Helper()
	base, output := t.TempDir(), t.TempDir()
	fsroot := filepath.Join(base, "shared-fs")
	if err := os.Mkdir(fsroot, 0700); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"client1", "client2"} {
		if err := os.Symlink(fsroot, filepath.Join(base, role)); err != nil {
			t.Fatal(err)
		}
	}
	for role, delay := range delays {
		if err := os.WriteFile(filepath.Join(fsroot, ".fixture-close-delay-"+role), []byte(delay), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if readerUnavailable {
		if err := os.WriteFile(filepath.Join(fsroot, ".fixture-reader-unavailable"), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	config := fmt.Sprintf(`version: 3
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: `+fixtureDingo(t)+`
  mds: ["127.0.0.1:6700"]
  clients:
    instances: {client1: {}, client2: {}, client3: {}}
    settings:
      binary: /fixture/client
      work_root: %s
      lifecycle: {health_timeout: 10s, unmount_timeout: 1s, stop_timeout: 1s, cleanup_timeout: %s}
profiles:
  baseline: {cache_store: disk, enable_cache: false, enable_stage: false, cache_group: "", vfs_data_writeback: false}
groups:
  cleanup:
    clients:
      client1: {profile: baseline, dummy_server_port: 11101}
      client2: {profile: baseline, dummy_server_port: 11102}
    cases: [data.fsync_visibility, data.overwrite_visibility]
run:
  output: %s
  timeout: 60s
  seed: 1
  jobs: 1
  group_jobs: 1
`, filepath.Join(base, "work"), budget, output)
	path := filepath.Join(base, "config.yaml")
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runDone := make(chan struct{})
	var barrier chan error
	if cancelOnClose {
		barrier = make(chan error, 1)
		go func() {
			tick := time.NewTicker(10 * time.Millisecond)
			defer tick.Stop()
			deadline := time.NewTimer(60 * time.Second)
			defer deadline.Stop()
			for {
				select {
				case <-tick.C:
					if _, err := os.Stat(filepath.Join(fsroot, ".fixture-close-started-client2")); err == nil {
						cancel()
						barrier <- nil
						return
					}
				case <-deadline.C:
					cancel()
					barrier <- fmt.Errorf("reader did not reach close barrier")
					return
				case <-runDone:
					barrier <- fmt.Errorf("runner finished before reader reached close barrier")
					return
				}
			}
		}()
	}
	driver := &remountDriver{base: base}
	engine := runner.Engine{DriverFactory: func(environment.GroupSpec) environment.Driver { return driver }}
	result, err := engine.Run(ctx, runner.Options{ConfigPath: path, GroupName: "cleanup", HelperPath: bin})
	close(runDone)
	if barrier != nil {
		if err := <-barrier; err != nil {
			t.Fatalf("%v: cases=%+v cleanup=%v", err, result.Cases, result.CleanupErrors)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	if driver.starts != 2 || driver.stops != 2 {
		t.Fatalf("clients not reclaimed: starts=%d stops=%d", driver.starts, driver.stops)
	}
	return result, driver, fsroot
}

func assertCleanupCloseEvent(t *testing.T, result report.Report, role string) {
	t.Helper()
	path := filepath.Join(result.Environment["output"], result.Cases[0].InstanceID+"-"+role+"-events.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var events []executor.Event
	if err := json.Unmarshal(data, &events); err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 || events[len(events)-1].Op != "close" || events[len(events)-1].Error != "" {
		t.Fatalf("%s did not complete close: %+v", role, events)
	}
}

// Read the same instance journal exposed to operators through report.json.
func phaseProgress(t *testing.T, r report.Report) []string {
	t.Helper()
	c := r.Cases[0]
	f, err := os.Open(filepath.Join(r.Environment["output"], c.PhaseJournal))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var progress []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var rec report.PhaseRecord
		if err := json.Unmarshal(scanner.Bytes(), &rec); err != nil {
			t.Fatal(err)
		}
		if rec.RunID != r.RunID || rec.SessionID != c.SessionID || rec.InstanceID != c.InstanceID || rec.CaseID != c.ID {
			t.Fatalf("journal belongs to another case: %+v", rec)
		}
		if (rec.State == "unknown" || rec.State == "failed") && rec.Error == "" {
			t.Fatalf("journal lost operation error: %+v", rec)
		}
		progress = append(progress, rec.Phase+"/"+rec.ActorID+"/"+rec.State)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return progress
}

func TestDualHelperCleanupUsesConfiguredBudget(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, fsroot := runHelperCleanupFixture(t, "7s", map[string]string{"client1": "6s"}, false, false)
	if !r.Passed() || r.Groups[0].State != "Closed" || r.Cases[1].InstanceID == "" {
		t.Fatalf("configured cleanup budget did not allow continuation: cases=%+v groups=%+v cleanup=%v", r.Cases, r.Groups, r.CleanupErrors)
	}
	for _, c := range r.Cases {
		if _, err := os.Stat(filepath.Join(fsroot, ".dingofs-test", r.RunID, c.InstanceID)); !os.IsNotExist(err) {
			t.Fatalf("successful case namespace not removed: %v", err)
		}
	}
}

func TestDualHelperCleanupBudgetsAreIndependent(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, _ := runHelperCleanupFixture(t, "2s", map[string]string{"client2": "1.2s", "client1": "1.2s"}, false, false)
	if !r.Passed() || r.Groups[0].State != "Closed" {
		t.Fatalf("reader consumed writer budget: cases=%+v cleanup=%v", r.Cases, r.CleanupErrors)
	}
	assertCleanupCloseEvent(t, r, "client2")
	assertCleanupCloseEvent(t, r, "client1")
}

func TestDualHelperCleanupTimeoutRetainsEvidenceAndQuarantines(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, fsroot := runHelperCleanupFixture(t, "2s", map[string]string{"client2": "3s", "client1": "1s"}, false, false)
	if len(r.CleanupErrors) == 0 || !strings.Contains(strings.Join(r.CleanupErrors, " "), "context deadline exceeded") || r.Groups[0].State != "Quarantined" {
		t.Fatalf("cleanup deadline ignored: groups=%+v cleanup=%v", r.Groups, r.CleanupErrors)
	}
	if r.Cases[0].Status != report.Pass || r.Cases[1].Status != report.Inconclusive || r.Cases[1].InstanceID != "" {
		t.Fatalf("unsafe continuation after cleanup failure: %+v", r.Cases)
	}
	assertCleanupCloseEvent(t, r, "client1")
	phases := phaseProgress(t, r)
	tail := []string{"cleanup/client2/intent", "cleanup/client2/unknown", "cleanup/client1/intent", "cleanup/client1/succeeded"}
	if len(phases) < len(tail) || !slices.Equal(phases[len(phases)-len(tail):], tail) {
		t.Fatalf("unconfirmed reader cleanup: %v", phases)
	}
	payload := filepath.Join(fsroot, ".dingofs-test", r.RunID, r.Cases[0].InstanceID, "payload")
	if info, err := os.Stat(payload); err != nil || info.Size() != 4<<20 {
		t.Fatalf("writer evidence lost after reader cleanup failure: %v", err)
	}
}

func TestDualHelperCleanupAfterReaderStartFailure(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, fsroot := runHelperCleanupFixture(t, "7s", map[string]string{"client1": "6s"}, true, false)
	if r.Cases[0].Status != report.Error || !strings.Contains(strings.Join(r.Cases[0].Errors, " "), "fixture reader unavailable") || len(r.CleanupErrors) != 0 {
		t.Fatalf("writer rollback ignored cleanup budget: cases=%+v cleanup=%v", r.Cases, r.CleanupErrors)
	}
	assertCleanupCloseEvent(t, r, "client1")
	want := []string{"startup/client1/intent", "startup/client1/succeeded", "startup/client2/intent", "startup/client2/failed", "cleanup/client1/intent", "cleanup/client1/succeeded"}
	if phases := phaseProgress(t, r); !slices.Equal(phases, want) {
		t.Fatalf("reader startup failure: %v", phases)
	}
	if _, err := os.Stat(filepath.Join(fsroot, ".dingofs-test", r.RunID, r.Cases[0].InstanceID)); !os.IsNotExist(err) {
		t.Fatalf("writer rollback retained namespace: %v", err)
	}
}

func TestDualHelperCleanupContinuesAfterCancellation(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, _ := runHelperCleanupFixture(t, "2s", map[string]string{"client2": "1.2s", "client1": "1.2s"}, false, true)
	if !r.Cancelled || r.Cases[0].Status != report.Pass || len(r.CleanupErrors) != 0 || r.Groups[0].State != "Closed" {
		t.Fatalf("cancellation interrupted cleanup: cases=%+v groups=%+v cleanup=%v cancelled=%v", r.Cases, r.Groups, r.CleanupErrors, r.Cancelled)
	}
	assertCleanupCloseEvent(t, r, "client2")
	assertCleanupCloseEvent(t, r, "client1")
}
