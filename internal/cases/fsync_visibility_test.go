package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type heldSyncClient struct {
	localClient
	file *os.File
}

func (c *heldSyncClient) WriteFileSyncOpen(_ context.Context, name string, data []byte) (executor.OpResult, error) {
	f, err := os.OpenFile(filepath.Join(c.dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return executor.OpResult{}, err
	}
	c.file = f
	n, err := f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	return executor.OpResult{Bytes: int64(n)}, err
}
func (c *heldSyncClient) ReleaseFile(context.Context) (executor.OpResult, error) {
	if c.file == nil {
		return executor.OpResult{}, os.ErrClosed
	}
	err := c.file.Close()
	c.file = nil
	return executor.OpResult{}, err
}

type verifyingHeldReader struct {
	Client
	writer       *heldSyncClient
	observedOpen bool
}

func (r *verifyingHeldReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	r.observedOpen = r.writer.file != nil
	return r.Client.ReadFile(ctx, name)
}

func TestFsyncVisibilityReadsWhileWriterDescriptorOpen(t *testing.T) {
	testCase, ok := Lookup("data.fsync_visibility")
	if !ok {
		t.Fatal("fsync case missing")
	}
	w := &heldSyncClient{localClient: localClient{dir: t.TempDir()}}
	r := &verifyingHeldReader{Client: w.localClient, writer: w}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	err = FsyncVisibility(context.Background(), &CaseContext{Client: w, Reader: r, WriterSync: w, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second})
	if err != nil || ledger.Finish().Status != report.Pass || !r.observedOpen || w.file != nil {
		t.Fatalf("fsync visibility: err=%v status=%s observed_open=%t", err, ledger.Finish().Status, r.observedOpen)
	}
}
