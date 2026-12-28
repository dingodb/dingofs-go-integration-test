package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"fmt"
	"syscall"
	"testing"
	"time"
)

type onceInventedReader struct {
	Client
	injected bool
}

type oncePrefixReader struct {
	Client
	triggerSize int
	empty       bool
	injected    bool
}

type countedVisibilityWriter struct {
	Client
	writes int
}

func (w *countedVisibilityWriter) WriteFile(ctx context.Context, path string, data []byte) (executor.OpResult, error) {
	w.writes++
	return w.Client.WriteFile(ctx, path, data)
}

type recreateEmptyReader struct {
	Client
	writer   *countedVisibilityWriter
	path     string
	injected bool
}

func (r *recreateEmptyReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	if r.writer.writes == 2 && path == r.path && !r.injected {
		r.injected = true
		return nil, executor.OpResult{}, nil
	}
	return r.Client.ReadFile(ctx, path)
}

func TestRecreateAllowsNewWriteEmptyState(t *testing.T) {
	for _, tc := range []struct{ id, path string }{
		{"data.unlink_recreate_visibility", "payload"},
		{"meta.rename_recreate_old_visibility", "old"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			testCase, _ := Lookup(tc.id)
			ledger, _ := check.New(testCase.Spec)
			c := successfulCaseContext(t, tc.id, ledger)
			writer := &countedVisibilityWriter{Client: c.Client}
			reader := &recreateEmptyReader{Client: c.Reader, writer: writer, path: tc.path}
			c.Client, c.Reader, c.ConsistencyContract = writer, reader, "bounded-convergence"
			err := testCase.Run(context.Background(), c)
			if err != nil || ledger.Finish().Status != report.Pass || !reader.injected {
				t.Fatalf("recreation's empty write state rejected: result=%+v err=%v", ledger.Finish(), err)
			}
		})
	}
}

func (r *oncePrefixReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	data, result, err := r.Client.ReadFile(ctx, path)
	if err == nil && result.Errno == 0 && len(data) == r.triggerSize && !r.injected {
		r.injected = true
		if r.empty {
			data = nil
		} else {
			data = data[:64<<10]
		}
		result.Bytes = int64(len(data))
	}
	return data, result, err
}

func TestBoundedWritesAllowPublishedPrefixes(t *testing.T) {
	for _, tc := range []struct {
		id   string
		size int
	}{
		{"data.fsync_visibility", 4 << 20},
		{"data.close_to_open_visibility", 16 << 20},
		{"meta.batch_namespace_visibility", 4096},
		{"meta.directory_tree_rename_visibility", 4096},
	} {
		t.Run(tc.id, func(t *testing.T) {
			testCase, _ := Lookup(tc.id)
			ledger, _ := check.New(testCase.Spec)
			c := successfulCaseContext(t, tc.id, ledger)
			r := &oncePrefixReader{Client: c.Reader, triggerSize: tc.size, empty: tc.size < 64<<10}
			c.Reader, c.ConsistencyContract = r, "bounded-convergence"
			err := testCase.Run(context.Background(), c)
			if err != nil || ledger.Finish().Status != report.Pass || !r.injected {
				t.Fatalf("legal partial write rejected: injected=%t result=%+v err=%v", r.injected, ledger.Finish(), err)
			}
		})
	}
}

func TestSingleTruncateDoesNotAllowUnwrittenEmptyState(t *testing.T) {
	for _, tc := range []struct {
		id   string
		size int
	}{
		{"data.truncate_visibility", (1 << 20) + 1},
		{"data.truncate_extend_zero_fill", 8 << 20},
	} {
		t.Run(tc.id, func(t *testing.T) {
			testCase, _ := Lookup(tc.id)
			ledger, _ := check.New(testCase.Spec)
			c := successfulCaseContext(t, tc.id, ledger)
			r := &oncePrefixReader{Client: c.Reader, triggerSize: tc.size, empty: true}
			c.Reader, c.ConsistencyContract = r, "bounded-convergence"
			err := testCase.Run(context.Background(), c)
			if err == nil || !r.injected {
				t.Fatalf("unwritten empty truncate state retried into success: %+v", ledger.Finish())
			}
		})
	}
}

