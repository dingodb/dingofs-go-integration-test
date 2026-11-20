package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type heldDataSyncClient struct {
	localClient
	file *os.File
}

type heldDataSyncMetadata struct {
	localMetadata
	writer *heldDataSyncClient
}

func (m heldDataSyncMetadata) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	if m.writer.file != nil {
		return executor.FileMetadata{}, executor.OpResult{}, errors.New("stat while payload FD held")
	}
	return m.localMetadata.Stat(ctx, name)
}
func (m heldDataSyncMetadata) ReadDir(ctx context.Context) ([]string, executor.OpResult, error) {
	return m.localMetadata.ReadDir(ctx)
}
func (m heldDataSyncMetadata) Rename(ctx context.Context, oldName, newName string) (executor.OpResult, error) {
	return m.localMetadata.Rename(ctx, oldName, newName)
}

func (w *heldDataSyncClient) WriteFileDataSyncOpen(_ context.Context, name string, data []byte) (executor.OpResult, error) {
	f, e := os.OpenFile(filepath.Join(w.dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return executor.OpResult{}, e
	}
	w.file = f
	n, e := f.Write(data)
	if e == nil {
		e = syscall.Fdatasync(int(f.Fd()))
	}
	return executor.OpResult{Bytes: int64(n)}, e
}

func TestDataSyncOpenCrashBoundaryAndFirstRead(t *testing.T) {
	if CrashBoundary("data.fdatasync_open_crash_recovery") != "fdatasync-open" || CrashDiagnosticBoundary("data.fdatasync_open_crash_recovery") != "" {
		t.Fatal("fdatasync case did not select strict crash recovery")
	}
	for _, mode := range []string{"ok", "corrupt", "missing", "restart-error"} {
		t.Run(mode, func(t *testing.T) {
			s, ok := Lookup("data.fdatasync_open_crash_recovery")
			if !ok {
				t.Fatal("fdatasync crash case missing")
			}
			base := localMetadata{localClient{t.TempDir()}}
			writer := &heldDataSyncClient{localClient: base.localClient}
			reader := &ctoMutationFixture{localMetadata: base, phase: 2, reads: map[int]int{}, seen: map[int][]byte{}, mode: mode}
			ledger, _ := check.New(s.Spec)
			prepared, crashed := false, false
			ctx := &CaseContext{Client: writer, Reader: reader, WriterMetadata: heldDataSyncMetadata{localMetadata: base, writer: writer}, WriterDataSync: writer, Checks: ledger, Seed: 3, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open", PrepareRecovery: func(context.Context) error { prepared = true; return nil }, Remount: func(_ context.Context, data []byte) (Client, bool, error) {
				if !prepared || writer.file == nil || len(data) != 32768 || len(reader.calls) != 0 {
					t.Fatal("fdatasync-open crash boundary violated")
				}
				crashed = true
				_ = writer.file.Close()
				writer.file = nil
				if mode == "restart-error" {
					return nil, false, errors.New("restart failed")
				}
				return reader, true, nil
			}}
			err := s.Run(context.Background(), ctx)
			if !crashed {
				t.Fatal("crash callback omitted")
			}
			if mode == "ok" && (err != nil || ledger.Finish().Status != report.Pass) {
				t.Fatalf("success: %v %+v", err, ledger.Finish())
			}
			if mode != "ok" && err == nil {
				t.Fatal("invalid recovery passed")
			}
			if len(reader.calls) > 0 && reader.calls[0] != "digest" {
				t.Fatalf("first call=%s", reader.calls[0])
			}
		})
	}
}
