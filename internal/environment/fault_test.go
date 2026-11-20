package environment

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestWriterFaultScenarioRecoversAfterWorkloadCancellation(t *testing.T) {
	d := &crashDriver{}
	s, err := NewManager().Prepare(context.Background(), group(t), d)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Running(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	verified := false
	err = s.RunWriterFault(ctx, func(context.Context) error { cancel(); return context.Canceled }, func(context.Context) error { verified = true; return nil })
	if err == nil || verified || len(d.faults) != 1 || s.writerCrashed {
		t.Fatalf("err=%v verified=%v faults=%d crashed=%v", err, verified, len(d.faults), s.writerCrashed)
	}
	raw, err := os.ReadFile(s.Journal())
	if err != nil || !strings.Contains(string(raw), "fault-recover-result") || !strings.Contains(string(raw), "context canceled") {
		t.Fatalf("missing recovery journal: %v", err)
	}
	if err := s.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}
