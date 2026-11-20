package cases

import (
	"context"
	"errors"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

// Inject at the reader boundary so that the handler's independently generated
// expected payload is untouched. Equal length must not imply equal content.
type oracleFaultReader struct {
	Client
	transport error
	injected  bool
}

func (r *oracleFaultReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	data, result, err := r.Client.ReadFile(ctx, name)
	if err != nil || result.Errno != 0 || len(data) == 0 {
		return data, result, err
	}
	r.injected = true
	if r.transport != nil {
		return nil, executor.OpResult{}, r.transport
	}
	data = append([]byte(nil), data...)
	data[len(data)/2] ^= 0xff
	return data, result, nil
}

func TestScenarioOracleContractRejectsCorruptionAndPreservesTransportError(t *testing.T) {
	for _, id := range []string{"data.overwrite_visibility", "meta.rename_visibility", "data.fsync_visibility"} {
		for _, fault := range []string{"same-length-corruption", "transport"} {
			t.Run(id+"/"+fault, func(t *testing.T) {
				testCase, ok := Lookup(id)
				if !ok {
					t.Fatal("missing registered scenario")
				}
				ledger, err := check.New(testCase.Spec)
				if err != nil {
					t.Fatal(err)
				}
				c := successfulCaseContext(t, id, ledger)
				reader := &oracleFaultReader{Client: c.Reader}
				if fault == "transport" {
					reader.transport = errors.New("injected reader transport failure")
				}
				c.Reader = reader
				err = testCase.Run(context.Background(), c)
				if !reader.injected || err == nil {
					t.Fatalf("fault not rejected: injected=%t err=%v", reader.injected, err)
				}
				var consistency *ConsistencyError
				if reader.transport != nil {
					if !errors.Is(err, reader.transport) || errors.As(err, &consistency) {
						t.Fatalf("transport failure lost or misclassified: %v", err)
					}
				} else if !errors.As(err, &consistency) {
					t.Fatalf("corruption must be a consistency violation: %v", err)
				}
				if result := ledger.Finish(); result.Status == report.Pass {
					t.Fatalf("interrupted checks must not pass: %+v", result)
				}
				if writer, ok := c.WriterSync.(*heldSyncClient); ok && writer.file != nil {
					t.Fatal("fsync descriptor leaked on reader failure")
				}
			})
		}
	}
}
