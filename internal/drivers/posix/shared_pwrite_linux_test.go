package posix

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSharedPwriteOnlyWithinRegularInstanceFile(t *testing.T) {
	mount := t.TempDir()
	owner, e := Open(mount, "run", "shared")
	if e != nil {
		t.Fatal(e)
	}
	defer owner.Close(true)
	f, e := owner.OpenFile("payload", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(make([]byte, 8192)); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	peer, e := OpenShared(mount, "run", "shared")
	if e != nil {
		t.Fatal(e)
	}
	defer peer.Close(false)
	if e = peer.PwriteSync("payload", 4096, []byte("peer")); e == nil {
		t.Fatal("generic write allowed on shared reader")
	}
	if e = peer.PwriteSharedSync("payload", 4096, []byte("peer")); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(mount, ".dingofs-test", "run", "shared", "payload"))
	if e != nil || string(b[4096:4100]) != "peer" {
		t.Fatalf("data=%q err=%v", b[4096:4100], e)
	}
	outside := filepath.Join(mount, "outside")
	if e = os.WriteFile(outside, []byte("safe"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink(outside, filepath.Join(mount, ".dingofs-test", "run", "shared", "link")); e != nil {
		t.Fatal(e)
	}
	if e = peer.PwriteSharedSync("link", 0, []byte("bad")); e == nil {
		t.Fatal("symlink write accepted")
	}
	if e = peer.PwriteSharedSync("../outside", 0, []byte("bad")); e == nil {
		t.Fatal("path escape accepted")
	}
	b, _ = os.ReadFile(outside)
	if string(b) != "safe" {
		t.Fatal("outside file changed")
	}
}
