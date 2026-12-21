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

type singleDirReader struct {
	treeLocal
	duplicate   bool
	missingStat bool
	hideLast    bool
	extraTemp   bool
}

type singleDirRegressingReader struct {
	treeLocal
	reads map[string]int
}

func (r *singleDirRegressingReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	r.reads[path]++
	if r.reads[path] > 1 {
		return []byte("unwritten"), executor.OpResult{Bytes: 9}, nil
	}
	return r.treeLocal.ReadFile(ctx, path)
}

func TestSingleDirFinalManifestRechecksPreviouslySeenFiles(t *testing.T) {
	base := localClient{t.TempDir()}
	tree := treeLocal{localMetadata{base}}
	reader := &singleDirRegressingReader{treeLocal: tree, reads: map[string]int{}}
	writer := &heldSyncClient{localClient: base}
	ledger, _ := check.New(check.Spec{Required: []string{"writer-published-count", "reader-scans-during-create", "reader-no-duplicate-entries", "reader-published-readable", "final-file-count", "final-manifest-content", "final-converged"}})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := singleDirCreateVisibility(ctx, &CaseContext{Client: base, Reader: reader, WriterMetadata: tree, ReaderMetadata: reader, WriterSync: writer, WriterDirectory: tree, ReaderDirectory: reader, Checks: ledger, ConsistencyWindow: time.Second}, 2)
	if err == nil || ledger.Finish().Status != report.Fail {
		t.Fatalf("old successful file reads reused in final manifest: result=%+v err=%v", ledger.Finish(), err)
	}
}

func (r singleDirReader) ReadDirAt(ctx context.Context, p string) ([]string, executor.OpResult, error) {
	names, result, err := r.treeLocal.ReadDirAt(ctx, p)
	if r.duplicate && len(names) > 0 {
		names = append(names, names[0])
	}
	if r.hideLast {
		filtered := names[:0]
		for _, name := range names {
			if name != "visible_00007.dat" {
				filtered = append(filtered, name)
			}
		}
		names = filtered
	}
	if r.extraTemp {
		names = append(names, ".visible_99999.dat.tmp")
	}
	return names, result, err
}
func (r singleDirReader) Stat(ctx context.Context, p string) (executor.FileMetadata, executor.OpResult, error) {
	if r.missingStat && filepath.Ext(p) == ".dat" {
		return executor.FileMetadata{}, executor.OpResult{Errno: 2}, nil
	}
	return r.treeLocal.Stat(ctx, p)
}

func TestSingleDirCreateVisibilitySmallConcurrentFixture(t *testing.T) {
	for _, tc := range []struct {
		name                                        string
		duplicate, missingStat, hideLast, extraTemp bool
		want                                        report.Status
	}{
		{"complete", false, false, false, false, report.Pass},
		{"duplicate entry", true, false, false, false, report.Fail},
		{"published stat missing", false, true, false, false, report.Fail},
		{"final set missing", false, false, true, false, report.Fail},
		{"unexpected temp", false, false, false, true, report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := localClient{t.TempDir()}
			meta := localMetadata{base}
			tree := treeLocal{meta}
			reader := singleDirReader{treeLocal: tree, duplicate: tc.duplicate, missingStat: tc.missingStat, hideLast: tc.hideLast, extraTemp: tc.extraTemp}
			writer := &heldSyncClient{localClient: base}
			ledger, err := check.New(check.Spec{Required: []string{"writer-published-count", "reader-scans-during-create", "reader-no-duplicate-entries", "reader-published-readable", "final-file-count", "final-manifest-content", "final-converged"}})
			if err != nil {
				t.Fatal(err)
			}
			var observations []report.VisibilityObservation
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			window := 2 * time.Second
			if tc.hideLast {
				window = 50 * time.Millisecond
			}
			err = singleDirCreateVisibility(ctx, &CaseContext{Client: base, Reader: reader, WriterMetadata: tree, ReaderMetadata: reader, WriterSync: writer, WriterDirectory: tree, ReaderDirectory: reader, Checks: ledger, ConsistencyWindow: window, Observations: &observations}, 8)
			result := ledger.Finish()
			if tc.want == report.Pass {
				if err != nil || result.Status != report.Pass || result.VerifiedBytes != int64(len(singleDirPayload("visible_00000.dat"))*8) || len(observations) == 0 {
					t.Fatalf("result=%+v err=%v observations=%v", result, err, observations)
				}
				if entries, e := os.ReadDir(filepath.Join(base.dir, "hotdir")); e != nil || len(entries) != 8 {
					t.Fatalf("entries=%v err=%v", entries, e)
				}
			} else if err == nil || result.Status != report.Fail {
				t.Fatalf("fault not reported as failure: result=%+v err=%v", result, err)
			}
		})
	}
}

type slowFinalReader struct {
	treeLocal
	readDelay, dirDelay time.Duration
	onList              func()
}

func (r slowFinalReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	time.Sleep(r.readDelay)
	return r.treeLocal.ReadFile(ctx, path)
}
func (r slowFinalReader) ReadDirAt(ctx context.Context, path string) ([]string, executor.OpResult, error) {
	time.Sleep(r.dirDelay)
	if r.onList != nil {
		r.onList()
	}
	return r.treeLocal.ReadDirAt(ctx, path)
}

