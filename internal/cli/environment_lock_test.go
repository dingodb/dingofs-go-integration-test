package cli

import (
	"bytes"
	"context"
	"dingofs-test/internal/envlock"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunAnnouncesOutputBeforeLockWait(t *testing.T) {
	spec := envlock.Spec{ID: "busy", Directory: t.TempDir()}
	t.Setenv("DINGOFS_ENVIRONMENT_ID", spec.ID)
	t.Setenv("DINGOFS_ENV_LOCK_DIR", spec.Directory)
	lease, err := envlock.Acquire(context.Background(), spec, envlock.Owner{RunID: "other-run"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close(true, "")

	output := filepath.Join(t.TempDir(), "test results")
	args := []string{"run", "--mount", "/unused", "--output", output, "--lock-wait", "0s"}
	var stdout, stderr bytes.Buffer
	if code := Main(context.Background(), args, &stdout, &stderr); code != 2 {
		t.Fatalf("expected a busy environment, got exit %d: %s", code, &stderr)
	}
	dirs, err := os.ReadDir(output)
	if err != nil || len(dirs) != 1 || !dirs[0].IsDir() {
		t.Fatalf("expected one run directory: %v, %v", dirs, err)
	}
	runID := dirs[0].Name()
	dir := filepath.Join(output, runID)
	if !strings.HasPrefix(stderr.String(), "run_id="+runID+" output="+dir+"\nrun_name=") || !strings.Contains(stderr.String(), "_busy_fs.smoke_"+runID[:8]+" execution_id="+runID+"\nwaiting for environment busy:") {
		t.Fatalf("expected run directory before lock wait on stderr, got %q", &stderr)
	}
	if !strings.HasPrefix(stdout.String(), "report: "+filepath.Join(dir, "report.json")+"\n") {
		t.Fatalf("unexpected result on stdout: %q", &stdout)
	}
}

func TestEnvironmentStatusAndRecovery(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "cli-test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", dir)
	spec := envlock.Spec{ID: "cli-test", Directory: dir}
	lease, err := envlock.Acquire(context.Background(), spec, envlock.Owner{RunID: "previous", Task: "build-42"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close(true, "")
	var out, stderr bytes.Buffer
	if code := Main(context.Background(), []string{"environment", "status"}, &out, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	var state envlock.State
	if err := json.Unmarshal(out.Bytes(), &state); err != nil || !state.Held || state.Owner.Task != "build-42" {
		t.Fatal(state, err)
	}
	args := []string{"environment", "recover", "--expected-run", "previous", "--reason", "resources verified"}
	if code := Main(context.Background(), args, &out, &stderr); code == 0 {
		t.Fatal("active task recovered")
	}
	if err := lease.Close(false, "residual"); err != nil {
		t.Fatal(err)
	}
	if code := Main(context.Background(), []string{"environment", "recover", "--expected-run", "previous"}, &out, &stderr); code == 0 {
		t.Fatal("recovered without verification reason")
	}
	out.Reset()
	if code := Main(context.Background(), args, &out, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	if err := json.Unmarshal(out.Bytes(), &state); err != nil || state.Held || state.Status != "ready" {
		t.Fatal(state, err)
	}
}
