package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/report"
	"errors"
	"testing"
)

func TestRunAndPlanRefuseBusyEnvironmentBeforeProbe(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "busy")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", dir)
	lease, err := envlock.Acquire(context.Background(), envlock.Spec{ID: "busy", Directory: dir}, envlock.Owner{RunID: "active-ci"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close(true, "")
	o := Options{Mount: "/missing-mount", OutputDir: t.TempDir(), HelperPath: "/missing-helper", LockWaitSet: true}
	if _, err = Plan(context.Background(), o); !errors.Is(err, envlock.ErrBusy) {
		t.Fatalf("plan bypassed environment guard: %v", err)
	}
	if _, err = Run(context.Background(), o); !errors.Is(err, envlock.ErrBusy) {
		t.Fatalf("run bypassed environment guard: %v", err)
	}
}

func TestRuntimeRequiresEnvironmentIdentity(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", "")
	if _, err := lockSpec(environment.Config{}, Options{}); err == nil {
		t.Fatal("missing environment allowed")
	}
}

func TestUnsafeResourceStateBlocksRelease(t *testing.T) {
	for _, r := range []report.Report{
		{CleanupErrors: []string{"client cleanup failed"}},
		{Groups: []report.GroupResult{{State: "Quarantined"}}},
		{Environment: map[string]string{"g.filesystem": `{"status":"retained-uncertain"}`}},
	} {
		if environmentReusable(r) {
			t.Fatalf("unsafe report reusable: %+v", r)
		}
	}
	if !environmentReusable(report.Report{Errors: []string{"assertion failed"}, Environment: map[string]string{"g.filesystem": "{\"status\":\"retained\"}"}}) {
		t.Fatal("isolated retained data unnecessarily blocks environment")
	}
}
