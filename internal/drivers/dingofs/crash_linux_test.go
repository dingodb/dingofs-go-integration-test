package dingofs

import (
	"context"
	"dingofs-test/internal/environment"
	"os/exec"
	"testing"
	"time"
)

func ownedSleepingProcess(t *testing.T) (*process, environment.Resource) {
	t.Helper()
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	r, e := processIdentity(cmd.Process.Pid)
	if e != nil {
		t.Fatal(e)
	}
	r.ID = "owned"
	r.Role = "client1"
	p := &process{cmd: cmd, resource: r, done: make(chan struct{})}
	go func() { p.err = cmd.Wait(); close(p.done) }()
	t.Cleanup(func() { _ = cmd.Process.Kill(); <-p.done })
	return p, r
}
func TestCrashSignalConfirmsOwnedProcessExit(t *testing.T) {
	p, r := ownedSleepingProcess(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if e := killOwnedProcess(ctx, p, r); e != nil {
		t.Fatal(e)
	}
	select {
	case <-p.done:
	default:
		t.Fatal("fault returned before exit")
	}
	if p.cmd.ProcessState.Success() {
		t.Fatal("process was not killed")
	}
}
func TestCrashSignalRefusesChangedIdentityAndCancelledRequest(t *testing.T) {
	for _, kind := range []string{"token", "exe", "cancelled"} {
		t.Run(kind, func(t *testing.T) {
			p, r := ownedSleepingProcess(t)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			switch kind {
			case "token":
				r.StartToken = "forged"
			case "exe":
				r.Executable = "/unrelated"
			case "cancelled":
				cancel()
			}
			if e := killOwnedProcess(ctx, p, r); e == nil {
				t.Fatal("unsafe signal accepted")
			}
			select {
			case <-p.done:
				t.Fatal("unrelated process killed")
			default:
			}
		})
	}
}
func TestCrashDriverRefusesUntrackedRoleAndMount(t *testing.T) {
	for _, kind := range []string{"untracked", "client2", "mount", "scope"} {
		t.Run(kind, func(t *testing.T) {
			p, r := ownedSleepingProcess(t)
			d := &Driver{processes: map[string]*process{"owned": p}}
			switch kind {
			case "untracked":
				r.ID = "missing"
			case "client2":
				r.Role = "client2"
			case "mount":
				r.Path = t.TempDir()
				r.MountID = 99
			case "scope":
				r.Path = "/"
			}
			if e := d.CrashWriter(context.Background(), r); e == nil {
				t.Fatal("unproven fault accepted")
			}
			select {
			case <-p.done:
				t.Fatal("unproven process killed")
			default:
			}
		})
	}
}
