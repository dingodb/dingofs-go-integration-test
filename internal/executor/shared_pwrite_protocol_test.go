package executor

import (
	"bytes"
	"context"
	"errors"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestSharedPwriteProtocol(t *testing.T) {
	writer, mount := startTestHelper(t)
	ctx := context.Background()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	reader, err := Start(ctx, bin, StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: "client2", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second, JoinExisting: true})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(ctx)
	if r, e := writer.WriteFile(ctx, "payload", []byte("aaaaaaaa")); e != nil || r.Errno != 0 {
		t.Fatalf("create: %+v %v", r, e)
	}
	if r, e := reader.WriteSharedAtSync(ctx, "payload", 4, []byte("BBBB")); e != nil || r.Errno != 0 || r.Bytes != 4 {
		t.Fatalf("shared write: %+v %v", r, e)
	}
	got, r, e := writer.ReadFile(ctx, "payload")
	if e != nil || r.Errno != 0 || string(got) != "aaaaBBBB" {
		t.Fatalf("final: %q %+v %v", got, r, e)
	}
	if r, e := reader.WriteSharedAtSync(ctx, "missing", 0, []byte("x")); e == nil && r.Errno != int(syscall.ENOENT) {
		t.Fatalf("missing accepted: %+v %v", r, e)
	}
}

func TestBoundaryIORewriteLostReply(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	spec := StartSpec{RunID: "test", SessionID: "session", InstanceID: "handoff-lost", Mount: t.TempDir(), OutputDir: t.TempDir(), ActorID: "client1", RequestTimeout: 5 * time.Second, MetadataCase: "data.truncate_append_handoff"}
	owner, err := Start(ctx, bin, spec)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close(ctx)
	if op, e := owner.WriteFile(ctx, "payload", make([]byte, 4096)); e != nil || op.Errno != 0 {
		t.Fatalf("baseline %v %v", op, e)
	}
	m, op, err := owner.Stat(ctx, "payload")
	if err != nil || op.Errno != 0 {
		t.Fatal(op, err)
	}
	spec.JoinExisting, spec.ActorID = true, "client2"
	peer, err := Start(ctx, bin, spec)
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close(ctx)
	want := bytes.Repeat([]byte{1}, 2048)
	if _, err = peer.RewriteSharedSync(ctx, m.Inode, want); !errors.Is(err, ErrMutationUnknown) {
		t.Fatalf("lost reply: %v", err)
	}
	count := 0
	for _, ev := range peer.Events() {
		if ev.Op == "rewrite_shared_sync" {
			count++
			if !ev.Unknown {
				t.Fatal("unconfirmed mutation marked known")
			}
		}
	}
	data, op, err := owner.ReadFile(ctx, "payload")
	if count != 1 || err != nil || op.Errno != 0 || !bytes.Equal(data, want) {
		t.Fatalf("attempts=%d size=%d op=%v err=%v", count, len(data), op, err)
	}
}
