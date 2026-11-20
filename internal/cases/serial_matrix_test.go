package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type serialMatrixWriter struct{ *stageSyncClient }

func (s serialMatrixWriter) RenameReplace(_ context.Context, oldName, newName string) (executor.OpResult, error) {
	err := os.Rename(filepath.Join(s.dir, oldName), filepath.Join(s.dir, newName))
	return executor.OpResult{}, err
}

func (s serialMatrixWriter) TruncateSync(_ context.Context, name string, size int64) (executor.OpResult, error) {
	f, e := os.OpenFile(filepath.Join(s.dir, name), os.O_RDWR, 0)
	if e != nil {
		return executor.OpResult{}, e
	}
	e = f.Truncate(size)
	if e == nil {
		e = f.Sync()
	}
	if ce := f.Close(); e == nil {
		e = ce
	}
	return executor.OpResult{}, e
}
func (s serialMatrixWriter) WriteAtSync(context.Context, string, int64, []byte) (executor.OpResult, error) {
	panic("unused")
}
func (s serialMatrixWriter) DigestFile(context.Context, string) (string, int64, executor.OpResult, error) {
	panic("unused")
}
func (s serialMatrixWriter) ReadAt(context.Context, string, int64, int) ([]byte, executor.OpResult, error) {
	panic("unused")
}

type serialMatrixReader struct {
	localMetadata
	corrupt bool
	digests int
}

func (s *serialMatrixReader) DigestFirstOpen(_ context.Context, name string) (string, int64, executor.OpResult, error) {
	b, e := os.ReadFile(filepath.Join(s.dir, name))
	if e != nil {
		return "", 0, executor.OpResult{}, e
	}
	s.digests++
	if s.corrupt && s.digests == 1 && len(b) > 0 {
		b[0] ^= 1
	}
	h := sha256.Sum256(b)
	return fmt.Sprintf("%x", h), int64(len(b)), executor.OpResult{Bytes: int64(len(b))}, nil
}
func (s *serialMatrixReader) ReadAt(_ context.Context, name string, off int64, n int) ([]byte, executor.OpResult, error) {
	f, e := os.Open(filepath.Join(s.dir, name))
	if e != nil {
		return nil, executor.OpResult{}, e
	}
	defer f.Close()
	b := make([]byte, n)
	count, e := f.ReadAt(b, off)
	if e == io.EOF {
		e = nil
	}
	return b[:count], executor.OpResult{Bytes: int64(count)}, e
}
func (s *serialMatrixReader) WriteAtSync(context.Context, string, int64, []byte) (executor.OpResult, error) {
	panic("unused")
}
func (s *serialMatrixReader) TruncateSync(context.Context, string, int64) (executor.OpResult, error) {
	panic("unused")
}
func (s *serialMatrixReader) DigestFile(context.Context, string) (string, int64, executor.OpResult, error) {
	panic("unused")
}

func TestSerialStrictMatrixRejectsBadFirstOpen(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		base := localClient{t.TempDir()}
		writer := serialMatrixWriter{&stageSyncClient{localClient: base}}
		reader := &serialMatrixReader{localMetadata: localMetadata{base}, corrupt: corrupt}
		checks := []string{"publish/v1", "publish/v2", "publish/v3", "publish/v4", "publish/v5", "old-path-absent", "deleted-path-absent"}
		for _, phase := range []string{"v1", "v2", "v3", "v4", "v5"} {
			for _, prefix := range []string{"first-open/", "content/", "metadata/", "eof/", "read/", "stable/"} {
				checks = append(checks, prefix+phase)
			}
		}
		ledger, e := check.New(check.Spec{Required: checks})
		if e != nil {
			t.Fatal(e)
		}
		c := &CaseContext{Client: writer, Reader: reader, WriterSync: writer, WriterBoundary: writer, WriterMetadata: localMetadata{base}, ReaderCTO: reader, ReaderMetadata: reader, ReaderBoundary: reader, Checks: ledger, Seed: 7, ConsistencyContract: "close-to-open", ConsistencyWindow: time.Second, parameters: map[string]string{"version_size": "4KiB"}}
		err := SerialStrictMatrix(context.Background(), c)
		if corrupt {
			if err == nil || reader.digests != 1 {
				t.Fatalf("bad first open accepted: err=%v reads=%d", err, reader.digests)
			}
		} else if err != nil || ledger.Finish().Status != report.Pass {
			t.Fatalf("matrix failed: %v %+v", err, ledger.Finish())
		}
	}
}
