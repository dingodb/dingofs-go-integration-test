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

func TestDevelopmentPairFencesBothSitesAndRollsBack(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	a := envlock.Spec{ID: "a", Directory: dir, WaitTimeout: "0s"}
	b := envlock.Spec{ID: "b", Directory: dir, WaitTimeout: "0s"}
	owner := envlock.Owner{RunID: "pair"}
	hold, err := envlock.Acquire(ctx, b, envlock.Owner{RunID: "other"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acquirePair(ctx, b, a, owner, nil); !errors.Is(err, envlock.ErrBusy) {
		t.Fatal(err)
	}
	if s, err := envlock.Status(a); err != nil || s.Held {
		t.Fatal(err, s.Status)
	}
	if err := hold.Close(true, ""); err != nil {
		t.Fatal(err)
	}
	pair, err := acquirePair(ctx, b, a, owner, nil)
	if err != nil {
		t.Fatal(err)
	}
	if pair.State.EnvironmentID != "b" {
		t.Fatal("wrong primary lease")
	}
	for _, site := range []envlock.Spec{a, b} {
		if _, err := envlock.Acquire(ctx, site, envlock.Owner{RunID: "other"}, nil); !errors.Is(err, envlock.ErrBusy) {
			t.Fatal(site.ID, err)
		}
	}
	if err := pair.Close(true, ""); err != nil {
		t.Fatal(err)
	}
	for _, site := range []envlock.Spec{a, b} {
		if s, err := envlock.Status(site); err != nil || s.Held || s.Status != "ready" {
			t.Fatal(err, s.Status)
		}
	}
}
