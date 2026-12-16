//go:build juicefs_pilot

// Run with go test -tags=juicefs_pilot -count=1 -v ./examples/juicefs-testing.
// The fixture uses only temporary local storage. See docs/juicefs-testing.md.
package pilot

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/payload"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newWriter(t *testing.T, dir string) *posix.Root {
	t.Helper()
	w, err := posix.Open(dir, "pilot", "sample")
	must(t, err)
	t.Cleanup(func() {
		if err := w.Close(true); err != nil {
			t.Error(err)
		}
	})
	return w
}

func data(name string, generation, size int) []byte {
	b := make([]byte, size)
	payload.Fill(b, 1, name, uint64(generation), 0)
	return b
}

func write(t *testing.T, w *posix.Root, name string, b []byte) {
	t.Helper()
	f, err := w.OpenFile(name, true)
	must(t, err)
	n, err := posix.FullWrite(f, b)
	must(t, errors.Join(err, f.Close()))
	if n != int64(len(b)) {
		t.Fatalf("short write to %s: %d/%d", name, n, len(b))
	}
}

func read(t *testing.T, r *posix.Root, name string) []byte {
	t.Helper()
	f, err := r.OpenFile(name, false)
	must(t, err)
	// The model never exceeds 8193 + 32*32 bytes. Read beyond that to catch a stale tail.
	b, err := io.ReadAll(io.LimitReader(f, 16<<10))
	must(t, errors.Join(err, f.Close()))
	return b
}

func verify(t *testing.T, view string, want, got []byte) {
	t.Helper()
	if i := check.FirstMismatch(want, got); i >= 0 {
		t.Fatalf("%s offset=%d expected_len=%d actual_len=%d", view, i, len(want), len(got))
	}
}

// Replace and unlink/recreate both leave the old descriptor pointing at the
// old object. An overwrite of the same inode has different semantics.
func replace(t *testing.T, w *posix.Root, rename bool, old, next []byte) {
	t.Helper()
	fd, err := w.OpenHeld("target", false)
	must(t, err)
	defer func() {
		if err := fd.Close(); err != nil {
			t.Error(err)
		}
	}()
	if rename {
		write(t, w, "stage", next)
		must(t, w.RenameReplace("stage", "target"))
	} else {
		must(t, w.Remove("target"))
		if _, err := w.Stat("target"); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("stat after unlink: expected ENOENT, got %v", err)
		}
		write(t, w, "target", next)
	}
	got, err := fd.ReadAt(0, len(old)+1)
	if !errors.Is(err, io.EOF) {
		must(t, err)
	}
	verify(t, "held fd", old, got)
	info, err := fd.Stat()
	must(t, err)
	current, err := w.Stat("target")
	must(t, err)
	if os.SameFile(info, current) {
		t.Fatal("new path still refers to the held inode")
	}
}

// One byte selects one operation and a boundary. Each input is replayable
// without depending on a global PRNG, wall clock or map iteration order.
func FuzzFileHistory(f *testing.F) {
	f.Add([]byte{0, 13, 14, 26, 3, 4, 5}) // overwrite, cross 4 KiB, shrink, extend, append, replace, recreate
	f.Add([]byte{2, 4, 2, 5, 43, 3})      // empty held files and a sparse write
	f.Add([]byte{4, 4, 5, 0, 1, 3, 2})
	f.Fuzz(func(t *testing.T, history []byte) {
		w := newWriter(t, t.TempDir())
		want := data("target", 1, 4096)
		write(t, w, "target", bytes.Clone(want))
		verify(t, "baseline", want, read(t, w, "target"))
		edges := [...]int{0, 1, 4095, 4096, 4097, 8191, 8192, 8193}
		for i, b := range history[:min(32, len(history))] {
			op := int(b) % 6
			edge := int(b) / 6 % len(edges)
			n := edges[edge]
			t.Logf("step=%d byte=%d op=%s boundary=%d", i+1, b,
				[...]string{"overwrite", "pwrite", "truncate", "append", "rename", "recreate"}[op], n)
			next := data("target", i+2, 4096)
			switch op {
			case 0:
				write(t, w, "target", bytes.Clone(next))
				want = next
			case 1:
				must(t, w.PwriteSync("target", int64(n), bytes.Clone(next[:32])))
				out := make([]byte, max(len(want), n+32))
				copy(out, want)
				copy(out[n:], next[:32])
				want = out
			case 2:
				must(t, w.TruncateSync("target", int64(n)))
				out := make([]byte, n)
				copy(out, want)
				want = out
			case 3:
				count, err := w.PublishMutation("target", posix.FileMutation{Kind: "append", Data: bytes.Clone(next[:32])})
				must(t, err)
				if count != 32 {
					t.Fatalf("append wrote %d bytes", count)
				}
				want = append(want, next[:32]...)
			case 4, 5:
				replace(t, w, op == 4, want, bytes.Clone(next))
				want = next
			}
			names, err := w.ReadDir()
			must(t, err)
			if len(names) != 1 || names[0] != "target" {
				t.Fatalf("unexpected directory entries: %v", names)
			}
			verify(t, "reopened path", want, read(t, w, "target"))
			info, err := w.Stat("target")
			must(t, err)
			if info.Size() != int64(len(want)) {
				t.Fatalf("stat size=%d, want %d", info.Size(), len(want))
			}
		}
	})
}