func TestSingleDirNamespaceDeadlineExcludesFinalContentVerification(t *testing.T) {
	for _, tc := range []struct {
		name                string
		readDelay, dirDelay time.Duration
		pass                bool
	}{
		{"slow valid content", 80 * time.Millisecond, 0, true},
		{"late directory", 0, 150 * time.Millisecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := localClient{t.TempDir()}
			tree := treeLocal{localMetadata{base}}
			if err := os.Mkdir(filepath.Join(base.dir, "hotdir"), 0755); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 2; i++ {
				name := singleDirName(i)
				if err := os.WriteFile(filepath.Join(base.dir, "hotdir", name), singleDirPayload(name), 0644); err != nil {
					t.Fatal(err)
				}
			}
			reader := slowFinalReader{treeLocal: tree, readDelay: tc.readDelay, dirDelay: tc.dirDelay}
			ledger, _ := check.New(check.Spec{Required: []string{"final-converged"}})
			done := make(chan struct{})
			close(done)
			at := time.Now()
			var writerErr error
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			result := scanSingleDir(ctx, &CaseContext{Reader: reader, ReaderMetadata: reader, ReaderDirectory: reader, Checks: ledger}, 2, 100*time.Millisecond, make(chan struct{}), make(chan struct{}), done, &writerErr, &at)
			passed := result.err == nil && result.elapsed <= 100*time.Millisecond && len(result.names) == 2 && len(result.seen) == 2
			if passed != tc.pass {
				t.Fatalf("pass=%v expected=%v result=%+v", passed, tc.pass, result)
			}
		})
	}
}

func TestSingleDirCompletionDuringScanAndFinalAuditDeadline(t *testing.T) {
	for _, tc := range []struct {
		name             string
		finishDuringList bool
		timeout          time.Duration
		pass             bool
	}{
		{"writer finishes during listing", true, 2 * time.Second, true},
		{"deadline during final audit", false, 250 * time.Millisecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := localClient{t.TempDir()}
			tree := treeLocal{localMetadata{base}}
			if err := os.Mkdir(filepath.Join(base.dir, "hotdir"), 0755); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 2; i++ {
				name := singleDirName(i)
				if err := os.WriteFile(filepath.Join(base.dir, "hotdir", name), singleDirPayload(name), 0644); err != nil {
					t.Fatal(err)
				}
			}
			done := make(chan struct{})
			at := time.Now()
			var writerErr error
			reader := slowFinalReader{treeLocal: tree, readDelay: 80 * time.Millisecond}
			if tc.finishDuringList {
				reader.onList = func() {
					select {
					case <-done:
					default:
						at = time.Now()
						close(done)
					}
				}
			} else {
				close(done)
			}
			ledger, _ := check.New(check.Spec{Required: []string{"final-converged"}})
			ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
			defer cancel()
			r := scanSingleDir(ctx, &CaseContext{Reader: reader, ReaderMetadata: reader, ReaderDirectory: reader, Checks: ledger}, 2, 100*time.Millisecond, make(chan struct{}), make(chan struct{}), done, &writerErr, &at)
			pass := r.err == nil && r.elapsed <= 100*time.Millisecond && len(r.names) == 2
			if pass != tc.pass {
				t.Fatalf("pass=%v want=%v elapsed=%v err=%v", pass, tc.pass, r.elapsed, r.err)
			}
		})
	}
}

type completionDuplicateReader struct {
	treeLocal
	done chan struct{}
	at   *time.Time
}

func (r completionDuplicateReader) ReadDirAt(ctx context.Context, path string) ([]string, executor.OpResult, error) {
	names, res, err := r.treeLocal.ReadDirAt(ctx, path)
	select {
	case <-r.done:
	default:
		*r.at = time.Now()
		close(r.done)
		names = append(names, names[0])
	}
	return names, res, err
}
func TestSingleDirRejectsDuplicateAcrossWriterCompletion(t *testing.T) {
	base := localClient{t.TempDir()}
	tree := treeLocal{localMetadata{base}}
	if err := os.Mkdir(filepath.Join(base.dir, "hotdir"), 0755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		name := singleDirName(i)
		if err := os.WriteFile(filepath.Join(base.dir, "hotdir", name), singleDirPayload(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	done := make(chan struct{})
	var at time.Time
	var writerErr error
	reader := completionDuplicateReader{tree, done, &at}
	ledger, _ := check.New(check.Spec{Required: []string{"final-converged"}})
	r := scanSingleDir(context.Background(), &CaseContext{Reader: reader, ReaderMetadata: reader, ReaderDirectory: reader, Checks: ledger}, 2, time.Second, make(chan struct{}), make(chan struct{}), done, &writerErr, &at)
	if r.err == nil || r.failure != "duplicate" {
		t.Fatalf("duplicate skipped: %+v", r)
	}
}

func TestSingleDirWorkBudget(t *testing.T) {
	if singleDirBudget(8) != 5*time.Minute || singleDirBudget(1000) != 2000*time.Second {
		t.Fatal("work budget must account for both full passes")
	}
	if singleDirOperationTimeout != 5*time.Minute {
		t.Fatal("one blocked operation must not consume the full work budget")
	}
}
