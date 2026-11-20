package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type appendLocal struct{ treeLocal }

func (a appendLocal) AppendFile(_ context.Context, name string, data []byte) (executor.OpResult, error) {
	f, err := os.OpenFile(filepath.Join(a.dir, name), os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return executor.OpResult{Errno: posix.Errno(err)}, eIfNoErrno(err)
	}
	n, err := f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return executor.OpResult{Bytes: int64(n), Errno: posix.Errno(err)}, eIfNoErrno(err)
}

type appendReader struct {
	appendLocal
	fault string
	stale int
}

func (r *appendReader) finalSize() int64 {
	i, err := os.Stat(filepath.Join(r.dir, "payload"))
	if err != nil {
		return -1
	}
	return i.Size()
}
func (r *appendReader) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	m, op, err := r.treeLocal.localMetadata.Stat(ctx, name)
	if r.finalSize() == 163840 {
		if r.fault == "stale-size" && r.stale > 0 {
			r.stale--
			m.Size = 65536
		}
		if r.fault == "wrong-size" {
			m.Size = 163839
		}
		if r.fault == "stat-missing" {
			op.Errno = int(syscall.ENOENT)
		}
		if r.fault == "stat-eio" {
			op.Errno = int(syscall.EIO)
		}
		if r.fault == "stat-transport" {
			return m, op, errors.New("transport disconnected")
		}
	}
	if r.finalSize() == -1 && r.fault == "delete-stat-visible" {
		op.Errno = 0
	}
	return m, op, err
}
func (r *appendReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	b, op, err := r.treeLocal.ReadFile(ctx, name)
	if r.finalSize() == 163840 {
		if r.fault == "prefix" {
			b[3] ^= 1
		}
		if r.fault == "suffix" {
			b[65536+3] ^= 1
		}
		if r.fault == "short-read" {
			b = b[:len(b)-1]
			op.Bytes--
		}
		if r.fault == "read-missing-with-bytes" {
			op.Errno = int(syscall.ENOENT)
		}
	}
	if r.finalSize() == -1 && r.fault == "delete-read-visible" {
		return []byte("stale"), executor.OpResult{Bytes: 5}, nil
	}
	return b, op, err
}

func TestAppendVisibility(t *testing.T) {
	for _, tc := range []struct {
		name, fault, contract string
		pass                  bool
	}{
		{"valid", "", "close-to-open", true},
		{"prefix-corrupt", "prefix", "close-to-open", false},
		{"suffix-corrupt", "suffix", "close-to-open", false},
		{"size-wrong", "wrong-size", "close-to-open", false},
		{"short-read", "short-read", "close-to-open", false},
		{"read-missing-with-bytes", "read-missing-with-bytes", "close-to-open", false},
		{"stat-missing", "stat-missing", "close-to-open", false},
		{"stat-eio", "stat-eio", "close-to-open", false},
		{"stat-transport", "stat-transport", "close-to-open", false},
		{"delete-stat-visible", "delete-stat-visible", "close-to-open", false},
		{"delete-read-visible", "delete-read-visible", "close-to-open", false},
		{"stale-bounded", "stale-size", "bounded-convergence", true},
		{"stale-immediate", "stale-size", "close-to-open", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testCase, ok := Lookup("data.append_visibility")
			if !ok {
				t.Fatal("append case missing")
			}
			writer := appendLocal{treeLocal{localMetadata{localClient{t.TempDir()}}}}
			reader := &appendReader{appendLocal: writer, fault: tc.fault, stale: 1}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var observations []report.VisibilityObservation
			err = testCase.Run(context.Background(), &CaseContext{Client: writer, Reader: reader, ReaderMetadata: reader, WriterAppend: writer, Checks: ledger, Seed: 7, ConsistencyWindow: time.Second, ConsistencyContract: tc.contract, Observations: &observations})
			result := ledger.Finish()
			if (result.Status == report.Pass) != tc.pass || (err == nil) != tc.pass {
				t.Fatalf("status=%s err=%v checks=%+v", result.Status, err, result.Checks)
			}
			if tc.pass && (result.VerifiedBytes != 229376 || len(result.Checks) != 15) {
				t.Fatalf("contract=%+v", result)
			}
			if len(observations) == 0 {
				t.Fatal("missing observations")
			}
			if tc.fault == "stale-size" && tc.pass && len(observations) < 4 {
				t.Fatalf("expected retry: %+v", observations)
			}
		})
	}
}
