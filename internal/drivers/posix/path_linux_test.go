package posix

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSafeRelativePath(t *testing.T) {
	for _, p := range []string{"file", "tree/left/data.bin"} {
		if !SafeRelativePath(p) {
			t.Errorf("rejected %q", p)
		}
	}
	for _, p := range []string{"", "/file", ".", "..", "a/../b", "a//b", "a/", "a\\b", "a\x00b", "a\nb", "a\rb"} {
		if SafeRelativePath(p) {
			t.Errorf("accepted %q", p)
		}
	}
}

func TestNestedPathsRefuseSymlinkParents(t *testing.T) {
	mount, outside := t.TempDir(), t.TempDir()
	w, err := Open(mount, "run", "paths")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close(false)
	base := Namespace(mount, "run", "paths")
	if err := os.Mkdir(filepath.Join(base, "tree"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "tree", "data"), []byte("inside"), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := w.OpenFile("tree/data", false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(f)
	f.Close()
	if err != nil || string(b) != "inside" {
		t.Fatalf("%q %v", b, err)
	}
	if _, err = w.OpenFile("tree/new", true); err == nil {
		t.Fatal("unowned parent accepted")
	}
	if err := os.WriteFile(filepath.Join(outside, "data"), []byte("sentinel"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err = w.OpenFile("link/data", false); err == nil {
		t.Fatal("followed parent link")
	}
	if _, err = w.Stat("link/data"); err == nil {
		t.Fatal("stat followed parent link")
	}
	if _, err = w.OpenFile("link/data", true); err == nil {
		t.Fatal("write followed parent link")
	}
	if err = w.Remove("link/data"); err == nil {
		t.Fatal("remove followed parent link")
	}
	b, err = os.ReadFile(filepath.Join(outside, "data"))
	if err != nil || string(b) != "sentinel" {
		t.Fatalf("external sentinel changed: %q %v", b, err)
	}
	if err := os.Symlink(filepath.Join(outside, "data"), filepath.Join(base, "leaf")); err != nil {
		t.Fatal(err)
	}
	if _, err = w.OpenFile("leaf", false); err == nil {
		t.Fatal("followed final link")
	}
}

func TestPinnedParentDoesNotEscapeInstance(t *testing.T) {
	mount, outside := t.TempDir(), t.TempDir()
	w, err := Open(mount, "run", "pinned")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close(false)
	base := Namespace(mount, "run", "pinned")
	if err = os.Mkdir(filepath.Join(base, "tree"), 0700); err != nil {
		t.Fatal(err)
	}
	parent, leaf, err := w.openParent("tree/data", false)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	if leaf != "data" {
		t.Fatal(leaf)
	}
	if err = os.Rename(filepath.Join(base, "tree"), filepath.Join(base, "saved")); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(outside, filepath.Join(base, "tree")); err != nil {
		t.Fatal(err)
	}
	// The already-open directory must still identify the original, not the link target.
	got, err := parent.Stat()
	want, e := os.Stat(filepath.Join(base, "saved"))
	if err != nil || e != nil || !os.SameFile(got, want) {
		t.Fatalf("parent changed: %v %v", err, e)
	}
	if _, _, err = w.openParent("tree/data", false); err == nil {
		t.Fatal("replacement symlink accepted")
	}
}
