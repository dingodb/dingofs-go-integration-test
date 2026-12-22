package suiteindex

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"dingofs-test/internal/regression"
	"dingofs-test/internal/runner"
)

type TaskChange struct {
	Case        string `json:"case"`
	Scenario    string `json:"scenario_id"`
	Sources     string `json:"sources"`
	Group       string `json:"group"`
	Route       string `json:"route,omitempty"`
	Disposition string `json:"disposition"`
	Concurrency string `json:"concurrency,omitempty"`
	Contract    string `json:"contract_sha256,omitempty"`
	Definition  string `json:"definition_sha256,omitempty"`
}

type Diff struct {
	MovedConfigs      map[string]string `json:"moved_configs,omitempty"`
	Before            Counts            `json:"before"`
	After             Counts            `json:"after"`
	Added             []TaskChange      `json:"added"`
	Removed           []TaskChange      `json:"removed"`
	Reordered         bool              `json:"reordered"`
	ScheduleChanged   bool              `json:"schedule_changed"`
	ExclusionsChanged bool              `json:"exclusions_changed"`
}

func readPlan(raw []byte) (plan, error) {
	var p plan
	var header struct {
		Matrix   string `json:"matrix_sha256"`
		Selected *int   `json:"selected_batches"`
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		return p, err
	}
	var cases, scenarios int
	switch {
	case header.Matrix != "":
		var r regression.Plan
		if err := json.Unmarshal(raw, &r); err != nil {
			return p, err
		}
		if err := p.addRegression(r); err != nil {
			return p, err
		}
		cases, scenarios = r.Unique, r.Scenarios
	case header.Selected != nil:
		var seq struct {
			DryRun  *runner.DryRunSummary `json:"dry_run"`
			Batches []struct {
				Code int               `json:"exit_code"`
				Plan runner.PlanReport `json:"plan"`
			} `json:"batches"`
		}
		if err := json.Unmarshal(raw, &seq); err != nil {
			return p, err
		}
		if seq.DryRun == nil || len(seq.Batches) == 0 || *header.Selected != len(seq.Batches) {
			return p, fmt.Errorf("incomplete Run v2 dry-run sequence")
		}
		for i, b := range seq.Batches {
			if b.Code != 0 {
				return p, fmt.Errorf("failed batch %d", i+1)
			}
			if err := p.addReport(b.Plan); err != nil {
				return p, fmt.Errorf("batch %d: %w", i+1, err)
			}
		}
		if seq.DryRun.SelectedTasks != len(p.tasks) || seq.DryRun.Batches != p.counts.Batches ||
			seq.DryRun.EstimatedInitialMounts != p.counts.Mounts || seq.DryRun.InapplicableTasks != *p.counts.Excluded {
			return p, fmt.Errorf("inconsistent Run v2 totals")
		}
		cases, scenarios = seq.DryRun.SelectedCases, seq.DryRun.UniqueScenarios
	default:
		var r runner.PlanReport
		if err := json.Unmarshal(raw, &r); err != nil {
			return p, err
		}
		if err := p.addReport(r); err != nil {
			return p, err
		}
		cases, scenarios = r.DryRun.SelectedCases, r.DryRun.UniqueScenarios
	}
	p.summarize()
	if cases != p.counts.Cases || scenarios != p.counts.Scenarios {
		return p, fmt.Errorf("case or scenario totals disagree with selected tasks")
	}
	return p, nil
}

func keys(p plan, moves map[string]string) []TaskChange {
	out := make([]TaskChange, 0, len(p.tasks))
	for _, t := range p.tasks {
		var sources []string
		for _, s := range t.sources {
			s, t.group = s.moved(moves, t.group)
			sources = append(sources, s.config+"#"+s.suite+"@"+s.profile)
		}
		out = append(out, TaskChange{
			Case: t.id, Scenario: t.scenario, Sources: strings.Join(sources, ", "), Group: t.group, Route: t.route,
			Disposition: t.disposition, Concurrency: t.concurrency, Contract: t.contract, Definition: t.definition,
		})
	}
	return out
}

// Subtract occurrences, preserving report order. A set would hide a lost
// isolated execution of an otherwise identical scenario.
func subtract(a, b []TaskChange) []TaskChange {
	counts := map[TaskChange]int{}
	for _, k := range b {
		counts[k]++
	}
	out := []TaskChange{}
	for _, k := range a {
		if counts[k] > 0 {
			counts[k]--
		} else {
			out = append(out, k)
		}
	}
	return out
}

func compare(before, after plan) Diff {
	moves := configMoves(before, after)
	a, b := keys(before, moves), keys(after, nil)
	d := Diff{Before: before.counts, After: after.counts, Added: subtract(b, a), Removed: subtract(a, b),
		MovedConfigs: moves,
		ScheduleChanged: !slices.EqualFunc(before.schedule, after.schedule, func(a, b schedule) bool {
			a.selection, a.batch.GroupID = a.selection.moved(moves, a.batch.GroupID)
			return a == b
		}),
		ExclusionsChanged: !slices.EqualFunc(before.exclusions, after.exclusions, func(a, b exclusion) bool {
			a.selection, _ = a.selection.moved(moves, "")
			return a == b
		})}
	d.Reordered = len(d.Added) == 0 && len(d.Removed) == 0 && !slices.Equal(a, b)
	return d
}

// CompareFiles only reads saved JSON. It does not depend on the current
// checkout, cluster credentials or a matching release matrix.
func CompareFiles(before, after string) (Diff, error) {
	var plans [2]plan
	for i, file := range []string{before, after} {
		raw, err := os.ReadFile(file)
		if err != nil {
			return Diff{}, err
		}
		plans[i], err = readPlan(raw)
		if err != nil {
			return Diff{}, fmt.Errorf("%s: %w", file, err)
		}
	}
	return compare(plans[0], plans[1]), nil
}
