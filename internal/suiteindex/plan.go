// Package suiteindex joins formal suites with their offline run plans.
package suiteindex

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"dingofs-test/internal/config"
	"dingofs-test/internal/regression"
	"dingofs-test/internal/runner"
)

// Counts always describes planned tasks, including repeated scenarios.
// Only v1 and v2 expose the number of static exclusions.
type Counts struct {
	Cases        int  `json:"cases"`
	Scenarios    int  `json:"scenarios"`
	Tasks        int  `json:"tasks"`
	Batches      int  `json:"batches"`
	Mounts       int  `json:"initial_mounts"`
	Excluded     *int `json:"inapplicable_tasks,omitempty"`
	Observations int  `json:"observations"`
	Unsupported  int  `json:"unsupported"`
}

type source struct {
	config, suite, profile string
}

type task struct {
	id, scenario, disposition, route, group string
	contract, definition                    string
	concurrency                             string
	sources                                 []source
}

// Compare only decisions exposed by the plan. Input digests can change
// with comments or a different checkout even when the schedule is identical.
type schedule struct {
	batch                           runner.BatchPlan
	selection                       source
	route, controller, faultCases   string
	jobs, groupJobs, retries        int
	seed                            uint64
	timeout                         time.Duration
	fault, control, fixture, worker bool
}

type exclusion struct {
	selection source
	detail    string
}

type plan struct {
	counts     Counts
	tasks      []task
	schedule   []schedule
	exclusions []exclusion
}

func (p *plan) summarize() {
	ids, scenarios := map[string]bool{}, map[string]bool{}
	for _, t := range p.tasks {
		ids[t.id], scenarios[t.scenario] = true, true
		switch t.disposition {
		case "observation":
			p.counts.Observations++
		case "unsupported":
			p.counts.Unsupported++
		}
	}
	p.counts.Cases, p.counts.Scenarios, p.counts.Tasks = len(ids), len(scenarios), len(p.tasks)
}

// Reports may come from different checkouts. Keep the entire formal suite
// path (in particular, attached and managed can have the same filename).
func configName(path string) string {
	path = filepath.ToSlash(path)
	for _, prefix := range []string{"configs/suites/", previousCache, "configs/runs/", "configs/matrices/snapshots/"} {
		if i := strings.LastIndex(path, "/"+prefix); i >= 0 {
			return path[i+1:]
		}
	}
	return path
}

func (p *plan) addReport(r runner.PlanReport) error {
	d := r.DryRun
	if d == nil || len(r.Errors) != 0 || d.UnmetRequiredSelections != 0 || d.SelectedTasks == 0 {
		return fmt.Errorf("expected a successful plan --dry-run JSON report")
	}
	start := len(p.tasks)
	for _, item := range r.Items {
		if item.Applicability == "SKIP" {
			selection := source{suite: item.Suite, profile: item.EnvironmentProfile}
			if len(item.SelectionSources) == 1 {
				selection.config = configName(item.SelectionSources[0].Source.Path)
			}
			p.exclusions = append(p.exclusions, exclusion{selection, fmt.Sprintf("%s %s %v", item.CaseID, item.ScenarioID, item.Missing)})
			continue
		}
		if item.Applicability != "PENDING_PROBE" {
			return fmt.Errorf("unexpected applicability %q", item.Applicability)
		}
		t := task{id: item.CaseID, scenario: item.ScenarioID, group: item.GroupID, disposition: "required"}
		if t.id == "" || t.scenario == "" {
			return fmt.Errorf("missing case or scenario_id in selected task")
		}
		if item.Observation {
			t.disposition = "observation"
		}
		if policy := item.CaseConcurrency; policy != nil {
			t.concurrency = strings.TrimSpace(string(policy.Mode) + " " + string(policy.Reason))
		}
		for _, s := range item.SelectionSources {
			t.sources = append(t.sources, source{configName(s.Source.Path), s.Suite, s.EnvironmentProfile})
		}
		// Merged Run v1 groups have a checkout-specific digest prefix.
		if s, ok := r.GroupSources[item.GroupID]; ok {
			t.group = s.Group
		} else if len(item.SelectionSources) > 0 {
			t.group = item.SelectionSources[0].Group
		}
		p.tasks = append(p.tasks, t)
	}
	if len(p.tasks)-start != d.SelectedTasks || len(r.BatchPlans) != d.Batches ||
		len(r.Items) != d.CandidateTasks || d.SelectedTasks+d.InapplicableTasks != d.CandidateTasks {
		return fmt.Errorf("incomplete dry-run tasks or batches")
	}
	if p.counts.Excluded == nil {
		p.counts.Excluded = new(int)
	}
	*p.counts.Excluded += d.InapplicableTasks
	p.counts.Batches += d.Batches
	p.counts.Mounts += d.EstimatedInitialMounts
	p.schedule = append(p.schedule, schedule{
		jobs: r.Jobs, groupJobs: r.GroupJobs, control: r.FilesystemControlRequested,
		fixture: r.UsesDiskFixture, worker: r.RequiresWorker, faultCases: strings.Join(r.ProcessFaultCases, ","),
	})
	var tasks, mounts int
	for _, b := range r.BatchPlans {
		tasks += b.SelectedTasks
		mounts += b.InitialMounts
		var selection source
		if s, ok := r.GroupSources[b.GroupID]; ok {
			b.GroupID = s.Group
			selection = source{configName(s.Source.Path), s.Suite, s.EnvironmentProfile}
		}
		p.schedule = append(p.schedule, schedule{batch: b, selection: selection})
	}
	if tasks != d.SelectedTasks || mounts != d.EstimatedInitialMounts {
		return fmt.Errorf("dry-run totals disagree with batch plans")
	}
	return nil
}

