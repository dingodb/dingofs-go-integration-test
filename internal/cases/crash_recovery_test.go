package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFsyncCrashRecoveryFirstReadAndFaultBoundary(t *testing.T) {
	for _, mode := range []string{"ok", "corrupt", "stale-meta", "stale-mtime", "extra-eof", "regress", "missing", "restart-error"} {
		t.Run(mode, func(t *testing.T) {
			s, ok := Lookup("data.fsync_crash_recovery")
			if !ok {
				t.Fatal("crash recovery case missing")
			}
			base := localMetadata{localClient{t.TempDir()}}
			writer := &heldSyncClient{localClient: base.localClient}
			reader := &ctoMutationFixture{localMetadata: base, phase: 2, reads: map[int]int{}, seen: map[int][]byte{1: []byte("old")}, mode: mode}
			ledger, _ := check.New(s.Spec)
			prepared, faulted := false, false
			c := &CaseContext{Client: writer, Reader: reader, WriterSync: writer, WriterMetadata: base, Checks: ledger, Seed: 3, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open", PrepareRecovery: func(context.Context) error {
				if _, e := os.Stat(filepath.Join(base.dir, "payload")); !os.IsNotExist(e) {
					t.Fatal("marker prepared after payload")
				}
				prepared = true
				return nil
			}, Remount: func(_ context.Context, data []byte) (Client, bool, error) {
				if !prepared || writer.file != nil || len(data) != 16<<20 || len(reader.calls) != 0 {
					t.Fatal("fault boundary violated or reader prewarmed")
				}
				faulted = true
				if mode == "restart-error" {
					return nil, false, errors.New("restart failed")
				}
				return reader, true, nil
			}}
			e := s.Run(context.Background(), c)
			if mode == "ok" {
				if e != nil || ledger.Finish().Status != report.Pass {
					t.Fatalf("success failed: %v %+v", e, ledger.Finish())
				}
			} else if e == nil {
				t.Fatal("invalid recovery passed")
			}
			if !faulted {
				t.Fatal("fault omitted")
			}
			if mode != "ok" && mode != "restart-error" && mode != "regress" && len(reader.calls) > 3 {
				t.Fatal("bad first read was retried")
			}
			if len(reader.calls) > 0 && reader.calls[0] != "digest" {
				t.Fatal("metadata refreshed before first digest")
			}
		})
	}
}