type onceEmptyRenamedReader struct {
	Client
	injected bool
}

func (r *onceEmptyRenamedReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	if path == "new" && !r.injected {
		r.injected = true
		return nil, executor.OpResult{}, nil
	}
	return r.Client.ReadFile(ctx, path)
}

func TestRenamePublicationDoesNotAllowEmptyContent(t *testing.T) {
	testCase, _ := Lookup("meta.rename_recreate_old_visibility")
	ledger, _ := check.New(testCase.Spec)
	c := successfulCaseContext(t, testCase.ID, ledger)
	reader := &onceEmptyRenamedReader{Client: c.Reader}
	c.Reader, c.ConsistencyContract = reader, "bounded-convergence"
	err := testCase.Run(context.Background(), c)
	if err == nil || !reader.injected {
		t.Fatalf("empty content at a rename-published path retried into success: %+v", ledger.Finish())
	}
}

func (r *onceInventedReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	data, result, err := r.Client.ReadFile(ctx, path)
	if err == nil && result.Errno == 0 && len(data) > 0 && !r.injected {
		data = bytes.Clone(data)
		data[0] ^= 0xff
		r.injected = true
	}
	return data, result, err
}

func TestNamespaceAndAppendDoNotRetryInventedBytes(t *testing.T) {
	for _, id := range []string{"data.append_visibility", "meta.batch_namespace_visibility", "meta.directory_tree_rename_visibility", "meta.rename_recreate_old_visibility"} {
		t.Run(id, func(t *testing.T) {
			testCase, _ := Lookup(id)
			ledger, _ := check.New(testCase.Spec)
			c := successfulCaseContext(t, id, ledger)
			reader := &onceInventedReader{Client: c.Reader}
			c.Reader = reader
			c.ConsistencyContract = "bounded-convergence"
			err := testCase.Run(context.Background(), c)
			if err == nil || !reader.injected {
				t.Fatalf("invented bytes retried into success: injected=%t result=%+v err=%v", reader.injected, ledger.Finish(), err)
			}
		})
	}
}

type sequenceVisibilityReader struct {
	Client
	contents [][]byte
	present  []bool
	reads    int
	lookups  int
	cancel   context.CancelFunc
}

func (r *sequenceVisibilityReader) ReadFile(context.Context, string) ([]byte, executor.OpResult, error) {
	data := r.contents[min(r.reads, len(r.contents)-1)]
	r.reads++
	if r.cancel != nil {
		r.cancel()
	}
	return data, executor.OpResult{Bytes: int64(len(data))}, nil
}

func (r *sequenceVisibilityReader) Exists(context.Context, string) (bool, executor.OpResult, error) {
	present := r.present[min(r.lookups, len(r.present)-1)]
	r.lookups++
	return present, executor.OpResult{}, nil
}

func TestWaitContentRejectsUnknownBytesBeforeConvergence(t *testing.T) {
	r := &sequenceVisibilityReader{contents: [][]byte{[]byte("never-written"), []byte("version-2")}}
	_, _, _, err := waitContent(context.Background(), r, "payload", []byte("version-2"), time.Second, time.Now(), "bounded-convergence", "overwrite", nil)
	if err == nil || r.reads != 1 {
		t.Fatalf("unknown bytes retried into success: reads=%d err=%v", r.reads, err)
	}
}

func TestWaitContentRejectsRegressionAfterMatch(t *testing.T) {
	r := &sequenceVisibilityReader{contents: [][]byte{[]byte("version-2"), []byte("version-1")}}
	_, _, _, err := waitContent(context.Background(), r, "payload", []byte("version-2"), time.Second, time.Now(), "bounded-convergence", "overwrite", nil)
	if err == nil || r.reads < 2 {
		t.Fatalf("regression after first match accepted: reads=%d err=%v", r.reads, err)
	}
}

