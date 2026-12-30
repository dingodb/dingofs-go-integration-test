package executor_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func startHistoryHelper(t *testing.T, mount, role, id string) *executor.Supervisor {
	t.Helper()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	h, e := executor.Start(t.Context(), binary, executor.StartSpec{
		RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test",
		ActorID: role, Mount: mount, OutputDir: t.TempDir(), RequestTimeout: 10 * time.Second,
		JoinExisting: role != "client1", MetadataCase: id,
	})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := h.Close(context.Background()); e != nil {
			t.Error(e)
		}
	})
	return h
}

// Use independent helper processes with one temporary filesystem. Only
// mount identity is supplied by the test binary, never the file operations.
func runHistoryCase(t *testing.T, id string) []report.VisibilityObservation {
	t.Helper()
	tc, ok := cases.Lookup(id)
	if !ok {
		t.Fatal("missing case", id)
	}
	ledger, err := check.New(tc.Spec)
	if err != nil {
		t.Fatal(err)
	}
	var observations []report.VisibilityObservation
	mount := t.TempDir()
	writer := startHistoryHelper(t, mount, "client1", id)
	var reader cases.Client
	if len(tc.Execution.RequiredRoles()) >= 2 {
		reader = startHistoryHelper(t, mount, "client2", id)
	}
	c := &cases.CaseContext{
		Clients: map[string]cases.Client{"client1": writer},
		Client:  writer, Reader: reader, WriterRenameReplace: writer, Checks: ledger,
		Seed: 20260810, ConsistencyContract: "final-consistency",
		ConsistencyWindow: time.Millisecond, Observations: &observations,
	}
	if reader != nil {
		c.Clients["client2"] = reader
	}
	if len(tc.Execution.RequiredRoles()) == 3 {
		c.Clients["client3"] = startHistoryHelper(t, mount, "client3", id)
	}
	if err = tc.Run(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	if result := ledger.Finish(); result.Status != report.Pass {
		t.Fatalf("ledger: %+v", result)
	}
	return observations
}

func TestPwriteHistoryWithHelpers(t *testing.T) {
	observations := runHistoryCase(t, "data.pwrite_history")
	count := 0
	for _, op := range observations {
		if op.Length == 4096 && op.Errno == 0 && op.Elapsed > op.RoundStartedElapsed && len(op.Digest) == 64 {
			count++
		}
	}
	if count != 36 {
		t.Fatalf("expected 36 complete writes, got %d", count)
	}
}

func TestPwriteHistoryRejectsInvalidIntervals(t *testing.T) {
	bin, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		path string
		off  int64
		n    int
	}{
		{"range-1", -4096, 4096}, {"range-1", 1, 4096}, {"range-1", 32768, 4096}, {"range-1", 0, 4095},
		{"range-2", 0, 4096}, {"other", 0, 4096},
	} {
		t.Run(fmt.Sprintf("%s-%d-%d", tc.path, tc.off, tc.n), func(t *testing.T) {
			s, e := executor.Start(t.Context(), bin, executor.StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: "client1", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: 5 * time.Second, MetadataCase: "data.pwrite_history"})
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close(context.Background())
			for path, n := range map[string]int{"range-1": 32768, "range-2": 32767, "other": 32768} {
				if op, e := s.WriteFile(t.Context(), path, make([]byte, n)); e != nil || op.Errno != 0 {
					t.Fatalf("prepare %s: %+v %v", path, op, e)
				}
			}
			if op, e := s.PwriteBlockOnce(t.Context(), "range-1", 7*4096, make([]byte, 4096)); e != nil || op.Bytes != 4096 || op.Errno != 0 {
				t.Fatalf("valid final block: %+v %v", op, e)
			}
			if op, e := s.PwriteBlockOnce(t.Context(), tc.path, tc.off, make([]byte, tc.n)); e == nil && op.Errno == 0 {
				t.Errorf("accepted invalid operation: %+v", tc)
			}
		})
	}
}

func TestStrictRenameWithHelpers(t *testing.T) {
	observations := runHistoryCase(t, "meta.rename_overwrite_strict")
	count := 0
	for _, op := range observations {
		if op.Phase == "concurrent-read" {
			if op.Length != 1<<20 || op.Errno != 0 {
				t.Fatalf("unexpected sample %+v", op)
			}
			count++
		}
	}
	if count == 0 {
		t.Fatal("no concurrent samples")
	}
	t.Logf("verified %d reads during 200 publications", count)
}

func TestMetadataP0WithHelpers(t *testing.T) {
	for _, id := range []string{"fs.metadata_single", "fs.metadata_errno", "meta.directory_reuse_visibility", "fs.hardlink_failure_integrity", "meta.rmdir_create_race", "meta.unlink_unlink_race", "meta.rename_rename_race", "meta.rmdir_rmdir_race", "meta.rename_create_race", "meta.unlink_recreate_race", "meta.link_unlink_race", "meta.chmod_access_race", "meta.xattr_update_race"} {
		t.Run(id, func(t *testing.T) { runHistoryCase(t, id) })
	}
}
