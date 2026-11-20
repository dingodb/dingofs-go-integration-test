package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type sparseLocal struct {
	localMetadata
	corruptHole bool
}

func (s sparseLocal) WriteAtSync(_ context.Context, p string, offset int64, data []byte) (executor.OpResult, error) {
	f, e := os.OpenFile(filepath.Join(s.dir, p), os.O_WRONLY, 0)
	if e != nil {
		return executor.OpResult{}, e
	}
	n, e := f.WriteAt(data, offset)
	if e == nil {
		e = f.Sync()
	}
	if closeErr := f.Close(); e == nil {
		e = closeErr
	}
	return executor.OpResult{Bytes: int64(n)}, e
}
func (s sparseLocal) WriteSharedAtSync(ctx context.Context, p string, offset int64, data []byte) (executor.OpResult, error) {
	return s.WriteAtSync(ctx, p, offset, data)
}
func (s sparseLocal) TruncateSync(context.Context, string, int64) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}
func (s sparseLocal) DigestFile(_ context.Context, p string) (string, int64, executor.OpResult, error) {
	f, e := os.Open(filepath.Join(s.dir, p))
	if e != nil {
		return "", 0, executor.OpResult{}, e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), n, executor.OpResult{Bytes: n}, e
}
func (s sparseLocal) ReadAt(_ context.Context, p string, offset int64, size int) ([]byte, executor.OpResult, error) {
	f, e := os.Open(filepath.Join(s.dir, p))
	if e != nil {
		return nil, executor.OpResult{}, e
	}
	defer f.Close()
	b := make([]byte, size)
	n, e := f.ReadAt(b, offset)
	if e == io.EOF {
		e = nil
	}
	b = b[:n]
	if s.corruptHole && offset == 0 && n > 0 {
		b[0] = 1
	}
	return b, executor.OpResult{Bytes: int64(n)}, e
}

func TestSparseSeekWrite(t *testing.T) {
	for _, tc := range []struct {
		name    string
		corrupt bool
		want    report.Status
	}{{"valid", false, report.Pass}, {"hole corruption", true, report.Fail}} {
		t.Run(tc.name, func(t *testing.T) {
			base := localClient{t.TempDir()}
			meta := localMetadata{base}
			writer := sparseLocal{localMetadata: meta}
			reader := sparseLocal{localMetadata: meta, corruptHole: tc.corrupt}
			ledger, _ := check.New(check.Spec{Required: []string{"empty-created", "tail-write", "reader-size", "reader-digest", "hole-zero", "tail-content", "eof", "reader-converged"}})
			err := sparseSeekWrite(context.Background(), &CaseContext{Client: base, Reader: base, WriterBoundary: writer, ReaderBoundary: reader, ReaderMetadata: reader, Checks: ledger, ConsistencyWindow: time.Second, ConsistencyContract: "bounded-convergence"}, 8192)
			if got := ledger.Finish().Status; got != tc.want || (tc.want == report.Pass && err != nil) || (tc.want == report.Fail && err == nil) {
				t.Fatalf("status=%s err=%v", got, err)
			}
		})
	}
}
