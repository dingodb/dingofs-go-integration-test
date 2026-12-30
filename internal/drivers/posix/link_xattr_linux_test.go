package posix

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

func newLinkXattrRoot(t *testing.T) (*Root, string) {
	t.Helper()
	mount := t.TempDir()
	root, err := Open(mount, "run", "link-xattr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close(true) })
	return root, mount
}

func writeOwnedFile(t *testing.T, root *Root, name string, data []byte) {
	t.Helper()
	f, err := root.OpenFile(name, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write(data); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRootHardlinkTracksBothNames(t *testing.T) {
	root, _ := newLinkXattrRoot(t)
	writeOwnedFile(t, root, "source", []byte("payload"))
	if err := root.Link("source", "alias"); err != nil {
		t.Fatal(err)
	}
	source, err := root.Lstat("source")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := root.Lstat("alias")
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(source, alias) {
		t.Fatal("hardlink paths do not identify the same inode")
	}
	stat := source.Sys().(*syscall.Stat_t)
	if stat.Nlink != 2 {
		t.Fatalf("nlink=%d want=2", stat.Nlink)
	}
	if err = root.Remove("source"); err != nil {
		t.Fatal(err)
	}
	f, err := root.OpenFile("alias", false)
	if err != nil {
		t.Fatal(err)
	}
	data := make([]byte, 7)
	if n, err := f.Read(data); err != nil || n != 7 || string(data) != "payload" {
		t.Fatalf("alias read=%q n=%d err=%v", data, n, err)
	}
	_ = f.Close()
}

func TestRootSymlinkLifecycleStaysInsideNamespace(t *testing.T) {
	root, mount := newLinkXattrRoot(t)
	writeOwnedFile(t, root, "target", []byte("data"))
	if err := root.Symlink("target", "link"); err != nil {
		t.Fatal(err)
	}
	target, err := root.Readlink("link")
	if err != nil || target != "target" {
		t.Fatalf("readlink=%q err=%v", target, err)
	}
	info, err := root.Lstat("link")
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("lstat=%v err=%v", info, err)
	}
	followed, err := root.StatFollow("link")
	if err != nil {
		t.Fatal(err)
	}
	targetInfo, err := root.Lstat("target")
	if err != nil || !os.SameFile(followed, targetInfo) {
		t.Fatalf("followed link does not identify target: %v", err)
	}
	if err = root.Symlink("../escape", "bad"); err == nil {
		t.Fatal("escaping symlink target accepted")
	}
	if err = root.Symlink("/etc/passwd", "absolute"); err == nil {
		t.Fatal("absolute symlink target accepted")
	}
	if err = root.Close(true); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Lstat(filepath.Join(mount, ".dingofs-test", "run", "link-xattr")); !os.IsNotExist(err) {
		t.Fatalf("instance remains after symlink cleanup: %v", err)
	}
}

func TestRootXattrLifecycle(t *testing.T) {
	root, _ := newLinkXattrRoot(t)
	writeOwnedFile(t, root, "payload", []byte("data"))
	large := bytes.Repeat([]byte("x"), 1024)
	if err := root.SetXattr("payload", "user.test", []byte("hello"), 0); err != nil {
		t.Fatal(err)
	}
	if err := root.SetXattr("payload", "user.large", large, 0); err != nil {
		t.Fatal(err)
	}
	got, err := root.GetXattr("payload", "user.test")
	if err != nil || string(got) != "hello" {
		t.Fatalf("get=%q err=%v", got, err)
	}
	names, err := root.ListXattr("payload")
	if err != nil || !slices.Equal(names, []string{"user.large", "user.test"}) {
		t.Fatalf("list=%v err=%v", names, err)
	}
	if err = root.RemoveXattr("payload", "user.test"); err != nil {
		t.Fatal(err)
	}
	if _, err = root.GetXattr("payload", "user.test"); err == nil || Errno(err) != int(syscall.ENODATA) {
		t.Fatalf("removed xattr err=%v errno=%d", err, Errno(err))
	}
	if err = root.SetXattr("payload", "user.too-large", bytes.Repeat([]byte("x"), 65537), 0); err == nil {
		t.Fatal("oversized xattr accepted")
	}
}

func TestRootXattrFlagsPreserveOriginalState(t *testing.T) {
	root, _ := newLinkXattrRoot(t)
	writeOwnedFile(t, root, "payload", []byte("data"))
	const create, replace = 1, 2 // Linux XATTR_CREATE and XATTR_REPLACE
	if err := root.SetXattr("payload", "user.middle", []byte("b"), create); err != nil {
		t.Fatal(err)
	}
	for _, probe := range []struct {
		key   string
		flags int
		want  syscall.Errno
	}{
		{"user.middle", create, syscall.EEXIST},
		{"user.missing", replace, syscall.ENODATA},
	} {
		err := root.SetXattr("payload", probe.key, []byte("unexpected"), probe.flags)
		if err == nil || Errno(err) != int(probe.want) {
			t.Errorf("%s: expected %v, got %v", probe.key, probe.want, err)
		}
	}
	if names, err := root.ListXattr("payload"); err != nil || !slices.Equal(names, []string{"user.middle"}) {
		t.Errorf("keys=%q err=%v", names, err)
	}
	if got, err := root.GetXattr("payload", "user.middle"); err != nil || string(got) != "b" {
		t.Errorf("value=%q err=%v", got, err)
	}
}

func TestRootLinkXattrRejectsUnsafePaths(t *testing.T) {
	root, mount := newLinkXattrRoot(t)
	writeOwnedFile(t, root, "payload", []byte("data"))
	instance := filepath.Join(mount, ".dingofs-test", "run", "link-xattr")
	if err := os.Symlink("payload", filepath.Join(instance, "replacement")); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		fn   func() error
	}{
		{"link parent", func() error { return root.Link("payload", "../alias") }},
		{"link absolute", func() error { return root.Link("payload", "/alias") }},
		{"xattr parent", func() error { return root.SetXattr("../payload", "user.test", []byte("x"), 0) }},
		{"xattr non-user", func() error { return root.SetXattr("payload", "security.test", []byte("x"), 0) }},
		{"xattr symlink", func() error { return root.SetXattr("replacement", "user.test", []byte("x"), 0) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.fn(); err == nil {
				t.Fatal("unsafe operation accepted")
			}
		})
	}
}
