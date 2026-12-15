package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"encoding/hex"
	"errors"
	"strings"
	"syscall"
	"testing"
	"time"
)

type staleReader struct {
	Client
	first []byte
}

type brieflyStaleReader struct {
	Client
	first          []byte
	staleReads     int
	staleDeletions int
}

type transientInconsistentReader struct {
	Client
	reads    int
	mode     string
	first    []byte
	injected bool
}

func (r *transientInconsistentReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	r.reads++
	data, result, err := r.Client.ReadFile(ctx, name)
	if r.first == nil {
		r.first = bytes.Clone(data)
	}
	if !r.injected && !bytes.Equal(data, r.first) {
		r.injected = true
		if r.mode == "missing" {
			return nil, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
		}
		b := []byte("temporary inconsistent bytes")
		return b, executor.OpResult{Bytes: int64(len(b))}, nil
	}
	return data, result, err
}

func (r *brieflyStaleReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	b, result, err := r.Client.ReadFile(ctx, name)
	if err != nil || result.Errno != 0 {
		return b, result, err
	}
	if r.first == nil {
		r.first = append([]byte(nil), b...)
		return b, result, nil
	}
	if r.staleReads > 0 && !bytes.Equal(b, r.first) {
		r.staleReads--
		return append([]byte(nil), r.first...), result, nil
	}
	return b, result, nil
}
func (r *brieflyStaleReader) Exists(ctx context.Context, name string) (bool, executor.OpResult, error) {
	if r.staleDeletions > 0 {
		r.staleDeletions--
		return true, executor.OpResult{}, nil
	}
	return r.Client.Exists(ctx, name)
}

func visibilityLedger(t *testing.T) *check.Ledger {
	t.Helper()
	ledger, err := check.New(check.Spec{Required: []string{"write-complete/v1", "reader-converged/v1", "reader-length/v1", "reader-content/v1", "write-complete/v2", "reader-converged/v2", "reader-length/v2", "reader-content/v2", "reader-delete-converged", "reader-deleted"}})
	if err != nil {
		t.Fatal(err)
	}
	return ledger
}

func (r *staleReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	b, result, err := r.Client.ReadFile(ctx, name)
	if err != nil || result.Errno != 0 {
		return b, result, err
	}
	if r.first == nil {
		r.first = append([]byte(nil), b...)
		return b, result, nil
	}
	return append([]byte(nil), r.first...), result, nil
}

func TestOverwriteVisibilityDetectsStaleSecondClient(t *testing.T) {
	for _, stale := range []bool{false, true} {
		base := localClient{t.TempDir()}
		reader := Client(base)
		if stale {
			reader = &staleReader{Client: base}
		}
		ledger := visibilityLedger(t)
		runErr := OverwriteVisibility(context.Background(), &CaseContext{Client: base, Reader: reader, Checks: ledger, Seed: 1, ConsistencyWindow: 30 * time.Millisecond})
		want := report.Pass
		if stale {
			want = report.Fail
		}
		if got := ledger.Finish(); got.Status != want {
			t.Fatalf("stale=%v status=%s checks=%+v", stale, got.Status, got.Checks)
		}
		if stale && (runErr == nil || !strings.Contains(runErr.Error(), "stale version 1")) {
			t.Fatalf("stale data was not identified: %v", runErr)
		}
	}
}

func TestOverwriteVisibilityAllowsBriefStaleReadAndDelete(t *testing.T) {
	base := localClient{t.TempDir()}
	reader := &brieflyStaleReader{Client: base, staleReads: 1, staleDeletions: 1}
	ledger := visibilityLedger(t)
	err := OverwriteVisibility(context.Background(), &CaseContext{Client: base, Reader: reader, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second})
	r := ledger.Finish()
	if err != nil || r.Status != report.Pass || reader.staleReads != 0 || reader.staleDeletions != 0 {
		t.Fatalf("brief inconsistency rejected: err=%v result=%+v", err, r)
	}
	for _, c := range r.Checks {
		if strings.HasPrefix(c.Key, "reader-") && strings.Contains(c.Key, "converged") && !strings.Contains(c.Detail, "actual=") {
			t.Fatalf("missing convergence time: %+v", c)
		}
	}
}

