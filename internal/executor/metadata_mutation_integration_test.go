package executor

import (
	"context"
	"os"
	"testing"
)

func TestChmodProtocolReturnsUpdatedMetadata(t *testing.T) {
	h, _ := startTestHelper(t)
	ctx := context.Background()
	if r, e := h.WriteFile(ctx, "payload", []byte("data")); e != nil || r.Errno != 0 {
		t.Fatalf("write=%v err=%v", r, e)
	}
	if r, e := h.Chmod(ctx, "payload", 0640); e != nil || r.Errno != 0 {
		t.Fatalf("chmod=%v err=%v", r, e)
	}
	m, r, e := h.Stat(ctx, "payload")
	if e != nil || r.Errno != 0 || m.Mode != 0640 || m.Inode == 0 || int(m.UID) != os.Geteuid() || int(m.GID) != os.Getegid() {
		t.Fatalf("metadata=%+v result=%v err=%v", m, r, e)
	}
}
