package envlock

import (
	"context"
	"dingofs-test/internal/executor"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCoordinatorChild(t *testing.T) {
	if os.Getenv("DINGO_COORD_CHILD") != "yes" {
		return
	}
	if err := ServeCoordinator(context.Background(), os.Stdin, os.Stdout); err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}

func coordinatorFixture(t *testing.T) Spec {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir)
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGO_COORD_BIN", bin)
	if err = os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\nexport DINGO_COORD_CHILD=yes\nexec \"$DINGO_COORD_BIN\" -test.run=^TestCoordinatorChild$\n"), 0700); err != nil {
		t.Fatal(err)
	}
	return Spec{ID: "fixture", Remote: &Coordinator{Name: "fixture", Endpoint: executor.RemoteEndpoint{Host: "test@fixture", Port: 22, Helper: "/fixture"}}}
}

func TestRemoteRosterAndDisconnect(t *testing.T) {
	s := coordinatorFixture(t)
	a, b := reader(t, s, "a"), reader(t, s, "b")
	state, err := Status(s)
	if err != nil || !state.Held || len(state.Readers) != 2 {
		t.Fatal(state, err)
	}
	ctx, stop := a.Guard(t.Context())
	defer stop()
	if err = a.remote.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("lost connection did not cancel workload")
	}
	if err = a.Close(true, ""); err == nil {
		t.Fatal("unacknowledged release")
	}
	if _, err = AcquireShared(t.Context(), s, Owner{RunID: "late"}, nil); !errors.Is(err, ErrRecovery) {
		t.Fatal(err)
	}
	if err = b.Close(true, ""); err != nil {
		t.Fatal(err)
	}
	if err = Recover(s, "a", "verified fixture"); err != nil {
		t.Fatal(err)
	}
	state, err = Status(s)
	if err != nil || state.Status != "ready" {
		t.Fatal(state, err)
	}
}

func TestRemoteCheckpointAndWait(t *testing.T) {
	s := coordinatorFixture(t)
	a, err := Acquire(t.Context(), s, Owner{RunID: "a", Action: "run"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close(false, "")
	if err = a.SetInventory(map[string]int{"x": 1}); err != nil {
		t.Fatal(err)
	}
	var seen string
	if _, err = Acquire(t.Context(), s, Owner{RunID: "b"}, func(st State) { seen = st.Owner.RunID }); !errors.Is(err, ErrBusy) || seen != "a" {
		t.Fatal(seen, err)
	}
	if err = a.Close(false, "test"); err != nil {
		t.Fatal(err)
	}
	b, err := AcquireWithRecovery(t.Context(), s, Owner{RunID: "b", Action: "run"}, nil, func(_ context.Context, o Owner, data json.RawMessage) error {
		if o.RunID != "a" || string(data) != `{"x":1}` {
			return errors.New("bad inventory")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if b.State.RecoveredRun != "a" {
		t.Fatal(b.State)
	}
	if err = b.Close(true, ""); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateFencesBeforeActivation(t *testing.T) {
	s := coordinatorFixture(t)
	s.Remote.Migration = s.Location()
	old := Spec{ID: s.ID, Directory: t.TempDir()}
	if _, err := Status(s); err == nil {
		t.Fatal("missing activation accepted")
	}
	a, err := Acquire(t.Context(), old, Owner{RunID: "old"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = Migrate(t.Context(), old, s); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	if err = a.Close(false, "verify"); err != nil {
		t.Fatal(err)
	}
	if err = Migrate(t.Context(), old, s); !errors.Is(err, ErrRecovery) {
		t.Fatal(err)
	}
	if err = Recover(old, "old", "verified"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = Migrate(t.Context(), old, s); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = Acquire(t.Context(), old, Owner{RunID: "bypass"}, nil); err == nil {
		t.Fatal("retired namespace accepted a task")
	}
	reader(t, s, "after")
}

func TestUnreachableCoordinatorNeverUsesLocalLock(t *testing.T) {
	s := coordinatorFixture(t)
	t.Setenv("PATH", t.TempDir())
	s.Directory = filepath.Join(t.TempDir(), "must-not-exist")
	if _, err := Acquire(t.Context(), s, Owner{RunID: "test"}, nil); err == nil {
		t.Fatal("missing transport accepted")
	}
	if _, err := os.Stat(s.Directory); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
