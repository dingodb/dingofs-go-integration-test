package cases

import (
	"context"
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
