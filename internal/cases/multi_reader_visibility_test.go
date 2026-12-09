package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"syscall"
	"testing"
	"time"
)

type countingMultiReader struct {
	Client
	reads   int
	corrupt bool
	missing bool
}

func (r *countingMultiReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	r.reads++
	if r.missing {
		return nil, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
	}
	data, result, err := r.Client.ReadFile(ctx, name)
	if r.corrupt && len(data) > 0 {
		data[0] ^= 1
	}
	return data, result, err
}

func TestMultiReaderSharedFinalBoundary(t *testing.T) {
	const window = 10 * time.Millisecond
	for _, fault := range []string{"none", "missing", "corrupt"} {
		t.Run(fault, func(t *testing.T) {
			tc, _ := Lookup("data.multi_reader_visibility")
			ledger, _ := check.New(tc.Spec)
			c := successfulCaseContext(t, tc.ID, ledger)
			c.ConsistencyContract, c.ConsistencyWindow = "final-consistency", window
			c.Clients["client3"] = &countingMultiReader{Client: c.Clients["client3"], missing: fault == "missing", corrupt: fault == "corrupt"}
			var observations []report.VisibilityObservation
			c.Observations = &observations
			err := tc.Run(context.Background(), c)
			if (err == nil) != (fault == "none") {
				t.Fatalf("unexpected result for %s: %v", fault, err)
			}
			if len(observations) != 2 || observations[0].Phase != "client2/published" || observations[1].Phase != "client3/published" {
				t.Fatalf("expected one observation per reader: %+v", observations)
			}
			for _, o := range observations {
				if o.PhaseStartedUnixNano == 0 || o.PhaseStartedUnixNano != observations[0].PhaseStartedUnixNano || o.RoundStartedElapsed < window {
					t.Fatalf("invalid shared publication boundary: %+v", observations)
				}
			}
		})
	}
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
