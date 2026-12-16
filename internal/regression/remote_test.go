package regression

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/portlease"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case WorkerFlag:
			if err := Serve(context.Background(), os.Stdin, os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			os.Exit(0)
		case "--internal-check-local":
			if err := executor.ServeCheckLocal(os.Stdin); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			os.Exit(0)
		case "--internal-port-lease":
			if err := portlease.Serve(os.Stdin, os.Stdout); err != nil {
				os.Exit(2)
			}
			os.Exit(0)
		}
	}
	os.Exit(m.Run())
}

// Exercise both real locks and worker IPC while replacing SSH and the Dingo
// metadata CLI with local fixtures. The client intentionally does not exist.
func TestWorkerRoundTripAndDroppedResponse(t *testing.T) {
	t.Run("legacy", func(t *testing.T) { checkWorkerRoundTrip(t, 1) })
	t.Run("common-inventory", func(t *testing.T) { checkWorkerRoundTrip(t, 2) })
	t.Run("v3", func(t *testing.T) { checkWorkerRoundTrip(t, 3) })
}

func checkWorkerRoundTrip(t *testing.T, version int) {
	common := version >= 2
	profiles, err := os.ReadFile("../../configs/profiles/clients/local.yaml")
	if err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("RUNNER_FIXTURE", bin)
	t.Setenv("DINGOFS_ENV_LOCK_DIR", filepath.Join(dir, "controller-locks"))
	for _, path := range []string{"profiles", "runs", "node"} {
		if err = os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write("ssh", `#!/bin/sh
set -eu
for arg; do last="$arg"; done
if [ "$DROP_RESPONSE" = deployment ]; then
  echo 'host key verification failed sensitive-banner' >&2
  exit 255
fi
if [ "$last" = "--internal-regression" ]; then
  if [ "$DROP_RESPONSE" = yes ]; then
    "$RUNNER_FIXTURE" --internal-regression >/dev/null
    echo 'connection reset sensitive-banner' >&2
    exit 255
  fi
  exec "$RUNNER_FIXTURE" --internal-regression
fi
printf 'READY\n%s\n' "$RUNNER_FIXTURE"
`)
	write("dingo", `#!/bin/sh
echo '[{"fs_name":"fixture"}]'
`)
	write("profiles/local.yaml", string(profiles))
	route := fmt.Sprintf("{controller: node, environment: ../worker.yaml, work_root: %s/node}", dir)
	if common {
		route = "{controller: node, resources: {clients: [client1]}}"
	}
	write("runs/full.yaml", fmt.Sprintf(`version: 3
routes:
  worker: %s
selections:
  - config: ../suite.yaml
    suites: [smoke]
    route: worker
`, route))
	write("suite.yaml", `version: 4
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
run: {timeout: 15s}
`)
	inventory := fmt.Sprintf(`environment:
  id: local-test
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: %[1]s/dingo
  mds: [127.0.0.1:1]
  clients:
    settings:
      binary: %[1]s/missing-client
      base_config: %[1]s/base.conf
      work_root: %[1]s/work
      runtime:
        ports: {range: [12000,12100]}
    instances:
      client1: {}
`, dir)
	main := strings.Replace(inventory, "  clients:", "  hosts: {node: {address: test@worker.invalid}}\n  clients:", 1)
	if common {
		main = "version: 2\n" + strings.Replace(main, "  mode: managed\n", fmt.Sprintf("  workers: {node: {work_root: %[1]s/node, dingo_binary: %[1]s/dingo}}\n", dir), 1)
		main = strings.Replace(main, "    instances:\n      client1: {}", "    managed_hosts: [node]", 1)
	} else {
		write("worker.yaml", inventory)
	}
	if version == 3 {
		main = strings.Split(main, "  clients:")[0] + fmt.Sprintf(`  managed:
    hosts: [node]
    binary: %[1]s/missing-client
    base_config: %[1]s/base.conf
    work_root: %[1]s/work
    port_range: [12000,12100]
`, dir)
		main = strings.Replace(main, "version: 2", "version: 3", 1)
	}
	write("main.yaml", main)
	run := func(id string) State {
		t.Helper()
		var log bytes.Buffer
		q := Request{Resume: id, Options: runner.Options{RunFile: "runs/full.yaml", EnvironmentPath: "main.yaml", HelperPath: bin, LockWaitSet: true}}
		if code, _ := Execute(t.Context(), q, &log, &log); code != 2 {
			t.Fatalf("unexpected exit %d %s", code, &log)
		}
		_, suffix, ok := strings.Cut(log.String(), "regression_id=")
		if !ok {
			t.Fatal(&log)
		}
		db, err := open(strings.Fields(suffix)[0])
		if err != nil {
			t.Fatal(err)
		}
		defer db.lock.Close()
		s, err := db.load()
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	t.Setenv("DROP_RESPONSE", "no")
	s := run("")
	a := s.Attempts[0]
	if a.Cleanup != "ready" || a.Results[0].Status != report.Blocked || !strings.Contains(a.Problem, "missing-client") {
		t.Fatalf("worker did not return clean evidence %+v", a)
	}
	for _, path := range []string{os.Getenv("DINGOFS_ENV_LOCK_DIR"), filepath.Join(dir, "node/environment-locks")} {
		state, err := envlock.Status(envlock.Spec{ID: "local-test", Directory: path})
		if err != nil || state.Status != "ready" || state.Held || state.Owner.RunID == "" {
			t.Fatalf("invalid lease %v %+v", err, state)
		}
	}
	if s = run(s.ID); len(s.Attempts) != 2 || s.Attempts[1].Cleanup != "ready" {
		t.Fatal("cannot resume on worker")
	}
	t.Setenv("DROP_RESPONSE", "deployment")
	rejected := run("")
	rawRejection, _ := json.Marshal(rejected)
	if bytes.Contains(rawRejection, []byte("sensitive-banner")) || !bytes.Contains(rawRejection, []byte("host key verification failed")) || rejected.Attempts[0].Path != "" {
		t.Fatal("unsafe deployment error or invalid child link")
	}
	t.Setenv("DROP_RESPONSE", "yes")
	s = run("")
	a = s.Attempts[0]
	raw, _ := json.Marshal(a)
	if files, _ := filepath.Glob(filepath.Join(a.Remote, "output/runs/*/report.json")); len(files) != 1 {
		t.Fatal("worker did not finish before response was dropped")
	}
	if a.Cleanup != "unverified" || a.Results[0].Status != report.Error || bytes.Contains(raw, []byte("sensitive-banner")) {
		t.Fatalf("unconfirmed remote run accepted %s", raw)
	}
	if s = run(s.ID); s.Attempts[1].Cleanup != "not-started" || s.Attempts[1].Results[0].Status != report.Blocked {
		t.Fatal("lost response did not quarantine controller")
	}
}
