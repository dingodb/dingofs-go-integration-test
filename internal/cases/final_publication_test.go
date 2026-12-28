package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

func TestCTOIgnoresLegacyFinalWindow(t *testing.T) {
	for _, mode := range []string{"ok", "corrupt", "missing", "stale-meta", "extra-eof"} {
		t.Run(mode, func(t *testing.T) {
			testCase, _ := Lookup("data.close_to_open_append_visibility")
			f := &ctoMutationFixture{localMetadata: localMetadata{localClient{t.TempDir()}}, reads: map[int]int{}, seen: map[int][]byte{}, mode: mode}
			ledger, _ := check.New(testCase.Spec)
			var observations []report.VisibilityObservation
			const window = 30 * time.Second
			err := testCase.Run(context.Background(), &CaseContext{Client: f, Reader: f, WriterMetadata: f.localMetadata, ReaderMetadata: f, WriterCTOMutation: f, ReaderBoundary: f, ReaderCTO: f, Checks: ledger, Seed: 7, ConsistencyContract: "final-consistency", ConsistencyWindow: window, Observations: &observations})
			if mode == "ok" {
				if err != nil || ledger.Finish().Status != report.Pass || len(observations) != 3 {
					t.Fatalf("err=%v observations=%d", err, len(observations))
				}
			} else if err == nil {
				t.Fatal("accepted final mismatch")
			}
			for _, o := range observations {
				if o.Attempt != 1 || o.RoundStartedElapsed >= window || o.Elapsed < o.RoundStartedElapsed || o.PhaseStartedUnixNano == 0 {
					t.Fatalf("invalid boundary evidence: %+v", o)
				}
			}
		})
	}
}
