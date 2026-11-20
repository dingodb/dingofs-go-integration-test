package executor

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAbortRetainedHelperNeedsNoFilesystemAccess(t *testing.T) {
	helper, mount := startTestHelper(t)
	if _, e := helper.WriteFile(context.Background(), "payload", []byte("retained")); e != nil {
		t.Fatal(e)
	}
	offline := filepath.Join(t.TempDir(), "offline")
	if e := os.Rename(mount, offline); e != nil {
		t.Fatal(e)
	}
	api, ok := any(helper).(interface{ AbortRetained(context.Context) error })
	if !ok {
		t.Fatal("helper has no filesystem-independent retained termination")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if e := api.AbortRetained(ctx); e != nil {
		t.Fatal(e)
	}
	if e := api.AbortRetained(ctx); e != nil {
		t.Fatal("abort not idempotent", e)
	}
	select {
	case <-helper.done:
	default:
		t.Fatal("helper exit not confirmed")
	}
	if len(helper.Events()) != 2 {
		t.Fatal("unexpected protocol request during abort")
	}
	b, e := os.ReadFile(filepath.Join(offline, ".dingofs-test", "run-test", "instance-test", "payload"))
	if e != nil || string(b) != "retained" {
		t.Fatalf("retained data changed: %q %v", b, e)
	}
}
