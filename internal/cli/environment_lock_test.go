package cli

import (
	"bytes"
	"context"
	"dingofs-test/internal/envlock"
	"encoding/json"
	"testing"
)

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
