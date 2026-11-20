package posix

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestHeldFDRenameUnlinkIdentity(t *testing.T) {
	root, _ := newLinkXattrRoot(t)
	writeOwnedFile(t, root, "original", []byte("original-data"))
	held, err := root.OpenHeld("original", false)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	before, err := held.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if err = root.Rename("original", "renamed"); err != nil {
		t.Fatal(err)
	}
	if err = root.Remove("renamed"); err != nil {
		t.Fatal(err)
	}
	after, err := held.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(before, after) {
		t.Fatal("held descriptor changed inode after rename and unlink")
	}
	got, err := held.ReadAt(0, len("original-data"))
	if err != nil || !bytes.Equal(got, []byte("original-data")) {
		t.Fatalf("read=%q err=%v", got, err)
	}
}

func TestHeldFDTruncateEOF(t *testing.T) {
	root, _ := newLinkXattrRoot(t)
	writeOwnedFile(t, root, "payload", []byte("abcdefgh"))
	held, err := root.OpenHeld("payload", false)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if err = root.Truncate("payload", 3); err != nil {
		t.Fatal(err)
	}
	got, err := held.ReadAt(0, 8)
	if err != nil || string(got) != "abc" {
		t.Fatalf("read=%q err=%v", got, err)
	}
	got, err = held.ReadAt(3, 1)
	if err != io.EOF || len(got) != 0 {
		t.Fatalf("EOF read=%q err=%v", got, err)
	}
}

func TestHeldFDCleanup(t *testing.T) {
	root, _ := newLinkXattrRoot(t)
	writeOwnedFile(t, root, "payload", []byte("data"))
	held, err := root.OpenHeld("payload", false)
	if err != nil {
		t.Fatal(err)
	}
	if err = held.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = held.Stat(); err == nil {
		t.Fatal("stat succeeded after close")
	}
	if err = held.Close(); err == nil {
		t.Fatal("duplicate close succeeded")
	}
}

func TestHeldFDRejectsUnsafePath(t *testing.T) {
	root, _ := newLinkXattrRoot(t)
	for _, path := range []string{"../escape", "/absolute", "a/../../escape"} {
		if _, err := root.OpenHeld(path, false); err == nil {
			t.Fatalf("unsafe path %q accepted", path)
		}
	}
}
