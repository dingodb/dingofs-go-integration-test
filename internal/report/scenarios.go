package report

import (
	"crypto/sha256"
	"fmt"
)

const Pending Status = "PENDING"

// ExecutionCounts counts actual starts, never a scheduling decision or a
// preflight failure. A single start can contain many step records.
type ExecutionCounts struct {
	Executions      int `json:"executions"`
	FirstExecutions int `json:"first_executions"`
	AutoRetries     int `json:"auto_retries"`
	ManualRetests   int `json:"manual_retests"`
}

func (n *ExecutionCounts) Started(kind string) {
	n.Executions++
	switch kind {
	case "resume":
		n.ManualRetests++
	case "retry":
		n.AutoRetries++
	default:
		n.FirstExecutions++
	}
}

type ScenarioEntry struct {
	ScenarioID, Case, Profile, Group, Known string
	First, Last, Verdict                    Status
	Observation, Executed                   bool
	ExecutionCounts
}

type Scenario struct {
	ScenarioID  string `json:"scenario_id"`
	Case        string `json:"case"`
	Profile     string `json:"profile"`
	Verdict     Status `json:"verdict"`
	First       Status `json:"first"`
	Last        Status `json:"last"`
	Known       string `json:"known_issue,omitempty"`
	Observation bool   `json:"observation"`
	Executed    bool   `json:"executed"`
	Executions  int    `json:"executions"`
	Indices     []int  `json:"indices"`
}

type ScenarioSummary struct {
	Cases         int `json:"cases"`
	Total         int `json:"total"`
	Assertions    int `json:"assertions"`
	Observations  int `json:"observations"`
	ExecutedCases int `json:"executed_cases"`
	Executed      int `json:"executed"`
	PlannedItems  int `json:"planned_items"`
	ExtraItems    int `json:"extra_items"`
	ExecutionCounts
	KnownFailures int `json:"known_failures"`
	NewFailures   int `json:"new_failures"`
	Unresolved    int `json:"unresolved"`
	// Fractions in [0,1]. A diagnostic-only selection has no denominator.
	PassRate          *float64       `json:"pass_rate"`
	FailureRate       *float64       `json:"failure_rate"`
	Statuses          map[Status]int `json:"statuses"`
	FirstStatuses     map[Status]int `json:"first_statuses"`
	LatestStatuses    map[Status]int `json:"latest_statuses"`
	AssertionStatuses map[Status]int `json:"assertion_statuses"`
	Legacy            bool           `json:"legacy"`
	Items             []Scenario     `json:"items"`
}

// WorstStatus keeps a trusted failure sticky. Ties between unresolved results
// use a deterministic ordering so a change in suite order cannot change a rollup.
func WorstStatus(a, b Status) Status {
	rank := func(s Status) int {
		switch s {
		case Fail:
			return 10
		case Error:
			return 9
		case Timeout:
			return 8
		case CancelledStatus:
			return 7
		case Blocked:
			return 6
		case Inconclusive:
			return 5
		case Pending:
			return 4
		case Skip:
			return 3
		case Observed:
			return 2
		case Pass:
			return 1
		case "":
			return 0
		default:
			return 9
		}
	}
	if rank(b) > rank(a) {
		return b
	}
	return a
}

