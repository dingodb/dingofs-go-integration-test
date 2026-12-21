package executor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareLocalRejectsOccupiedAndSymlink(t *testing.T) {
	r := LocalPreparation{WorkRoot: t.TempDir(), SessionID: "s", Role: "client1"}
	p, err := prepareLocal(r)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(p.Mount, "sentinel")
	_ = os.WriteFile(sentinel, []byte("keep"), 0600)
	if _, err = prepareLocal(r); err == nil {
		t.Fatal("occupied workspace accepted")
	}
	if _, err = os.Stat(sentinel); err != nil {
		t.Fatal("sentinel removed")
	}
	parent := t.TempDir()
	_ = os.Symlink(r.WorkRoot, filepath.Join(parent, "link"))
	r.WorkRoot = filepath.Join(parent, "link", "work")
	if _, err = prepareLocal(r); err == nil {
		t.Fatal("symlink accepted")
	}
}

func TestOwnedDirectoryProtectsMountsAndRejectsSymlinks(t *testing.T) {
	if err := CheckOwnedDirectory("/proc"); err == nil {
		t.Fatal("accepted an existing mount as a removable directory")
	}
	dir := t.TempDir()
	if err := CheckOwnedDirectory(filepath.Join(dir, "future", "workspace")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dir, filepath.Join(dir, "alias")); err != nil {
		t.Fatal(err)
	}
	if err := CheckOwnedDirectory(filepath.Join(dir, "alias", "workspace")); err == nil {
		t.Fatal("accepted symlink ancestor")
	}
}

func TestPrepareLocalSplitRoots(t *testing.T) {
	root := t.TempDir()
	r := LocalPreparation{WorkRoot: filepath.Join(root, "work"), SessionID: "s", Role: "client1"}
	r.Paths.MountRoot = filepath.Join(root, "mounts")
	r.Paths.LogRoot = filepath.Join(root, "logs")
	r.Paths.CacheRoot = filepath.Join(root, "data")
	p, err := prepareLocal(r)
	if err != nil {
		t.Fatal(err)
	}
	for path, expected := range map[string]string{p.Mount: "mounts/s-client1/mount", p.LogDir: "logs/s-client1/log", p.CacheDir: "data/s-client1/cache"} {
		if path != filepath.Join(root, expected) {
			t.Fatal(path)
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	r.SessionID = "next"
	r.Paths.CacheRoot = filepath.Join(root, "link")
	if err = os.Symlink(root, r.Paths.CacheRoot); err != nil {
		t.Fatal(err)
	}
	if _, err = prepareLocal(r); err == nil {
		t.Fatal("accepted symlink")
	}
}
