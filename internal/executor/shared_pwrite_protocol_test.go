package executor

import (
	"context"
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
