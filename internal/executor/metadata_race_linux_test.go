package executor

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Exercise real helper dispatch and cleanup in both serializations of the race.
func TestMetadataProbeHelpers(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, id := range []string{"fs.hardlink_failure_integrity", "meta.rmdir_create_race"} {
		t.Run(id, func(t *testing.T) {
			race := id == "meta.rmdir_create_race"
			spec := StartSpec{RunID: "metadata-probe", SessionID: "session", InstanceID: "shared", ActorID: "client1", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: 5 * time.Second, MetadataCase: id, CrossHost: race}
			start := func() *Supervisor {
				h, e := Start(ctx, bin, spec)
				if e != nil {
					t.Fatal(e)
				}
				t.Cleanup(func() {
					if e := h.Close(ctx); e != nil {
						t.Error(e)
					}
				})
				return h
			}
			check := func(want syscall.Errno) func(OpResult, error) {
				return func(op OpResult, e error) {
					t.Helper()
					if e != nil || op.Errno != int(want) {
						t.Fatalf("want errno %d got %+v %v", want, op, e)
					}
				}
			}
			owner := start()
			inode := func(name string) uint64 {
				m, op, e := owner.Stat(ctx, name)
				check(0)(op, e)
				if m.Inode == 0 {
					t.Fatal("missing inode")
				}
				return m.Inode
			}
			if !race {
				for _, name := range []string{"source", "target"} {
					check(0)(owner.WriteFile(ctx, name, []byte(name)))
				}
				ino := inode("source")
				check(syscall.EEXIST)(owner.MetadataProbe(ctx, "link_exists", "source", "", ino))
				check(syscall.ENOENT)(owner.MetadataProbe(ctx, "link_missing", "source", "", ino))
				return
			}
			spec.JoinExisting = true
			spec.ActorID = "client2"
			peer := start()
			for i, name := range []string{"dir-0", "dir-1"} {
				check(0)(owner.Mkdir(ctx, name))
				ino := inode(name)
				check(0)(peer.MetadataProbe(ctx, "pin_child", name, "item", ino))
				if i == 0 {
					check(0)(owner.Rmdir(ctx, name))
					check(syscall.ENOENT)(peer.MetadataProbe(ctx, "race_child", name, "item", ino))
				} else {
					check(0)(peer.MetadataProbe(ctx, "race_child", name, "item", ino))
					check(syscall.ENOTEMPTY)(owner.Rmdir(ctx, name))
					data, op, e := owner.ReadFile(ctx, name+"/item")
					check(0)(op, e)
					if string(data) != name {
						t.Fatalf("bad child %q", data)
					}
				}
			}
			for _, h := range []*Supervisor{peer, owner} {
				if e := h.Close(ctx); e != nil {
					t.Fatal(e)
				}
			}
			if _, e := os.Stat(filepath.Join(spec.Mount, ".dingofs-test-cross-host", spec.RunID, spec.InstanceID)); !os.IsNotExist(e) {
				t.Fatalf("namespace cleanup: %v", e)
			}
		})
	}
}
