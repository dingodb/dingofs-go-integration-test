package posix

import (
	"syscall"
	"testing"
)

func TestPublicationReadsBoundHistoryMutations(t *testing.T) {
	a, mount := newLinkXattrRoot(t)
	b, err := OpenShared(mount, "run", "link-xattr")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close(false)
	f, err := a.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.Truncate(4 * 4096); err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	inode := info.Sys().(*syscall.Stat_t).Ino
	for _, tc := range []struct {
		role        string
		phase, size int
		ino         uint64
	}{
		{"client2", 1, 4096, inode}, {"client3", 8, 0, inode}, {"client2", 8, 0, inode + 1},
		{"client2", 11, 4095, inode}, {"client2", 2, 0, inode}, {"client2", 8, 4096, inode},
	} {
		if _, err = b.CommitHistory(tc.role, HistoryMutation{tc.phase, tc.ino}, make([]byte, tc.size)); err == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
	if _, size, err := a.DigestFile("payload"); err != nil || size != 4*4096 {
		t.Fatalf("invalid operation changed file: size=%d err=%v", size, err)
	}
}
