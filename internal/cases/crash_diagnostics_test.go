package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type diagnosticWriter struct {
	localClient
	file *os.File
}

func (w *diagnosticWriter) WriteFileOpen(_ context.Context, p string, b []byte) (executor.OpResult, error) {
	f, e := os.OpenFile(filepath.Join(w.dir, p), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return executor.OpResult{}, e
	}
	w.file = f
	n, e := f.Write(b)
	return executor.OpResult{Bytes: int64(n)}, e
}

type diagnosticReader struct {
	localMetadata
	mode  string
	calls []string
}

func (r *diagnosticReader) DigestFirstOpen(_ context.Context, p string) (string, int64, executor.OpResult, error) {
	r.calls = append(r.calls, "digest")
	if r.mode == "transport" {
		return "", 0, executor.OpResult{}, errors.New("lost response")
	}
	if r.mode == "read-error" {
		return "", 0, executor.OpResult{Errno: 5}, nil
	}
	b, e := os.ReadFile(filepath.Join(r.dir, p))
	if os.IsNotExist(e) {
		return "", 0, executor.OpResult{Errno: 2}, nil
	}
	if e != nil {
		return "", 0, executor.OpResult{}, e
	}
	h := sha256.Sum256(b)
	return fmt.Sprintf("%x", h), int64(len(b)), executor.OpResult{Bytes: int64(len(b))}, nil
}
func (r *diagnosticReader) Stat(ctx context.Context, p string) (executor.FileMetadata, executor.OpResult, error) {
	r.calls = append(r.calls, "stat")
	if r.mode == "meta-error" {
		return executor.FileMetadata{}, executor.OpResult{Errno: 5}, nil
	}
	return r.localMetadata.Stat(ctx, p)
}
func (r *diagnosticReader) ReadAt(_ context.Context, p string, off int64, size int) ([]byte, executor.OpResult, error) {
	r.calls = append(r.calls, "eof")
	if r.mode == "eof-error" {
		return nil, executor.OpResult{Errno: 5}, nil
	}
	f, e := os.Open(filepath.Join(r.dir, p))
	if e != nil {
		return nil, executor.OpResult{}, e
	}
	defer f.Close()
	b := make([]byte, size)
	n, e := f.ReadAt(b, off)
	if e == io.EOF {
		e = nil
	}
	return b[:n], executor.OpResult{Bytes: int64(n)}, e
}
func (r *diagnosticReader) WriteAtSync(context.Context, string, int64, []byte) (executor.OpResult, error) {
	panic("unexpected write")
}
func (r *diagnosticReader) TruncateSync(context.Context, string, int64) (executor.OpResult, error) {
	panic("unexpected truncate")
}
func (r *diagnosticReader) DigestFile(context.Context, string) (string, int64, executor.OpResult, error) {
	panic("expected fresh open")
}
func TestCrashDiagnosticsObserveWithoutPersistenceAssertions(t *testing.T) {
	for _, id := range []string{"data.close_only_crash_diagnostic", "data.open_unsynced_crash_diagnostic"} {
		for _, tc := range []struct{ mode, outcome string }{{"full", "FULL"}, {"partial", "PARTIAL"}, {"empty", "EMPTY"}, {"missing", "MISSING"}, {"other", "OTHER_CONTENT"}, {"overlong", "OVERLONG"}, {"read-error", "READ_ERROR"}, {"meta-error", "FULL"}, {"eof-error", "FULL"}, {"transport", ""}} {
			t.Run(id+"/"+tc.mode, func(t *testing.T) {
				testCase, ok := Lookup(id)
				if !ok {
					t.Fatal("diagnostic case missing")
				}
				dir := t.TempDir()
				writer := &diagnosticWriter{localClient: localClient{dir}}
				t.Cleanup(func() {
					if writer.file != nil {
						_ = writer.file.Close()
					}
				})
				reader := &diagnosticReader{localMetadata: localMetadata{localClient{dir}}, mode: tc.mode}
				ledger, _ := check.New(testCase.Spec)
				d := &report.CrashDiagnostic{}
				c := &CaseContext{Client: writer, WriterUnsynced: writer, Checks: ledger, Seed: 5, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open", Diagnostic: d, PrepareRecovery: func(context.Context) error {
					if _, e := os.Stat(filepath.Join(dir, "payload")); !os.IsNotExist(e) {
						t.Fatal("marker after payload")
					}
					return nil
				}, Remount: func(_ context.Context, data []byte) (Client, bool, error) {
					open := id == "data.open_unsynced_crash_diagnostic"
					if open != (writer.file != nil) || len(reader.calls) != 0 || len(data) != 16<<20 {
						t.Fatal("fault boundary changed or warmed")
					}
					if writer.file != nil {
						_ = writer.file.Close()
						writer.file = nil
					}
					p := filepath.Join(dir, "payload")
					switch tc.mode {
					case "partial":
						_ = os.Truncate(p, 1234)
					case "empty":
						_ = os.Truncate(p, 0)
					case "missing":
						_ = os.Remove(p)
					case "other":
						f, _ := os.OpenFile(p, os.O_WRONLY, 0)
						_, _ = f.WriteAt([]byte("bad"), 0)
						_ = f.Close()
					case "overlong":
						f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
						_, _ = f.Write([]byte("x"))
						_ = f.Close()
					}
					return reader, true, nil
				}}
				e := testCase.Run(context.Background(), c)
				if tc.mode == "transport" {
					if e == nil || d.Completed {
						t.Fatal("transport became observation")
					}
					return
				}
				if e != nil || !d.Completed || d.Outcome != tc.outcome || ledger.Finish().Status != report.Pass || ledger.Finish().VerifiedBytes != 0 {
					t.Fatalf("mode=%s error=%v diagnostic=%+v checks=%+v", tc.mode, e, d, ledger.Finish())
				}
				if len(reader.calls) == 0 || reader.calls[0] != "digest" {
					t.Fatal("first request refreshed metadata")
				}
				reads := 0
				for _, op := range reader.calls {
					if op == "digest" {
						reads++
					}
				}
				if reads != 1 {
					t.Fatal("observation retried")
				}
			})
		}
	}
}
