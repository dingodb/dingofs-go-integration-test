package suiteindex

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/matrixrun"
	"dingofs-test/internal/runner"
)

type MatrixScope struct {
	Baseline string `json:"baseline,omitempty"`
	Targets  int    `json:"targets"`
	Covered  int    `json:"covered"`
}

func matrixEntry(ctx context.Context, root, file string) (Run, []task, error) {
	const env = "configs/environments/40-dingofs.yaml"
	var r Run
	o := runner.Options{RunFile: file, EnvironmentPath: filepath.Join(root, env)}
	c, err := matrixrun.Resolve(ctx, &o)
	if err != nil {
		return r, nil, err
	}
	cfg, err := o.MatrixRun.Load(file, o.EnvironmentPath)
	if err != nil {
		return r, nil, err
	}
	relative := func(path string) string {
		return filepath.ToSlash(strings.TrimPrefix(path, root+string(filepath.Separator)))
	}
	r.File = relative(file)
	r.Name = strings.TrimSuffix(strings.TrimPrefix(r.File, "configs/runs/"), ".yaml")
	r.Version = o.MatrixRun.Manifest.Version
	r.Environments = []string{env}
	r.Matrix = &MatrixScope{Targets: len(c.Targets), Covered: c.Covered}
	if c.Baseline != "none" {
		r.Matrix.Baseline = relative(c.Baseline)
	}
	for _, src := range c.SelectedSources {
		s := Suite{Config: relative(src.Config), Name: src.Suite}
		r.Suites = append(r.Suites, s.Label())
	}
	d := c.Summary
	r.Counts = Counts{Cases: d.SelectedCases, Scenarios: d.UniqueScenarios, Tasks: d.SelectedTasks, Batches: d.Batches, Mounts: d.EstimatedInitialMounts, Excluded: &d.InapplicableTasks}
	for _, g := range cfg.Groups {
		for _, id := range g.Cases {
			test, ok := cases.Lookup(id)
			if !ok {
				return r, nil, fmt.Errorf("unknown matrix case %s", id)
			}
			needs, _ := requirements(g, "", test)
			r.add(needs)
		}
	}
	var tasks []task
	for _, item := range c.Targets {
		if item.Covered {
			continue
		}
		src := c.SourceFor(item.Pair)
		tasks = append(tasks, task{id: item.Case, scenario: item.ID, sources: []source{{relative(src.Config), src.Suite, item.Profile}}})
	}
	return r, tasks, nil
}
