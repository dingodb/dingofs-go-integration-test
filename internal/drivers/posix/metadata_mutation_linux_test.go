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

func TestGroupProbeRejectsWrongTargets(t *testing.T) {
	for _, kind := range []string{"regular", "symlink", "directory"} {
		t.Run(kind, func(t *testing.T) {
			r, _ := newLinkXattrRoot(t)
			switch kind {
			case "regular":
				writeOwnedFile(t, r, "mask", []byte("data"))
			case "symlink":
				if err := r.Mkdir("other"); err != nil {
					t.Fatal(err)
				}
				if err := r.Symlink("other", "mask"); err != nil {
					t.Fatal(err)
				}
			case "directory":
				if err := r.Mkdir("mask"); err != nil {
					t.Fatal(err)
				}
				if err := r.Chmod("mask", os.ModeSetgid|0755); err == nil {
					t.Fatal("ordinary chmod allowed setgid")
				}
				return
			}
			if err := r.CreateGroupEntries(true); err == nil {
				t.Fatal("invalid setgid target accepted")
			}
		})
	}
}
