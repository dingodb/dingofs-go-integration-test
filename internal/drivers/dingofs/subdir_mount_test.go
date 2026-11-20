package dingofs

import (
	"dingofs-test/internal/environment"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRenderAddsValidatedFuseSubdir(t *testing.T) {
	g := environment.GroupSpec{Filesystem: "fixture", ClientBinary: "/bin/client", MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{"p": {CacheStore: "disk"}}}
	r, err := Render(g, environment.ClientSpec{Profile: "p", SubdirSourceRole: "client1", Subdir: "a/b"}, RuntimePaths{Mount: "/tmp/m", CacheDir: "/tmp/c", LogDir: "/tmp/l", ConfigPath: "/tmp/f"}, "v")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(r.Args, "--fuse_subdir=/a/b") {
		t.Fatalf("args=%v", r.Args)
	}
	if _, err = Render(g, environment.ClientSpec{Profile: "p", SubdirSourceRole: "client1", Subdir: "../escape"}, RuntimePaths{Mount: "/tmp/m", CacheDir: "/tmp/c", LogDir: "/tmp/l", ConfigPath: "/tmp/f"}, "v"); err == nil {
		t.Fatal("unsafe subdir accepted")
	}
}

func TestPrepareLocalSubdirCreatesNestedComponents(t *testing.T) {
	root := t.TempDir()
	inode, created, err := prepareLocalSubdir(root, "a/b/c")
	if err != nil || inode == 0 || !slices.Equal(created, []string{"a", "a/b", "a/b/c"}) {
		t.Fatalf("inode=%d created=%v err=%v", inode, created, err)
	}
	if info, err := os.Stat(filepath.Join(root, "a/b/c")); err != nil || !info.IsDir() {
		t.Fatalf("nested info=%v err=%v", info, err)
	}
}

func TestPrepareLocalSubdirRejectsSymlinkComponent(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "a")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := prepareLocalSubdir(root, "a/b"); err == nil {
		t.Fatal("symlink component accepted")
	}
}

func TestPrepareLocalSubdirRejectsUnsafePath(t *testing.T) {
	if _, _, err := prepareLocalSubdir(t.TempDir(), "a/../../escape"); err == nil {
		t.Fatal("unsafe path accepted")
	}
}

func TestSubdirSourceRefusesForeignOrStaleIdentity(t *testing.T) {
	g := environment.GroupSpec{SessionID: "session", Filesystem: "fixture"}
	c := environment.ClientSpec{SubdirSourceRole: "client1"}
	source := environment.Resource{ID: "session-client1", Role: "client1", Owned: true, PID: os.Getpid(), HostID: "host", StartToken: "stale", Path: t.TempDir(), MountID: 123}
	if err := validateSubdirSource(g, c, source); err == nil {
		t.Fatal("stale process accepted")
	}
	source.ID = "other-session-client1"
	if err := validateSubdirSource(g, c, source); err == nil {
		t.Fatal("foreign session accepted")
	}
}
