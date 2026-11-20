package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteFileOpenHoldsUnsyncedDescriptorWithoutFinal(t *testing.T) {
	s, mount := startTestHelper(t)
	api, ok := any(s).(interface {
		WriteFileOpen(context.Context, string, []byte) (OpResult, error)
	})
	if !ok {
		t.Fatal("unsynced held write capability missing")
	}
	data := make([]byte, chunkSize+17)
	r, e := api.WriteFileOpen(context.Background(), "payload", data)
	if e != nil || r.Bytes != int64(len(data)) || r.Errno != 0 {
		t.Fatalf("write=%+v error=%v", r, e)
	}
	held := false
	fds, e := os.ReadDir(filepath.Join("/proc", fmt.Sprint(s.cmd.Process.Pid), "fd"))
	if e != nil {
		t.Fatal(e)
	}
	for _, fd := range fds {
		p, _ := os.Readlink(filepath.Join("/proc", fmt.Sprint(s.cmd.Process.Pid), "fd", fd.Name()))
		held = held || strings.HasSuffix(p, "/payload")
	}
	if !held {
		t.Fatal("payload descriptor was closed")
	}
	for _, event := range s.Events()[1:] {
		if event.Op != "write" {
			t.Fatalf("unexpected boundary operation: %s", event.Op)
		}
		raw, _ := json.Marshal(event)
		var v struct {
			Final *bool `json:"final"`
		}
		_ = json.Unmarshal(raw, &v)
		if v.Final == nil || *v.Final {
			t.Fatal("write final flag was not explicitly false")
		}
	}
	if e = s.AbortRetained(context.Background()); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(mount, ".dingofs-test", "run-test", "instance-test", "payload")); e != nil {
		t.Fatal("payload not retained", e)
	}
}
