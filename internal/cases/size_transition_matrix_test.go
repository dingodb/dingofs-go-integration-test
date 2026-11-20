package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type sizeTransitionReader struct {
	*serialMatrixReader
	corrupt   bool
	corrupted bool
}

func (s *sizeTransitionReader) DigestFirstOpen(_ context.Context, name string) (string, int64, executor.OpResult, error) {
	b, e := os.ReadFile(filepath.Join(s.dir, name))
	if e != nil {
		return "", 0, executor.OpResult{}, e
	}
	if s.corrupt && !s.corrupted && len(b) > 0 {
		b[0] ^= 1
		s.corrupted = true
	}
	h := sha256.Sum256(b)
	return fmt.Sprintf("%x", h), int64(len(b)), executor.OpResult{Bytes: int64(len(b))}, nil
}

func TestSizeTransitionMatrixChecksEveryFirstOpen(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		base := localClient{t.TempDir()}
		writer := serialMatrixWriter{&stageSyncClient{localClient: base}}
		reader := &sizeTransitionReader{serialMatrixReader: &serialMatrixReader{localMetadata: localMetadata{base}}, corrupt: corrupt}
		checks := []string{"initial-created"}
		for _, phase := range []string{"empty", "small", "medium", "large"} {
			checks = append(checks, "publish/"+phase)
			for _, prefix := range []string{"first-open/", "content/", "metadata/", "eof/", "read/", "stable/"} {
				checks = append(checks, prefix+phase)
			}
		}
		ledger, e := check.New(check.Spec{Required: checks})
		if e != nil {
			t.Fatal(e)
		}
		c := &CaseContext{Client: writer, Reader: reader, WriterSync: writer, WriterBoundary: writer, ReaderCTO: reader, ReaderMetadata: reader, ReaderBoundary: reader, Checks: ledger, Seed: 7, ConsistencyContract: "close-to-open", ConsistencyWindow: time.Second, parameters: map[string]string{"small_size": "4KiB", "medium_size": "64KiB", "large_size": "128KiB"}}
		err := SizeTransitionMatrix(context.Background(), c)
		if corrupt {
			if err == nil || !reader.corrupted {
				t.Fatalf("bad first open accepted: %v", err)
			}
		} else if err != nil || ledger.Finish().Status != report.Pass {
			t.Fatalf("matrix failed: %v %+v", err, ledger.Finish())
		}
	}
}
