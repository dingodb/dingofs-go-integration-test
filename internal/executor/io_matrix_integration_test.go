package executor

import (
	"context"
	"fmt"
	"testing"
)

func TestIOPatternPreservesUnsignedSeed(t *testing.T) {
	h, _ := startTestHelper(t)
	ctx := context.Background()
	const high uint64 = 16509069718181499045
	seen := make(map[string]uint64)
	for i, seed := range []uint64{0, high &^ (1 << 63), high, ^uint64(0)} {
		path := fmt.Sprintf("seed-%d", i)
		want, n, r, err := h.WriteIOPattern(ctx, path, 4096, seed, "sequential")
		if err != nil || r.Errno != 0 || n != 4096 {
			t.Fatalf("write seed=%d n=%d result=%v err=%v", seed, n, r, err)
		}
		got, size, r, err := h.DigestFile(ctx, path)
		if err != nil || r.Errno != 0 || size != n || got != want {
			t.Fatalf("read seed=%d got=%s want=%s size=%d result=%v err=%v", seed, got, want, size, r, err)
		}
		if other, ok := seen[got]; ok {
			t.Fatalf("seeds %d and %d produced identical data", seed, other)
		}
		seen[got] = seed
	}
}

func TestIOPatternProtocolDigestMatchesReader(t *testing.T) {
	h, _ := startTestHelper(t)
	ctx := context.Background()
	want, n, r, e := h.WriteIOPattern(ctx, "payload", 128<<10, 17, "overlap")
	if e != nil || r.Errno != 0 || n != 128<<10 {
		t.Fatalf("write digest=%s n=%d result=%v err=%v", want, n, r, e)
	}
	got, size, r, e := h.DigestFile(ctx, "payload")
	if e != nil || r.Errno != 0 || size != n || got != want {
		t.Fatalf("got=%s size=%d result=%v err=%v", got, size, r, e)
	}
}
