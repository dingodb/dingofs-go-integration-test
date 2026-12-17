package envlock

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"
)

func reader(t *testing.T, s Spec, id string) *Lease {
	t.Helper()
	l, err := AcquireShared(context.Background(), s, Owner{RunID: id}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close(true, "") })
	return l
}

func TestSharedWriterDrains(t *testing.T) {
	s := Spec{ID: "test", Directory: t.TempDir()}
	a, b := reader(t, s, "a"), reader(t, s, "b")
	state, err := Status(s)
	if err != nil || len(state.Readers) != 2 || state.Usage() != "共享使用中" {
		t.Fatal(state, err)
	}
	if _, err = AcquireShared(context.Background(), s, Owner{RunID: "a"}, nil); err == nil {
		t.Fatal("duplicate owner")
	}
	if err = a.SetInventory(1); err == nil {
		t.Fatal("shared checkpoint")
	}
	if err = Recover(s, "a", "unsafe"); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	announced := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() {
		w := s
		w.WaitTimeout = "3s"
		l, err := Acquire(context.Background(), w, Owner{RunID: "ci"}, func(State) {
			select {
			case announced <- struct{}{}:
			default:
			}
		})
		if err == nil {
			err = l.Close(true, "")
		}
		done <- err
	}()
	select {
	case <-announced:
	case <-time.After(time.Second):
		t.Fatal("writer did not queue")
	}
	if _, err = AcquireShared(context.Background(), s, Owner{RunID: "late"}, nil); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	if err = a.Close(true, ""); err != nil || a.State.Status != "ready" || a.State.Owner.RunID != "a" || a.State.Held {
		t.Fatal(a.State, err)
	}
	state, err = Status(s)
	if err != nil || len(state.Readers) != 1 || state.Owner.RunID != "b" {
		t.Fatal(state, err)
	}
	if err = b.Close(true, ""); err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	state, err = Status(s)
	if err != nil || state.Usage() != "空闲" || state.Owner.RunID != "ci" {
		t.Fatal(state, err)
	}
}

func TestSharedCrashAndRecovery(t *testing.T) {
	if dir := os.Getenv("TEST_CRASH_READER_DIR"); dir != "" {
		reader(t, Spec{Directory: dir, ID: "test"}, "crash")
		os.Exit(0)
	}
	s := Spec{ID: "test", Directory: t.TempDir()}
	live := reader(t, s, "live")
	cmd := exec.Command(os.Args[0], "-test.run=^TestSharedCrashAndRecovery$")
	cmd.Env = append(os.Environ(), "TEST_CRASH_READER_DIR="+s.Directory)
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("%s %v", out, e)
	}
	state, err := Status(s)
	if err != nil || state.Usage() != "待恢复" || state.Owner.RunID != "crash" {
		t.Fatal(state, err)
	}
	if _, err = AcquireShared(context.Background(), s, Owner{RunID: "late"}, nil); !errors.Is(err, ErrRecovery) {
		t.Fatal(err)
	}
	if err = live.Close(false, "residual"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"live", "crash"} {
		if _, err = Acquire(context.Background(), s, Owner{RunID: "ci"}, nil); !errors.Is(err, ErrRecovery) {
			t.Fatal(err)
		}
		if err = Recover(s, id, "verified"); err != nil {
			t.Fatal(err)
		}
	}
	reader(t, s, "next")
}

func TestSharedConcurrentRoster(t *testing.T) {
	s := Spec{ID: "test", Directory: t.TempDir(), WaitTimeout: "2s"}
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l, e := AcquireShared(context.Background(), s, Owner{RunID: fmt.Sprint(i)}, nil)
			if e != nil {
				t.Error(e)
				return
			}
			if e = l.Close(true, ""); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	state, e := Status(s)
	if e != nil || state.Status != "ready" || len(state.Readers) != 0 {
		t.Fatal(state, e)
	}
}
