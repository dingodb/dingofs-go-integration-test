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
