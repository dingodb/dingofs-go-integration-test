package cachegroup

import (
	"context"
	"errors"
	"testing"
)

func TestProcessFaultScenarioRecoversAndRecordsPhases(t *testing.T) {
	s := liveSession(t)
	defer s.Close(context.Background())
	s.query = func(_ context.Context, spec Spec, _ string, global bool) (Snapshot, error) {
		r := s.evidence.Resources[0]
		if !r.Running {
			return Snapshot{Global: global, GroupName: spec.Name}, nil
		}
		return Snapshot{Global: global, GroupName: spec.Name, Members: []Member{{ID: r.MemberID, Endpoint: r.Endpoint, State: 1, GroupName: spec.Name}}}, nil
	}
	if err := s.Start(context.Background(), "one"); err != nil {
		t.Fatal(err)
	}
	missed := errors.New("upload already completed")
	unexpected := func(context.Context) error { t.Fatal("fault started after guard rejected window"); return nil }
	if err := s.RunProcessFaultWhen(context.Background(), "one", func(context.Context) error { return missed }, unexpected, unexpected); !errors.Is(err, missed) {
		t.Fatal(err)
	}
	for _, action := range s.Evidence().Actions {
		if action.Action == "fault-inject" || action.Action == "fault-recover" {
			t.Fatal("fault armed despite failed precheck")
		}
	}
	workloadError := errors.New("workload assertion")
	verified := false
	err := s.RunProcessFault(context.Background(), "one", func(context.Context) error { return workloadError }, func(context.Context) error { verified = true; return nil })
	if !errors.Is(err, workloadError) || verified {
		t.Fatalf("err=%v verified=%v", err, verified)
	}
	_, resource, err := s.resource("one")
	if err != nil || !resource.Running {
		t.Fatalf("member not recovered: %v %+v", err, resource)
	}
	var recoveryRecorded bool
	for _, action := range s.Evidence().Actions {
		if action.Action == "fault-recover" && action.Phase == "result" && action.Error == "" {
			recoveryRecorded = true
		}
	}
	if !recoveryRecorded {
		t.Fatal("missing durable recovery evidence")
	}
}
