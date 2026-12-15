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

type recreateReader struct {
	localMetadata
	fault         string
	remaining     int
	first, second []byte
}

func (r *recreateReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	if current, err := os.ReadFile(filepath.Join(r.dir, "old")); err == nil && len(current) == 98304 {
		r.second = append([]byte(nil), current...)
	}
	data, result, err := r.localMetadata.ReadFile(ctx, path)
	if path == "old" && result.Errno == 0 && len(data) == 65536 {
		r.first = append([]byte(nil), data...)
	}
	if path == "old" && result.Errno == 0 && len(data) == 98304 {
		r.second = append([]byte(nil), data...)
	}
	if len(r.second) > 0 {
		switch r.fault {
		case "stale-old":
			if path == "old" {
				data = append([]byte(nil), r.first...)
			}
		case "alias-new":
			if path == "new" {
				data = append([]byte(nil), r.second...)
			}
		case "delayed":
			if path == "old" && r.remaining > 0 {
				r.remaining--
				data = append([]byte(nil), r.first...)
			}
		}
	}
	return data, result, err
}

func (r *recreateReader) ReadDir(ctx context.Context) ([]string, executor.OpResult, error) {
	names, result, err := r.localMetadata.ReadDir(ctx)
	if r.fault == "stale-directory" && len(names) == 2 {
		names = []string{"new"}
	}
	return names, result, err
}

func TestRenameRecreateOldVisibility(t *testing.T) {
	for _, test := range []struct {
		name, fault, contract string
		want                  report.Status
	}{
		{"success", "", "close-to-open", report.Pass},
		{"stale old content", "stale-old", "close-to-open", report.Fail},
		{"new aliases recreated old", "alias-new", "close-to-open", report.Fail},
		{"stale directory", "stale-directory", "close-to-open", report.Fail},
		{"delayed bounded", "delayed", "bounded-convergence", report.Pass},
		{"delayed first observation", "delayed", "close-to-open", report.Fail},
	} {
		t.Run(test.name, func(t *testing.T) {
			testCase, ok := Lookup("meta.rename_recreate_old_visibility")
			if !ok {
				t.Fatal("rename/recreate case missing")
			}
			base := localMetadata{localClient{t.TempDir()}}
			reader := &recreateReader{localMetadata: base, fault: test.fault, remaining: 1}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var observations []report.VisibilityObservation
			err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: reader, WriterMetadata: base, ReaderMetadata: reader, Checks: ledger, Seed: 7, ConsistencyWindow: time.Second, ConsistencyContract: test.contract, Observations: &observations})
			result := ledger.Finish()
			if result.Status != test.want || (err != nil) != (test.want == report.Fail) {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			if test.want == report.Pass {
				if result.VerifiedBytes != 294912 || len(result.Checks) != len(testCase.Spec.Required) {
					t.Fatalf("incomplete verification: %+v", result)
				}
				entries, err := os.ReadDir(base.dir)
				if err != nil || len(entries) != 0 {
					t.Fatalf("unclean directory: %v %v", entries, err)
				}
				seen := map[string]bool{}
				for _, o := range observations {
					seen[o.Phase] = true
				}
				for _, phase := range []string{"baseline/old", "rename/old", "rename/new", "recreate/old", "recreate/new", "cleanup/old", "cleanup/new"} {
					if !seen[phase] {
						t.Fatalf("missing observation phase %s", phase)
					}
				}
			}
		})
	}
}

func TestRenameRecreatePreservesExistingDestination(t *testing.T) {
	testCase, ok := Lookup("meta.rename_recreate_old_visibility")
	if !ok {
		t.Fatal("case missing")
	}
	base := localMetadata{localClient{t.TempDir()}}
	if err := os.WriteFile(filepath.Join(base.dir, "new"), []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := testCase.Run(context.Background(), &CaseContext{Client: base, Reader: base, WriterMetadata: base, ReaderMetadata: base, Checks: ledger, Seed: 7, ConsistencyContract: "close-to-open"}); err == nil {
		t.Fatal("unexpected destination accepted")
	}
	data, err := os.ReadFile(filepath.Join(base.dir, "new"))
	if err != nil || string(data) != "untouched" {
		t.Fatalf("destination changed: %q %v", data, err)
	}
}
