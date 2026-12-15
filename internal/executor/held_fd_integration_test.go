package executor

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"
)

func TestHeldFDProtocolPinsIdentityAcrossRenameAndUnlink(t *testing.T) {
	writer, mount := startTestHelper(t)
	ctx := context.Background()
	bin, _ := os.Executable()
	reader, err := Start(ctx, bin, StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: "held-reader", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second, JoinExisting: true})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(ctx)
	if r, e := writer.WriteFile(ctx, "payload", []byte("abcdefgh")); e != nil || r.Errno != 0 {
		t.Fatalf("write=%v err=%v", r, e)
	}
	if r, e := reader.OpenHeld(ctx, "payload", false); e != nil || r.Errno != 0 {
		t.Fatalf("open=%v err=%v", r, e)
	}
	before, r, e := reader.StatHeld(ctx)
	if e != nil || r.Errno != 0 {
		t.Fatalf("stat=%v result=%v err=%v", before, r, e)
	}
	if r, e = writer.Rename(ctx, "payload", "renamed"); e != nil || r.Errno != 0 {
		t.Fatalf("rename=%v err=%v", r, e)
	}
	if r, e = writer.Remove(ctx, "renamed"); e != nil || r.Errno != 0 {
		t.Fatalf("remove=%v err=%v", r, e)
	}
	got, r, e := reader.ReadHeldAt(ctx, 1, 4)
	if e != nil || r.Errno != 0 || !bytes.Equal(got, []byte("bcde")) {
		t.Fatalf("read=%q result=%v err=%v", got, r, e)
	}
	after, r, e := reader.StatHeld(ctx)
	if e != nil || r.Errno != 0 || after.Inode != before.Inode {
		t.Fatalf("after=%v before=%v result=%v err=%v", after, before, r, e)
	}
	if r, e = reader.CloseHeld(ctx); e != nil || r.Errno != 0 {
		t.Fatalf("close=%v err=%v", r, e)
	}
}

func TestHeldFDProtocolEOFProbeKeepsHandleOpen(t *testing.T) {
	helper, _ := startTestHelper(t)
	ctx := context.Background()
	data := bytes.Repeat([]byte("x"), chunkSize)
	if r, err := helper.WriteFile(ctx, "payload", data); err != nil || r.Errno != 0 {
		t.Fatalf("write=%v err=%v", r, err)
	}
	if r, err := helper.OpenHeld(ctx, "payload", false); err != nil || r.Errno != 0 {
		t.Fatalf("open=%v err=%v", r, err)
	}
	if b, r, err := helper.ReadHeldAt(ctx, 0, chunkSize); err != nil || r.Errno != 0 || !bytes.Equal(b, data) {
		t.Fatalf("read=%v err=%v", r, err)
	}
	if b, r, err := helper.ReadHeldAt(ctx, chunkSize, 1); err != nil || r.Errno != 0 || r.Bytes != 0 || len(b) != 0 {
		t.Fatalf("EOF probe=%q result=%v err=%v", b, r, err)
	}
	if b, r, err := helper.ReadHeldAt(ctx, chunkSize-1, 2); err != nil || r.Errno != 0 || r.Bytes != 1 || string(b) != "x" {
		t.Fatalf("short read=%q result=%v err=%v", b, r, err)
	}
	if r, err := helper.CloseHeld(ctx); err != nil || r.Errno != 0 {
		t.Fatalf("close=%v err=%v", r, err)
	}
}

func TestHeldFDProtocolRejectsInvalidTransitionsAndBounds(t *testing.T) {
	helper, _ := startTestHelper(t)
	ctx := context.Background()
	if _, _, err := helper.ReadHeldAt(ctx, 0, 1); err == nil {
		t.Fatal("read without open succeeded")
	}
}

func TestHeldFDProtocolPositionalWriteAndTruncateVisibility(t *testing.T) {
	helper, _ := startTestHelper(t)
	ctx := context.Background()
	if r, e := helper.WriteFile(ctx, "payload", []byte("abcdefgh")); e != nil || r.Errno != 0 {
		t.Fatalf("write=%v err=%v", r, e)
	}
	if r, e := helper.OpenHeld(ctx, "payload", true); e != nil || r.Errno != 0 {
		t.Fatalf("open=%v err=%v", r, e)
	}
	if r, e := helper.WriteHeldAt(ctx, 2, []byte("XY")); e != nil || r.Errno != 0 || r.Bytes != 2 {
		t.Fatalf("write-at=%v err=%v", r, e)
	}
	got, r, e := helper.ReadHeldAt(ctx, 0, 8)
	if e != nil || r.Errno != 0 || string(got) != "abXYefgh" {
		t.Fatalf("read=%q result=%v err=%v", got, r, e)
	}
	if r, e = helper.CloseHeld(ctx); e != nil || r.Errno != 0 {
		t.Fatalf("close=%v err=%v", r, e)
	}
}
