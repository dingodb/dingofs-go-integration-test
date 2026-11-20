package executor

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestWriteDataSyncOpenKeepsDescriptorUntilCrashBoundary(t *testing.T) {
	s, mount := startTestHelper(t)
	ctx := context.Background()
	data := bytes.Repeat([]byte("D"), chunkSize+17)
	r, err := s.WriteFileDataSyncOpen(ctx, "payload", data)
	if err != nil || r.Errno != 0 || r.Bytes != int64(len(data)) {
		t.Fatalf("datasync write: %+v %v", r, err)
	}
	got, err := os.ReadFile(filepath.Join(mount, ".dingofs-test", "run-test", "instance-test", "payload"))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("payload mismatch: %v", err)
	}
	fds, err := os.ReadDir(filepath.Join("/proc", strconv.Itoa(s.cmd.Process.Pid), "fd"))
	if err != nil {
		t.Fatal(err)
	}
	held := false
	for _, fd := range fds {
		p, _ := os.Readlink(filepath.Join("/proc", strconv.Itoa(s.cmd.Process.Pid), "fd", fd.Name()))
		held = held || strings.HasSuffix(p, "/payload")
	}
	if !held {
		t.Fatal("datasynced payload FD closed before crash boundary")
	}
	for _, event := range s.Events()[1:] {
		if event.Op != "write_datasync" {
			t.Fatalf("unexpected operation %s", event.Op)
		}
	}
	if r, err = s.ReleaseFile(ctx); err != nil || r.Errno != 0 {
		t.Fatalf("release: %+v %v", r, err)
	}
	if _, err = s.WriteFileDataSyncOpen(ctx, "empty", nil); err == nil {
		t.Fatal("empty payload accepted")
	}
}
