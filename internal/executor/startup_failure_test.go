package executor

import (
	"context"
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestHandshakeFailurePreservesCleanupEvidence(t *testing.T) {
	bin, _ := os.Executable()
	cleanup := errors.New("residual helper pid=123 start=boot:42 namespace=run/instance")
	_, err := start(context.Background(), bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "../invalid", ActorID: "client", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second}, func(s *Supervisor) error { return errors.Join(s.terminate(), cleanup) })
	if !errors.Is(err, cleanup) || !strings.Contains(err.Error(), "boot:42") {
		t.Fatalf("lost cleanup evidence: %v", err)
	}
}
func TestHandshakeTimeoutIsBounded(t *testing.T) {
	bin, _ := os.Executable()
	begin := time.Now()
	_, err := Start(context.Background(), bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "probe", ActorID: "handshake-stall", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: 100 * time.Millisecond, ProbeOnly: true})
	if !errors.Is(err, ErrMutationUnknown) || time.Since(begin) > 5*time.Second {
		t.Fatalf("unbounded or successful stalled handshake: %v", err)
	}
}

func TestHandshakeErrnoStopsAndReapsHelper(t *testing.T) {
	owner, _ := startTestHelper(t)
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Creating the same exclusive instance twice yields EEXIST in hello.
	var child *Supervisor
	s, err := start(context.Background(), bin, owner.spec, func(failed *Supervisor) error {
		child = failed
		return failed.terminate()
	})
	if s != nil {
		_ = s.Close(context.Background())
		t.Fatal("accepted hello with target EEXIST")
	}
	if !errors.Is(err, syscall.EEXIST) || errors.Is(err, ErrMutationUnknown) || child == nil {
		t.Fatalf("hello errno or cleanup lost: child=%p err=%v", child, err)
	}
	select {
	case <-child.done:
	default:
		t.Fatal("failed helper still running")
	}
}

func TestCloseLosesReplyOnlyAfterDispatch(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	spec := StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "lose-close", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := Start(cancelled, bin, spec); !errors.Is(err, context.Canceled) || errors.Is(err, ErrMutationUnknown) {
		t.Fatalf("undispatched hello err=%v", err)
	}
	s, err := Start(ctx, bin, spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(ctx); !errors.Is(err, ErrMutationUnknown) {
		t.Errorf("missing close reply err=%v", err)
	}
	events := s.Events()
	if len(events) != 2 || events[1].Op != "close" || !events[1].Unknown {
		t.Fatalf("lost close events: %+v", events)
	}
	another, _ := startTestHelper(t)
	if err := another.Close(cancelled); !errors.Is(err, context.Canceled) || errors.Is(err, ErrMutationUnknown) || len(another.Events()) != 1 {
		t.Fatalf("undispatched close events=%+v err=%v", another.Events(), err)
	}
}
