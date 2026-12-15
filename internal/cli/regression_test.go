package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/envlock"
	"dingofs-test/internal/regression"
	"dingofs-test/internal/report"
)

// Use the real Runner up to the lock boundary. There is no SSH host, client,
// mount or live DingoFS service in this fixture.
func TestRegressionCLIAndResume(t *testing.T) {
	profiles, err := os.ReadFile("../../configs/profiles/clients/local.yaml")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	spec := envlock.Spec{ID: "fixture", Directory: t.TempDir()}
	t.Setenv("DINGOFS_ENV_LOCK_DIR", spec.Directory)
	lease, err := envlock.Acquire(t.Context(), spec, envlock.Owner{RunID: "holder"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close(true, "")
	if err = os.Mkdir("profiles", 0700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"profiles/local.yaml": string(profiles),
		"run.yaml":            "version: 3\nselections: [{config: suite.yaml, suites: [smoke]}]\n",
		"suite.yaml": `version: 4
profile_files: [profiles/local.yaml]
environment_profiles:
  single.local:
    clients:
      client1: {profile: no-cache-stage-off}
suites:
  smoke:
    coverage_rules:
      - profiles: [single.local]
        cases: [fs.smoke]
run: {timeout: 10s}
`,
		"env.yaml": `environment:
  id: fixture
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: /usr/bin/false
  mds: [127.0.0.1:1]
  clients:
    settings:
      binary: /nonexistent/client
      base_config: /nonexistent/base.conf
      work_root: /nonexistent/work
      runtime:
        ports: {range: [12000,12100]}
    instances:
      client1: {}
`,
	}
	for name, data := range files {
		if err = os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want int, match string, args ...string) {
		t.Helper()
		var out bytes.Buffer
		code := Main(t.Context(), args, &out, &out)
		if code != want || !strings.Contains(out.String(), match) {
			t.Fatalf("exit %d %s", code, out.String())
		}
	}
	check(0, "VALID", "validate", "--run-file", "run.yaml", "--environment", "env.yaml")
	check(0, "1 个独立用例", "plan", "--summary", "--run-file", "run.yaml", "--environment", "env.yaml")
	check(2, "unsupported", "run", "--upgrade", "--run-file", "run.yaml", "--environment", "env.yaml")
	check(2, "regression_id=", "run", "--run-file", "run.yaml", "--environment", "env.yaml", "--lock-wait", "0s")
	dirs, _ := filepath.Glob("output/regressions/*")
	if len(dirs) != 1 {
		t.Fatalf("unexpected directories %v", dirs)
	}
	id := filepath.Base(dirs[0])
	check(2, "regression_id=", "resume", "--run-id", id, "--lock-wait", "0s")
	data, err := os.ReadFile(filepath.Join(dirs[0], "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		regression.Summary
		Attempts []regression.Attempt
	}
	if json.Unmarshal(data, &v) != nil || len(v.Attempts) != 2 || v.ExecutedTasks != 0 || v.Statuses[report.Blocked] != 1 {
		t.Fatal("bad aggregate report")
	}
	for _, a := range v.Attempts {
		if !strings.Contains(a.Problem, "occupied") {
			t.Fatalf("unexpected error %s", a.Problem)
		}
		if _, err = os.Stat(filepath.Join(dirs[0], a.Path)); err != nil {
			t.Fatal(err)
		}
	}
	if err = os.WriteFile("suite.yaml", []byte(files["suite.yaml"]+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	check(2, "changed", "resume", "--run-id", id)
}
