package report

import (
	"slices"
	"testing"
	"time"

	"dingofs-test/internal/steptrace"
)

func TestScenarioVerdictsAndDenominator(t *testing.T) {
	// The same profile label can refer to two distinct effective settings.
	entries := []ScenarioEntry{
		{Case: "read", Profile: "local", ScenarioID: "one", Verdict: Pass},
		{Case: "read", Profile: "local", ScenarioID: "two", Verdict: Pass},
		{Case: "read", Profile: "alias", ScenarioID: "one", Verdict: Blocked},
		{Case: "crash", ScenarioID: "diagnostic", Observation: true, Verdict: Blocked},
		{Case: "write", ScenarioID: "three", First: Fail, Last: Pass, Verdict: Fail, Known: "D-1"},
		{Case: "write", ScenarioID: "three", Verdict: Pass},
		{Case: "write", ScenarioID: "three", Verdict: Fail, Last: Pass},
		{Case: "write", ScenarioID: "four", Verdict: Fail, Known: "D-2"},
	}
	for _, i := range []int{0, 1, 4, 5, 6, 7} {
		entries[i].Started("initial")
	}
	entries[4].Started("resume")
	entries[6].Started("retry")
	s := SummarizeScenarios(entries)
	if s.Legacy || s.Total != 5 || s.Cases != 3 || s.PlannedItems != 8 || s.ExtraItems != 3 || s.Assertions != 4 || s.Observations != 1 ||
		s.KnownFailures != 1 || s.NewFailures != 1 || s.Unresolved != 1 || s.Statuses[Blocked] != 2 || s.AssertionStatuses[Blocked] != 1 ||
		*s.PassRate != .25 || *s.FailureRate != .5 || s.Executions != 8 || s.FirstExecutions != 6 || s.AutoRetries != 1 || s.ManualRetests != 1 ||
		s.ExecutedCases != 2 || s.Executed != 4 || s.FirstStatuses[Fail] != 2 || s.LatestStatuses[Fail] != 1 {
		t.Fatalf("unexpected totals %+v", s)
	}
	if !slices.Equal(s.Items[0].Indices, []int{0, 2}) || s.Items[0].Verdict != Blocked || s.Items[3].Known != "" || s.Items[3].Verdict != Fail || s.Items[3].Last != Pass {
		t.Fatalf("lost evidence %+v", s.Items)
	}
	slices.Reverse(entries)
	if r := SummarizeScenarios(entries); r.KnownFailures != 1 || r.NewFailures != 1 || r.Unresolved != 1 {
		t.Fatal("order changed verdicts")
	}
	for _, v := range []Status{Error, Timeout, CancelledStatus, Blocked, Inconclusive, Skip, Pending, Observed} {
		if WorstStatus(Pass, v) != v || WorstStatus(v, Pass) != v || WorstStatus(v, Fail) != Fail || WorstStatus(Fail, v) != Fail {
			t.Fatalf("wrong precedence %s", v)
		}
	}
}

func TestScenarioLegacyFallbackAndMissingDenominator(t *testing.T) {
	entry := ScenarioEntry{Case: "crash", Profile: "one", Observation: true, Verdict: Observed}
	typed := entry
	typed.ScenarioID = "v1-current"
	s := SummarizeScenarios([]ScenarioEntry{entry, entry, typed})
	if !s.Legacy || s.Cases != 1 || s.Total != 2 || s.Observations != 2 || s.Assertions != 0 || s.PassRate != nil || s.FailureRate != nil || s.Executed != 0 {
		t.Fatalf("unexpected legacy %+v", s)
	}
	entry.Profile = ""
	if s := SummarizeScenarios([]ScenarioEntry{entry, entry}); s.Total != 2 {
		t.Fatal("merged unidentifiable rows")
	}
}

func TestScenarioStartsUseStepsAndAttemptKind(t *testing.T) {
	now := time.Now()
	r := Report{StartedAt: now, Cases: []CaseResult{
		{ID: "read", ScenarioID: "a", Status: Pass, StepExecutions: []steptrace.Record{{Status: "PASS", StartedAt: now}, {Status: "PASS", StartedAt: now}}},
		{ID: "crash", ScenarioID: "b", Observation: true, Status: Blocked, StepExecutions: []steptrace.Record{{Status: "NOT_RUN", StartedAt: now}, {Status: "SKIP", StartedAt: now}, {Status: "PASS"}}},
	}}
	if q := r.Summary().Scenarios; q.Statuses[Pending] != 2 || q.Executions != 1 || q.FirstExecutions != 1 || q.Unresolved != 1 {
		t.Fatal(q)
	}
	r.FinishedAt = now
	r.AttemptKind = "retry"
	if q := r.Summary().Scenarios; q.AutoRetries != 1 || q.FirstExecutions != 0 || q.Executions != 1 || q.Executed != 1 || q.Observations != 1 || q.Unresolved != 0 {
		t.Fatal(q)
	}
	r.AttemptKind = ""
	r.ParentRun = "prior"
	if q := r.Summary().Scenarios; q.ManualRetests != 1 || q.FirstExecutions != 0 {
		t.Fatal(q)
	}
}