func (p *plan) addRegression(r regression.Plan) error {
	for _, b := range r.Batches {
		p.counts.Batches++
		p.counts.Mounts += b.InitialMounts
		p.schedule = append(p.schedule, schedule{
			selection: source{configName(b.Config), b.Suite, b.Profile},
			batch:     runner.BatchPlan{InitialMounts: b.InitialMounts, SelectedTasks: len(b.Tasks)},
			route:     b.Route, controller: b.Controller, jobs: b.Jobs, groupJobs: b.GroupJobs, retries: r.Retries,
			timeout: b.Timeout, seed: b.Seed, fault: b.Fault, control: b.Control, fixture: b.DiskFixture,
		})
		for _, v := range b.Tasks {
			if v.Case == "" || v.ScenarioID == "" ||
				(v.Disposition != "required" && v.Disposition != "observation" && v.Disposition != "unsupported") {
				return fmt.Errorf("incomplete regression task")
			}
			t := task{
				id: v.Case, scenario: v.ScenarioID, disposition: v.Disposition, route: b.Route, group: v.Group,
				contract: v.Contract, definition: v.Definition, sources: []source{{configName(b.Config), b.Suite, v.Profile}},
			}
			if v.RequiresIsolation {
				t.concurrency = "isolated"
			}
			p.tasks = append(p.tasks, t)
		}
	}
	if len(p.tasks) != r.Tasks || r.Tasks == 0 {
		return fmt.Errorf("incomplete regression plan")
	}
	return nil
}

func offlinePlan(ctx context.Context, path, env string, version int) (plan, []string, error) {
	var p plan
	environments := []string{env}
	// Always use dry-run, including v2 selections. No execution, probes or leases.
	opts := runner.Options{DryRun: true, StrictCoverage: true, RequireSuite: true}
	switch version {
	case 1:
		opts.RunFile, opts.EnvironmentPath = path, env
		r, err := runner.Plan(ctx, opts)
		if err != nil {
			return p, nil, err
		}
		if err := p.addReport(r); err != nil {
			return p, nil, err
		}
	case 2:
		selections, _, err := config.LoadRunSequence(path)
		if err != nil {
			return p, nil, err
		}
		environments = nil
		for _, s := range selections {
			opts.ConfigPath, opts.SuiteName, opts.EnvironmentPath = s.Config, s.Suite, s.Environment
			opts.SequenceCases, opts.SequenceProfile, opts.Timeout = s.Cases, s.EnvironmentProfile, s.Timeout
			r, err := runner.Plan(ctx, opts)
			if err != nil {
				return p, nil, err
			}
			if err := p.addReport(r); err != nil {
				return p, nil, err
			}
			environments = append(environments, s.Environment)
		}
	case 3:
		r, err := regression.Build(ctx, path, env)
		if err != nil {
			return p, nil, err
		}
		if err := p.addRegression(r); err != nil {
			return p, nil, err
		}
	default:
		return p, nil, fmt.Errorf("unknown Run version %d", version)
	}
	p.summarize()
	return p, environments, nil
}
