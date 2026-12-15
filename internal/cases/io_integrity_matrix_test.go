package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"
)

type ioPatternFixture struct {
	localClient
	digests map[string]string
	sizes   map[string]int64
}

func (f *ioPatternFixture) WriteIOPattern(_ context.Context, p string, size int64, seed uint64, pattern string) (string, int64, executor.OpResult, error) {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%d:%s", size, seed, pattern)))
	d := hex.EncodeToString(sum[:])
	f.digests[p] = d
	f.sizes[p] = size
	return d, size, executor.OpResult{Bytes: size}, nil
}
func (f *ioPatternFixture) DigestFile(_ context.Context, p string) (string, int64, executor.OpResult, error) {
	return f.digests[p], f.sizes[p], executor.OpResult{Bytes: f.sizes[p]}, nil
}
func (f *ioPatternFixture) WriteAtSync(context.Context, string, int64, []byte) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}
func (f *ioPatternFixture) TruncateSync(context.Context, string, int64) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}
func (f *ioPatternFixture) ReadAt(context.Context, string, int64, int) ([]byte, executor.OpResult, error) {
	return nil, executor.OpResult{}, nil
}

var patternMatrixCheckIDs = []string{"client2/sequential", "client2/reverse", "client2/random", "client2/overlap", "client2/random-repeat", "repeatable"}

func TestIOIntegrityMatrixHandlersExist(t *testing.T) {
	for _, tc := range []struct {
		id  string
		run Handler
	}{{"io.block_size_integrity_matrix", BlockSizeIntegrityMatrix}, {"io.random_sequential_pattern_matrix", RandomSequentialPatternMatrix}} {
		t.Run(tc.id, func(t *testing.T) {
			registered, _ := Lookup(tc.id)
			ledger, _ := check.New(registered.Spec)
			f := &ioPatternFixture{localClient: localClient{t.TempDir()}, digests: map[string]string{}, sizes: map[string]int64{}}
			ctx := &CaseContext{Client: f, Reader: f, WriterBoundary: f, ReaderBoundary: f, Checks: ledger, Seed: 7}
			if err := tc.run(context.Background(), ctx); err != nil || ledger.Finish().Status != report.Pass {
				t.Fatalf("result=%+v err=%v", ledger.Finish(), err)
			}
		})
	}
}

type fourthReadFault struct {
	*ioPatternFixture
	reads   int
	readErr error
}

func (r *fourthReadFault) DigestFile(ctx context.Context, name string) (string, int64, executor.OpResult, error) {
	digest, n, op, err := r.ioPatternFixture.DigestFile(ctx, name)
	r.reads++
	if r.reads == 4 {
		return strings.Repeat("0", 64), n, op, r.readErr
	}
	return digest, n, op, err
}

func runPatternMatrixReadFault(t *testing.T, readErr error) (report.CaseResult, error) {
	t.Helper()
	testCase, ok := Lookup("io.random_sequential_pattern_matrix")
	if !ok {
		t.Fatal("missing pattern matrix")
	}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	writer := &ioPatternFixture{localClient: localClient{t.TempDir()}, digests: map[string]string{}, sizes: map[string]int64{}}
	reader := &fourthReadFault{ioPatternFixture: writer, readErr: readErr}
	c := &CaseContext{Client: writer, ReaderBoundary: reader, Checks: ledger, Seed: 9}
	recorder := &steptrace.Recorder{Checks: ledger.StepChecks}
	err = testCase.Run(steptrace.WithRecorder(context.Background(), recorder), c)
	steps := recorder.Snapshot()
	if len(steps) != 2 || steps[0].ID != "matrix" || steps[1].ID != "repeat-random" {
		t.Fatalf("wrong steps: %+v", steps)
	}
	if readErr == nil && (steps[0].Status != "FAIL" || steps[1].Status != "PASS") {
		t.Fatalf("wrong digest evidence: %+v", steps)
	}
	if readErr != nil && (steps[0].Status != "ERROR" || steps[1].Status != "NOT_RUN") {
		t.Fatalf("wrong transport evidence: %+v", steps)
	}
	return ledger.Finish(), err
}

func TestPatternMatrixReportsWrongDigestWithCorrectLength(t *testing.T) {
	result, err := runPatternMatrixReadFault(t, nil)
	if err == nil || result.Status != report.Fail {
		t.Fatalf("expected failed digest check, got %v, err=%v", result, err)
	}
	if len(result.Checks) != len(patternMatrixCheckIDs) {
		t.Fatalf("missing check evidence: %+v", result.Checks)
	}
	expected := fmt.Sprintf("%x", sha256.Sum256([]byte("4194304:9:overlap")))
	detail := fmt.Sprintf("expected sha256=%s size=4194304 actual sha256=%s size=4194304", expected, strings.Repeat("0", 64))
	for _, record := range result.Checks {
		if record.Key != "client2/overlap" {
			if !record.Passed {
				t.Fatalf("unaffected check failed: %+v", record)
			}
			continue
		}
		if record.Passed || record.Detail != detail {
			t.Fatalf("wrong failure evidence: %+v", record)
		}
	}
	markdown := report.RenderMarkdown(report.Report{Cases: []report.CaseResult{result}})
	if !strings.Contains(markdown, "| client2/overlap | FAIL | "+detail+" |") {
		t.Fatalf("report missing overlap diagnosis: %s", markdown)
	}
}

func TestPatternMatrixReadErrorPreservesCompletedChecks(t *testing.T) {
	broken := errors.New("reader disconnected")
	result, err := runPatternMatrixReadFault(t, broken)
	if !errors.Is(err, broken) || !strings.Contains(err.Error(), "client2/overlap") {
		t.Fatalf("missing read failure or mode: %v", err)
	}
	if len(result.Checks) != 3 {
		t.Fatalf("expected three completed reads: %+v", result.Checks)
	}
	for i, record := range result.Checks {
		if record.Key != patternMatrixCheckIDs[i] || !record.Passed {
			t.Fatalf("unexpected completed check: %+v", record)
		}
	}
}
