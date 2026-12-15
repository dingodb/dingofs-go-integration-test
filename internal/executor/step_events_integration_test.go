package executor_test

import (
	"dingofs-test/internal/report"
	"testing"
)

func requireHelperStep(t *testing.T, c report.CaseResult, stepID, actor, operation string) {
	t.Helper()
	for _, step := range c.StepExecutions {
		if step.ID != stepID {
			continue
		}
		if step.Status != "PASS" || step.CaseID != c.ID || step.InstanceID != c.InstanceID || step.SessionID != c.SessionID {
			t.Fatalf("%s has unexpected status or identity: %+v", stepID, step)
		}
		for _, event := range step.HelperEvents {
			if event.Actor == actor && event.Op == operation && event.Seq > 0 && !event.Unknown && event.Errno == 0 && event.Error == "" {
				return
			}
		}
		t.Fatalf("%s missing %s/%s, got %+v", stepID, actor, operation, step.HelperEvents)
	}
	t.Fatalf("missing step %s", stepID)
}
