package executor_test

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/runner"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type multiFixtureDriver struct{ remountDriver }

func (d *multiFixtureDriver) Start(ctx context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	resource, err := d.remountDriver.Start(ctx, g, c)
	if c.Role == "client3" {
		resource.MountID = 101
		resource.Identity.MountID = 101
		resource.Identity.Device = "0:101"
	}
	return resource, err
}

func TestMultiReaderRunnerUsesThreeHelpersAndCleansOwner(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	base, output := t.TempDir(), t.TempDir()
	fsroot := filepath.Join(base, "shared-fs")
	if err := os.Mkdir(fsroot, 0700); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"client1", "client2", "client3"} {
		if err := os.Symlink(fsroot, filepath.Join(base, role)); err != nil {
			t.Fatal(err)
		}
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
  baseline: {cache_store: disk, enable_cache: false, enable_stage: false, cache_group: "", vfs_data_writeback: false}
groups:
  multi:
    clients:
      client1: {profile: baseline, dummy_server_port: 11101}
      client2: {profile: baseline, dummy_server_port: 11102}
      client3: {profile: baseline, dummy_server_port: 11103}
    cases: [data.multi_reader_visibility]
run:
  output: %s
  timeout: 30s
  seed: 17
  jobs: 1
  group_jobs: 1
`, filepath.Join(base, "work"), output)
	path := filepath.Join(base, "config.yaml")
	if err := os.WriteFile(path, []byte(conf), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	driver := &multiFixtureDriver{remountDriver: remountDriver{base: base}}
	engine := runner.Engine{DriverFactory: func(environment.GroupSpec) environment.Driver { return driver }}
	result, err := engine.Run(context.Background(), runner.Options{ConfigPath: path, GroupName: "multi", HelperPath: bin})
	if err != nil || !result.Passed() || len(result.Cases) != 1 || driver.starts != 3 || driver.stops != 3 {
		t.Fatalf("multi execution: err=%v report=%+v starts=%d stops=%d", err, result, driver.starts, driver.stops)
	}
	c := result.Cases[0]
	requireHelperStep(t, c, "publish", "client1", "write")
	requireHelperStep(t, c, "readers", "client2", "read")
	requireHelperStep(t, c, "readers", "client3", "read")
	for _, event := range c.StepExecutions[1].HelperEvents {
		if event.Actor != "client2" && event.Actor != "client3" {
			t.Fatalf("observer phase has unexpected actor: %+v", event)
		}
	}
	if c.VerifiedBytes != 2*65536 || len(c.Checks) != 4 || result.Groups[0].State != "Closed" {
		t.Fatalf("missing validation or cleanup: case=%+v group=%+v", c, result.Groups[0])
	}
	for _, role := range []string{"client1", "client2", "client3"} {
		assertCleanupCloseEvent(t, result, role)
		data, err := os.ReadFile(filepath.Join(result.Environment["output"], c.InstanceID+"-"+role+"-events.json"))
		if err != nil {
			t.Fatal(err)
		}
		var events []executor.Event
		if err := json.Unmarshal(data, &events); err != nil {
			t.Fatal(err)
		}
		wanted, wantStep := "read", "readers"
		if role == "client1" {
			wanted, wantStep = "write", "publish"
		}
		found := false
		for _, event := range events {
			if event.Op == wanted {
				if event.StepID != wantStep {
					t.Fatalf("%s/%s sequence %d belongs to %q, want %q", role, event.Op, event.Seq, event.StepID, wantStep)
				}
				found = true
			}
		}
		if !found {
			t.Fatalf("%s missing %s events: %+v", role, wanted, events)
		}
	}
	if _, err := os.Stat(filepath.Join(fsroot, ".dingofs-test", result.RunID, c.InstanceID)); !os.IsNotExist(err) {
		t.Fatalf("owner namespace not removed: %v", err)
	}
}
