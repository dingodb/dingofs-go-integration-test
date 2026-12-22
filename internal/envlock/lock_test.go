package envlock

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

func TestExclusionIsolationAndRecovery(t *testing.T) {
	s := Spec{ID: "env-a", Directory: t.TempDir()}
	a, err := Acquire(context.Background(), s, Owner{RunID: "run-a"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Acquire(context.Background(), s, Owner{RunID: "run-b"}, nil); !errors.Is(err, ErrBusy) {
		t.Fatalf("wanted busy: %v", err)
	}
	other := s
	other.ID = "env-b"
	b, err := Acquire(context.Background(), other, Owner{RunID: "run-b"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = b.Close(true, ""); err != nil {
		t.Fatal(err)
	}
	if err = Recover(s, "run-a", "checked resources"); !errors.Is(err, ErrBusy) {
		t.Fatalf("recovered active owner: %v", err)
	}
	if err = a.Close(false, "residual client"); err != nil {
		t.Fatal(err)
	}
	if _, err = Acquire(context.Background(), s, Owner{RunID: "run-c"}, nil); !errors.Is(err, ErrRecovery) {
		t.Fatalf("wanted recovery: %v", err)
	}
	if err = Recover(s, "wrong", "checked"); err == nil {
		t.Fatal("wrong owner recovered")
	}
	if err = Recover(s, "run-a", "client confirmed stopped"); err != nil {
		t.Fatal(err)
	}
	c, err := Acquire(context.Background(), s, Owner{RunID: "run-c"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close(true, "")
}
func TestWaitCancellationAndOwnerDetails(t *testing.T) {
	s := Spec{ID: "env", Directory: t.TempDir(), WaitTimeout: "1s"}
	a, err := Acquire(context.Background(), s, Owner{RunID: "first", Task: "build-1"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close(true, "")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	notified := false
	_, err = Acquire(ctx, s, Owner{RunID: "second"}, func(state State) {
		notified = true
		if state.Owner.Task != "build-1" {
			t.Fatal(state)
		}
	})
	if !errors.Is(err, context.DeadlineExceeded) || !notified {
		t.Fatalf("%v notified=%v", err, notified)
	}
}

func TestProcessCrashRequiresRecovery(t *testing.T) {
	if os.Getenv("ENVLOCK_CHILD") == "1" {
		lease, err := Acquire(context.Background(), Spec{ID: "crash", Directory: os.Getenv("ENVLOCK_CHILD_DIR")}, Owner{RunID: "crashed-ci"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println("locked")
		// Keep the lease reachable until the parent terminates this process.
		for {
			time.Sleep(time.Second)
			runtime.KeepAlive(lease)
		}
	}
	s := Spec{ID: "crash", Directory: t.TempDir()}
	cmd := exec.Command(os.Args[0], "-test.run=^TestProcessCrashRequiresRecovery$")
	cmd.Env = append(os.Environ(), "ENVLOCK_CHILD=1", "ENVLOCK_CHILD_DIR="+s.Directory)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := make(chan string, 1)
	go func() { line, _ := bufio.NewReader(stdout).ReadString('\n'); ready <- line }()
	select {
	case line := <-ready:
		if line != "locked\n" {
			t.Fatalf("child: %q", line)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("child startup timeout")
	}
	if _, err = Acquire(context.Background(), s, Owner{RunID: "other"}, nil); !errors.Is(err, ErrBusy) {
		t.Fatalf("live child not excluded: %v", err)
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	state, err := Status(s)
	if err != nil || state.Held || state.Status != "running" {
		t.Fatalf("crash state: %+v %v", state, err)
	}
	if _, err = Acquire(context.Background(), s, Owner{RunID: "other"}, nil); !errors.Is(err, ErrRecovery) {
		t.Fatalf("crashed owner silently replaced: %v", err)
	}
	if err = Recover(s, "crashed-ci", "verified stopped clients and clean cache"); err != nil {
		t.Fatal(err)
	}
	next, err := Acquire(context.Background(), s, Owner{RunID: "next"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = next.Close(true, ""); err != nil {
		t.Fatal(err)
	}
}

func TestWaiterAcquiresAfterSafeRelease(t *testing.T) {
	s := Spec{ID: "waiter", Directory: t.TempDir(), WaitTimeout: "1s"}
	first, err := Acquire(context.Background(), s, Owner{RunID: "first"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close(true, "")
	notified := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() {
		next, err := Acquire(context.Background(), s, Owner{RunID: "second"}, func(State) { notified <- struct{}{} })
		if err == nil {
			err = next.Close(true, "")
		}
		done <- err
	}()
	select {
	case <-notified:
	case <-time.After(time.Second):
		t.Fatal("waiter did not wait")
	}
	if err = first.Close(true, ""); err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
}

func TestDingoStoreSharesExistingSiteLease(t *testing.T) {
	for _, ids := range [][2]string{{"cluster40", "40-dingofs"}, {"cluster16", "16-tikv"}, {"16-dingofs", "16-tikv"}, {"79-rocky", "79-rocky-tikv"}, {"db-dingofs", "db-dingofs-tikv"}} {
		t.Run(ids[0]+"-"+ids[1], func(t *testing.T) {
			old := Spec{ID: ids[0], Directory: t.TempDir()}
			current := old
			current.ID = ids[1]
			for _, pair := range [][2]Spec{{old, current}, {current, old}} {
				first, other := pair[0], pair[1]
				l, err := Acquire(t.Context(), first, Owner{RunID: "original"}, nil)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := Acquire(t.Context(), other, Owner{RunID: "second"}, nil); !errors.Is(err, ErrBusy) {
					t.Fatalf("concurrent access via %s: %v", other.ID, err)
				}
				if err := l.Close(false, "test quarantine"); err != nil {
					t.Fatal(err)
				}
				state, err := Status(other)
				if err != nil || state.EnvironmentID != other.ID || state.Status != "quarantined" {
					t.Fatal(state, err)
				}
				if err := Recover(other, "original", "test verified"); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
