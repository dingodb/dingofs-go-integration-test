package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

type closeTrackingReader struct {
	Client
	writer        *heldSyncClient
	reads         int
	readWhileOpen bool
}
type staleMtimeReader struct{ localMetadata }
type wrongSizeMetadata struct{ localMetadata }

func (m wrongSizeMetadata) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	meta, result, err := m.localMetadata.Stat(ctx, name)
	meta.Size = 0
	return meta, result, err
}

func TestCloseToOpenRejectsIncorrectStatSizes(t *testing.T) {
	for _, tc := range []struct {
		name           string
		writer, reader bool
	}{
		{"client1", true, false},
		{"client2", false, true},
		{"both", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testCase, _ := Lookup("data.close_to_open_visibility")
			base := localMetadata{localClient{t.TempDir()}}
			writer := &heldSyncClient{localClient: base.localClient}
			var writerMeta, readerMeta MetadataClient = base, base
			if tc.writer {
				writerMeta = wrongSizeMetadata{base}
			}
			if tc.reader {
				readerMeta = wrongSizeMetadata{base}
			}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			err = testCase.Run(context.Background(), &CaseContext{Client: writer, Reader: base.localClient, WriterSync: writer, WriterMetadata: writerMeta, ReaderMetadata: readerMeta, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open"})
			if err == nil || ledger.Finish().Status != report.Fail {
				t.Fatalf("incorrect stat size accepted: err=%v result=%+v", err, ledger.Finish())
			}
		})
	}
}

func (r staleMtimeReader) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	meta, result, err := r.localMetadata.Stat(ctx, name)
	meta.ModTimeUnixNano--
	return meta, result, err
}
func (r *closeTrackingReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	r.reads++
	r.readWhileOpen = r.writer.file != nil
	return r.Client.ReadFile(ctx, name)
}

func TestCloseToOpenRejectsStaleMtime(t *testing.T) {
	testCase, ok := Lookup("data.close_to_open_visibility")
	if !ok {
		t.Fatal("close-to-open case missing")
	}
	base := localMetadata{localClient{t.TempDir()}}
	writer := &heldSyncClient{localClient: base.localClient}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	err = testCase.Run(context.Background(), &CaseContext{Client: writer, Reader: base.localClient, WriterSync: writer, WriterMetadata: base, ReaderMetadata: staleMtimeReader{base}, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open"})
	if err == nil || ledger.Finish().Status != report.Fail {
		t.Fatalf("stale mtime accepted: err=%v result=%+v", err, ledger.Finish())
	}
}

func TestCloseToOpenChecksAfterWriterClose(t *testing.T) {
	testCase, ok := Lookup("data.close_to_open_visibility")
	if !ok {
		t.Fatal("close-to-open case missing")
	}
	base := localMetadata{localClient{t.TempDir()}}
	writer := &heldSyncClient{localClient: base.localClient}
	reader := &closeTrackingReader{Client: base.localClient, writer: writer}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	err = testCase.Run(context.Background(), &CaseContext{Client: writer, Reader: reader, WriterSync: writer, WriterMetadata: base, ReaderMetadata: base, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open"})
	if err != nil || ledger.Finish().Status != report.Pass || reader.reads == 0 || reader.readWhileOpen || writer.file != nil {
		t.Fatalf("close-to-open: err=%v status=%s reads=%d open=%t", err, ledger.Finish().Status, reader.reads, reader.readWhileOpen)
	}
}
