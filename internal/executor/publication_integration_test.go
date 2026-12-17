package executor

import (
	"os/exec"
	"syscall"
	"testing"
)

func TestExclusiveProbeKeepsOwnedFile(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := t.Context()
	if r, e := s.Mkdir(ctx, "parent"); e != nil || r.Errno != 0 {
		t.Fatal(r, e)
	}
	path := "parent/item"
	if r, e := s.WriteFile(ctx, path, []byte("original")); e != nil || r.Errno != 0 {
		t.Fatal(r, e)
	}
	if r, e := s.ProbeExclusive(ctx, path); e != nil || r.Errno != int(syscall.EEXIST) {
		t.Fatal(r, e)
	}
	if r, e := s.Rmdir(ctx, "parent"); e != nil || r.Errno != int(syscall.ENOTEMPTY) {
		t.Fatal(r, e)
	}
	if _, r, e := s.ReadFile(ctx, path+"/child"); e != nil || r.Errno != int(syscall.ENOTDIR) {
		t.Fatal(r, e)
	}
	if _, r, e := s.ReadFile(ctx, "parent/missing"); e != nil || r.Errno != int(syscall.ENOENT) {
		t.Fatal(r, e)
	}
	if b, r, e := s.ReadFile(ctx, path); e != nil || r.Errno != 0 || string(b) != "original" {
		t.Fatal(string(b), r, e)
	}
	if e := s.Close(ctx); e != nil {
		t.Fatal(e)
	}
}

func TestRsyncFirstDirectoryTime(t *testing.T) {
	for _, command := range []string{"python3", "rsync"} {
		if _, err := exec.LookPath(command); err != nil {
			t.Skip(err)
		}
	}
	s, _ := startTestHelper(t)
	ctx := t.Context()
	diff, op, err := s.RsyncIncremental(ctx, "write", "directory-mtime")
	if err != nil || op.Errno != 0 || diff != "" {
		t.Fatal(diff, op, err)
	}
	if meta, op, err := s.Stat(ctx, "rsync-tree"); err != nil || op.Errno != 0 || meta.ModTimeUnixNano != 1704164645000000000 {
		t.Fatal(meta, op, err)
	}
	if e := s.Close(ctx); e != nil {
		t.Fatal(e)
	}
}
