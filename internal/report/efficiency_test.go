package report

import "testing"

func TestEfficiencyUsesObservedOwnedResources(t *testing.T) {
	r := Report{Groups: []GroupResult{
		{GroupID: "owned", SessionID: "s", State: "Closed", ClientBindings: map[string]string{"writer": "c"}, PrepareCount: 1, ClientLifecycle: &ClientLifecycleCounts{Started: 1, ReadyMounts: 1, Released: 1, ReleasedMounts: 1}},
		{GroupID: "cache", SessionID: "cs", State: "Closed", PrepareCount: 8},
		{GroupID: "unused", State: "Skipped"},
	}, Cases: []CaseResult{{GroupID: "owned", InstanceID: "1", SessionID: "s"}, {GroupID: "owned", InstanceID: "2", SessionID: "s"}, {GroupID: "cache", InstanceID: "3", SessionID: "cs"}}}
	e := r.ObservedEfficiency()
	if e.Batches != 2 || e.DispatchedClientTasks != 2 || e.ClientPreparations != 1 || e.ReadyMounts != 1 || e.TasksAfterFirstInSession != 1 {
		t.Fatal(e)
	}
}
