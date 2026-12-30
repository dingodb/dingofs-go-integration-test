package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

func TestDirectFinalBoundaries(t *testing.T) {
	for _, name := range []string{"metadata", "xattr", "bidirectional", "held"} {
		t.Run(name, func(t *testing.T) {
			keys := map[string][]string{
				"metadata":      {"baseline", "mutation", "same-inode", "ctime-forward", "mode-visible"},
				"xattr":         {"file-created", "xattr-set", "reader-value", "xattr-updated", "reader-updated", "xattr-removed", "reader-removed"},
				"bidirectional": {"full-created", "sub-read", "sub-created", "full-read", "full-overwrite", "sub-overwrite-read", "sub-removed", "full-absent"},
				"held":          {"v1-prefix-content", "overwrite-length", "held-read", "reopened", "reopen-length", "reopen-content"},
			}
			ledger, err := check.New(check.Spec{Required: keys[name]})
			if err != nil {
				t.Fatal(err)
			}
			var observations []report.VisibilityObservation
			c := &CaseContext{Checks: ledger, ConsistencyContract: "final-consistency", ConsistencyWindow: 5 * time.Millisecond, Observations: &observations}
			var run func(context.Context, *CaseContext) error
			want := 2
			switch name {
			case "metadata":
				h := &heldLocal{localClient: localClient{t.TempDir()}}
				c.Client, c.Reader, c.WriterMetadata, c.ReaderMetadata, c.WriterMode = h, h, h, h, h
				run = CTimeCrossClient
			case "xattr":
				s := newSemanticsClient()
				c.Client, c.Reader = s, s
				run = XattrCrossClientVisibility
				want = 3
			case "bidirectional":
				s := newSemanticsClient()
				c.Client, c.Reader = subdirView{s, ""}, subdirView{s, "scope"}
				run = SubdirBidirectionalVisibility
				want = 4
			case "held":
				// Snapshot reads model a remote reader whose already-open FD keeps
				// serving its old view until the descriptor is closed and reopened.
				h := &heldLocal{localClient: localClient{t.TempDir()}, snapshotReads: true}
				c.Client, c.Reader = h, h
				run = WriteDuringReadConsistency
				want = 2
			}
			start := time.Now()
			if err := run(context.Background(), c); err != nil {
				t.Fatal(err)
			}
			expectedObservations := want
			if name == "held" {
				expectedObservations += 2
			}
			if len(observations) != expectedObservations {
				t.Fatalf("boundaries=%d want %d", len(observations), expectedObservations)
			}
			if name == "held" {
				reopened := observations[len(observations)-1]
				if reopened.Phase != "reopened-fd-diagnostic" || len(reopened.PathMismatches) != 1 || reopened.PathMismatches[0] != "outcome=FULL_V2" || reopened.Digest == "" {
					t.Fatalf("reopened diagnostic = %+v", reopened)
				}
				diagnostic := observations[len(observations)-2]
				boundary := observations[1]
				if diagnostic.PhaseStartedUnixNano != boundary.PhaseStartedUnixNano || reopened.PhaseStartedUnixNano != boundary.PhaseStartedUnixNano ||
					diagnostic.RoundStartedElapsed < boundary.Elapsed || diagnostic.Elapsed < diagnostic.RoundStartedElapsed ||
					reopened.RoundStartedElapsed < diagnostic.Elapsed || reopened.Elapsed < reopened.RoundStartedElapsed {
					t.Fatalf("invalid overwrite observation timing: %+v", observations)
				}
				if diagnostic.Phase != "held-fd-diagnostic" || len(diagnostic.PathMismatches) != 1 || diagnostic.PathMismatches[0] != "outcome=FULL_V1" || diagnostic.Digest == "" {
					t.Fatalf("held diagnostic = %+v", diagnostic)
				}
			}
			if time.Since(start) < time.Duration(want)*c.ConsistencyWindow {
				t.Fatal("returned before final boundaries")
			}
		})
	}
}

type constantCTimeReader struct{ *heldLocal }

func (r constantCTimeReader) Stat(ctx context.Context, path string) (executor.FileMetadata, executor.OpResult, error) {
	m, result, err := r.heldLocal.Stat(ctx, path)
	m.CTimeUnixNano = 1
	return m, result, err
}

func TestCTimeRejectsFrozenTimestamp(t *testing.T) {
	h := &heldLocal{localClient: localClient{t.TempDir()}}
	tc, _ := Lookup("metadata.ctime_cross_client")
	l, err := check.New(tc.Spec)
	if err != nil {
		t.Fatal(err)
	}
	c := &CaseContext{Client: h, Reader: h, WriterMetadata: h, ReaderMetadata: constantCTimeReader{h}, WriterMode: h, Checks: l}
	if err := CTimeCrossClient(t.Context(), c); err == nil || l.Finish().Status != report.Fail {
		t.Fatalf("frozen ctime was accepted: %v", err)
	}
}
