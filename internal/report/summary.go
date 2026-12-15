package report

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Summary is the small CI artifact. A task is a (group, case) occurrence,
// even when several selections contributed it. Static exclusions are separate.
type Summary struct {
	Scenarios ScenarioSummary `json:"scenario_summary"`
	RunInfo
	Revision         string            `json:"revision,omitempty"`
	Branch           string            `json:"branch,omitempty"`
	Versions         []VersionEvidence `json:"versions,omitempty"`
	IssueMatches     []IssueMatch      `json:"issue_matches,omitempty"`
	EnvironmentID    string            `json:"environment_id,omitempty"`
	LockStatus       string            `json:"environment_lock_status,omitempty"`
	Retests          []Retest          `json:"retests,omitempty"`
	RunID            string            `json:"run_id"`
	ParentRun        string            `json:"parent_run,omitempty"`
	StartedAt        time.Time         `json:"started_at,omitzero"`
	FinishedAt       time.Time         `json:"finished_at,omitzero"`
	Scope            string            `json:"selection_scope"`
	Suite            string            `json:"suite_name,omitempty"`
	Verdict          string            `json:"verdict"`
	ExitCode         int               `json:"exit_code"`
	Strict           bool              `json:"strict_coverage"`
	SuiteComplete    bool              `json:"suite_complete"`
	Tasks            int               `json:"tasks"`
	UniqueCases      int               `json:"unique_cases"`
	Statuses         map[string]int    `json:"statuses"`
	Excluded         int               `json:"excluded"`
	RequiredExcluded int               `json:"required_excluded"`
	Gaps             []string          `json:"strict_coverage_gaps,omitempty"`
	Issues           []Issue           `json:"issues,omitempty"`
	Errors           []string          `json:"infrastructure_errors,omitempty"`
}

type Retest struct {
	Group  string `json:"group_id"`
	Case   string `json:"case_id"`
	Before Status `json:"before"`
	After  Status `json:"after"`
}

// AttachPrevious preserves one generation of evidence for verified --failed-from
// selections. The same case can have different outcomes in different groups.
func (r *Report) AttachPrevious(previous *Report) {
	if previous == nil || previous.RunID == "" || previous.RunID != r.ParentRun {
		return
	}
	prior := map[[2]string]*CaseResult{}
	for i := range previous.Cases {
		c := &previous.Cases[i]
		prior[[2]string{c.GroupID, c.ID}] = c
	}
	for i := range r.Cases {
		c := &r.Cases[i]
		if old := prior[[2]string{c.GroupID, c.ID}]; old != nil {
			v := old.Issue()
			c.Previous = &v
		}
	}
}