func TestWaitDeletedRejectsReappearance(t *testing.T) {
	r := &sequenceVisibilityReader{present: []bool{false, true}}
	_, _, err := waitDeleted(context.Background(), r, "payload", time.Second, time.Now(), "bounded-convergence", "delete", nil)
	if err == nil || r.lookups < 2 {
		t.Fatalf("deleted path reappearance accepted: lookups=%d err=%v", r.lookups, err)
	}
}

func TestWaitContentConfirmsStabilityWithoutExtendingConvergenceTime(t *testing.T) {
	r := &sequenceVisibilityReader{contents: [][]byte{[]byte("version-2")}}
	var observations []report.VisibilityObservation
	_, _, elapsed, err := waitContent(context.Background(), r, "payload", []byte("version-2"), 50*time.Millisecond, time.Now(), "bounded-convergence", "overwrite", &observations)
	if err != nil || elapsed > 50*time.Millisecond || len(observations) < 2 || observations[len(observations)-1].Elapsed-observations[0].Elapsed < 200*time.Millisecond {
		t.Fatalf("stability evidence or first-match time missing: elapsed=%s observations=%+v err=%v", elapsed, observations, err)
	}
}

func TestWaitContentHonorsCancellationDuringStability(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := &sequenceVisibilityReader{contents: [][]byte{[]byte("version-2")}, cancel: cancel}
	_, _, _, err := waitContent(ctx, r, "payload", []byte("version-2"), time.Second, time.Now(), "bounded-convergence", "overwrite", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation ignored after first match: %v", err)
	}
}

func TestPublishedRenameRejectsPartialVersions(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("version")} {
		r := &sequenceVisibilityReader{contents: [][]byte{data, []byte("version-2")}}
		_, _, _, err := waitPublishedContent(context.Background(), r, "target", []byte("version-2"), time.Second, time.Now(), "bounded-convergence", "rename-final", nil, []byte("version-1"))
		if err == nil || r.reads != 1 {
			t.Fatalf("partial rename version retried: content=%q reads=%d err=%v", data, r.reads, err)
		}
	}
}

func TestWaitContentKeepsLateFirstMatchOutsideDeadline(t *testing.T) {
	r := &sequenceVisibilityReader{contents: [][]byte{[]byte("version-2")}}
	_, _, elapsed, err := waitContent(context.Background(), r, "payload", []byte("version-2"), time.Second, time.Now().Add(-2*time.Second), "bounded-convergence", "late", nil)
	if err != nil || elapsed <= time.Second || r.reads != 1 {
		t.Fatalf("late first match lost its original deadline: elapsed=%s reads=%d err=%v", elapsed, r.reads, err)
	}
}

type finalSequenceReader struct {
	Client
	start     time.Time
	window    time.Duration
	calls     int
	finalBad  bool
	opErr     int
	transport error
	delay     time.Duration
}

func (r *finalSequenceReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	r.calls++
	began := time.Since(r.start)
	if r.delay > 0 {
		time.Sleep(r.delay)
	}
	if r.transport != nil || r.opErr != 0 {
		return nil, executor.OpResult{Errno: r.opErr}, r.transport
	}
	if began >= r.window {
		if r.finalBad {
			return []byte("bad-final"), executor.OpResult{}, nil
		}
		return []byte("target"), executor.OpResult{}, nil
	}
	if r.calls == 1 {
		return []byte("target"), executor.OpResult{}, nil
	}
	return []byte("arbitrary-intermediate-corruption"), executor.OpResult{}, nil
}

