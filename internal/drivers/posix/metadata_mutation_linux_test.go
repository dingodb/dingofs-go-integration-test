package posix

import (
	"os"
	"testing"
)

func TestChmodOwnedFilePreservesIdentity(t *testing.T) {
	r, _ := newLinkXattrRoot(t)
	writeOwnedFile(t, r, "payload", []byte("data"))
	before, _ := r.Lstat("payload")
	if err := r.Chmod("payload", 0640); err != nil {
		t.Fatal(err)
	}
	after, err := r.Lstat("payload")
	if err != nil || after.Mode().Perm() != 0640 || !os.SameFile(before, after) {
		t.Fatalf("after=%v err=%v", after, err)
	}
}

func TestChmodOwnedDirectoryPreservesIdentity(t *testing.T) {
	r, _ := newLinkXattrRoot(t)
	if err := r.Mkdir("dir"); err != nil {
		t.Fatal(err)
	}
	before, _ := r.Lstat("dir")
	if err := r.Chmod("dir", 0750); err != nil {
		t.Fatal(err)
	}
	after, err := r.Lstat("dir")
	if err != nil || after.Mode().Perm() != 0750 || !os.SameFile(before, after) {
		t.Fatalf("after=%v err=%v", after, err)
	}
}

func TestChmodRejectsSymlinkAndUnsafeMode(t *testing.T) {
	r, _ := newLinkXattrRoot(t)
	writeOwnedFile(t, r, "payload", []byte("data"))
	if err := r.Symlink("payload", "link"); err != nil {
		t.Fatal(err)
	}
	if err := r.Chmod("link", 0600); err == nil {
		t.Fatal("symlink chmod accepted")
	}
	if err := r.Chmod("payload", os.ModeSetuid|0600); err == nil {
		t.Fatal("setuid mode accepted")
	}
}
