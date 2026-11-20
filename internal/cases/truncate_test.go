package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

type brieflyStaleSize struct {
	localMetadata
	stale int
}
type lateCorrectSize struct{ localMetadata }

type disjointFileReader struct {
	localMetadata
	beforeSize, afterSize int64
	baseline              []byte
	stale                 bool
	stats                 int
}

func (r *disjointFileReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	if r.stale {
		return r.baseline, executor.OpResult{Bytes: int64(len(r.baseline))}, nil
	}
	data, result, err := r.localMetadata.ReadFile(ctx, name)
	if int64(len(data)) == r.beforeSize {
		r.baseline = append([]byte(nil), data...)
	}
	return data, result, err
}

func (r *disjointFileReader) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	meta, result, err := r.localMetadata.Stat(ctx, name)
	if err == nil && result.Errno == 0 && meta.Size == r.afterSize {
		r.stats++
		r.stale = true
		if r.stats == 1 {
			meta.Size = r.beforeSize
		}
	}
	return meta, result, err
}

func TestTruncateRequiresContentAndSizeInSameRound(t *testing.T) {
	for _, tc := range []struct {
		id                    string
		beforeSize, afterSize int64
	}{
		{"data.truncate_visibility", 4 << 20, (1 << 20) + 1},
		{"data.truncate_extend_zero_fill", 1 << 20, 8 << 20},
	} {
		t.Run(tc.id, func(t *testing.T) {
			testCase, _ := Lookup(tc.id)
			base := localMetadata{localClient{t.TempDir()}}
			reader := &disjointFileReader{localMetadata: base, beforeSize: tc.beforeSize, afterSize: tc.afterSize}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: reader, ReaderMetadata: reader, WriterMutation: base, Checks: ledger, Seed: 4, ConsistencyWindow: 500 * time.Millisecond, ConsistencyContract: "bounded-convergence"})
			if err == nil {
				t.Fatalf("different observation rounds combined into success: %+v", ledger.Finish())
			}
		})
	}
}

func (m lateCorrectSize) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	time.Sleep(250 * time.Millisecond)
	return m.localMetadata.Stat(ctx, name)
}

func TestTruncateVisibilityRejectsSizeAfterWindow(t *testing.T) {
	var testCase Case
	for _, s := range Catalog() {
		if s.ID == "data.truncate_visibility" {
			testCase = s
		}
	}
	base := localMetadata{localClient{t.TempDir()}}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: base, ReaderMetadata: lateCorrectSize{base}, WriterMutation: base, Checks: ledger, Seed: 4, ConsistencyWindow: 150 * time.Millisecond})
	if err == nil || ledger.Finish().Status != report.Fail {
		t.Fatalf("late size accepted: %v %+v", err, ledger.Finish())
	}
}

func (m *brieflyStaleSize) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	meta, result, err := m.localMetadata.Stat(ctx, name)
	if m.stale > 0 {
		m.stale--
		meta.Size = truncateInitialSize
	}
	return meta, result, err
}

func TestTruncateVisibilityAllowsMetadataSizeToConverge(t *testing.T) {
	var testCase Case
	for _, s := range Catalog() {
		if s.ID == "data.truncate_visibility" {
			testCase = s
		}
	}
	base := localMetadata{localClient{t.TempDir()}}
	readerMeta := &brieflyStaleSize{localMetadata: base, stale: 1}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: base, ReaderMetadata: readerMeta, WriterMutation: base, Checks: ledger, Seed: 4, ConsistencyWindow: time.Second})
	if err != nil || ledger.Finish().Status != report.Pass || readerMeta.stale != 0 {
		t.Fatalf("size did not converge: %v %+v", err, ledger.Finish())
	}
}

func TestTruncateVisibilityRejectsOldTail(t *testing.T) {
	var testCase Case
	for _, s := range Catalog() {
		if s.ID == "data.truncate_visibility" {
			testCase = s
		}
	}
	if testCase.ID == "" {
		t.Fatal("truncate case missing")
	}
	for _, stale := range []bool{false, true} {
		base := localMetadata{localClient{t.TempDir()}}
		reader := Client(base)
		if stale {
			reader = &staleReader{Client: base}
		}
		ledger, err := check.New(testCase.Spec)
		if err != nil {
			t.Fatal(err)
		}
		err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: reader, ReaderMetadata: base, WriterMutation: base, Checks: ledger, Seed: 4, ConsistencyWindow: 500 * time.Millisecond})
		want := report.Pass
		if stale {
			want = report.Fail
		}
		if result := ledger.Finish(); result.Status != want || (err != nil) != stale {
			t.Fatalf("stale=%v result=%+v err=%v", stale, result, err)
		}
	}
}
