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

// Optional runs select existing pairs independently of the formal plans.
func LoadMatrixRuns(ctx context.Context, root string) ([]Run, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	files, err := filepath.Glob(filepath.Join(root, "configs/runs/cache/[^.]*.yaml"))
	if err != nil {
		return nil, err
	}
	var runs []Run
	for _, file := range files {
		r, err := matrixEntry(ctx, root, file)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		runs = append(runs, r)
	}
	return runs, nil
}

func matrixEntry(ctx context.Context, root, file string) (Run, error) {
	const env = "configs/environments/40-dingofs-DingoStore.yaml"
	var r Run
	o := runner.Options{RunFile: file, EnvironmentPath: filepath.Join(root, env)}
	c, err := matrixrun.Resolve(ctx, &o)
	if err != nil {
		return r, err
	}
	cfg, err := o.MatrixRun.Load(file, o.EnvironmentPath)
	if err != nil {
		return r, err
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
				return r, fmt.Errorf("unknown matrix case %s", id)
			}
			needs, _ := requirements(g, "", test)
			r.add(needs)
		}
	}
	return r, nil
}
