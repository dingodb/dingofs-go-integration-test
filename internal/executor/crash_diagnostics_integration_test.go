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
	"testing"
)

type diagnosticLifecycleDriver struct {
	*crashFixtureDriver
	outcome string
}

func (d *diagnosticLifecycleDriver) Start(ctx context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	r, e := d.crashFixtureDriver.Start(ctx, g, c)
	if e != nil || d.starts != 3 {
		return r, e
	}
	e = filepath.WalkDir(filepath.Join(d.base, "shared-fs"), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() != "payload" {
			return nil
		}
		switch d.outcome {
		case "PARTIAL":
			return os.Truncate(path, 1234)
		case "EMPTY":
			return os.Truncate(path, 0)
		case "MISSING":
			return os.Remove(path)
		case "OTHER_CONTENT":
			f, e := os.OpenFile(path, os.O_WRONLY, 0)
			if e != nil {
				return e
			}
			_, e = f.WriteAt([]byte("bad"), 0)
			return errors.Join(e, f.Close())
		}
		return nil
	})
	return r, e
}
func (d *diagnosticLifecycleDriver) Stop(ctx context.Context, r environment.Resource) error {
	if d.outcome == "final-cleanup-error" && d.starts >= 4 {
		return errors.New("injected final client cleanup failure")
	}
	return d.crashFixtureDriver.Stop(ctx, r)
}
func runDiagnosticLifecycle(t *testing.T, id, outcome string) (report.Report, *diagnosticLifecycleDriver, string) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	t.Helper()
	base, output := t.TempDir(), t.TempDir()
	fsroot := filepath.Join(base, "shared-fs")
	if e := os.Mkdir(fsroot, 0700); e != nil {
		t.Fatal(e)
	}
	if outcome == "helper-cleanup-error" {
		if e := os.WriteFile(filepath.Join(fsroot, ".fixture-close-delay-client2"), []byte("6s"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	d := &diagnosticLifecycleDriver{crashFixtureDriver: &crashFixtureDriver{remountDriver: remountDriver{base: base}, faultErr: outcome == "fault-error"}, outcome: outcome}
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
  diagnostic:
    consistency_contract: final-consistency
    consistency_window: 10s
    clients:
      client1: {profile: baseline, dummy_server_port: 11101}
      client2: {profile: baseline, dummy_server_port: 11102}
    cases: [%s, data.overwrite_visibility]
suites:
  observations: {groups: [diagnostic]}
run:
  output: %s
  timeout: 60s
  jobs: 1
  group_jobs: 1
`, filepath.Join(base, "work"), id, output)
	p := filepath.Join(base, "config.yaml")
	if e := os.WriteFile(p, []byte(conf), 0600); e != nil {
		t.Fatal(e)
	}
	bin, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	engine := runner.Engine{DriverFactory: func(environment.GroupSpec) environment.Driver { return d }}
	result, e := engine.Run(context.Background(), runner.Options{AllowProcessFault: true, ConfigPath: p, SuiteName: "observations", HelperPath: bin})
	if e != nil {
		t.Fatal(e)
	}
	return result, d, fsroot
}
func TestDiagnosticLifecycleRetainsObservedDataAndNeverPassesSuite(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, id := range []string{"data.close_only_crash_diagnostic", "data.open_unsynced_crash_diagnostic"} {
		for _, outcome := range []string{"FULL", "PARTIAL", "EMPTY", "MISSING", "OTHER_CONTENT", "fault-error"} {
			t.Run(id+"/"+outcome, func(t *testing.T) {
				r, d, root := runDiagnosticLifecycle(t, id, outcome)
				if len(r.Cases) != 2 || d.faults != 1 {
					t.Fatalf("fault missing: %+v", r.Cases)
				}
				c := r.Cases[0]
				if outcome == "fault-error" {
					if c.Status != report.Error || r.Cases[1].Status != report.Blocked || r.ExitCode() != 2 {
						t.Fatalf("unknown fault observed: %+v", r.Cases)
					}
				} else {
					if c.Status != report.Observed || c.Diagnostic == nil || c.Diagnostic.Outcome != outcome || r.Cases[1].Status != report.Pass || r.ExitCode() != 3 || r.SuiteComplete || r.Diagnostics == nil || r.Diagnostics.Observed != 1 || c.VerifiedBytes != 0 {
						t.Fatalf("bad diagnostic: %+v summary=%+v exit=%d", r.Cases, r.Diagnostics, r.ExitCode())
					}
				}
				instance := filepath.Join(root, ".dingofs-test", r.RunID, c.InstanceID)
				if _, e := os.Stat(filepath.Join(instance, ".owner")); e != nil {
					t.Fatal("diagnostic owner removed", e)
				}
				if outcome != "MISSING" {
					if _, e := os.Stat(filepath.Join(instance, "payload")); e != nil {
						t.Fatal("diagnostic data removed", e)
					}
				}
				output := filepath.Dir(r.Groups[0].ResourceJournal)
				b, e := os.ReadFile(filepath.Join(output, c.InstanceID+"-writer-before-events.json"))
				if e != nil {
					t.Fatal(e)
				}
				var events []executor.Event
				if e = json.Unmarshal(b, &events); e != nil {
					t.Fatal(e)
				}
				payloadWrites, release := 0, 0
				for _, event := range events {
					if event.Op == "release_file" {
						release++
					}
					if event.Path == "payload" {
						if event.Op != "write" || event.Final == nil {
							t.Fatalf("extra pre-fault payload operation: %+v", event)
						}
						payloadWrites++
						if id == "data.open_unsynced_crash_diagnostic" && *event.Final {
							t.Fatal("open payload closed before fault")
						}
					}
					if event.Op == "close" {
						t.Fatal("fault helper closed through protocol")
					}
				}
				if payloadWrites != 256 || release != 1 {
					t.Fatalf("wrong boundary writes=%d release=%d", payloadWrites, release)
				}
				if _, e = os.Stat(filepath.Join(output, c.InstanceID+"-writer-reclaim-events.json")); !os.IsNotExist(e) {
					t.Fatal("diagnostic was reclaimed", e)
				}
			})
		}
	}
}

func TestDiagnosticCleanupFailureCannotRemainObserved(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, _ := runDiagnosticLifecycle(t, "data.close_only_crash_diagnostic", "helper-cleanup-error")
	if r.Cases[0].Status != report.Error || r.ExitCode() != 2 || r.Cases[0].Diagnostic == nil || !r.Cases[0].Diagnostic.Completed || len(r.CleanupErrors) == 0 {
		t.Fatalf("cleanup error hidden by observation: status=%s diagnostic=%+v cleanup=%v", r.Cases[0].Status, r.Cases[0].Diagnostic, r.CleanupErrors)
	}
	if r.Cases[1].Status != report.Blocked {
		t.Fatal("next case was dispatched after cleanup failure")
	}
}

func TestDiagnosticFinalGroupCleanupIsErrorInSummary(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, _ := runDiagnosticLifecycle(t, "data.close_only_crash_diagnostic", "final-cleanup-error")
	c := r.Cases[0]
	if c.Status != report.Error || c.Diagnostic == nil || !c.Diagnostic.Completed || c.Diagnostic.Outcome != "FULL" || r.Diagnostics == nil || r.Diagnostics.Observed != 0 || r.Diagnostics.Errors != 1 || r.ExitCode() != 2 {
		t.Fatalf("final cleanup hidden: status=%s summary=%+v cleanup=%v", c.Status, r.Diagnostics, r.CleanupErrors)
	}
}
