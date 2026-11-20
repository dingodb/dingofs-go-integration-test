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

func TestStrictCTOMutationsThroughAttachedHelpers(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	shared, paths := t.TempDir(), t.TempDir()
	writer, reader := filepath.Join(paths, "client1"), filepath.Join(paths, "client2")
	for _, p := range []string{writer, reader} {
		if e := os.Symlink(shared, p); e != nil {
			t.Fatal(e)
		}
	}
	config := filepath.Join(t.TempDir(), "cto.yaml")
	text := fmt.Sprintf(`version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: %s}
      client2: {mount: %s}
groups:
  strict-mutations:
    clients:
      client1: {}
      client2: {}
    consistency_contract: final-consistency
    consistency_window: 10s
    cases: [data.close_to_open_shrink_visibility, data.close_to_open_extend_visibility, data.close_to_open_append_visibility, data.close_to_open_chunk_visibility]
run:
  output: %s
`, writer, reader, t.TempDir())
	if e := os.WriteFile(config, []byte(text), 0600); e != nil {
		t.Fatal(e)
	}
	bin, _ := os.Executable()
	result, e := runner.Run(context.Background(), runner.Options{ConfigPath: config, GroupName: "strict-mutations", HelperPath: bin, Timeout: 180 * time.Second})
	if e != nil || !result.Passed() || len(result.Cases) != 4 {
		t.Fatalf("runner mutation integration %+v %v", result, e)
	}
	for _, c := range result.Cases {
		events := func(actor string) []executor.Event {
			raw, e := os.ReadFile(filepath.Join(result.Environment["output"], c.InstanceID+"-"+actor+"-events.json"))
			if e != nil {
				t.Fatal(e)
			}
			var events []executor.Event
			if e = json.Unmarshal(raw, &events); e != nil {
				t.Fatal(e)
			}
			return events
		}
		writerEvents := events("client1")
		var publications []*executor.PublicationEvidence
		for _, event := range writerEvents {
			if event.Publication != nil {
				publications = append(publications, event.Publication)
				if event.Unknown || event.Error != "" || event.Result.Errno != 0 {
					t.Fatalf("mutation not confirmed %+v", event)
				}
			}
		}
		if len(publications) != 2 || publications[0].Sync || !publications[1].Sync {
			t.Fatalf("publication boundaries %+v", publications)
		}
		first := map[string]bool{}
		for _, event := range events("client2") {
			if event.Phase != "" && !first[event.Phase] {
				first[event.Phase] = true
				if event.Op != "digest_first_open" || event.Attempt != 1 {
					t.Fatalf("reader prewarmed before first open %+v", event)
				}
			}
		}
		if len(first) != 3 {
			t.Fatalf("phase coverage %v", first)
		}
	}
}
