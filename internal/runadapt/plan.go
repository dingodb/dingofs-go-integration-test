// Package runadapt compares an immutable reference selection with a concrete
// integration inventory. Only typed inventory gaps may narrow a plan.
package runadapt

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"dingofs-test/internal/config"
	"dingofs-test/internal/regression"
	"dingofs-test/internal/runner"
)

type Task struct {
	Case        string `json:"case"`
	Profile     string `json:"profile"`
	Suite       string `json:"suite"`
	Config      string `json:"config"`
	Route       string `json:"route"`
	ScenarioID  string `json:"scenario_id"`
	Unsupported string `json:"unsupported,omitempty"`
}
type Gap struct {
	Task
	Reason string `json:"reason"`
}
type Plan struct {
	Target      int      `json:"target"`
	Selected    int      `json:"selected"`
	Unsupported int      `json:"unsupported"`
	TargetCases []string `json:"target_cases"`
	TargetTasks []Task   `json:"target_tasks"`
	Tasks       []Task   `json:"tasks"`
	Gaps        []Gap    `json:"gaps"`
	RunFile     string   `json:"run_file"`
	temp        string
}

func (p *Plan) Close() error {
	if p == nil || p.temp == "" {
		return nil
	}
	return os.Remove(p.temp)
}

func runRoot(file string) (string, error) {
	f, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	for d := filepath.Dir(f); d != filepath.Dir(d); d = filepath.Dir(d) {
		if filepath.Base(d) == "runs" && filepath.Base(filepath.Dir(d)) == "configs" {
			return d, nil
		}
	}
	return "", fmt.Errorf("no configs/runs root for %s", file)
}

func TargetTasks(ctx context.Context, run, reference string) ([]Task, error) {
	if reference == "" {
		root, err := runRoot(run)
		if err != nil {
			return nil, err
		}
		reference = filepath.Join(filepath.Dir(root), "environments", "40-dingofs.yaml")
	}
	var tasks []Task
	switch config.RunFileVersion(run) {
	case 3:
		p, err := regression.Build(ctx, run, reference)
		if err != nil {
			return nil, err
		}
		for _, b := range p.Batches {
			for _, t := range b.Tasks {
				tasks = append(tasks, Task{t.Case, t.Profile, b.Suite, b.Config, b.Route, t.ScenarioID, t.Unsupported})
			}
		}
	case 1:
		p, err := runner.Plan(ctx, runner.Options{RunFile: run, EnvironmentPath: reference, DryRun: true, StrictCoverage: true})
		if err != nil {
			return nil, err
		}
		for _, t := range p.Items {
			if t.Applicability == "SKIP" {
				continue
			}
			if len(t.SelectionSources) == 0 || t.ScenarioID == "" {
				return nil, fmt.Errorf("unresolved task %s", t.CaseID)
			}
			src := t.SelectionSources[0]
			path, err := filepath.Abs(src.Source.Path)
			if err != nil {
				return nil, err
			}
			tasks = append(tasks, Task{t.CaseID, src.EnvironmentProfile, src.Suite, path, "main", t.ScenarioID, ""})
		}
	default:
		return nil, fmt.Errorf("adaptation requires v1 or v3 Run")
	}
	return tasks, nil
}

func caseIDs(tasks []Task) []string {
	var ids []string
	for _, t := range tasks {
		if !slices.Contains(ids, t.Case) {
			ids = append(ids, t.Case)
		}
	}
	return ids
}
func TargetCases(ctx context.Context, run, reference string) ([]string, error) {
	tasks, err := TargetTasks(ctx, run, reference)
	return caseIDs(tasks), err
}
