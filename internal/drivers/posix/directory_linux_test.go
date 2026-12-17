package posix

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

func directoryFixture(t *testing.T) (*Root, string) {
	t.Helper()
	m := t.TempDir()
	w, err := Open(m, "run", "tree")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.Close(false) })
	for _, p := range []string{"old-tree", "old-tree/left", "old-tree/right", "old-tree-extra"} {
		if err = w.Mkdir(p); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"old-tree/root.bin", "old-tree/left/data.bin", "old-tree/right/data.bin"} {
		f, e := w.OpenFile(p, true)
		if e != nil {
			t.Fatal(e)
		}
		_, e = f.Write([]byte(p))
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	return w, Namespace(m, "run", "tree")
}

func TestOwnedDirectoryTreeRename(t *testing.T) {
	w, base := directoryFixture(t)
	if err := w.Rename("old-tree", "new-tree"); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"old-tree", "old-tree/left", "old-tree/right"} {
		if _, ok := w.ownedDirs[p]; ok {
			t.Fatal("old directory owned", p)
		}
		info, e := w.Stat("new-tree" + p[len("old-tree"):])
		if e != nil || !info.IsDir() || info.Mode().Perm() != 0700 {
			t.Fatalf("directory %s: %v %v", p, info, e)
		}
	}
	if _, ok := w.ownedDirs["old-tree-extra"]; !ok {
		t.Fatal("prefix boundary lost")
	}
	names, err := w.ReadDirAt("new-tree")
	if err != nil || !slices.Equal(names, []string{"left", "right", "root.bin"}) {
		t.Fatalf("%v %v", names, err)
	}
	for _, p := range []string{"new-tree/root.bin", "new-tree/left/data.bin", "new-tree/right/data.bin"} {
		if err = w.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"new-tree/left", "new-tree/right", "new-tree", "old-tree-extra"} {
		if err = w.Rmdir(p); err != nil {
			t.Fatal(err)
		}
	}
	names, err = w.ReadDir()
	if err != nil || len(names) != 0 {
		t.Fatalf("not empty %v %v", names, err)
	}
	if _, err = os.Stat(filepath.Join(base, "old-tree")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestDirectoryMutationSafety(t *testing.T) {
	w, base := directoryFixture(t)
	for _, pair := range [][2]string{{"old-tree", "old-tree-extra"}, {"old-tree", "old-tree/left/child"}, {"unknown", "new"}} {
		if e := w.Rename(pair[0], pair[1]); e == nil {
			t.Fatal("unsafe rename", pair)
		}
	}
	if err := w.Rmdir("old-tree"); err == nil {
		t.Fatal("removed nonempty directory")
	}
	if err := w.Mkdir("old-tree"); err == nil {
		t.Fatal("adopted existing directory")
	}
	reader, err := OpenShared(filepath.Dir(filepath.Dir(filepath.Dir(base))), "run", "tree")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(false)
	if err = reader.Mkdir("x"); err == nil {
		t.Fatal("reader mkdir")
	}
	if err = reader.Rmdir("old-tree"); err == nil {
		t.Fatal("reader rmdir")
	}
	if err = reader.Rename("old-tree", "new"); err == nil {
		t.Fatal("reader rename")
	}
	if err = os.Rename(filepath.Join(base, "old-tree/left"), filepath.Join(base, "saved")); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(filepath.Join(base, "old-tree/left"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err = w.OpenFile("old-tree/left/new", true); err == nil {
		t.Fatal("replaced parent write")
	}
	if err = w.Rename("old-tree", "new"); err == nil {
		t.Fatal("replaced subtree renamed")
	}
}

func TestProbeExclusiveRequiresOriginalOwnedFile(t *testing.T) {
	w, base := directoryFixture(t)
	const path = "old-tree/root.bin"
	if err := w.ProbeExclusive(path); !errors.Is(err, syscall.EEXIST) {
		t.Fatalf("owned entry: %v", err)
	}
	// Keep the original inode allocated so it cannot be reused by the new file.
	if err := os.Rename(filepath.Join(base, path), filepath.Join(base, "unowned")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, path), []byte("different"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{path, "unowned", "missing", "old-tree", "../escape"} {
		if err := w.ProbeExclusive(name); err == nil || errors.Is(err, syscall.EEXIST) {
			t.Errorf("probe must reject %q before creating: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(base, "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing path changed: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(base, path)); err != nil || string(b) != "different" {
		t.Fatalf("replacement changed: %q %v", b, err)
	}
}

func TestDirectoryTreeForeignEntriesArePreserved(t *testing.T) {
	w, base := directoryFixture(t)
	sentinel := filepath.Join(base, "old-tree/left/sentinel")
	if e := os.WriteFile(sentinel, []byte("foreign"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := w.Rename("old-tree", "new"); e == nil {
		t.Fatal("renamed foreign subtree")
	}
	if e := w.Close(true); e == nil {
		t.Fatal("cleanup did not report foreign entry")
	}
	b, e := os.ReadFile(sentinel)
	if e != nil || string(b) != "foreign" {
		t.Fatalf("foreign content lost %q %v", b, e)
	}
}

func TestCloseCleansOwnedTreeDeepestFirst(t *testing.T) {
	w, base := directoryFixture(t)
	if err := w.Rename("old-tree", "new-tree"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(base); !os.IsNotExist(err) {
		t.Fatalf("instance remains: %v", err)
	}
}

func TestRenameIdentityFailureRetainsTree(t *testing.T) {
	w, base := directoryFixture(t)
	w.renameFn = func(ofd int, old string, nfd int, next string) error {
		if e := renameNoReplace(ofd, old, nfd, next); e != nil {
			return e
		}
		if e := os.Rename(filepath.Join(base, "new-tree"), filepath.Join(base, "saved-tree")); e != nil {
			return e
		}
		return os.Mkdir(filepath.Join(base, "new-tree"), 0700)
	}
	if err := w.Rename("old-tree", "new-tree"); err == nil {
		t.Fatal("identity mismatch accepted")
	}
	if !w.unsafeMutation {
		t.Fatal("unknown identity not quarantined")
	}
	if err := w.Mkdir("new"); err == nil {
		t.Fatal("unsafe mkdir")
	}
	if _, err := w.OpenFile("file", true); err == nil {
		t.Fatal("unsafe write")
	}
	if err := w.Rename("old-tree-extra", "other"); err == nil {
		t.Fatal("unsafe rename")
	}
	if err := w.Rmdir("old-tree-extra"); err == nil {
		t.Fatal("unsafe rmdir")
	}
	if err := w.Remove("old-tree/root.bin"); err == nil {
		t.Fatal("unsafe remove")
	}
	if err := w.Close(true); err == nil {
		t.Fatal("unsafe cleanup")
	}
	b, e := os.ReadFile(filepath.Join(base, "saved-tree/root.bin"))
	if e != nil || string(b) != "old-tree/root.bin" {
		t.Fatalf("lost retained data %q %v", b, e)
	}
}

func TestCrossHostDirectoriesKeepConfiguredPermissions(t *testing.T) {
	w, e := OpenCrossHostAtWithPermissions(t.TempDir(), "", "run", "mode", 0750, 0640)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close(true)
	if e = w.Mkdir("tree"); e != nil {
		t.Fatal(e)
	}
	i, e := w.Stat("tree")
	if e != nil || i.Mode().Perm() != 0750 {
		t.Fatalf("%v %v", i, e)
	}
}
