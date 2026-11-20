package environment

import (
	"context"
	"errors"
	"testing"
)

type crashDriver struct {
	recordingDriver
	faults   []Resource
	crashErr error
}

func (d *crashDriver) CrashWriter(_ context.Context, r Resource) error {
	d.faults = append(d.faults, r)
	return d.crashErr
}
func TestCrashWriterGatesFaultAndPreservesCacheRestart(t *testing.T) {
	d := &crashDriver{}
	s, e := NewManager().Prepare(context.Background(), group(t), d)
	if e != nil {
		t.Fatal(e)
	}
	api, ok := any(s).(interface{ CrashWriter(context.Context) error })
	if !ok {
		t.Fatal("Session has no controlled writer fault capability")
	}
	if e = api.CrashWriter(context.Background()); e == nil {
		t.Fatal("fault allowed before Running")
	}
	if e = s.Running(); e != nil {
		t.Fatal(e)
	}
	old := s.Resources()
	if e = api.CrashWriter(context.Background()); e != nil {
		t.Fatal(e)
	}
	if len(d.faults) != 1 || d.faults[0].Role != "client1" || len(d.stopped) != 0 {
		t.Fatalf("wrong fault or premature stop: %+v %+v", d.faults, d.stopped)
	}
	if e = api.CrashWriter(context.Background()); e == nil {
		t.Fatal("duplicate fault accepted")
	}
	if e = s.RestartReusingWriterCache(context.Background()); e != nil {
		t.Fatal(e)
	}
	after := s.Resources()
	if after[0].CacheDir != old[0].CacheDir || after[1].CacheDir == old[1].CacheDir {
		t.Fatal("writer reuse / reader freshness not honored")
	}
	if e = s.Close(context.Background()); e != nil {
		t.Fatal(e)
	}
}
func TestCrashFailureQuarantinesAndWithholdsCleanup(t *testing.T) {
	d := &crashDriver{crashErr: errors.New("exit not confirmed")}
	s, e := NewManager().Prepare(context.Background(), group(t), d)
	if e != nil {
		t.Fatal(e)
	}
	_ = s.Running()
	api, ok := any(s).(interface{ CrashWriter(context.Context) error })
	if !ok {
		t.Fatal("Session has no controlled writer fault capability")
	}
	if e = api.CrashWriter(context.Background()); e == nil || s.UnsafeReason() == nil {
		t.Fatal("failed crash not isolated")
	}
	if e = s.RestartReusingWriterCache(context.Background()); e == nil {
		t.Fatal("restart allowed after unknown fault")
	}
	if e = s.Close(context.Background()); e == nil || len(d.stopped) != 0 {
		t.Fatalf("unsafe cleanup: %v %v", e, d.stopped)
	}
}
