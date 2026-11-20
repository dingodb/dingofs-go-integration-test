package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

type countingChunkReader struct {
	Client
	CTOReader
	MetadataClient
	BoundaryClient
	reads   int
	corrupt bool
}

func (r *countingChunkReader) DigestFirstOpen(ctx context.Context, name string) (string, int64, executor.OpResult, error) {
	r.reads++
	h, n, result, e := r.CTOReader.DigestFirstOpen(ctx, name)
	if r.corrupt && r.reads == 1 {
		h = "0000000000000000000000000000000000000000000000000000000000000000"
	}
	return h, n, result, e
}

func TestChunkCacheMatrixChecksHotAndColdReaders(t *testing.T) {
	for _, badCold := range []bool{false, true} {
		f := &ctoMutationFixture{localMetadata: localMetadata{localClient{t.TempDir()}}, reads: map[int]int{}, seen: map[int][]byte{}, mode: "ok"}
		hot := &countingChunkReader{Client: f, CTOReader: f, MetadataClient: f, BoundaryClient: f}
		cold := &countingChunkReader{Client: f, CTOReader: f, MetadataClient: f, BoundaryClient: f, corrupt: badCold}
		checks := []string{"publish/v1", "publish/v2", "publish/v3", "publish/v4", "guard/hot", "guard/cold"}
		for _, phase := range []string{"hot-v1", "hot-v2", "hot-v3", "hot-v4", "cold-v4"} {
			for _, prefix := range []string{"first-open/", "content/", "metadata/", "eof/", "read/", "stable/"} {
				checks = append(checks, prefix+phase)
			}
		}
		ledger, e := check.New(check.Spec{Required: checks})
		if e != nil {
			t.Fatal(e)
		}
		// This fixture verifies first-read content and hot/cold coverage, not throughput.
		// Race instrumentation must be able to digest each 64 MiB generation.
		c := &CaseContext{Client: f, Reader: hot, Clients: map[string]Client{"client1": f, "client2": hot, "client3": cold}, Checks: ledger, Seed: 7, ConsistencyContract: "close-to-open", ConsistencyWindow: 10 * time.Second}
		err := ChunkCacheMatrix(context.Background(), c)
		if badCold {
			if err == nil || cold.reads != 1 {
				t.Fatalf("bad cold read accepted: %v reads=%d", err, cold.reads)
			}
		} else if err != nil || hot.reads < 4 || cold.reads == 0 || ledger.Finish().Status != report.Pass {
			t.Fatalf("matrix failed: %v hot=%d cold=%d %+v", err, hot.reads, cold.reads, ledger.Finish())
		}
	}
}
