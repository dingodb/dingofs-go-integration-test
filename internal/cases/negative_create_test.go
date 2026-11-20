package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestNegativeDentryCreatePublish(t *testing.T) {
	for _, tc := range []struct {
		name, contract string
		stale          int
		want           report.Status
	}{
		{"immediate", "close-to-open", 0, report.Pass},
		{"bounded-stale", "bounded-convergence", 1, report.Pass},
		{"first-open-stale", "close-to-open", 1, report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testCase, ok := Lookup("meta.negative_dentry_create_publish")
			if !ok {
				t.Fatal("case missing")
			}
			base := localMetadata{localClient{t.TempDir()}}
			reader := &negativePublishReader{localMetadata: base, stale: tc.stale}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var observations []report.VisibilityObservation
			err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: reader, WriterMetadata: base, ReaderMetadata: reader, Checks: ledger, Seed: 5, ConsistencyWindow: 400 * time.Millisecond, ConsistencyContract: tc.contract, Observations: &observations})
			got := ledger.Finish()
			if got.Status != tc.want || (err != nil) != (tc.want == report.Fail) {
				t.Fatalf("status=%s err=%v", got.Status, err)
			}
			if len(observations) < 2 || observations[0].Phase != "negative-prime" || observations[0].Errno != int(syscall.ENOENT) {
				t.Fatalf("observations=%+v", observations)
			}
			if tc.want == report.Pass {
				if got.VerifiedBytes != 1<<20 {
					t.Fatalf("verified=%d", got.VerifiedBytes)
				}
				entries, e := os.ReadDir(base.dir)
				if e != nil || len(entries) != 0 {
					t.Fatalf("cleanup=%v err=%v", entries, e)
				}
			}
		})
	}
}
