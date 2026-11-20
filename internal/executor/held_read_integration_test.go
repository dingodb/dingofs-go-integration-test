package executor

import (
	"bytes"
	"context"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestHeldReadSurvivesUnlink(t *testing.T) {
	writer, mount := startTestHelper(t)
	ctx := context.Background()
	bin, _ := os.Executable()
	reader, err := Start(ctx, bin, StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: "client2", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second, JoinExisting: true})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(ctx)
	payload := bytes.Repeat([]byte("abcdef"), 20000)
	if r, e := writer.WriteFile(ctx, "payload", payload); e != nil || r.Errno != 0 {
		t.Fatalf("write %v %v", r, e)
	}
	if r, e := reader.OpenReadHeld(ctx, "payload"); e != nil || r.Errno != 0 {
		t.Fatalf("open %v %v", r, e)
	}
	if r, e := writer.Remove(ctx, "payload"); e != nil || r.Errno != 0 {
		t.Fatalf("unlink %v %v", r, e)
	}
	got, r, e := reader.ReadHeld(ctx)
	if e != nil || r.Errno != 0 || !bytes.Equal(got, payload) {
		t.Fatalf("held read len=%d result=%v err=%v", len(got), r, e)
	}
	_, r, e = reader.ReadFile(ctx, "payload")
	if e != nil || r.Errno != int(syscall.ENOENT) {
		t.Fatalf("new open result=%v err=%v", r, e)
	}
}
