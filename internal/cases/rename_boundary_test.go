package cases

import (
	"context"
	"errors"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

// Simulate a stale lookup even though readdir already lists only the new name.
type staleRenameLookup struct {
	treeLocal
	old, new string
}

func (r staleRenameLookup) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	meta, op, err := r.treeLocal.Stat(ctx, name)
	if err == nil && op.Errno == int(syscall.ENOENT) && name == r.old {
		return r.treeLocal.Stat(ctx, r.new)
	}
	return meta, op, err
}

func TestRenameBoundaryRecordsFailedChecks(t *testing.T) {
	for _, tc := range []struct{ id, old, new, phase, failure string }{
		{"meta.batch_namespace_visibility", "original-00", "new-00", "mutate", "mutate/paths"},
		{"meta.directory_tree_rename_visibility", "old-tree", "new-tree", "rename", "rename/old-absent"},
		{"meta.rename_recreate_old_visibility", "old", "new", "rename", "rename/old/absent"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			s, _ := Lookup(tc.id)
			w := treeLocal{localMetadata{localClient{t.TempDir()}}}
			r := staleRenameLookup{w, tc.old, tc.new}
			ledger, err := check.New(s.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var obs []report.VisibilityObservation
			err = s.Run(t.Context(), &CaseContext{
				Client: w, Reader: r, WriterMetadata: w, ReaderMetadata: r,
				WriterDirectory: w, ReaderDirectory: r, Checks: ledger,
				CacheBoundaries: []report.CacheBoundary{NewCacheBoundary("client2", DentryTTLFlag, 0, "test")},
				Seed:            7, ConsistencyContract: "final-consistency", ConsistencyWindow: time.Millisecond, Observations: &obs,
			})
			var mismatch *ConsistencyError
			if !errors.As(err, &mismatch) {
				t.Fatalf("expected boundary error, got %v", err)
			}
			result := ledger.Finish()
			var failed []string
			for _, c := range result.Checks {
				if !c.Passed {
					failed = append(failed, c.Key)
				}
			}
			if result.Status != report.Fail || !slices.Equal(failed, []string{tc.phase + "/converged", tc.failure}) {
				t.Fatalf("status=%s failed=%v", result.Status, failed)
			}
			observed := false
			for _, o := range obs {
				if phase, _, _ := strings.Cut(o.Phase, "/"); phase == tc.phase {
					observed = true
					if o.RoundStartedElapsed < time.Second {
						t.Fatalf("reader checked too early: %s", o.RoundStartedElapsed)
					}
				}
				if o.Attempt != 1 {
					t.Fatalf("unexpected retry: %+v", o)
				}
			}
			if !observed {
				t.Fatal("missing rename observation")
			}
		})
	}
}

func TestRenameWindow(t *testing.T) {
	c := CaseContext{ConsistencyContract: "final-consistency"}
	if got := c.renameWindow(10 * time.Second); got != 11*time.Second {
		t.Fatalf("default window %s", got)
	}
	c.CacheBoundaries = []report.CacheBoundary{NewCacheBoundary("client2", DentryTTLFlag, 0, "test")}
	if got := c.renameWindow(10 * time.Second); got != time.Second {
		t.Fatalf("zero TTL window %s", got)
	}
	c.ConsistencyContract = "close-to-open"
	if got := c.renameWindow(10 * time.Second); got != 10*time.Second {
		t.Fatalf("changed legacy window %s", got)
	}
}

type staleDeletedDestination struct{ localMetadata }

func (r staleDeletedDestination) Exists(ctx context.Context, name string) (bool, executor.OpResult, error) {
	if name == "new" {
		return true, executor.OpResult{}, nil
	}
	return r.localMetadata.Exists(ctx, name)
}

func TestRenameDeleteRestartsDentryBoundary(t *testing.T) {
	s, _ := Lookup("meta.rename_visibility")
	base := localMetadata{localClient{t.TempDir()}}
	ledger, _ := check.New(s.Spec)
	var obs []report.VisibilityObservation
	err := s.Run(t.Context(), &CaseContext{Client: base, Reader: staleDeletedDestination{base}, WriterMetadata: base, ReaderMetadata: base, Checks: ledger, Seed: 1,
		ConsistencyContract: CacheExpiry, ConsistencyWindow: time.Millisecond,
		CacheBoundaries: []report.CacheBoundary{NewCacheBoundary("client2", DentryTTLFlag, 0, "test")}, Observations: &obs})
	var mismatch *ConsistencyError
	result := ledger.Finish()
	if !errors.As(err, &mismatch) || result.Status != report.Fail {
		t.Fatalf("expected stale destination, got %v (%s)", err, result.Status)
	}
	seen := map[string]int{}
	for _, o := range obs {
		if o.Phase == "rename" || o.Phase == "delete" {
			seen[o.Phase]++
			if o.Attempt != 1 || o.RoundStartedElapsed < time.Second {
				t.Fatalf("incorrect boundary: %+v", o)
			}
		}
	}
	if seen["rename"] != 1 || seen["delete"] != 1 {
		t.Fatalf("unexpected observations: %v", seen)
	}
	var failed []string
	for _, c := range result.Checks {
		if !c.Passed {
			failed = append(failed, c.Key)
		}
	}
	if !slices.Equal(failed, []string{"reader-delete-converged", "reader-deleted"}) {
		t.Fatalf("failed checks %v", failed)
	}
}