// SummarizeScenarios preserves plan order and points back into the complete,
// unfiltered source list. Callers supply the retained verdict of each source.
func SummarizeScenarios(entries []ScenarioEntry) ScenarioSummary {
	s := ScenarioSummary{PlannedItems: len(entries), Statuses: map[Status]int{}, FirstStatuses: map[Status]int{}, LatestStatuses: map[Status]int{}, AssertionStatuses: map[Status]int{}, Items: []Scenario{}}
	positions := map[[2]string]int{}
	cases := map[string]bool{}
	for i, e := range entries {
		if e.ScenarioID == "" {
			s.Legacy = true
			// Never join an old name-based estimate to a resolved identity.
			key := "profile:" + e.Profile
			if e.Profile == "" {
				key = "group:" + e.Group
				if e.Group == "" {
					key = fmt.Sprintf("row:%d", i)
				}
			}
			e.ScenarioID = fmt.Sprintf("legacy-%x", sha256.Sum256([]byte(e.Case+"\x00"+key)))
		}
		if e.Verdict == "" {
			e.Verdict = Pending
		}
		if e.First == "" {
			e.First = e.Verdict
		}
		if e.Last == "" {
			e.Last = e.Verdict
		}
		k := [2]string{e.Case, e.ScenarioID}
		pos, ok := positions[k]
		if !ok {
			pos = len(s.Items)
			positions[k] = pos
			s.Items = append(s.Items, Scenario{ScenarioID: e.ScenarioID, Case: e.Case, Profile: e.Profile, Observation: e.Observation})
		}
		t := &s.Items[pos]
		t.Indices = append(t.Indices, i)
		t.Observation = t.Observation && e.Observation
		if e.Verdict == Fail && (t.Verdict != Fail || e.Known == "") {
			t.Known = e.Known
		}
		t.Verdict = WorstStatus(t.Verdict, e.Verdict)
		t.First = WorstStatus(t.First, e.First)
		t.Last = WorstStatus(t.Last, e.Last)
		t.Executed = t.Executed || e.Executed || e.Executions > 0
		t.Executions += e.Executions
		cases[e.Case] = cases[e.Case] || t.Executed
		s.Executions += e.Executions
		s.FirstExecutions += e.FirstExecutions
		s.AutoRetries += e.AutoRetries
		s.ManualRetests += e.ManualRetests
	}
	s.Cases, s.Total = len(cases), len(s.Items)
	s.ExtraItems = s.PlannedItems - s.Total
	for _, started := range cases {
		if started {
			s.ExecutedCases++
		}
	}
	for _, t := range s.Items {
		s.Statuses[t.Verdict]++
		s.FirstStatuses[t.First]++
		s.LatestStatuses[t.Last]++
		if t.Executed {
			s.Executed++
		}
		if t.Observation {
			s.Observations++
			continue
		}
		s.Assertions++
		s.AssertionStatuses[t.Verdict]++
		switch t.Verdict {
		case Pass:
		case Fail:
			if t.Known != "" {
				s.KnownFailures++
			} else {
				s.NewFailures++
			}
		default:
			s.Unresolved++
		}
	}
	if s.Assertions > 0 {
		passed, failed := float64(s.AssertionStatuses[Pass])/float64(s.Assertions), float64(s.AssertionStatuses[Fail])/float64(s.Assertions)
		s.PassRate, s.FailureRate = &passed, &failed
	}
	return s
}

// Executed reports whether at least one case step actually started.
func (c CaseResult) Executed() bool {
	for _, step := range c.StepExecutions {
		if !step.StartedAt.IsZero() && step.Status != "SKIP" && step.Status != "NOT_RUN" {
			return true
		}
	}
	return false
}

func (r Report) scenarioSummary() ScenarioSummary {
	entries := make([]ScenarioEntry, 0, len(r.Cases))
	for _, c := range r.Cases {
		e := ScenarioEntry{ScenarioID: c.ScenarioID, Case: c.ID, Profile: c.EnvironmentProfile, Group: c.GroupID, Verdict: c.Status, Observation: c.Observation || c.ScenarioID == "" && (c.Diagnostic != nil || c.Status == Observed)}
		if r.unfinished() {
			e.Verdict = Pending
		}
		if e.Verdict == Fail {
			if m := r.Matches(c); len(m) > 0 {
				e.Known = m[0].Issue
			}
		}
		if c.Executed() {
			kind := r.AttemptKind
			if kind == "" && r.ParentRun != "" {
				kind = "resume"
			}
			e.Started(kind)
		}
		entries = append(entries, e)
	}
	return SummarizeScenarios(entries)
}
