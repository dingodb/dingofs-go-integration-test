package cases

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type staleReopenHeld struct {
	*heldLocal
	first []byte
}

func (h *staleReopenHeld) OpenHeld(ctx context.Context, path string, writable bool) (r executor.OpResult, err error) {
	r, err = h.heldLocal.OpenHeld(ctx, path, writable)
	if err != nil {
		return r, err
	}
	if h.first == nil {
		h.first = append([]byte(nil), h.heldSnapshot...)
	} else {
		h.heldSnapshot = append([]byte(nil), h.first...)
	}
	return r, nil
}

func TestClassifyHeldVersion(t *testing.T) {
	v1 := []byte{1, 1, 1, 1}
	v2 := []byte{2, 2, 2, 2}
	for _, tc := range []struct {
		name       string
		actual     []byte
		outcome    string
		firstOther int
	}{
		{name: "v1", actual: v1, outcome: "FULL_V1", firstOther: -1},
		{name: "v2", actual: v2, outcome: "FULL_V2", firstOther: -1},
		{name: "mixed", actual: []byte{1, 2, 1, 2}, outcome: "MIXED_V1_V2", firstOther: -1},
		{name: "other", actual: []byte{1, 2, 9, 2}, outcome: "OTHER", firstOther: 2},
		{name: "short", actual: []byte{1, 1}, outcome: "OTHER", firstOther: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := classifyHeldVersion(tc.actual, v1, v2)
			if got.outcome != tc.outcome || got.firstOther != tc.firstOther {
				t.Fatalf("got %+v, want (%s,%d)", got, tc.outcome, tc.firstOther)
			}
		})
	}
}

func TestMixedHeldVersionEvidence(t *testing.T) {
	v1 := bytes.Repeat([]byte{0x35}, 4<<20)
	v2 := bytes.Repeat([]byte{0xca}, len(v1))
	mixed := bytes.Clone(v2)
	copy(mixed, v1[:128<<10])
	var observations []report.VisibilityObservation
	now := time.Now()
	recordHeldDiagnostic(&CaseContext{Observations: &observations}, "reopened-fd-diagnostic", now, now, mixed, v1, v2)
	details := observations[0].PathMismatches
	if len(details) != 2 || details[0] != "outcome=MIXED_V1_V2" ||
		details[1] != "v1_bytes=131072 v2_bytes=4063232 common_bytes=0 first_v1=0 first_v2=131072 switches=1" {
		t.Fatalf("mixed reopen details = %v", details)
	}

	got := classifyHeldVersion([]byte{2, 0, 1, 2}, []byte{1, 0, 1, 1}, []byte{2, 0, 2, 2})
	if got.v1Bytes != 1 || got.v2Bytes != 2 || got.commonBytes != 1 || got.firstV2 != 0 || got.firstV1 != 2 || got.switches != 2 {
		t.Fatalf("unexpected classification with common byte: %+v", got)
	}
}

func TestWriteDuringReadFailsWhenReopenIsStale(t *testing.T) {
	base := &heldLocal{localClient: localClient{t.TempDir()}, snapshotReads: true}
	h := &staleReopenHeld{heldLocal: base}
	tc, _ := Lookup("data.write_during_read_consistency")
	ledger, err := check.New(tc.Spec)
	if err != nil {
		t.Fatal(err)
	}
	err = WriteDuringReadConsistency(context.Background(), &CaseContext{
		Client: h, Reader: h, Checks: ledger,
		ConsistencyContract: "final-consistency", ConsistencyWindow: time.Millisecond,
	})
	if err == nil || !strings.Contains(err.Error(), "reopen-content") {
		t.Fatalf("stale reopen error = %v", err)
	}
}
