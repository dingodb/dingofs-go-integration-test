package posix

import (
	"fmt"
	"testing"
)

func TestDeterministicIOExactSizesAndRepeatableSeeds(t *testing.T) {
	for _, size := range []int64{4 << 10, 128 << 10, 4 << 20, 16 << 20, 64 << 20} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			r, _ := newLinkXattrRoot(t)
			a, n, err := r.WriteIOPattern("a", size, 7, "sequential")
			if err != nil || n != size {
				t.Fatalf("digest=%s n=%d err=%v", a, n, err)
			}
			b, n, err := r.WriteIOPattern("b", size, 7, "sequential")
			if err != nil || n != size || a != b {
				t.Fatalf("repeat digest=%s/%s n=%d err=%v", a, b, n, err)
			}
		})
	}
}

func TestDeterministicIOPatternsAndOverlap(t *testing.T) {
	for _, pattern := range []string{"sequential", "reverse", "random", "overlap"} {
		t.Run(pattern, func(t *testing.T) {
			r, _ := newLinkXattrRoot(t)
			want, n, err := r.WriteIOPattern("payload", 1<<20, 99, pattern)
			if err != nil || n != 1<<20 {
				t.Fatalf("write digest=%s n=%d err=%v", want, n, err)
			}
			got, size, err := r.DigestFile("payload")
			if err != nil || size != n || got != want {
				t.Fatalf("got=%s size=%d want=%s/%d err=%v", got, size, want, n, err)
			}
		})
	}
}

func TestDeterministicIORejectsInvalidBounds(t *testing.T) {
	r, _ := newLinkXattrRoot(t)
	for _, size := range []int64{0, 65 << 20} {
		if _, _, err := r.WriteIOPattern("payload", size, 1, "sequential"); err == nil {
			t.Fatalf("size %d accepted", size)
		}
	}
	if _, _, err := r.WriteIOPattern("payload", 4096, 1, "unknown"); err == nil {
		t.Fatal("unknown pattern accepted")
	}
}
