package executor_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/dingofs"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/evidence"
	"dingofs-test/internal/runner"
)

// Only mount identity and startup observations are simulated. Use the real
// suite, profile renderer, supervisor protocol, filesystem calls and verdicts.
type rangeDriver struct{ remountDriver }

func (d *rangeDriver) Start(ctx context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	r, e := d.remountDriver.Start(ctx, g, c)
	if e == nil {
		r.Launch.Observed = configfile.Redact(dingofs.ProfileFlags(g.Profiles[c.Profile]))
	}
	return r, e
}

func TestRangeIOManagedSuite(t *testing.T) {
	checkManagedIOSuite(t, "range-io", 6, 4)
}
func TestMappedIOManagedSuite(t *testing.T) {
	checkManagedIOSuite(t, "mapped-io", 2, 2)
}
func checkManagedIOSuite(t *testing.T, name string, count, clients int) {
	t.Helper()
	suite, err := filepath.Abs("../../configs/suites/data/" + name + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	// The suite's relative output path is resolved against the process directory.
	t.Chdir(base)
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	root := filepath.Join(base, "shared-fs")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"client1", "client2"} {
		if err := os.Symlink(root, filepath.Join(base, role)); err != nil {
			t.Fatal(err)
		}
	}
	env := filepath.Join(base, "environment.yaml")
	conf := fmt.Sprintf(`environment:
  id: range-test
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: %q
  mds: ["127.0.0.1:6700"]
  clients:
    instances: {client1: {}, client2: {}}
    settings: {binary: /fixture/client, work_root: %q, runtime: {ports: {range: [32700, 32750]}}}
`, fixtureDingo(t), filepath.Join(base, "work"))
	if err := os.WriteFile(env, []byte(conf), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	d := &rangeDriver{remountDriver{base: base}}
	engine := runner.Engine{DriverFactory: func(environment.GroupSpec) environment.Driver { return d }}
	r, err := engine.Run(t.Context(), runner.Options{ConfigPath: suite, SuiteName: name, EnvironmentPath: env, HelperPath: bin, StrictCoverage: true})
	if err != nil || len(r.Cases) != count {
		t.Fatalf("run: %v, cases=%d errors=%v", err, len(r.Cases), r.Errors)
	}
	for _, c := range r.Cases {
		if c.ConsistencyContract != cases.CloseToOpen || c.PublicationWindow != 0 {
			t.Fatalf("%s wrong contract %s window=%s", c.ID, c.ConsistencyContract, c.PublicationWindow)
		}
		if e := evidence.Verdict(r, c); e != nil {
			t.Fatalf("%s: %v %v", c.ID, e, c.Errors)
		}
		step := "reverse"
		if c.ID == "io.mmap_truncate" {
			step = "change"
		}
		if c.ID == "io.mmap_msync" || c.ID == "io.direct_buffered" {
			step = "size32"
		}
		for _, role := range []string{"client1", "client2"} {
			requireHelperStep(t, c, step, role, "client_io")
		}
		if _, e := os.Stat(filepath.Join(root, ".dingofs-test", r.RunID, c.InstanceID)); !os.IsNotExist(e) {
			t.Fatalf("%s incomplete cleanup: %v", c.ID, e)
		}
	}
	if !r.Passed() || d.starts != clients || d.stops != clients {
		t.Fatalf("starts=%d stops=%d errors=%v cleanup=%v", d.starts, d.stops, r.Errors, r.CleanupErrors)
	}
}
