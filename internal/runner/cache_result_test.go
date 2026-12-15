package runner

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
	"fmt"
	"testing"
)

func TestConsistencyInvariantIsFailAndTransportRemainsError(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, tc := range []struct {
		name string
		err  error
		want report.Status
	}{
		{"regression", fmt.Errorf("reader phase: %w", &cases.ConsistencyError{Reason: "content regressed"}), report.Fail},
		{"deadline", context.DeadlineExceeded, report.Timeout}, {"cancelled", context.Canceled, report.CancelledStatus},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := applyCaseError(report.CaseResult{Status: report.Inconclusive}, tc.err)
			if r.Status != tc.want || len(r.Errors) != 1 {
				t.Fatalf("incorrect error classification: %+v", r)
			}
		})
	}
}

func TestIncompleteCacheEvidenceStaysInconclusive(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r := applyCaseError(report.CaseResult{Status: report.Inconclusive}, &cases.InconclusiveError{Reason: "metric missing"})
	if r.Status != report.Inconclusive || len(r.Errors) != 1 || (report.Report{Cases: []report.CaseResult{r}}).ExitCode() != 3 {
		t.Fatalf("missing metric was misclassified: %+v", r)
	}
}

func TestFailedContentCheckStaysFail(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r := applyCaseError(report.CaseResult{Status: report.Fail}, &cases.InconclusiveError{Reason: "later metric missing"})
	if r.Status != report.Fail || (report.Report{Cases: []report.CaseResult{r}}).ExitCode() != 1 {
		t.Fatalf("failed content was hidden: %+v", r)
	}
}
