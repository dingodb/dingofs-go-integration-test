package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"strings"
	"testing"
	"time"
)

func TestUnlinkRecreateVisibilityRejectsStalePreDeleteContent(t *testing.T) {
	testCase, ok := Lookup("data.unlink_recreate_visibility")
	if !ok {
		t.Fatal("unlink-recreate visibility case missing")
	}
	for _, stale := range []bool{false, true} {
		base := localClient{t.TempDir()}
		reader := Client(base)
		if stale {
			reader = &staleReader{Client: base}
		}
		ledger, err := check.New(testCase.Spec)
		if err != nil {
			t.Fatal(err)
		}
		runErr := testCase.Run(context.Background(), &CaseContext{
			Client:              base,
			Reader:              reader,
			Checks:              ledger,
			Seed:                7,
			ConsistencyWindow:   30 * time.Millisecond,
			ConsistencyContract: "bounded-convergence",
		})
		want := report.Pass
		if stale {
			want = report.Fail
		}
		if got := ledger.Finish(); got.Status != want {
			t.Fatalf("stale=%v status=%s checks=%+v err=%v", stale, got.Status, got.Checks, runErr)
		}
		if stale && (runErr == nil || !strings.Contains(runErr.Error(), "pre-delete version")) {
			t.Fatalf("stale pre-delete data was not identified: %v", runErr)
		}
	}
}
