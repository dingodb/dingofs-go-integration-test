package executor

import (
	"syscall"
	"testing"
)

func TestMetadataBoundaryHelper(t *testing.T) {
	h, _ := startTestHelper(t)
	ctx := t.Context()
	defer h.Close(ctx)
	if n, op, e := h.NameLimit(ctx); e != nil || op.Errno != 0 || n <= 0 {
		t.Fatal(n, op, e)
	}
	for _, pair := range [][2]string{{"absent", "dangling"}, {"b", "a"}, {"a", "b"}} {
		if op, e := h.Symlink(ctx, pair[0], pair[1]); e != nil || op.Errno != 0 {
			t.Fatal(pair, op, e)
		}
	}
	for name, want := range map[string]syscall.Errno{"dangling": syscall.ENOENT, "a": syscall.ELOOP, "b": syscall.ELOOP} {
		if _, op, e := h.StatFollow(ctx, name); e != nil || op.Errno != int(want) {
			t.Fatal(name, op, e)
		}
	}
	for _, name := range []string{"dangling", "a", "b"} {
		if op, e := h.UnlinkSymlink(ctx, name); e != nil || op.Errno != 0 {
			t.Fatal(name, op, e)
		}
	}
}
