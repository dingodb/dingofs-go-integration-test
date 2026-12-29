package cases

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

// Synthetic controller timings keep the fixture deterministic even with
// GOMAXPROCS=1. The actual block writes and readback use a local file.
type disjointLocal struct {
	sparseLocal
	mu     sync.Mutex
	events []executor.Event
	serial bool
}

func (d *disjointLocal) Events() []executor.Event {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.events)
}

func (d *disjointLocal) WriteAtSync(ctx context.Context, path string, offset int64, data []byte) (executor.OpResult, error) {
	return d.write(ctx, "pwrite_sync", path, offset, data)
}

func (d *disjointLocal) WriteSharedAtSync(ctx context.Context, path string, offset int64, data []byte) (executor.OpResult, error) {
	return d.write(ctx, "pwrite_shared_sync", path, offset, data)
}

func (d *disjointLocal) write(ctx context.Context, op, path string, offset int64, data []byte) (executor.OpResult, error) {
	r, err := d.sparseLocal.WriteAtSync(ctx, path, offset, data)
	i := int(offset / disjointBlockSize)
	start := time.Duration(i) * time.Millisecond
	if !d.serial {
		start = time.Duration(i/2) * time.Millisecond
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.events = append(d.events, executor.Event{
		Op: op, Path: path, Result: r, Phase: disjointWritePhase, Attempt: i + 1,
		Timing: &executor.OperationTiming{
			PhaseOriginUnixNano: 100, StartedElapsed: start, CompletedElapsed: start + time.Millisecond, Duration: time.Millisecond,
			Helper: &executor.HelperTiming{OperationExecuted: true, OperationDuration: time.Microsecond},
		},
	})
	return r, err
}

func TestDisjointPwriteRequiresCurrentControllerOverlap(t *testing.T) {
	tc, _ := Lookup("data.disjoint_pwrite")
	l, _ := check.New(tc.Spec)
	c := successfulCaseContext(t, tc.ID, l)
	if err := tc.Run(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	// Old successful events must not rescue a serial second batch.
	c.WriterBoundary.(*disjointLocal).serial = true
	c.ReaderBoundary.(*disjointLocal).serial = true
	l, _ = check.New(tc.Spec)
	c.Checks = l
	err := tc.Run(t.Context(), c)
	var incomplete *InconclusiveError
	if !errors.As(err, &incomplete) || !strings.Contains(err.Error(), "overlapping") {
		t.Fatalf("accepted adjacent controller windows: %v", err)
	}
	if r := l.Finish(); r.Status != report.Inconclusive || r.VerifiedBytes != disjointFileSize {
		t.Fatalf("correct readback without concurrency evidence: %+v", r)
	}
}

func TestDisjointPwriteRequiresCompleteHelperEvidence(t *testing.T) {
	tc, _ := Lookup("data.disjoint_pwrite")
	l, _ := check.New(tc.Spec)
	c := successfulCaseContext(t, tc.ID, l)
	if err := tc.Run(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	writes := [2][]executor.Event{c.WriterBoundary.(*disjointLocal).Events(), c.ReaderBoundary.(*disjointLocal).Events()}
	for name, invalidate := range map[string]func(*executor.Event){
		"other origin":          func(e *executor.Event) { e.Timing.PhaseOriginUnixNano++ },
		"helper skipped":        func(e *executor.Event) { e.Timing.Helper.OperationExecuted = false },
		"missing helper timing": func(e *executor.Event) { e.Timing.Helper = nil },
		"wrong role":            func(e *executor.Event) { e.Attempt-- },
		"missing block":         func(e *executor.Event) { e.Phase = "" },
		"zero duration":         func(e *executor.Event) { e.Timing.CompletedElapsed = e.Timing.StartedElapsed },
	} {
		t.Run(name, func(t *testing.T) {
			bad := writes
			bad[1] = slices.Clone(writes[1])
			event := &bad[1][0]
			timing, helper := *event.Timing, *event.Timing.Helper
			event.Timing, timing.Helper = &timing, &helper
			invalidate(event)
			if disjointRequestsOverlap(bad, "disjoint") {
				t.Fatal("accepted invalid request timing")
			}
		})
	}
}

type droppedPeerBlock struct{ sparseLocal }

func (w droppedPeerBlock) WriteSharedAtSync(ctx context.Context, path string, offset int64, data []byte) (executor.OpResult, error) {
	if offset == 4096 {
		return executor.OpResult{Bytes: int64(len(data))}, nil
	}
	return w.sparseLocal.WriteSharedAtSync(ctx, path, offset, data)
}

func TestDisjointPwriteRejectsAcknowledgedMissingBlock(t *testing.T) {
	tc, _ := Lookup("data.disjoint_pwrite")
	ledger, _ := check.New(tc.Spec)
	c := successfulCaseContext(t, tc.ID, ledger)
	c.ReaderBoundary = droppedPeerBlock{c.ReaderBoundary.(*disjointLocal).sparseLocal}
	c.ConsistencyContract = "final-consistency"
	c.ConsistencyWindow = 10 * time.Millisecond
	var incomplete *InconclusiveError
	if err := tc.Run(context.Background(), c); err == nil || errors.As(err, &incomplete) || ledger.Finish().Status != report.Fail {
		t.Fatalf("accepted an acknowledged but unwritten block: %v", err)
	}
}

type recordingBlockReader struct {
	*disjointLocal
	offsets []int64
}

func (r *recordingBlockReader) ReadAt(ctx context.Context, path string, offset int64, size int) ([]byte, executor.OpResult, error) {
	r.offsets = append(r.offsets, offset)
	return r.sparseLocal.ReadAt(ctx, path, offset, size)
}

func TestDisjointPwriteReproducibleRandomReads(t *testing.T) {
	run := func(seed uint64) []int64 {
		tc, _ := Lookup("data.disjoint_pwrite")
		ledger, _ := check.New(tc.Spec)
		c := successfulCaseContext(t, tc.ID, ledger)
		reader := &recordingBlockReader{disjointLocal: c.ReaderBoundary.(*disjointLocal)}
		c.ReaderBoundary = reader
		c.Seed = seed
		c.ConsistencyContract = "final-consistency"
		c.ConsistencyWindow = 10 * time.Millisecond
		if err := tc.Run(t.Context(), c); err != nil || ledger.Finish().Status != report.Pass {
			t.Fatalf("seed %d: %v", seed, err)
		}
		offsets := slices.Clone(reader.offsets)
		slices.Sort(offsets)
		if len(offsets) != disjointBlocks || slices.Equal(offsets, reader.offsets) {
			t.Fatalf("expected out-of-order reads: %v", reader.offsets)
		}
		for i, off := range offsets {
			if off != int64(i*disjointBlockSize) {
				t.Fatalf("missing block %d: %v", i, offsets)
			}
		}
		return reader.offsets
	}
	a, b, c := run(1), run(1), run(2)
	if !slices.Equal(a, b) || slices.Equal(a, c) {
		t.Fatalf("read order not controlled by seed: %v %v %v", a, b, c)
	}
}
