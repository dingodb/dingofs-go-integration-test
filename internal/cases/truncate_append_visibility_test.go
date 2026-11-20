package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"testing"
	"time"
)

type truncateAppendReader struct {
	appendLocal
	fault string
}

type ineffectiveTruncate struct{ MutationClient }

func (ineffectiveTruncate) Truncate(context.Context, string, int64) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}

func (r truncateAppendReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	data, op, err := r.appendLocal.ReadFile(ctx, name)
	if err == nil && op.Errno == 0 {
		switch {
		case r.fault == "zero-rewrite" && len(data) == 32768:
			clear(data)
		case r.fault == "old-tail" && len(data) == 32768:
			data = append(data, 0x5a)
			op.Bytes++
		case r.fault == "wrong-append-offset" && len(data) == 49152:
			data[32768] ^= 1
		}
	}
	return data, op, err
}

func TestTruncateAppendVisibility(t *testing.T) {
	for _, tc := range []struct {
		name, fault  string
		noOpTruncate bool
		want         report.Status
	}{
		{name: "valid", want: report.Pass},
		{name: "ineffective-truncate", noOpTruncate: true, want: report.Fail},
		{name: "old-tail-after-rewrite", fault: "old-tail", want: report.Fail},
		{name: "append-at-wrong-offset", fault: "wrong-append-offset", want: report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testCase, ok := Lookup("data.truncate_append_visibility")
			if !ok {
				t.Fatal("truncate-append case missing")
			}
			writer := appendLocal{treeLocal{localMetadata{localClient{t.TempDir()}}}}
			reader := truncateAppendReader{appendLocal: writer, fault: tc.fault}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var observations []report.VisibilityObservation
			mutation := MutationClient(writer)
			if tc.noOpTruncate {
				mutation = ineffectiveTruncate{writer}
			}
			err = testCase.Run(context.Background(), &CaseContext{
				Client: writer, Reader: reader, ReaderMetadata: reader,
				WriterMutation: mutation, WriterAppend: writer, Checks: ledger,
				Seed: 7, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open",
				Observations: &observations,
			})
			result := ledger.Finish()
			if result.Status != tc.want || (err == nil) != (tc.want == report.Pass) {
				t.Fatalf("status=%s err=%v checks=%+v", result.Status, err, result.Checks)
			}
			if tc.want == report.Pass && (result.VerifiedBytes != 147456 || len(result.Checks) != 25) {
				t.Fatalf("contract=%+v", result)
			}
			if len(observations) == 0 {
				t.Fatal("missing visibility observations")
			}
		})
	}
}

func TestTruncateAppendContinuousVisibility(t *testing.T) {
	for _, fault := range []string{"", "zero-rewrite"} {
		t.Run(fault, func(t *testing.T) {
			const id = "data.truncate_append_continuous_visibility"
			testCase, ok := Lookup(id)
			if !ok {
				t.Fatal(id)
			}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			c := successfulCaseContext(t, id, ledger)
			reader := truncateAppendReader{appendLocal: c.Client.(appendLocal), fault: fault}
			c.Reader = reader
			c.ConsistencyContract = "final-consistency"
			c.ConsistencyWindow = 250 * time.Millisecond
			var observations []report.VisibilityObservation
			c.Observations = &observations
			err = testCase.Run(context.Background(), c)
			var early, boundary bool
			for _, o := range observations {
				if o.Phase != "rewrite" {
					if o.RoundStartedElapsed < c.ConsistencyWindow {
						t.Fatalf("unexpected early observation: %+v", o)
					}
					continue
				}
				early = early || o.RoundStartedElapsed < c.ConsistencyWindow
				boundary = boundary || o.RoundStartedElapsed >= c.ConsistencyWindow
			}
			if !early || !boundary {
				t.Fatalf("missing active or boundary observations: %+v", observations)
			}
			if fault == "" {
				if err != nil || ledger.Finish().Status != report.Pass {
					t.Fatalf("expected successful boundary read: %v", err)
				}
			} else {
				var mismatch *ConsistencyError
				if !errors.As(err, &mismatch) {
					t.Fatalf("expected boundary consistency failure, got %v", err)
				}
			}
		})
	}
}
