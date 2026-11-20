package runner

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"testing"
	"time"
)

type multiErrorWriter struct {
	cases.Client
	data []byte
}

func (w *multiErrorWriter) WriteFile(_ context.Context, _ string, data []byte) (executor.OpResult, error) {
	w.data = append([]byte(nil), data...)
	return executor.OpResult{Bytes: int64(len(data))}, nil
}

type multiErrorReader struct {
	cases.Client
	writer *multiErrorWriter
	mode   string
}

func (r multiErrorReader) ReadFile(context.Context, string) ([]byte, executor.OpResult, error) {
	if r.mode == "transport" {
		return nil, executor.OpResult{}, errors.New("fixture transport failure")
	}
	data := append([]byte(nil), r.writer.data...)
	if r.mode == "corrupt" {
		data[0] ^= 1
	}
	return data, executor.OpResult{Bytes: int64(len(data))}, nil
}
func TestMultiReaderErrorsPreserveRuntimeClassification(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, mode := range []string{"transport", "corrupt"} {
		t.Run(mode, func(t *testing.T) {
			testCase, _ := cases.Lookup("data.multi_reader_visibility")
			ledger, _ := check.New(testCase.Spec)
			writer := &multiErrorWriter{}
			clients := map[string]cases.Client{"client1": writer, "client2": multiErrorReader{writer: writer}, "client3": multiErrorReader{writer: writer, mode: mode}}
			err := testCase.Run(context.Background(), &cases.CaseContext{Clients: clients, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open"})
			if err == nil {
				t.Fatal("reader failure ignored")
			}
			raw := ledger.Finish()
			if raw.Status == report.Fail {
				t.Fatalf("partial reads poisoned aggregate checks: %+v", raw)
			}
			result := applyCaseError(raw, err)
			want := report.Error
			if mode == "corrupt" {
				want = report.Fail
				var consistency *cases.ConsistencyError
				if !errors.As(err, &consistency) {
					t.Fatalf("missing semantic error: %v", err)
				}
			}
			if result.Status != want {
				t.Fatalf("got %s want %s: %v", result.Status, want, err)
			}
		})
	}
}
