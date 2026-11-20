package executor

import (
	"context"
	"testing"
)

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
