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

type twoWriterLocal struct{ serialMatrixWriter }

func (w *twoWriterLocal) PublishMutation(_ context.Context, name string, m executor.FileMutation) (executor.OpResult, error) {
	f, e := os.OpenFile(filepath.Join(w.dir, name), os.O_WRONLY|os.O_APPEND, 0)
	if e != nil {
		return executor.OpResult{}, e
	}
	n, e := f.Write(m.Data)
	if e == nil && m.Sync {
		e = f.Sync()
	}
	if x := f.Close(); e == nil {
		e = x
	}
	return executor.OpResult{Bytes: int64(n)}, e
}

func TestNormalPublicationRejectsWrongFirstOpen(t *testing.T) {
	for _, id := range []string{"data.writeback_rename_publish", "data.writeback_rename_held_fd", "data.writeback_recreate_inode", "data.two_writer_truncate_append"} {
		t.Run(id, func(t *testing.T) {
			tc, ok := Lookup(id)
			if !ok {
				t.Fatal("case missing")
			}
			ledger, e := check.New(tc.Spec)
			if e != nil {
				t.Fatal(e)
			}
			c := successfulCaseContext(t, id, ledger)
			c.Reader.(*serialMatrixReader).corrupt = true
			e = tc.Run(context.Background(), c)
			if e == nil || ledger.Finish().Status != report.Fail {
				t.Fatalf("wrong first open accepted: %v %+v", e, ledger.Finish())
			}
		})
	}
}
func TestRemoteMetadataMatrixRejectsStaleMode(t *testing.T) {
	tc, _ := Lookup("meta.remote_metadata_matrix")
	ledger, e := check.New(tc.Spec)
	if e != nil {
		t.Fatal(e)
	}
	c := successfulCaseContext(t, tc.ID, ledger)
	c.Reader = badModeReader{c.Reader.(*serialMatrixReader)}
	e = tc.Run(context.Background(), c)
	if e == nil || ledger.Finish().Status != report.Fail {
		t.Fatalf("stale metadata accepted: %v %+v", e, ledger.Finish())
	}
}

type normalWriterLocal struct{ serialMatrixWriter }

func (w normalWriterLocal) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	return localMetadata{w.localClient}.Stat(ctx, name)
}
func (w normalWriterLocal) ReadDir(ctx context.Context) ([]string, executor.OpResult, error) {
	return localMetadata{w.localClient}.ReadDir(ctx)
}
func (w normalWriterLocal) Rename(ctx context.Context, a, b string) (executor.OpResult, error) {
	return localMetadata{w.localClient}.Rename(ctx, a, b)
}

type badModeReader struct{ *serialMatrixReader }

func (r badModeReader) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	m, result, e := r.serialMatrixReader.Stat(ctx, name)
	m.Mode ^= 0111
	return m, result, e
}

type staleNthReader struct {
	*serialMatrixReader
	nth, calls   int
	previousHash string
	previousSize int64
}

func (r *staleNthReader) DigestFirstOpen(ctx context.Context, name string) (string, int64, executor.OpResult, error) {
	hash, size, result, e := r.serialMatrixReader.DigestFirstOpen(ctx, name)
	r.calls++
	if r.calls == r.nth {
		return r.previousHash, r.previousSize, executor.OpResult{Bytes: r.previousSize}, nil
	}
	r.previousHash, r.previousSize = hash, size
	return hash, size, result, e
}
func TestNormalPublicationRejectsStalePublishedVersion(t *testing.T) {
	for _, tc := range []struct {
		id  string
		nth int
	}{{"data.writeback_rename_publish", 2}, {"data.writeback_rename_held_fd", 2}, {"data.writeback_recreate_inode", 2}, {"data.two_writer_truncate_append", 2}} {
		t.Run(tc.id, func(t *testing.T) {
			testCase, _ := Lookup(tc.id)
			ledger, e := check.New(testCase.Spec)
			if e != nil {
				t.Fatal(e)
			}
			c := successfulCaseContext(t, tc.id, ledger)
			stale := &staleNthReader{serialMatrixReader: c.Reader.(*serialMatrixReader), nth: tc.nth}
			c.Reader = stale
			c.Clients["client2"] = stale
			e = testCase.Run(context.Background(), c)
			if e == nil || ledger.Finish().Status != report.Fail {
				t.Fatalf("stale published version accepted: %v %+v", e, ledger.Finish())
			}
		})
	}
}

func TestTwoWriterStopsAtFirstStaleStage(t *testing.T) {
	for stage, nth := range map[string]int{"truncate": 2, "rewrite": 3, "append": 4} {
		t.Run(stage, func(t *testing.T) {
			tc, _ := Lookup("data.two_writer_truncate_append")
			ledger, _ := check.New(tc.Spec)
			c := successfulCaseContext(t, tc.ID, ledger)
			c.ConsistencyContract = "final-consistency"
			c.ConsistencyWindow = 10 * time.Millisecond
			reader := &staleNthReader{serialMatrixReader: c.Reader.(*serialMatrixReader), nth: nth}
			c.Reader, c.Clients["client2"] = reader, reader
			err := tc.Run(context.Background(), c)
			if err == nil || ledger.Finish().Status != report.Fail || reader.calls != nth {
				t.Fatalf("expected failure at %s, reads=%d err=%v", stage, reader.calls, err)
			}
		})
	}
}
