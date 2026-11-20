package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type ctoPublishingWriter struct {
	localMetadata
	file          *os.File
	writes, syncs int
	warmed        map[int]bool
}

func (w *ctoPublishingWriter) WriteFile(ctx context.Context, name string, data []byte) (executor.OpResult, error) {
	w.writes++
	return w.localMetadata.WriteFile(ctx, name, data)
}

func (w *ctoPublishingWriter) WriteFileSyncOpen(_ context.Context, name string, data []byte) (executor.OpResult, error) {
	w.writes++
	f, err := os.OpenFile(filepath.Join(w.dir, name), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return executor.OpResult{}, err
	}
	w.file = f
	n, err := f.Write(data)
	if err == nil {
		err = f.Sync()
		w.syncs++
	}
	return executor.OpResult{Bytes: int64(n)}, err
}

func (w *ctoPublishingWriter) ReleaseFile(context.Context) (executor.OpResult, error) {
	if w.file == nil {
		return executor.OpResult{}, os.ErrClosed
	}
	err := w.file.Close()
	w.file = nil
	return executor.OpResult{}, err
}

type ctoWarmedReader struct {
	localMetadata
	writer        *ctoPublishingWriter
	stalePhase    int
	seen          map[int][]byte
	reads         map[int]int
	readWhileOpen bool
	unwarmedWrite bool
}

func (r *ctoWarmedReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	phase := r.writer.writes
	r.reads[phase]++
	r.readWhileOpen = r.readWhileOpen || r.writer.file != nil
	if phase > 1 && !r.writer.warmed[phase-1] {
		r.unwarmedWrite = true
	}
	if phase == r.stalePhase && r.reads[phase] == 1 {
		old := r.seen[phase-1]
		return old, executor.OpResult{Bytes: int64(len(old))}, nil
	}
	data, result, err := r.localMetadata.ReadFile(ctx, name)
	if err == nil && result.Errno == 0 {
		r.seen[phase] = bytes.Clone(data)
		r.writer.warmed[phase] = true
	}
	return data, result, err
}

func TestCloseToOpenOverwriteChecksWarmCloseAndSyncClose(t *testing.T) {
	for _, stalePhase := range []int{0, 2, 3} {
		t.Run(string(rune('0'+stalePhase)), func(t *testing.T) {
			testCase, ok := Lookup("data.close_to_open_overwrite_visibility")
			if !ok {
				t.Fatal("strict overwrite CTO case missing")
			}
			base := localMetadata{localClient{t.TempDir()}}
			writer := &ctoPublishingWriter{localMetadata: base, warmed: map[int]bool{}}
			defer func() {
				if writer.file != nil {
					writer.file.Close()
				}
			}()
			reader := &ctoWarmedReader{localMetadata: base, writer: writer, stalePhase: stalePhase, seen: map[int][]byte{}, reads: map[int]int{}}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			err = testCase.Run(context.Background(), &CaseContext{Client: writer, Reader: reader, WriterSync: writer, WriterMetadata: writer, ReaderMetadata: reader, Checks: ledger, Seed: 7, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open"})
			if stalePhase != 0 {
				if err == nil || ledger.Finish().Status != report.Fail || reader.reads[stalePhase] != 1 {
					t.Fatalf("stale first read retried or accepted: phase=%d reads=%v result=%+v err=%v", stalePhase, reader.reads, ledger.Finish(), err)
				}
				return
			}
			if err != nil || ledger.Finish().Status != report.Pass || writer.writes != 3 || writer.syncs != 1 || reader.readWhileOpen || reader.unwarmedWrite || !writer.warmed[3] {
				t.Fatalf("incorrect publication boundaries: writer=%+v reader=%+v result=%+v err=%v", writer, reader, ledger.Finish(), err)
			}
			if bytes.Equal(reader.seen[1], reader.seen[2]) || bytes.Equal(reader.seen[2], reader.seen[3]) || ledger.Finish().VerifiedBytes != 3<<20 {
				t.Fatalf("versions not independently verified: %+v", ledger.Finish())
			}
		})
	}
}

func TestCloseToOpenOverwriteRejectsBoundedContract(t *testing.T) {
	testCase, ok := Lookup("data.close_to_open_overwrite_visibility")
	if !ok {
		t.Fatal("strict overwrite CTO case missing")
	}
	ledger, _ := check.New(testCase.Spec)
	base := localMetadata{localClient{t.TempDir()}}
	writer := &ctoPublishingWriter{localMetadata: base}
	err := testCase.Run(context.Background(), &CaseContext{Client: writer, Reader: base, WriterSync: writer, WriterMetadata: base, ReaderMetadata: base, Checks: ledger, ConsistencyContract: "bounded-convergence"})
	if err == nil || writer.writes != 0 {
		t.Fatalf("bounded CTO downgrade accepted: writes=%d err=%v", writer.writes, err)
	}
}
