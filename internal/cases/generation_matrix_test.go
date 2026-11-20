package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

func TestGenerationMatrixChecksEveryHotAndColdVersion(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		base := localClient{t.TempDir()}
		writer := serialMatrixWriter{&stageSyncClient{localClient: base}}
		hot := &sizeTransitionReader{serialMatrixReader: &serialMatrixReader{localMetadata: localMetadata{base}}, corrupt: corrupt}
		cold := &sizeTransitionReader{serialMatrixReader: &serialMatrixReader{localMetadata: localMetadata{base}}}
		ledger, e := check.New(check.Spec{Required: []string{"initial-published", "hot-all-generations", "cold-final", "hot-remounted", "hot-after-remount"}})
		if e != nil {
			t.Fatal(e)
		}
		remounted := false
		c := &CaseContext{Client: writer, Reader: hot, Clients: map[string]Client{"client1": writer, "client2": hot, "client3": cold}, Checks: ledger, Seed: 7, ConsistencyContract: "close-to-open", ConsistencyWindow: time.Second, parameters: map[string]string{"version_size": "64KiB", "shrink_size": "16KiB", "iterations": "5"}, RestartClient: func(context.Context, string) (Client, error) { remounted = true; return hot, nil }}
		err := GenerationMatrix(context.Background(), c)
		if corrupt {
			if err == nil || remounted {
				t.Fatalf("corrupt hot read accepted: err=%v remounted=%v", err, remounted)
			}
		} else if err != nil || !remounted || ledger.Finish().Status != report.Pass {
			t.Fatalf("matrix failed: %v remounted=%v %+v", err, remounted, ledger.Finish())
		}
	}
}
