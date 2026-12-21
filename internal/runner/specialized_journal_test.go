package runner

import (
	"context"
	"testing"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func TestSpecializedRunnerSetupFailureRecordsUndispatchedSteps(t *testing.T) {
	for _, id := range []string{"metadata.three_client_convergence", "mount_subdir.bidirectional_visibility", "data.remount_persistence"} {
		t.Run(id, func(t *testing.T) {
			tc, ok := cases.Lookup(id)
			if !ok {
				t.Fatal(id)
			}
			ctx := context.Background()
			spec := executor.StartSpec{SessionID: "session", InstanceID: "instance", RunID: "run", OutputDir: t.TempDir()}
			group := environment.GroupSpec{SessionID: spec.SessionID}
			var result report.CaseResult
			switch id {
			case "metadata.three_client_convergence":
				result, _, _ = runMultiCase(ctx, "/missing/helper", group, nil, spec.OutputDir, spec.RunID, spec.InstanceID, time.Second, tc, 1, nil)
			case "mount_subdir.bidirectional_visibility":
				result, _, _ = runSubdirCase(ctx, "/missing/helper", group, nil, environment.ClientSpec{}, environment.ClientSpec{}, environment.Resource{}, spec.OutputDir, spec.RunID, spec.InstanceID, time.Second, tc, 1)
			case "data.remount_persistence":
				result, _, _ = runRemountCase(ctx, "/missing/helper", executor.RemoteEndpoint{}, executor.RemoteEndpoint{}, spec, spec, tc, 1, time.Second, "", nil, false, time.Second)
			}
			if result.Status != report.Error {
				t.Fatalf("setup failure status %s", result.Status)
			}
			assertCacheStepJournal(t, spec.OutputDir, result, "NOT_RUN")
			for _, step := range result.StepExecutions {
				if step.RunID != spec.RunID || step.InstanceID != spec.InstanceID || step.SessionID != spec.SessionID || step.CaseID != id {
					t.Fatalf("unexpected identity %+v", step.Identity)
				}
			}
		})
	}
}
