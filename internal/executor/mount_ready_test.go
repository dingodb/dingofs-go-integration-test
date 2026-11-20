package executor

import (
	"context"
	"errors"
	"syscall"
	"testing"
	"time"
)

func TestInitialMountWaitsForRootVisibility(t *testing.T) {
	calls := 0
	probe := func(string, string) (Identity, error) {
		calls++
		if calls == 1 {
			return Identity{}, syscall.ENOENT
		}
		return Identity{Source: "DingoFS:new"}, nil
	}
	id, err := probeInitialMount(context.Background(), StartSpec{WaitForMountRoot: true, RequestTimeout: time.Second}, true, probe)
	if err != nil || id.Source != "DingoFS:new" || calls != 2 {
		t.Fatalf("%+v %v calls=%d", id, err, calls)
	}
}
func TestInitialMountWaitIsBoundedAndOptIn(t *testing.T) {
	for _, tc := range []struct {
		wait, initial bool
		errno         syscall.Errno
		want          error
	}{{true, true, syscall.ENOENT, context.DeadlineExceeded}, {false, true, syscall.ENOENT, syscall.ENOENT}, {true, false, syscall.ENOENT, syscall.ENOENT}, {true, true, syscall.EACCES, syscall.EACCES}} {
		_, err := probeInitialMount(context.Background(), StartSpec{WaitForMountRoot: tc.wait, RequestTimeout: 10 * time.Millisecond}, tc.initial, func(string, string) (Identity, error) { return Identity{}, tc.errno })
		if !errors.Is(err, tc.want) {
			t.Fatalf("%+v: %v", tc, err)
		}
	}
}
