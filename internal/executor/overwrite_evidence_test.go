package executor_test

import (
	"slices"
	"syscall"
	"testing"

	"dingofs-test/internal/evidence"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

func TestOverwriteVisibilityHelperEvidence(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, _ := runHelperCleanupFixture(t, "5s", nil, false, false, "data.overwrite_visibility")
	if !r.Passed() || len(r.Cases) != 1 {
		t.Fatalf("local two-helper run failed: %v %+v", r.Errors, r.Cases)
	}
	c := r.Cases[0]
	if err := evidence.Verdict(r, c); err != nil {
		t.Fatal(err)
	}
	ids := []string{"write-v1", "read-v1", "write-v2", "read-v2", "remove", "check-deleted"}
	ops := []string{"write", "read", "write", "read", "remove", "exists"}
	if len(c.StepExecutions) != len(ids) || len(c.Checks) != 10 || c.VerifiedBytes != 2*65536 {
		t.Fatalf("unexpected steps, checks or verified bytes: %+v", c)
	}
	for i, s := range c.StepExecutions {
		if s.ID != ids[i] || len(s.HelperEvents) == 0 {
			t.Fatalf("missing helper evidence for %s", ids[i])
		}
		for _, e := range s.HelperEvents {
			if e.Actor != s.Actor || e.Op != ops[i] || e.Path != "payload" {
				t.Fatalf("misattributed operation at %s: %+v", s.ID, e)
			}
		}
	}
	for _, test := range []struct {
		name string
		edit func(*report.CaseResult)
	}{
		{"missing-step", func(v *report.CaseResult) { v.StepExecutions = slices.Delete(v.StepExecutions, 4, 5) }},
		{"wrong-order", func(v *report.CaseResult) {
			v.StepExecutions[4], v.StepExecutions[5] = v.StepExecutions[5], v.StepExecutions[4]
		}},
		{"failed-read-without-remove", func(v *report.CaseResult) {
			v.Status = report.Fail
			v.StepExecutions[5].Status, v.StepExecutions[5].Detail = "FAIL", "path still visible"
			v.StepExecutions = slices.Delete(v.StepExecutions, 4, 5)
		}},
		{"no-event", func(v *report.CaseResult) { v.StepExecutions[4].HelperEvents = nil }},
		{"wrong-path", func(v *report.CaseResult) { v.StepExecutions[4].HelperEvents[0].Path = "another" }},
		{"wrong-actor", func(v *report.CaseResult) { v.StepExecutions[4].HelperEvents[0].Actor = "client2" }},
		{"wrong-operation", func(v *report.CaseResult) { v.StepExecutions[4].HelperEvents[0].Op = "exists" }},
		{"unknown", func(v *report.CaseResult) { v.StepExecutions[4].HelperEvents[0].Unknown = true }},
		{"denied", func(v *report.CaseResult) { v.StepExecutions[4].HelperEvents[0].Errno = int(syscall.EACCES) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			v := c
			v.StepExecutions = slices.Clone(c.StepExecutions)
			v.StepExecutions[4].HelperEvents = slices.Clone(c.StepExecutions[4].HelperEvents)
			test.edit(&v)
			if evidence.Verdict(r, v) == nil {
				t.Fatal("accepted corrupted removal evidence")
			}
		})
	}
	// The runner stops on a real remove error, without creating a new check.
	c.StepExecutions = slices.Clone(c.StepExecutions)
	c.StepExecutions[4].HelperEvents = slices.Clone(c.StepExecutions[4].HelperEvents)
	c.Status = report.Fail
	c.Checks = c.Checks[:8]
	c.StepExecutions[5] = steptrace.Record{Info: c.StepExecutions[5].Info, Status: "NOT_RUN"}
	remove := &c.StepExecutions[4]
	remove.Status, remove.Detail = "FAIL", "permission denied"
	if evidence.Verdict(r, c) == nil {
		t.Fatal("successful syscall treated as removal failure")
	}
	remove.HelperEvents[0].Errno = int(syscall.EACCES)
	if err := evidence.Verdict(r, c); err != nil {
		t.Fatalf("witnessed removal failure rejected: %v", err)
	}
	c.StepExecutions[4] = steptrace.Record{Info: remove.Info, Status: "NOT_RUN"}
	c.StepExecutions[3].Status, c.StepExecutions[3].Detail = "FAIL", "stale content"
	if err := evidence.Verdict(r, c); err != nil {
		t.Fatalf("failure before remove rejected: %v", err)
	}
}
