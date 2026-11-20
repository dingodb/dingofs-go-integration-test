package executor

import (
	"context"
	"errors"
	"os"
	"strings"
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
	if err == nil || time.Since(begin) > 5*time.Second {
		t.Fatalf("unbounded or successful stalled handshake: %v", err)
	}
}
