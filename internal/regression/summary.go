package regression

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"path/filepath"
	"time"

	"dingofs-test/internal/report"
)

type row struct {
	ScenarioID  string `json:"scenario_id"`
	Observation bool   `json:"observation"`
	report.ExecutionCounts
	Batch    int           `json:"batch"`
	Source   string        `json:"source"`
	Profile  string        `json:"profile"`
	Case     string        `json:"case"`
	Group    string        `json:"group"`
	First    report.Status `json:"first"`
	Last     report.Status `json:"last"`
	Verdict  report.Status `json:"verdict"`
	Executed bool          `json:"executed"`
	Attempts int           `json:"attempts"`
	Known    string        `json:"known_issue,omitempty"`
	Reason   string        `json:"reason,omitempty"`
}

type Summary struct {
	Scenarios       report.ScenarioSummary   `json:"scenario_summary"`
	First           map[report.Status]int    `json:"first_task_counts"`
	FirstExecuted   int                      `json:"first_executed_tasks"`
	ResumeArgs      []string                 `json:"resume_args,omitempty"`
	Latest          map[report.Status]int    `json:"latest_task_counts"`
	Problem         string                   `json:"controller_error,omitempty"`
	Cancelled       bool                     `json:"cancelled,omitempty"`
	RunID           string                   `json:"run_id"`
	ExitCode        int                      `json:"exit_code"`
	Statuses        map[report.Status]int    `json:"task_counts"`
	Cases           map[string]report.Status `json:"cases"`
	CaseCounts      map[report.Status]int    `json:"case_counts"`
	ExecutedCases   int                      `json:"executed_cases"`
	ExecutedTasks   int                      `json:"executed_tasks"`
	ExecutedPairs   int                      `json:"executed_case_profiles"`
	Tasks           []row                    `json:"tasks"`
	Known           int                      `json:"known_failures"`
	NewFailures     int                      `json:"new_failures"`
	CleanupProblems int                      `json:"unverified_cleanups"`
	Recovered       int                      `json:"passed_after_retry"`
	FirstTime       time.Duration            `json:"initial_duration_ns"`
	RetryTime       time.Duration            `json:"retry_duration_ns"`
	Mounts          int                      `json:"ready_mounts"`
	Unmounts        int                      `json:"released_mounts"`
}

