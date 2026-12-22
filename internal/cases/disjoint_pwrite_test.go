package cases

import (
	"context"
	"slices"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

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
	c.ReaderBoundary = droppedPeerBlock{c.ReaderBoundary.(sparseLocal)}
	c.ConsistencyContract = "final-consistency"
	c.ConsistencyWindow = 10 * time.Millisecond
	if err := tc.Run(context.Background(), c); err == nil || ledger.Finish().Status != report.Fail {
		t.Fatalf("accepted an acknowledged but unwritten block: %v", err)
	}
}

type recordingBlockReader struct {
	sparseLocal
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
		reader := &recordingBlockReader{sparseLocal: c.ReaderBoundary.(sparseLocal)}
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
