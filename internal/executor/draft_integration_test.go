package executor_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/evidence"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

// Use a temporary mount and the real helper subprocess, never a cluster.
func TestDraftManagedSession(t *testing.T) {
	root := t.TempDir()
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	write := func(name string, b []byte) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"profiles/clients/local.yaml", "profiles/topologies/single-client.yaml"} {
		data, err := os.ReadFile("../../configs/" + file)
		if err != nil {
			t.Fatal(err)
		}
		write(file, data)
	}
	src, err := os.ReadFile("../../docs/case-authoring/repeated_read.yaml")
	if err != nil {
		t.Fatal(err)
	}
	src = bytes.Replace(src, []byte("data.repeated_read"), []byte("test.draft_session"), 1)
	draft, err := cases.CompileDraft("draft.yaml", src)
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	write("environments/local.yaml", []byte(fmt.Sprintf(`version: 1
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: %s
  mds: ["127.0.0.1:6700"]
  clients:
    instances: {client1: {}}
    settings:
      binary: /fixture/client
      work_root: %s
      lifecycle: {health_timeout: 20s, unmount_timeout: 4s, stop_timeout: 12s, cleanup_timeout: 20s}
`, fixtureDingo(t), work)))
	t.Chdir(root)
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, fail := range []bool{false, true} {
		driver := &matrixDriver{root: work, fail: fail}
		engine := runner.Engine{Kind: "fixture", DriverFactory: func(environment.GroupSpec) environment.Driver { return driver }}
		r, err := engine.Run(t.Context(), runner.Options{HelperPath: bin, Draft: draft, DraftProfile: "single.no-cache.stage-off", EnvironmentPath: "environments/local.yaml", StrictCoverage: true, RunType: "dev", Timeout: 20 * time.Second})
		if len(r.Cases) != 1 || len(driver.starts) != 1 || len(driver.stops) != 1 {
			t.Fatalf("draft session: %v cases=%d starts=%d stops=%d errors=%v", err, len(r.Cases), len(driver.starts), len(driver.stops), r.Cases)
		}
		c := r.Cases[0]
		if c.ID != draft.ID() || len(c.StepExecutions) != 4 || r.Environment["draft_case"] != c.ID {
			t.Fatalf("lost draft steps: %v %+v", err, c)
		}
		if fail {
			if c.Status == report.Pass || c.StepExecutions[0].Status != "NOT_RUN" {
				t.Fatalf("startup failure: %+v", c)
			}
		} else if err != nil || c.Status != report.Pass || c.VerifiedBytes != 65536 || len(c.Checks) != 6 {
			t.Fatalf("draft result: %v %+v", err, c)
		}
		if !fail {
			if evidence.Verdict(r, c) == nil {
				t.Fatal("formal evidence verifier accepted draft")
			}
			c.Checks = c.Checks[:1]
			if evidence.VerifyExecution(r, c, draft) == nil {
				t.Fatal("accepted a draft with missing checks")
			}
		}
		if _, err := os.Stat(filepath.Join(r.Environment["output"], "report.json")); err != nil {
			t.Fatal(err)
		}
	}
}
