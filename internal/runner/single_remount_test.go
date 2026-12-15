package runner

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"testing"
)

func TestSingleRemountIdentity(t *testing.T) {
	a := environment.Resource{CacheGroup: "owned", MountID: 1, HostID: "host", StartToken: "one", Owned: true, PID: 100, Path: "/old/mount", Identity: executor.Identity{Source: "DingoFS:fs", Root: "/"}}
	b := a
	b.MountID = 2
	b.StartToken = "two"
	b.PID = 200
	b.Path = "/new/mount"
	if err := validateSingleRemount(a, b); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*environment.Resource){func(r *environment.Resource) { r.MountID = 0 }, func(r *environment.Resource) { r.CacheGroup = "other" }, func(r *environment.Resource) { r.HostID = "other" }, func(r *environment.Resource) { r.StartToken = "one" }, func(r *environment.Resource) { r.Path = a.Path }, func(r *environment.Resource) { r.Identity.Source = "DingoFS:other" }, func(r *environment.Resource) { r.PID = 0 }} {
		r := b
		mutate(&r)
		if err := validateSingleRemount(a, r); err == nil {
			t.Fatalf("bad remount accepted: %+v", r)
		}
	}
}

func TestSingleRemountAcceptsReusedMountIDWithNewProcess(t *testing.T) {
	a := environment.Resource{Owned: true, MountID: 4407, HostID: "host", StartToken: "host:100", PID: 100, Path: "/old/mount", CacheGroup: "owned", Identity: executor.Identity{Source: "DingoFS:fs", Root: "/"}}
	b := a
	b.StartToken = "host:200"
	b.PID = 200
	b.Path = "/new/mount"
	if err := validateSingleRemount(a, b); err != nil {
		t.Fatal(err)
	}
}

func TestJointRunnerWritesSetupFailureJournal(t *testing.T) {
	tc, ok := cases.Lookup("cache.joint_remote_writeback_flush")
	if !ok {
		t.Fatal("joint case missing")
	}
	spec := executor.StartSpec{RunID: "run", SessionID: "session", InstanceID: "joint-missing-session", OutputDir: t.TempDir()}
	r, _, _ := runJointNormalCase(context.Background(), "", executor.RemoteEndpoint{}, spec, tc, 7, nil, environment.Resource{})
	assertCacheStepJournal(t, spec.OutputDir, r, "NOT_RUN")
}