func TestCloseToOpenRejectsFirstStaleReadAndRecordsIt(t *testing.T) {
	base := localClient{t.TempDir()}
	reader := &brieflyStaleReader{Client: base, staleReads: 1}
	ledger := visibilityLedger(t)
	var observed []report.VisibilityObservation
	err := OverwriteVisibility(context.Background(), &CaseContext{Client: base, Reader: reader, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open", Observations: &observed})
	if err == nil || ledger.Finish().Status != report.Fail || reader.staleReads != 0 {
		t.Fatalf("first stale read accepted: err=%v observations=%+v", err, observed)
	}
	var second []report.VisibilityObservation
	for _, o := range observed {
		if o.Phase == "v2" {
			second = append(second, o)
		}
	}
	if len(second) != 1 || second[0].Attempt != 1 || second[0].Digest == "" {
		t.Fatalf("stale observation missing: %+v", observed)
	}
	first, err := check.Payload(1, "payload", 1, 0, 65536)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(first)
	if second[0].Digest != hex.EncodeToString(digest[:]) {
		t.Fatalf("wrong observed digest: %+v", second[0])
	}
}

func TestOverwriteVisibilityAllowsMissingButRejectsUnknownContent(t *testing.T) {
	for _, mode := range []string{"missing", "different"} {
		t.Run(mode, func(t *testing.T) {
			base := localClient{t.TempDir()}
			ledger := visibilityLedger(t)
			reader := &transientInconsistentReader{Client: base, mode: mode}
			err := OverwriteVisibility(context.Background(), &CaseContext{Client: base, Reader: reader, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second})
			if mode == "different" {
				var violation *ConsistencyError
				if !errors.As(err, &violation) || !reader.injected {
					t.Fatalf("unknown content not rejected: %v", err)
				}
			} else if err != nil || ledger.Finish().Status != report.Pass || !reader.injected {
				t.Fatalf("temporary missing content rejected: %v", err)
			}
		})
	}
}

func TestOverwriteVisibilityStopsOnContextDeadlineBeforeWindow(t *testing.T) {
	base := localClient{t.TempDir()}
	ledger := visibilityLedger(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := OverwriteVisibility(ctx, &CaseContext{Client: base, Reader: &staleReader{Client: base}, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second})
	if err == nil || !strings.Contains(err.Error(), "deadline exceeded") {
		t.Fatalf("context cancellation hidden: %v", err)
	}
}

func TestVisibilityWindowAllowsConfiguredMarginWithoutChangingDefault(t *testing.T) {
	tests := []struct {
		name    string
		input   time.Duration
		want    time.Duration
		wantErr string
	}{
		{name: "default", want: 10 * time.Second},
		{name: "attached-margin", input: 15 * time.Second, want: 15 * time.Second},
		{name: "maximum", input: 60 * time.Second, want: 60 * time.Second},
		{name: "over-maximum", input: 60*time.Second + time.Nanosecond, wantErr: "(0, 60s]"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := visibilityWindow(test.input)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("visibilityWindow(%s) error = %v, want containing %q", test.input, err, test.wantErr)
				}
				return
			}
			if err != nil || got != test.want {
				t.Fatalf("visibilityWindow(%s) = %s, %v; want %s", test.input, got, err, test.want)
			}
		})
	}
}

func TestOverwriteWorkflowStopsAtStaleVersion(t *testing.T) {
	tc, ok := Lookup("data.overwrite_visibility")
	if !ok {
		t.Fatal("missing overwrite visibility case")
	}
	ledger, err := check.New(tc.Spec)
	if err != nil {
		t.Fatal(err)
	}
	base := localClient{t.TempDir()}
	recorder := &steptrace.Recorder{Checks: ledger.StepChecks}
	ctx := steptrace.WithRecorder(context.Background(), recorder)
	err = tc.Run(ctx, &CaseContext{Client: base, Reader: &staleReader{Client: base}, Checks: ledger, Seed: 1, ConsistencyWindow: time.Millisecond, ConsistencyContract: "close-to-open"})
	steps := recorder.Snapshot()
	if err == nil || !strings.Contains(err.Error(), "stale version 1") || len(steps) != 6 ||
		steps[0].Status != "PASS" || steps[1].Status != "PASS" || steps[2].Status != "PASS" ||
		steps[3].ID != "read-v2" || steps[3].Status != "FAIL" ||
		steps[4].Status != "NOT_RUN" || steps[5].Status != "NOT_RUN" {
		t.Fatalf("steps=%+v err=%v", steps, err)
	}
	exists, _, err := base.Exists(ctx, "payload")
	if err != nil || !exists {
		t.Fatalf("cleanup ran after stale read: exists=%v err=%v", exists, err)
	}
}
