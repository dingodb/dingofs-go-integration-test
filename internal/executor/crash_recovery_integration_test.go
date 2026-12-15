package executor_test

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type crashFixtureDriver struct {
	remountDriver
	faults            int
	faultErr, stopErr bool
	corrupt           bool
	deadMount         bool
}

func (d *crashFixtureDriver) Start(ctx context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	r, e := d.remountDriver.Start(ctx, g, c)
	if e != nil {
		return r, e
	}
	if d.starts == 3 {
		_ = os.Remove(filepath.Join(d.base, "shared-fs", ".fixture-writer-unavailable"))
	}
	r.Path = filepath.Join(d.base, g.SessionID, c.Role)
	if e = os.MkdirAll(filepath.Dir(r.Path), 0700); e != nil {
		return r, e
	}
	if e = os.Symlink(filepath.Join(d.base, "shared-fs"), r.Path); e != nil {
		return r, e
	}
	if d.corrupt && d.starts == 3 {
		_ = filepath.WalkDir(filepath.Join(d.base, "shared-fs"), func(path string, entry os.DirEntry, err error) error {
			if err == nil && entry.Name() == "payload" {
				f, e := os.OpenFile(path, os.O_WRONLY, 0)
				if e != nil {
					return e
				}
				_, e = f.WriteAt([]byte("corrupt"), 0)
				return errors.Join(e, f.Close())
			}
			return err
		})
	}
	r.CacheDir = g.RestartCacheDirs[c.Role]
	if r.CacheDir == "" {
		r.CacheDir = filepath.Join(d.base, "cache", g.SessionID+"-"+c.Role, "cache")
		e = os.MkdirAll(r.CacheDir, 0700)
	}
	return r, e
}
func (d *crashFixtureDriver) CrashWriter(_ context.Context, r environment.Resource) error {
	if r.Role != "client1" {
		return errors.New("wrong role")
	}
	d.faults++
	if d.deadMount {
		if e := os.WriteFile(filepath.Join(d.base, "shared-fs", ".fixture-writer-unavailable"), nil, 0600); e != nil {
			return e
		}
	}

	if d.faultErr {
		return errors.New("injected unknown exit")
	}
	return nil
}
func (d *crashFixtureDriver) Stop(ctx context.Context, r environment.Resource) error {
	if d.stopErr {
		return errors.New("injected stop failure")
	}
	return d.remountDriver.Stop(ctx, r)
}
func runCrashFixture(t *testing.T, mode string) (report.Report, *crashFixtureDriver, string) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	t.Helper()
	base, output := t.TempDir(), t.TempDir()
	fsroot := filepath.Join(base, "shared-fs")
	if e := os.Mkdir(fsroot, 0700); e != nil {
		t.Fatal(e)
	}
	if mode == "writeback" {
		if e := os.WriteFile(filepath.Join(fsroot, ".stats"), []byte("dingofs_disk_cache_0_stage_blocks : 0\n"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	d := &crashFixtureDriver{remountDriver: remountDriver{base: base}, faultErr: mode == "fault-error", stopErr: mode == "stop-error", corrupt: mode == "corrupt"}
	d.deadMount = mode == "dead-mount"
	if mode == "restart-error" {
		d.failAt = 3
	}
	conf := fmt.Sprintf(`version: 3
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
profiles:
  baseline: {cache_store: none, enable_cache: false, enable_stage: true, cache_group: "", vfs_data_writeback: false}
groups:
  crash:
    consistency_contract: final-consistency
    consistency_window: 10s
    clients:
      client1: {profile: baseline, dummy_server_port: 11101}
      client2: {profile: baseline, dummy_server_port: 11102}
    cases: [data.fsync_crash_recovery, data.overwrite_visibility]
run:
  output: %s
  timeout: 60s
  jobs: 1
  group_jobs: 1
`, filepath.Join(base, "work"), output)
	if mode == "writeback" {
		conf = strings.Replace(conf, "vfs_data_writeback: false", "vfs_data_writeback: true", 1)
	}
	p := filepath.Join(base, "config.yaml")
	if e := os.WriteFile(p, []byte(conf), 0600); e != nil {
		t.Fatal(e)
	}
	bin, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	engine := runner.Engine{DriverFactory: func(environment.GroupSpec) environment.Driver { return d }}
	result, e := engine.Run(context.Background(), runner.Options{AllowProcessFault: true, ConfigPath: p, GroupName: "crash", HelperPath: bin})
	if e != nil {
		t.Fatal(e)
	}
	if d.faults > 0 {
		for _, role := range []string{"writer-before", "reader-before"} {
			path := filepath.Join(filepath.Dir(result.Groups[0].ResourceJournal), result.Cases[0].InstanceID+"-"+role+"-events.json")
			b, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			var events []executor.Event
			if e = json.Unmarshal(b, &events); e != nil {
				t.Fatal(e)
			}
			for _, event := range events {
				if event.Op == "close" {
					t.Fatalf("ordinary close touched fault-path mount: %s", role)
				}
			}
		}
	}
	return result, d, fsroot
}
func TestManagedCrashRecoveryLifecycleAndReclaim(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, d, root := runCrashFixture(t, "ok")
	if len(r.Cases) != 2 || r.Cases[0].Status != report.Pass || r.Cases[1].Status != report.Pass || d.faults != 1 || d.starts != 4 || d.stops != 4 {
		t.Fatalf("bad recovery: cases=%+v starts=%d stops=%d faults=%d", r.Cases, d.starts, d.stops, d.faults)
	}
	evidence := r.Cases[0].Remount
	if evidence == nil || evidence.Crash == nil || evidence.Crash.ExitedAt == nil || evidence.Crash.CacheAfter == nil || evidence.Crash.CacheBefore != *evidence.Crash.CacheAfter || evidence.Crash.Signal != "SIGKILL" || evidence.Crash.RestartDuration <= 0 || evidence.Crash.VerifyDuration <= 0 || r.Cases[0].ConcurrencyMode != "RunAlone" || r.Cases[0].IsolationReason != "ClientLifecycle" {
		t.Fatalf("missing fault evidence: %+v", evidence)
	}
	for _, c := range r.Cases {
		if _, e := os.Stat(filepath.Join(root, ".dingofs-test", r.RunID, c.InstanceID)); !os.IsNotExist(e) {
			t.Fatalf("instance not reclaimed: %v", e)
		}
	}
}
func TestManagedCrashFailuresStopLaterCasesAndPreserveEvidence(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, mode := range []string{"fault-error", "restart-error", "stop-error"} {
		t.Run(mode, func(t *testing.T) {
			r, d, root := runCrashFixture(t, mode)
			if len(r.Cases) != 2 || r.Cases[0].Status != report.Error || r.Cases[1].Status != report.Blocked || d.faults != 1 || r.Groups[0].State != "Quarantined" {
				t.Fatalf("unsafe recovery: %+v faults=%d groups=%+v", r.Cases, d.faults, r.Groups)
			}
			if _, e := os.Stat(filepath.Join(root, ".dingofs-test", r.RunID, r.Cases[0].InstanceID, "payload")); e != nil {
				t.Fatalf("failed case evidence lost: %v", e)
			}
		})
	}
}

func TestManagedCrashBadRecoveredDataIsFailureAndRetained(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, root := runCrashFixture(t, "corrupt")
	if r.Cases[0].Status != report.Fail {
		t.Fatalf("bad recovered data was not FAIL: status=%s errors=%v", r.Cases[0].Status, r.Cases[0].Errors)
	}
	if _, e := os.Stat(filepath.Join(root, ".dingofs-test", r.RunID, r.Cases[0].InstanceID, "payload")); e != nil {
		t.Fatal("corruption evidence removed", e)
	}
}

func TestManagedCrashWritebackWaitsForStageDrain(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, _ := runCrashFixture(t, "writeback")
	if r.Cases[0].Status != report.Pass {
		t.Fatalf("writeback failed: %v", r.Cases[0].Errors)
	}
	e := r.Cases[0].Remount
	if e.StageAfter == nil || *e.StageAfter != 0 || e.StageBefore != nil || e.Crash.StageDrainDuration < time.Second {
		t.Fatalf("stage drain missing or fabricated pre-crash stage: %+v", e)
	}
}

func TestManagedCrashDisconnectedWriterDoesNotBlockRestart(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, _ := runCrashFixture(t, "dead-mount")
	if r.Cases[0].Status != report.Pass {
		t.Fatalf("disconnected old mount prevented recovery: %v", r.Cases[0].Errors)
	}
}