func (s *State) summary() Summary {
	x := Summary{First: map[report.Status]int{}, RunID: s.ID, Problem: s.Problem, Cancelled: s.Cancelled, Latest: map[report.Status]int{}, Statuses: map[report.Status]int{}, Cases: map[string]report.Status{}, CaseCounts: map[report.Status]int{}}
	cases := map[string]bool{}
	pairs := map[[2]string]bool{}
	starts := map[int]int{}
	for i, b := range s.Plan.Batches {
		starts[i+1] = len(x.Tasks)
		for _, t := range b.Tasks {
			v := row{ScenarioID: t.ScenarioID, Observation: t.Disposition == diagnosticTask, Batch: i + 1, Source: filepath.Base(b.Config) + "/" + b.Suite, Case: t.Case, Profile: t.Profile, Group: t.Group, First: report.Pending, Last: report.Pending, Verdict: report.Pending}
			if t.Unsupported != "" {
				v.First = report.Blocked
				v.Last = report.Blocked
				v.Verdict = report.Blocked
				v.Reason = t.Unsupported
			}
			x.Tasks = append(x.Tasks, v)
		}
	}
	infra := s.Problem != ""
	for _, a := range s.Attempts {
		if a.Ended.IsZero() {
			continue
		}
		if a.Cleanup == "unverified" {
			x.CleanupProblems++
			infra = true
		}
		if a.Kind == "initial" {
			x.FirstTime += a.Ended.Sub(a.Started)
		} else {
			x.RetryTime += a.Ended.Sub(a.Started)
		}
		x.Mounts += a.Efficiency.ReadyMounts
		x.Unmounts += a.Efficiency.ReleasedMounts
		allFinal := true
		for k, r := range a.Results {
			v := &x.Tasks[starts[a.Batch]+a.Indices[k]]
			if v.Attempts == 0 {
				v.First = r.Status
				if r.Executed {
					x.FirstExecuted++
				}
			}
			v.Attempts++
			if r.Executed {
				v.Started(a.Kind)
			}
			v.Last = r.Status
			v.Executed = v.Executed || r.Executed
			if r.Status != report.Pass && r.Status != report.Observed && r.Status != report.Fail {
				allFinal = false
			}
			// A later pass or known issue cannot erase a new assertion failure.
			if v.Verdict != report.Fail || r.Status == report.Fail && r.Known == "" {
				v.Verdict = r.Status
				v.Known = r.Known
				v.Reason = r.Reason
			}
		}
		if a.EvidenceError || allFinal && a.Problem != "" {
			infra = true
		}
	}
	entries := make([]report.ScenarioEntry, 0, len(x.Tasks))
	for _, v := range x.Tasks {
		entries = append(entries, report.ScenarioEntry{
			ScenarioID: v.ScenarioID, Case: v.Case, Profile: v.Profile, Group: v.Group, First: v.First, Last: v.Last, Verdict: v.Verdict,
			Observation: v.Observation, Known: v.Known, Executed: v.Executed, ExecutionCounts: v.ExecutionCounts,
		})
		if v.Executed {
			x.ExecutedTasks++
			cases[v.Case] = true
			pairs[[2]string{v.Case, v.Profile}] = true
		}
		if v.Attempts > 1 && v.First != report.Pass && v.Last == report.Pass {
			x.Recovered++
		}
		x.First[v.First]++
		x.Statuses[v.Verdict]++
		x.Latest[v.Last]++
		switch v.Last {
		case report.Blocked, report.Timeout, report.CancelledStatus, report.Error:
			infra = true
		}
		x.Cases[v.Case] = report.WorstStatus(x.Cases[v.Case], v.Verdict)
		switch v.Verdict {
		case report.Pass:
		case report.Fail:
			if v.Known != "" {
				x.Known++
			} else {
				x.NewFailures++
			}
		case report.Inconclusive, report.Observed, report.Pending, report.Skip:
			if x.ExitCode == 0 {
				x.ExitCode = 3
			}
		default:
			infra = true
		}
	}
	x.Scenarios = report.SummarizeScenarios(entries)
	x.ExecutedCases = len(cases)
	x.ExecutedPairs = len(pairs)
	for _, status := range x.Cases {
		x.CaseCounts[status]++
	}
	if x.NewFailures+x.Known > 0 {
		x.ExitCode = 1
	}
	if infra {
		x.ExitCode = 2
	}
	if s.Ended.IsZero() && x.ExitCode == 0 {
		x.ExitCode = 3
	}
	if s.Cancelled {
		x.ExitCode = 130
	}
	s.checkRelease(&x)
	if x.ExitCode != 0 && validID.MatchString(s.ID) && x.CleanupProblems == 0 {
		for i, b := range s.Plan.Batches {
			if len(pending(b, s.latest(i+1), true)) != 0 {
				x.ResumeArgs = []string{"resume", "--run-id", s.ID, "--retry-failed"}
				break
			}
		}
	}
	return x
}

type view struct {
	Summary
	Plan     Plan      `json:"plan"`
	Binary   string    `json:"runner_sha256"`
	Start    time.Time `json:"started_at"`
	End      time.Time `json:"finished_at,omitzero"`
	Attempts []Attempt `json:"attempts"`
}

func (s *State) publish(dir string) error {
	v := view{s.summary(), s.Plan, s.Binary, s.Started, s.Ended, append([]Attempt(nil), s.Attempts...)}
	for i, a := range v.Attempts {
		if a.Path != "" {
			rel, err := filepath.Rel(dir, a.Path)
			if err != nil {
				return err
			}
			v.Attempts[i].Path = rel
		}
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err = report.AtomicWrite(dir, "report.json", data); err != nil {
		return err
	}
	var page bytes.Buffer
	if err = htmlReport.Execute(&page, v); err != nil {
		return err
	}
	return report.AtomicWrite(dir, "report.html", page.Bytes())
}

//go:embed report.html.tmpl
var reportTemplate string

var htmlReport = template.Must(template.New("regression").Funcs(template.FuncMap{
	"duration": func(a Attempt) string {
		if a.Ended.IsZero() {
			return "进行中"
		}
		return a.Ended.Sub(a.Started).Round(time.Millisecond).String()
	},
	"batch": func(p Plan, i int) Batch { return p.Batches[i-1] },
	"base":  filepath.Base,
	"count": func(counts map[report.Status]int, key report.Status) int { return counts[key] },
	"issues": func(items []report.Scenario) []report.Scenario {
		var issues []report.Scenario
		for _, item := range items {
			switch item.Verdict {
			case report.Pass, report.Observed, report.Pending:
				continue
			}
			issues = append(issues, item)
		}
		return issues
	},
	"percent": func(n, total int) string {
		if total == 0 {
			return "—"
		}
		return fmt.Sprintf("%.2f%%", 100*float64(n)/float64(total))
	},
}).Parse(reportTemplate))
