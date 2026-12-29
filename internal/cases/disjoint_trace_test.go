package cases

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/steptrace"
)

// Hold one odd block inside the second helper while all other writes may finish.
type heldPeerWrite struct {
	*disjointLocal
	release    chan struct{}
	lastWrite  chan time.Time
	digestRead chan time.Time
}

func (w heldPeerWrite) WriteSharedAtSync(ctx context.Context, path string, offset int64, data []byte) (executor.OpResult, error) {
	if offset == 4096 {
		select {
		case <-w.release:
		case <-ctx.Done():
			return executor.OpResult{}, ctx.Err()
		}
	}
	r, err := w.disjointLocal.WriteSharedAtSync(ctx, path, offset, data)
	if offset == 4096 {
		w.lastWrite <- time.Now()
	}
	return r, err
}

func (w heldPeerWrite) DigestFile(ctx context.Context, path string) (string, int64, executor.OpResult, error) {
	select {
	case w.digestRead <- time.Now():
	default:
	}
	return w.sparseLocal.DigestFile(ctx, path)
}

func TestDisjointTraceShowsWaitingWriterBeforeFinalObservation(t *testing.T) {
	tc, _ := Lookup("data.disjoint_pwrite")
	l, _ := check.New(tc.Spec)
	c := successfulCaseContext(t, tc.ID, l)
	release := make(chan struct{})
	lastWrite, digestRead := make(chan time.Time, 1), make(chan time.Time, 1)
	c.ReaderBoundary = heldPeerWrite{c.ReaderBoundary.(*disjointLocal), release, lastWrite, digestRead}
	c.ConsistencyContract = "final-consistency"
	c.ConsistencyWindow = time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	records := make(chan steptrace.Record, 128)
	ctx = steptrace.WithRecorder(ctx, &steptrace.Recorder{Checks: l.StepChecks, Emit: func(r steptrace.Record) error { records <- r; return nil }})
	done := make(chan struct{})
	var runErr error
	go func() {
		defer close(done)
		runErr = tc.Run(ctx, c)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	var starts, finished = map[string]bool{}, map[string]bool{}
	for len(starts) != 8 || len(finished) != 7 {
		select {
		case r := <-records:
			if r.ID == "verify" || (r.ID == "concurrent-write" && r.Status == "PASS") {
				t.Fatal("verification advanced during blocked write", r)
			}
			if r.ParentID != "concurrent-write" {
				continue
			}
			switch r.Status {
			case "START":
				starts[r.ID] = true
			case "PASS":
				finished[r.ID] = true
			default:
				t.Fatal("unexpected writer evidence", r)
			}
		case <-done:
			t.Fatalf("case exited while writer held: %v", runErr)
		case <-ctx.Done():
			t.Fatalf("partial writes not observable: started=%v finished=%v", starts, finished)
		}
	}
	for i := range 8 {
		want := fmt.Sprintf("concurrent-write/client%d-block-%d-offset-%d", 1+i%2, i, i*4096)
		if !starts[want] || finished[want] != (i != 1) {
			t.Fatalf("wrong writer for %s: started=%v finished=%v", want, starts, finished)
		}
	}
	close(release)
	select {
	case <-done:
		if runErr != nil {
			t.Fatal(runErr)
		}
	case <-ctx.Done():
		t.Fatal("case did not finish after release")
	}
	if len(digestRead) != 1 || len(lastWrite) != 1 {
		t.Fatalf("missing boundary evidence: digest calls=%d held write returns=%d", len(digestRead), len(lastWrite))
	}
	if observed := (<-digestRead).Sub(<-lastWrite); observed < 0 || observed >= c.ConsistencyWindow {
		t.Fatalf("digest read %v after last write, must be non-negative and less than %v", observed, c.ConsistencyWindow)
	}
	close(records)
	waiterEnded, verifyStarted, digestCompleted, readBlocks := false, false, false, 0
	for r := range records {
		if r.ID == "concurrent-write/client2-block-1-offset-4096" && r.Status == "PASS" {
			waiterEnded = true
		}
		if r.ID == "verify" && r.Status == "START" {
			if !waiterEnded {
				t.Fatal("verification began before waiting branch completed")
			}
			verifyStarted = true
		}
		if r.ID == "verify/client2-digest-1" && r.Attempt == 1 && r.Status == "PASS" {
			digestCompleted = true
		}
		if r.ParentID == "verify" && r.Status == "PASS" && strings.Contains(r.ID, "block-") {
			if !digestCompleted {
				t.Fatal("block read before digest request completed")
			}
			readBlocks++
		}
	}
	if !verifyStarted || readBlocks != 8 {
		t.Fatalf("verify started=%t traced read blocks=%d", verifyStarted, readBlocks)
	}
}
