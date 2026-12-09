package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// The filesystem operations are real; only post-publication stale observations
// are injected, because a local filesystem cannot emulate distributed caches.
type negativePublishReader struct {
	localMetadata
	stale                                       int
	forever, corrupt, wrongMode, staleDirectory bool
	sourceStillReadable                         bool
}

func (r *negativePublishReader) Stat(ctx context.Context, path string) (executor.FileMetadata, executor.OpResult, error) {
	meta, result, err := r.localMetadata.Stat(ctx, path)
	if path == "published" && result.Errno == 0 {
		if r.forever || r.stale > 0 {
			r.stale--
			return executor.FileMetadata{}, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
		}
		if r.wrongMode {
			meta.Mode ^= 0111
		}
	}
	return meta, result, err
}

func (r *negativePublishReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	if r.sourceStillReadable && path == "staging" {
		return []byte("stale"), executor.OpResult{Bytes: 5}, nil
	}
	data, result, err := r.localMetadata.ReadFile(ctx, path)
	if os.IsNotExist(err) {
		return nil, result, nil
	}
	if r.corrupt && path == "published" && len(data) > 0 {
		data[0] ^= 1
	}
	return data, result, err
}

func (r *negativePublishReader) ReadDir(ctx context.Context) ([]string, executor.OpResult, error) {
	if r.staleDirectory {
		return []string{"staging"}, executor.OpResult{}, nil
	}
	return r.localMetadata.ReadDir(ctx)
}

func TestNegativeDentryRenamePublish(t *testing.T) {
	for _, test := range []struct {
		name, contract                              string
		stale                                       int
		forever, corrupt, wrongMode, staleDirectory bool
		sourceStillReadable                         bool
		want                                        report.Status
	}{
		{name: "immediate", contract: "close-to-open", want: report.Pass},
		{name: "delayed bounded", contract: "bounded-convergence", stale: 1, want: report.Pass},
		{name: "delayed first observation", contract: "close-to-open", stale: 1, want: report.Fail},
		{name: "persistent negative", contract: "bounded-convergence", forever: true, want: report.Fail},
		{name: "wrong content", contract: "close-to-open", corrupt: true, want: report.Fail},
		{name: "wrong mode", contract: "close-to-open", wrongMode: true, want: report.Fail},
		{name: "stale directory", contract: "close-to-open", staleDirectory: true, want: report.Fail},
		{name: "source still readable", contract: "final-consistency", sourceStillReadable: true, want: report.Fail},
	} {
		t.Run(test.name, func(t *testing.T) {
			testCase, ok := Lookup("meta.negative_dentry_rename_publish")
			if !ok {
				t.Fatal("negative-dentry publication case missing")
			}
			base := localMetadata{localClient{t.TempDir()}}
			reader := &negativePublishReader{localMetadata: base, stale: test.stale, forever: test.forever, corrupt: test.corrupt, wrongMode: test.wrongMode, staleDirectory: test.staleDirectory}
			reader.sourceStillReadable = test.sourceStillReadable
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var observations []report.VisibilityObservation
			err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: reader, WriterMetadata: base, ReaderMetadata: reader, Checks: ledger, Seed: 5, ConsistencyWindow: 400 * time.Millisecond, ConsistencyContract: test.contract, Observations: &observations})
			result := ledger.Finish()
			if result.Status != test.want || (err != nil) != (test.want == report.Fail) {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			if len(observations) < 2 || observations[0].Phase != "negative-prime" || observations[0].Errno != int(syscall.ENOENT) {
				t.Fatalf("missing negative lookup evidence: %+v", observations)
			}
			if test.want == report.Pass {
				if result.VerifiedBytes != 65536 {
					t.Fatalf("verified bytes=%d", result.VerifiedBytes)
				}
				entries, e := os.ReadDir(base.dir)
				if e != nil || len(entries) != 0 {
					t.Fatalf("cleanup entries=%v err=%v", entries, e)
				}
			}
		})
	}
}

func TestNegativeDentryRenamePublishRejectsExistingDestination(t *testing.T) {
	testCase, ok := Lookup("meta.negative_dentry_rename_publish")
	if !ok {
		t.Fatal("case missing")
	}
	base := localMetadata{localClient{t.TempDir()}}
	if err := os.WriteFile(filepath.Join(base.dir, "published"), []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: base, WriterMetadata: base, ReaderMetadata: base, Checks: ledger, Seed: 5})
	if err == nil || ledger.Finish().Status != report.Fail {
		t.Fatalf("existing target accepted: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(base.dir, "published"))
	if err != nil || string(data) != "existing" {
		t.Fatalf("existing target altered: %q %v", data, err)
	}
}