func TestFinalContentBoundary(t *testing.T) {
	for _, bad := range []bool{false, true} {
		t.Run(fmt.Sprintf("finalBad=%t", bad), func(t *testing.T) {
			window := 130 * time.Millisecond
			start := time.Now()
			r := &finalSequenceReader{start: start, window: window, finalBad: bad}
			var observations []report.VisibilityObservation
			ctx := context.Background()
			_, _, elapsed, err := waitPublishedContent(ctx, r, "file", []byte("target"), window, start, "final-consistency", "test", &observations)
			if bad {
				var consistency *ConsistencyError
				if !errors.As(err, &consistency) {
					t.Fatalf("final mismatch: %v", err)
				}
				return
			}
			if err != nil || elapsed != window || r.calls != 1 {
				t.Fatalf("elapsed=%s calls=%d err=%v", elapsed, r.calls, err)
			}
			last := observations[len(observations)-1]
			if last.RoundStartedElapsed < window || last.Elapsed < last.RoundStartedElapsed {
				t.Fatalf("invalid final observation: %+v", last)
			}
		})
	}
}

func TestFinalRoundMustStartAfterWindow(t *testing.T) {
	window := 10 * time.Millisecond
	start := time.Now()
	r := &finalSequenceReader{start: start, window: window, delay: 20 * time.Millisecond}
	var observations []report.VisibilityObservation
	ctx := context.Background()
	_, _, elapsed, err := waitContent(ctx, r, "file", []byte("target"), window, start, "final-consistency", "slow", &observations)
	if err != nil || r.calls != 1 || elapsed != window {
		t.Fatalf("calls=%d elapsed=%s err=%v", r.calls, elapsed, err)
	}
	if observations[0].RoundStartedElapsed < window || observations[0].Elapsed < window {
		t.Fatalf("rounds: %+v", observations)
	}
}

func TestFinalVisibilityOperationErrorsAndCancellation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		errno     int
		transport error
	}{
		{name: "permission", errno: int(syscall.EACCES)},
		{name: "transport", transport: errors.New("disconnected")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Now()
			r := &finalSequenceReader{start: start, window: time.Second, opErr: tc.errno, transport: tc.transport}
			_, _, _, err := waitContent(context.Background(), r, "file", []byte("target"), time.Second, start, "final-consistency", "error", nil)
			if err == nil || r.calls != 1 {
				t.Fatalf("calls=%d err=%v", r.calls, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitFinalBoundary(ctx, time.Now(), time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("barrier cancellation: %v", err)
	}
	r := &finalSequenceReader{}
	_, _, _, err := waitContent(ctx, r, "file", nil, time.Second, time.Now(), "final-consistency", "cancel", nil)
	if !errors.Is(err, context.Canceled) || r.calls != 0 {
		t.Fatalf("calls=%d err=%v", r.calls, err)
	}
}

func TestFinalConsistencySharedCaseLoops(t *testing.T) {
	for _, id := range []string{
		"data.overwrite_visibility", "data.append_visibility", "meta.rename_visibility",
		"meta.negative_dentry_create_publish", "meta.negative_dentry_rename_publish",
		"meta.directory_tree_rename_visibility", "meta.batch_namespace_visibility",
		"meta.rename_recreate_old_visibility", "data.sparse_seek_write", "data.unlink_open_fd",
		"meta.single_dir_create_visibility",
	} {
		t.Run(id, func(t *testing.T) {
			testCase, ok := Lookup(id)
			if !ok {
				t.Fatalf("missing %s", id)
			}
			ledger, _ := check.New(testCase.Spec)
			c := successfulCaseContext(t, id, ledger)
			c.ConsistencyContract = "final-consistency"
			c.ConsistencyWindow = 5 * time.Millisecond
			c.CacheBoundaries = []report.CacheBoundary{NewCacheBoundary("client2", DentryTTLFlag, 0, "test")}
			if err := testCase.Run(context.Background(), c); err != nil {
				t.Fatal(err)
			}
			if got := ledger.Finish(); got.Status != report.Pass {
				t.Fatalf("%+v", got)
			}
		})
	}
}
