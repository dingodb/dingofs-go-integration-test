package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

type countingMultiReader struct {
	Client
	reads   int
	corrupt bool
}

func (r *countingMultiReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	r.reads++
	data, result, err := r.Client.ReadFile(ctx, name)
	if r.corrupt && len(data) > 0 {
		data[0] ^= 1
	}
	return data, result, err
}
func TestMultiReaderVisibilityChecksEveryReader(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		base := localClient{t.TempDir()}
		first := &countingMultiReader{Client: base}
		second := &countingMultiReader{Client: base, corrupt: corrupt}
		third := &countingMultiReader{Client: base}
		testCase, _ := Lookup("data.multi_reader_visibility")
		ledger, _ := check.New(testCase.Spec)
		err := testCase.Run(context.Background(), &CaseContext{Clients: map[string]Client{"client1": base, "client2": first, "client3": second, "client4": third}, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open"})
		result := ledger.Finish()
		if first.reads == 0 || second.reads == 0 || third.reads == 0 {
			t.Fatal("not every reader checked")
		}
		if !corrupt && (err != nil || result.Status != report.Pass || result.VerifiedBytes != 3*65536) {
			t.Fatalf("err=%v result=%+v", err, result)
		}
		if corrupt && (err == nil || result.Status == report.Pass) {
			t.Fatalf("corrupted independent reader passed: %+v", result)
		}
	}
}