type Issue struct {
	Group    string `json:"group_id"`
	Case     string `json:"case_id"`
	Profile  string `json:"environment_profile,omitempty"`
	Instance string `json:"instance_id,omitempty"`
	Session  string `json:"session_id,omitempty"`
	Status   Status `json:"status"`
	Step     string `json:"step,omitempty"`
	Actor    string `json:"actor,omitempty"`
	Check    string `json:"check,omitempty"`
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// Use recorded evidence only. A NOT_RUN successor is not the failing step.
func (c CaseResult) Issue() Issue {
	i := Issue{Group: c.GroupID, Case: c.ID, Profile: c.EnvironmentProfile, Instance: c.InstanceID, Session: c.SessionID, Status: c.Status}
	for _, step := range c.StepExecutions {
		switch step.Status {
		case "FAIL", "ERROR", "TIMEOUT", "BLOCKED", "CANCELLED", "UNKNOWN", "INCONCLUSIVE":
			i.Step, i.Actor, i.Reason = step.ID, step.Actor, step.Detail
			for _, result := range step.Results {
				if !result.Passed {
					i.Check, i.Expected, i.Actual = result.Key, result.Expected, result.Actual
					if result.Detail != "" {
						i.Reason = result.Detail
					}
					break
				}
			}
		default:
			continue
		}
		break
	}
	if i.Check == "" && i.Step == "" {
		for _, check := range c.Checks {
			if !check.Passed {
				i.Check, i.Expected, i.Actual, i.Reason = check.Key, check.Expected, check.Actual, check.Detail
				break
			}
		}
	}
	if i.Reason == "" && len(c.Errors) > 0 {
		i.Reason = c.Errors[0]
	}
	if c.Status == Skip {
		i.Reason = c.SkipReason
		if i.Reason == "" {
			i.Reason = strings.Join(c.MissingCapabilities, ", ")
		}
	}
	if c.Status == Observed && c.Diagnostic != nil {
		i.Reason = c.Diagnostic.Outcome
	}
	return i
}

func (r Report) fullSelection() bool {
	return r.SelectionScope == "suite" || r.SelectionScope == "run-file"
}

func (r Report) quarantined() bool {
	return r.EnvironmentLock != nil && r.EnvironmentLock.Status == "quarantined"
}

func (r Report) unfinished() bool {
	return !r.StartedAt.IsZero() && r.FinishedAt.IsZero()
}

func (r Report) strictGaps() []string {
	if !r.StrictCoverage {
		return nil
	}
	seen := make(map[[2]string]bool)
	for _, c := range r.Cases {
		if c.Status == Pass {
			seen[[2]string{c.GroupID, c.ID}] = true
		}
	}
	var gaps []string
	for group, ids := range r.Required {
		for _, id := range ids {
			if !seen[[2]string{group, id}] {
				gaps = append(gaps, group+" / "+id)
			}
		}
	}
	for group, exclusions := range r.ProfileExclusions {
		for _, e := range exclusions {
			if e.Required {
				gaps = append(gaps, group+" / "+e.CaseID+" · "+e.Reason)
			}
		}
	}
	sort.Strings(gaps)
	return gaps
}

func (r Report) Summary() Summary {
	s := Summary{RunInfo: r.RunInfo, RunID: r.RunID, ParentRun: r.ParentRun, StartedAt: r.StartedAt, FinishedAt: r.FinishedAt, Scope: r.SelectionScope, Suite: r.SuiteName,
		Strict: r.StrictCoverage, SuiteComplete: r.SuiteComplete, Tasks: len(r.Cases), Statuses: map[string]int{}, ExitCode: r.ExitCode()}
	s.Versions = r.Versions()
	s.Scenarios = r.scenarioSummary()
	if r.Context != nil {
		s.Revision, s.Branch = r.Context.Revision, r.Context.Branch
	}
	if lock := r.EnvironmentLock; lock != nil {
		s.EnvironmentID, s.LockStatus = lock.EnvironmentID, lock.Status
		if r.quarantined() {
			s.Errors = append(s.Errors, "环境 "+lock.EnvironmentID+" 在本次运行结束时已隔离，请先核查资源和锁状态。"+lock.Reason)
		}
	}
	switch s.ExitCode {
	case 130:
		s.Verdict = "CANCELLED"
	case 2:
		s.Verdict = "ERROR"
	case 1:
		s.Verdict = "FAIL"
	case 3:
		s.Verdict = "INCOMPLETE"
	case 0:
		s.Verdict = "PASS"
		if r.fullSelection() && !r.SuiteComplete {
			s.Verdict = "INCOMPLETE"
		}
	}
	if r.unfinished() {
		s.Verdict = "UNFINISHED"
	} else {
		s.Gaps = r.strictGaps()
	}
	distinct := map[string]bool{}
	for _, c := range r.Cases {
		distinct[c.ID] = true
		if r.unfinished() {
			continue
		}
		s.Statuses[string(c.Status)]++
		s.IssueMatches = append(s.IssueMatches, r.Matches(c)...)
		if c.Previous != nil {
			s.Retests = append(s.Retests, Retest{Group: c.GroupID, Case: c.ID, Before: c.Previous.Status, After: c.Status})
		}
		if c.Status != Pass {
			s.Issues = append(s.Issues, c.Issue())
		}
	}
	s.UniqueCases = len(distinct)
	for _, exclusions := range r.ProfileExclusions {
		s.Excluded += len(exclusions)
		for _, e := range exclusions {
			if e.Required {
				s.RequiredExcluded++
			}
		}
	}
	s.Errors = append(s.Errors, r.Errors...)
	for _, g := range r.Groups {
		for _, msg := range g.Errors {
			s.Errors = append(s.Errors, g.GroupID+" · "+msg)
		}
	}
	for _, msg := range r.CleanupErrors {
		s.Errors = append(s.Errors, "cleanup · "+msg)
	}
	return s
}

func (s Summary) Line() string {
	return fmt.Sprintf("verdict=%s scope=%s tasks=%d passed=%d excluded=%d suite_complete=%t exit=%d cases=%d scenarios=%d assertion_scenarios=%d observations=%d",
		s.Verdict, s.Scope, s.Tasks, s.Statuses[string(Pass)], s.Excluded, s.SuiteComplete, s.ExitCode, s.Scenarios.Cases, s.Scenarios.Total, s.Scenarios.Assertions, s.Scenarios.Observations)
}

func (s Summary) JSON() ([]byte, error) {
	b, err := json.MarshalIndent(s, "", "  ")
	return append(b, '\n'), err
}
