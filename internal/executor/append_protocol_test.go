package executor

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAppendProtocolTwoFrames(t *testing.T) {
	w, mount := startTestHelper(t)
	ctx := context.Background()
	prefix := bytes.Repeat([]byte("p"), 65536)
	tail := bytes.Repeat([]byte("t"), 98304)
	if r, err := w.WriteFile(ctx, "payload", prefix); err != nil || r.Errno != 0 || r.Bytes != 65536 {
		t.Fatalf("baseline %+v %v", r, err)
	}
	bin, _ := os.Executable()
	reader, err := Start(ctx, bin, StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: "append-reader", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second, JoinExisting: true})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(ctx)
	if r, err := w.AppendFile(ctx, "payload", tail); err != nil || r.Errno != 0 || r.Bytes != 98304 {
		t.Fatalf("append %+v %v", r, err)
	}
	actual, r, err := reader.ReadFile(ctx, "payload")
	if err != nil || r.Errno != 0 || len(actual) != 163840 || !bytes.Equal(actual[:65536], prefix) || !bytes.Equal(actual[65536:], tail) {
		t.Fatalf("read len=%d result=%+v err=%v", len(actual), r, err)
	}
}

func TestAppendProtocolRejectsOldHandshake(t *testing.T) {
	for _, pair := range []struct {
		version int
		build   string
	}{{8, Build}, {Protocol, "dingofs-test-r6"}} {
		spec := StartSpec{RunID: "r", SessionID: "s", InstanceID: "i", ActorID: "a", Mount: t.TempDir(), ProbeOnly: true}
		var in, out bytes.Buffer
		_ = encode(&in, frame{header: header{Version: pair.version, Build: pair.build, RunID: "r", SessionID: "s", InstanceID: "i", ActorID: "a", Seq: 1, Op: "hello"}, Spec: &spec})
		if err := serve(context.Background(), &in, &out, func(string, string) (Identity, error) { return Identity{MountID: 1}, nil }); err == nil || out.Len() != 0 {
			t.Fatalf("accepted old handshake %+v: %v", pair, err)
		}
	}
}

func TestAppendEmptyAndLostReply(t *testing.T) {
	ctx := context.Background()
	bin, _ := os.Executable()
	mount := t.TempDir()
	s, err := Start(ctx, bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "append-lost", ActorID: "append-die", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if r, err := s.AppendFile(ctx, "absent", nil); err == nil || r.Bytes != 0 {
		t.Fatalf("empty append accepted %+v %v", r, err)
	}
	if _, err := os.Stat(filepath.Join(mount, ".dingofs-test/run/append-lost/absent")); !os.IsNotExist(err) {
		t.Fatalf("empty append created file: %v", err)
	}
	if r, err := s.WriteFile(ctx, "payload", []byte("base")); err != nil || r.Errno != 0 {
		t.Fatalf("baseline %+v %v", r, err)
	}
	if _, err := s.AppendFile(ctx, "payload", []byte("tail")); err == nil {
		t.Fatal("lost reply accepted")
	}
	count := 0
	for _, ev := range s.Events() {
		if ev.Op == "append" {
			count++
			if !ev.Unknown {
				t.Fatal("lost append not unknown")
			}
		}
	}
	if count != 1 {
		t.Fatalf("append retried %d times", count)
	}
	_ = s.Close(ctx)
	actual, err := os.ReadFile(filepath.Join(mount, ".dingofs-test/run/append-lost/payload"))
	if err != nil || string(actual) != "basetail" {
		t.Fatalf("lost append target %q %v", actual, err)
	}
}
