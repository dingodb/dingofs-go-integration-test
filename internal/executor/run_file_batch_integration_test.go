package executor_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"dingofs-test/internal/environment"
	"dingofs-test/internal/runner"
)

func TestRunFileReusesManagedClientAcrossSuites(t *testing.T) {
	dir := t.TempDir()
	work := t.TempDir()
	t.Setenv("DINGOFS_ENV_LOCK_DIR", dir)
	write := func(name, content string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	env := write("environment.yaml", fmt.Sprintf(`environment:
  id: batch-test
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: %q
  mds: ["127.0.0.1:6700"]
  clients:
    instances: {client1: {}}
    settings: {binary: /fixture/client, work_root: %q}
`, fixtureDingo(t), work))
	write("suite.yaml", `version: 4
default_profile: common
profiles:
  plain: {cache_store: none, enable_cache: false, enable_stage: false, cache_group: "", vfs_data_writeback: false}
environment_profiles:
  common: {clients: {client1: {profile: plain}}}
suites:
  smoke: {run_on_profiles: default, cases: [fs.smoke]}
  integration: {run_on_profiles: all, cases: [fs.smoke, data.overwrite]}
run: {jobs: 1}
`)
	manifest := write("run.yaml", fmt.Sprintf(`version: 1
selections:
  - {config: suite.yaml, suite: smoke}
  - {config: suite.yaml, suite: integration}
run: {output: %q, timeout: 30s}
`, filepath.Join(dir, "out")))
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	driver := &matrixDriver{root: work}
	engine := runner.Engine{Kind: "fixture", DriverFactory: func(environment.GroupSpec) environment.Driver { return driver }}
	opts := runner.Options{RunFile: manifest, EnvironmentPath: env, HelperPath: bin}
	r, err := engine.Run(context.Background(), opts)
	if err != nil || !r.Passed() || len(r.Groups) != 1 || len(r.Cases) != 2 || len(driver.starts) != 1 || len(driver.stops) != 1 {
		t.Fatalf("err=%v errors=%v groups=%d cases=%d starts=%d stops=%d", err, r.Errors, len(r.Groups), len(r.Cases), len(driver.starts), len(driver.stops))
	}
	for _, c := range r.Cases {
		if c.ID == "fs.smoke" {
			if len(c.SelectionSources) != 2 || c.SelectionSources[0].Suite != "smoke" || c.SelectionSources[1].Suite != "integration" {
				t.Fatalf("overlapping task sources: %+v", c.SelectionSources)
			}
		} else if len(c.SelectionSources) != 1 || c.Suite != "integration" {
			t.Fatalf("single suite task sources: %+v", c.SelectionSources)
		}
	}
}
