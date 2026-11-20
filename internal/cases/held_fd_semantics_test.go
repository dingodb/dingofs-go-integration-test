package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"strings"
	"testing"
	"time"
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
			outcome, firstOther := classifyHeldVersion(tc.actual, v1, v2)
			if outcome != tc.outcome || firstOther != tc.firstOther {
				t.Fatalf("got (%s,%d), want (%s,%d)", outcome, firstOther, tc.outcome, tc.firstOther)
			}
		})
	}
}

func TestWriteDuringReadFailsWhenReopenIsStale(t *testing.T) {
	base := &heldLocal{localClient: localClient{t.TempDir()}, snapshotReads: true}
	h := &staleReopenHeld{heldLocal: base}
	ledger, err := check.New(check.Spec{Required: []string{"reopen-length", "reopen-content"}})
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
