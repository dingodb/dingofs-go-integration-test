package posix

import (
	"os"
	"syscall"
	"testing"
)

func TestPeerPublicationRejectsWrongIdentity(t *testing.T) {
	mount := t.TempDir()
	a, e := Open(mount, "run", "instance")
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if e := a.Close(false); e != nil {
			t.Error(e)
		}
	}()
	b, e := OpenShared(mount, "run", "instance")
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close(false)
	for _, dir := range []string{"staged", "staged/files"} {
		if e := a.Mkdir(dir); e != nil {
			t.Fatal(e)
		}
	}
	f, e := a.OpenFile(peerOld, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	inode := func(fi os.FileInfo) uint64 { return fi.Sys().(*syscall.Stat_t).Ino }
	x := PublicationChange{Tree: inode(a.ownedDirs["staged"]), Parent: inode(a.ownedDirs["staged/files"]), Removed: inode(a.owned[peerOld])}
	for i := 0; i < 3; i++ {
		wrong := x
		targets := []*uint64{&wrong.Tree, &wrong.Parent, &wrong.Removed}
		*targets[i]++
		if _, e = b.ChangePublication(wrong, make([]byte, 123)); e == nil {
			t.Fatal("unverified peer accepted")
		}
		if _, e = a.Stat(peerOld); e != nil {
			t.Fatal(e)
		}
		if _, e = a.Stat(peerNew); !os.IsNotExist(e) {
			t.Fatal("unexpected peer leaf", e)
		}
	}
	x.Added, e = b.ChangePublication(x, make([]byte, 123))
	if e != nil {
		t.Fatal(e)
	}
	wrong := x
	wrong.Added++
	if a.AcceptPublication(wrong) == nil || a.owned[peerNew] != nil || a.owned[peerOld] == nil {
		t.Fatal("incorrect receipt changed ownership")
	}
	if e = a.AcceptPublication(x); e != nil {
		t.Fatal(e)
	}
	if e = a.Rename("staged", "current"); e != nil {
		t.Fatal(e)
	}
}
