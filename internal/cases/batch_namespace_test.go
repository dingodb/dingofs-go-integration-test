package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type batchReader struct {
	localMetadata
	fault     string
	remaining int
	cached    executor.FileMetadata
}

func (r *batchReader) mutated() bool {
	_, err := os.Stat(filepath.Join(r.dir, "new-00"))
	return err == nil
}

func (r *batchReader) ReadDir(ctx context.Context) ([]string, executor.OpResult, error) {
	names, result, err := r.localMetadata.ReadDir(ctx)
	if r.mutated() {
		switch r.fault {
		case "duplicate":
			names = append(names, "new-00")
		case "missing":
			names = names[:len(names)-1]
		case "old-entry":
			names = append(names, "original-00")
		case "delayed":
			if r.remaining > 0 {
				r.remaining--
				names = append(names, "original-00")
			}
		}
	}
	sort.Strings(names)
	return names, result, err
}

func (r *batchReader) Stat(ctx context.Context, path string) (executor.FileMetadata, executor.OpResult, error) {
	meta, result, err := r.localMetadata.Stat(ctx, path)
	if path == "original-31" && result.Errno == 0 {
		r.cached = meta
	}
	if r.mutated() && r.fault == "stale-stat" && path == "original-31" {
		return r.cached, executor.OpResult{}, nil
	}
	if r.mutated() && r.fault == "wrong-size" && path == "new-00" {
		meta.Size++
	}
	return meta, result, err
}

func (r *batchReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	if r.mutated() && r.fault == "swapped-content" {
		if path == "new-00" {
			path = "new-01"
		} else if path == "new-01" {
			path = "new-00"
		}
	}
	return r.localMetadata.ReadFile(ctx, path)
}

func TestBatchNamespaceVisibility(t *testing.T) {
	for _, test := range []struct {
		name, fault, contract string
		want                  report.Status
	}{
		{"normal", "", "close-to-open", report.Pass},
		{"duplicate entry", "duplicate", "close-to-open", report.Fail},
		{"missing entry", "missing", "close-to-open", report.Fail},
		{"old name remains", "old-entry", "close-to-open", report.Fail},
		{"deleted stat remains", "stale-stat", "close-to-open", report.Fail},
		{"wrong size", "wrong-size", "close-to-open", report.Fail},
		{"same-size files swapped", "swapped-content", "close-to-open", report.Fail},
		{"delayed bounded", "delayed", "bounded-convergence", report.Pass},
		{"delayed first observation", "delayed", "close-to-open", report.Fail},
	} {
		t.Run(test.name, func(t *testing.T) {
			testCase, ok := Lookup("meta.batch_namespace_visibility")
			if !ok {
				t.Fatal("batch namespace case missing")
			}
			base := localMetadata{localClient{t.TempDir()}}
			reader := &batchReader{localMetadata: base, fault: test.fault, remaining: 1}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var observations []report.VisibilityObservation
			err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: reader, WriterMetadata: base, ReaderMetadata: reader, Checks: ledger, Seed: 9, ConsistencyWindow: time.Second, ConsistencyContract: test.contract, Observations: &observations})
			result := ledger.Finish()
			if test.fault == "stale-stat" || test.fault == "wrong-size" || test.fault == "swapped-content" {
				if len(observations) == 0 || len(observations[len(observations)-1].PathMismatches) == 0 {
					t.Fatalf("failed paths missing from evidence: %+v", observations)
				}
			}
			if result.Status != test.want || (err != nil) != (test.want == report.Fail) {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			if test.want == report.Pass {
				if len(result.Checks) != 24 || result.VerifiedBytes != 196608 {
					t.Fatalf("incomplete checks: %+v", result)
				}
				entries, err := os.ReadDir(base.dir)
				if err != nil || len(entries) != 0 {
					t.Fatalf("unclean directory: %v %v", entries, err)
				}
				if len(observations) < 3 || observations[0].Phase != "baseline" || observations[len(observations)-1].Phase != "cleanup" {
					t.Fatalf("missing phase evidence: %+v", observations)
				}
			}
		})
	}
}
