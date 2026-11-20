package executor

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestDirectoryProtocolRoundTrip(t *testing.T) {
	w, mount := startTestHelper(t)
	ctx := context.Background()
	bin, _ := os.Executable()
	for _, p := range []string{"old", "old/child"} {
		r, e := w.Mkdir(ctx, p)
		if e != nil || r.Errno != 0 {
			t.Fatalf("mkdir %s %v %v", p, r, e)
		}
	}
	if r, e := w.WriteFile(ctx, "old/child/data", []byte("payload")); e != nil || r.Errno != 0 {
		t.Fatalf("write %v %v", r, e)
	}
	reader, e := Start(ctx, bin, StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: "client2", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second, JoinExisting: true})
	if e != nil {
		t.Fatal(e)
	}
	defer reader.Close(ctx)
	names, r, e := reader.ReadDirAt(ctx, "old")
	if e != nil || r.Errno != 0 || !slices.Equal(names, []string{"child"}) {
		t.Fatalf("list %v %v %v", names, r, e)
	}
	if r, e = w.Rename(ctx, "old", "new"); e != nil || r.Errno != 0 {
		t.Fatalf("rename %v %v", r, e)
	}
	data, r, e := reader.ReadFile(ctx, "new/child/data")
	if e != nil || r.Errno != 0 || string(data) != "payload" {
		t.Fatalf("read %q %v %v", data, r, e)
	}
	_, r, e = reader.ReadDirAt(ctx, "old")
	if e != nil || r.Errno != int(syscall.ENOENT) {
		t.Fatalf("old list %v %v", r, e)
	}
	_, r, e = reader.Stat(ctx, "old/child/data")
	if e != nil || r.Errno != int(syscall.ENOENT) {
		t.Fatalf("old stat %v %v", r, e)
	}
	names, r, e = reader.ReadDir(ctx)
	if e != nil || r.Errno != 0 || !slices.Equal(names, []string{"new"}) {
		t.Fatalf("root list %v %v %v", names, r, e)
	}
	if e = reader.Close(ctx); e != nil {
		t.Fatal(e)
	}
	for _, op := range []string{"mkdir", "rmdir"} {
		denied, e := Start(ctx, bin, StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: op, Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second, JoinExisting: true})
		if e != nil {
			t.Fatal(e)
		}
		if op == "mkdir" {
			_, e = denied.Mkdir(ctx, "foreign")
		} else {
			_, e = denied.Rmdir(ctx, "new")
		}
		if e == nil {
			t.Fatal("reader mutation accepted", op)
		}
		for _, ev := range denied.Events() {
			if ev.Op == op && ev.Unknown {
				t.Fatal("confirmed safety rejection marked unknown", op)
			}
		}
		_ = denied.Close(ctx)
	}
	if e = w.Close(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(mount, ".dingofs-test/run-test/instance-test")); !os.IsNotExist(e) {
		t.Fatalf("tree not cleaned %v", e)
	}
}

func TestPagedDirectoryProtocolPreservesPageBoundaries(t *testing.T) {
	w, _ := startTestHelper(t)
	ctx := context.Background()
	if r, e := w.Mkdir(ctx, "many"); e != nil || r.Errno != 0 {
		t.Fatalf("mkdir %v %v", r, e)
	}
	for i := 0; i < 23; i++ {
		name := fmt.Sprintf("many/f%03d", i)
		if r, e := w.WriteFile(ctx, name, []byte{1}); e != nil || r.Errno != 0 {
			t.Fatalf("write %s %v %v", name, r, e)
		}
	}
	pages, r, e := w.ReadDirPagesAt(ctx, "many", 7)
	if e != nil || r.Errno != 0 {
		t.Fatalf("pages %v %v", r, e)
	}
	seen := map[string]bool{}
	for _, page := range pages {
		if len(page) < 1 || len(page) > 7 {
			t.Fatalf("page length %d", len(page))
		}
		for _, name := range page {
			if seen[name] {
				t.Fatalf("duplicate %q", name)
			}
			seen[name] = true
		}
	}
	if len(seen) != 23 {
		t.Fatalf("seen %d entries", len(seen))
	}
}

func TestDirectoryProtocolRejectsPreviousVersion(t *testing.T) {
	for _, version := range []struct {
		v int
		b string
	}{{7, Build}, {Protocol, "dingofs-test-r5"}} {
		spec := StartSpec{RunID: "r", SessionID: "s", InstanceID: "i", ActorID: "a", Mount: t.TempDir(), ProbeOnly: true}
		var in, out bytes.Buffer
		_ = encode(&in, frame{header: header{Version: version.v, Build: version.b, RunID: "r", SessionID: "s", InstanceID: "i", ActorID: "a", Seq: 1, Op: "hello"}, Spec: &spec})
		if e := serve(context.Background(), &in, &out, func(string, string) (Identity, error) { return Identity{MountID: 1}, nil }); e == nil || out.Len() != 0 {
			t.Fatalf("accepted previous protocol %v %v", version, e)
		}
	}
}

func TestLostDirectoryMutationIsUnknownAndNotRetried(t *testing.T) {
	bin, _ := os.Executable()
	mount := t.TempDir()
	ctx := context.Background()
	s, e := Start(ctx, bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "lost-dir", ActorID: "mkdir-die", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Mkdir(ctx, "tree"); e == nil {
		t.Fatal("lost response accepted")
	}
	count := 0
	for _, ev := range s.Events() {
		if ev.Op == "mkdir" {
			count++
			if !ev.Unknown {
				t.Fatal("missing unknown")
			}
		}
	}
	if count != 1 {
		t.Fatal("mutation retried", count)
	}
	_ = s.Close(ctx)
	if info, e := os.Stat(filepath.Join(mount, ".dingofs-test/run/lost-dir/tree")); e != nil || !info.IsDir() {
		t.Fatalf("unknown target lost %v", e)
	}
}
