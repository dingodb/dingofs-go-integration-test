package executor_test

import (
	"context"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/runner"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRenameObservationsLinkToOperationTiming(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	shared, paths, output := t.TempDir(), t.TempDir(), t.TempDir()
	writer, reader := filepath.Join(paths, "client1"), filepath.Join(paths, "client2")
	for _, mount := range []string{writer, reader} {
		if err := os.Symlink(shared, mount); err != nil {
			t.Fatal(err)
		}
	}
	config := filepath.Join(t.TempDir(), "timing.yaml")
	text := fmt.Sprintf(`version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: %s}
      client2: {mount: %s}
groups:
  timing:
    clients:
      client1: {}
      client2: {}
    cases: [meta.rename_visibility, meta.directory_tree_rename_visibility]
run:
  output: %s
`, writer, reader, output)
	if err := os.WriteFile(config, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	result, err := runner.Run(context.Background(), runner.Options{ConfigPath: config, GroupName: "timing", HelperPath: bin, Timeout: 15 * time.Second})
	if err != nil || !result.Passed() || len(result.Cases) != 2 {
		t.Fatalf("changed existing case outcome: %+v %v", result, err)
	}
	for _, c := range result.Cases {
		var events []executor.Event
		raw, err := os.ReadFile(filepath.Join(result.Environment["output"], c.InstanceID+"-client2-events.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(raw, &events); err != nil {
			t.Fatal(err)
		}
		for _, o := range c.Observations {
			raw, err := json.Marshal(o)
			if err != nil {
				t.Fatal(err)
			}
			var ot struct {
				PhaseOrigin  int64         `json:"phase_started_unix_nano"`
				RoundStarted time.Duration `json:"round_started_elapsed"`
			}
			if err := json.Unmarshal(raw, &ot); err != nil {
				t.Fatal(err)
			}
			if ot.PhaseOrigin <= 0 || ot.RoundStarted <= 0 || ot.RoundStarted > o.Elapsed {
				t.Fatalf("observation clock absent: %s", raw)
			}
			matched := 0
			for _, e := range events {
				if e.Phase != o.Phase || e.Attempt != o.Attempt {
					continue
				}
				matched++
				if e.Timing == nil || e.Timing.PhaseOriginUnixNano != ot.PhaseOrigin || e.Timing.StartedElapsed < ot.RoundStarted || e.Timing.CompletedElapsed > o.Elapsed || e.Timing.CompletedElapsed-e.Timing.StartedElapsed != e.Timing.Duration {
					t.Fatalf("request not enclosed by matching round: obs=%+v event=%+v timing=%+v", o, e, e.Timing)
				}
			}
			if matched == 0 {
				t.Fatalf("no request associated with %s phase=%s attempt=%d", c.ID, o.Phase, o.Attempt)
			}
		}
	}
}
