package executor

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNormalOwnerTransferToSecondMountPreservesNewVersion(t *testing.T) {
	testOwnerTransfer(t, false)
}

func TestCrossHostOwnerTransferPreservesNewVersion(t *testing.T) {
	testOwnerTransfer(t, true)
}

func testOwnerTransfer(t *testing.T, crossHost bool) {
	t.Helper()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	mount, output := t.TempDir(), t.TempDir()
	spec := StartSpec{RunID: "transfer-run", SessionID: "transfer-session", InstanceID: "transfer-instance", ActorID: "client1", Mount: mount, OutputDir: output, RequestTimeout: time.Second}
	spec.CrossHost = crossHost
	old, err := Start(ctx, bin, spec)
	if err != nil {
		t.Fatal(err)
	}
	v1, v2 := bytes.Repeat([]byte("a"), 4096), bytes.Repeat([]byte("b"), 4096)
	token := "transfer-token"
	for _, file := range []struct {
		name string
		data []byte
	}{{".owner", []byte(token)}, {"payload", v1}} {
		r, e := old.WriteFileSyncOpen(ctx, file.name, file.data)
		if e != nil || r.Errno != 0 || r.Bytes != int64(len(file.data)) {
			t.Fatalf("write %s: %+v %v", file.name, r, e)
		}
		if r, e = old.ReleaseFile(ctx); e != nil || r.Errno != 0 {
			t.Fatalf("release %s: %+v %v", file.name, r, e)
		}
	}
	join := spec
	join.ActorID = "client3"
	join.JoinExisting = true
	second, err := Start(ctx, bin, join)
	if err != nil {
		t.Fatal(err)
	}
	readerSpec := spec
	readerSpec.ActorID = "client2"
	readerSpec.JoinExisting = true
	reader, err := Start(ctx, bin, readerSpec)
	if err != nil {
		t.Fatal(err)
	}
	old.Retain()
	if err = old.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err = second.Close(ctx); err != nil {
		t.Fatal(err)
	}
	join.JoinExisting = false
	join.Reclaim = true
	join.ReclaimToken = token
	join.ReclaimSHA256 = digestForTest(v1)
	join.ReclaimSize = int64(len(v1))
	second, err = Start(ctx, bin, join)
	if err != nil {
		t.Fatal(err)
	}
	r, e := second.WriteFileSyncOpen(ctx, "payload", v2)
	if e != nil || r.Errno != 0 || r.Bytes != int64(len(v2)) {
		t.Fatalf("new write: %+v %v", r, e)
	}
	if r, e = second.ReleaseFile(ctx); e != nil || r.Errno != 0 {
		t.Fatalf("new release: %+v %v", r, e)
	}
	got, r, e := reader.ReadFile(ctx, "payload")
	if e != nil || r.Errno != 0 || !bytes.Equal(got, v2) {
		t.Fatalf("reader got stale content: %+v %v", r, e)
	}
	if err = reader.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err = second.Close(ctx); err != nil {
		t.Fatal(err)
	}
	namespace := ".dingofs-test"
	if crossHost {
		namespace = ".dingofs-test-cross-host"
	}
	if _, err = os.Stat(filepath.Join(mount, namespace, "transfer-run", "transfer-instance")); !os.IsNotExist(err) {
		t.Fatalf("namespace retained: %v", err)
	}
}
