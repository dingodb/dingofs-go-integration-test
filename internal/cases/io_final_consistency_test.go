package cases

import (
	"context"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

func TestIOPatternFinalBoundary(t *testing.T) {
	f := &ioPatternFixture{localClient: localClient{t.TempDir()}, digests: map[string]string{}, sizes: map[string]int64{}}
	var observations []report.VisibilityObservation
	c := &CaseContext{Client: f, ReaderBoundary: f, ConsistencyContract: "final-consistency", ConsistencyWindow: 5 * time.Millisecond, Observations: &observations}
	start := time.Now()
	result, err := ioPatternRoundtrip(context.Background(), c, "final", 4096, "sequential")
	if err != nil || !result.matches(4096) {
		t.Fatalf("readback=%+v err=%v", result, err)
	}
	if time.Since(start) < c.ConsistencyWindow || len(observations) != 1 {
		t.Fatal("missing final boundary")
	}
}
