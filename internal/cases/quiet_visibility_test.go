package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

func TestFinalConsistencyQuietRead(t *testing.T) {
	window := 20 * time.Millisecond
	start := time.Now()
	r := &finalSequenceReader{start: start, window: window}
	var observations []report.VisibilityObservation
	_, _, _, err := waitContent(context.Background(), r, "file", []byte("target"), window, start, "final-consistency", "quiet", &observations)
	if err != nil || r.calls != 1 || len(observations) != 1 || observations[0].RoundStartedElapsed < window {
		t.Fatalf("err=%v calls=%d observations=%+v", err, r.calls, observations)
	}
}

func TestTruncateAppendQuietPhases(t *testing.T) {
	for _, id := range []string{"data.truncate_append_visibility"} {
		t.Run(id, func(t *testing.T) {
			tc, ok := Lookup(id)
			if !ok {
				t.Fatal(id)
			}
			ledger, _ := check.New(tc.Spec)
			c := successfulCaseContext(t, id, ledger)
			c.ConsistencyContract = "final-consistency"
			c.ConsistencyWindow = 10 * time.Millisecond
			var obs []report.VisibilityObservation
			c.Observations = &obs
			if err := tc.Run(context.Background(), c); err != nil {
				t.Fatal(err)
			}
			if ledger.Finish().Status != report.Pass {
				t.Fatal("case failed")
			}
			phases := map[string]int{}
			for _, o := range obs {
				phases[o.Phase]++
				if o.RoundStartedElapsed < c.ConsistencyWindow {
					t.Fatalf("early reader access: %+v", o)
				}
			}
			if len(phases) != 5 {
				t.Fatalf("phases=%v", phases)
			}
			for phase, n := range phases {
				if n != 1 {
					t.Fatalf("%s observations=%d", phase, n)
				}
			}
		})
	}
}

func TestVisibilityPollsOnlyBaseline(t *testing.T) {
	for _, tc := range []struct {
		id     string
		phases []string
	}{
		{"data.append_visibility", []string{"baseline", "append", "cleanup"}},
		{"data.overwrite_visibility", []string{"v1", "v2", "delete"}},
		{"data.truncate_visibility", []string{"baseline", "truncate", "delete"}},
	} {
		t.Run(tc.id, func(t *testing.T) { checkBaselineTiming(t, tc.id, tc.phases) })
	}
}

func checkBaselineTiming(t *testing.T, id string, phases []string) {
	t.Helper()
	tc, ok := Lookup(id)
	if !ok {
		t.Fatal(id)
	}
	ledger, err := check.New(tc.Spec)
	if err != nil {
		t.Fatal(err)
	}
	c := successfulCaseContext(t, id, ledger)
	c.ConsistencyContract = "final-consistency"
	c.ConsistencyWindow = 250 * time.Millisecond
	var observations []report.VisibilityObservation
	c.Observations = &observations
	if err := tc.Run(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	if ledger.Finish().Status != report.Pass || len(observations) != 3 {
		t.Fatalf("unexpected observations: %+v", observations)
	}
	for i, phase := range phases {
		o := observations[i]
		if o.Phase != phase || (o.RoundStartedElapsed < c.ConsistencyWindow) != (i == 0) {
			t.Fatalf("unexpected observation timing: %+v", o)
		}
	}
}
