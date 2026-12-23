package matrixrun

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"dingofs-test/internal/config"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runadapt"
	"dingofs-test/internal/runner"
)

// ResolveForInventory preserves strict matrix validation. A missing resource
// may narrow the reviewed pairs only after the complete reference resolves.
func ResolveForInventory(ctx context.Context, o *runner.Options) (*Coverage, error) {
	c, err := Resolve(ctx, o)
	if !errors.As(err, &config.ResourceGap{}) || o.StrictCoverage || o.FailedFrom != "" || o.ServerInventory != "" {
		return c, err
	}
	root := filepath.Dir(filepath.Dir(filepath.Clean(o.RunFile)))
	if filepath.Base(root) != "runs" || filepath.Base(filepath.Dir(root)) != "configs" {
		return nil, err
	}
	ref := filepath.Join(filepath.Dir(root), "environments", "40-dingofs.yaml")
	base := runner.Options{RunFile: o.RunFile, EnvironmentPath: ref}
	original, e := Resolve(ctx, &base)
	if e != nil {
		return nil, fmt.Errorf("matrix reference: %w", e)
	}
	m := base.MatrixRun.Manifest
	// Never carry reference inventory decisions or a release exception over
	// to another deployment. Resolve its actual baseline before subtraction.
	b, e := readBaseline(ctx, m.Baseline, o.EnvironmentPath)
	if errors.As(e, &config.ResourceGap{}) && filepath.Base(m.Baseline) != "release.yaml" {
		p, buildErr := runadapt.Build(ctx, m.Baseline, o.EnvironmentPath, ref)
		if buildErr != nil {
			return nil, buildErr
		}
		defer p.Close()
		if p.RunFile == "" {
			return nil, fmt.Errorf("no applicable baseline for %s", m.Baseline)
		}
		b, e = readBaseline(ctx, p.RunFile, o.EnvironmentPath)
	}
	if e != nil {
		return nil, fmt.Errorf("baseline %s: %w", m.Baseline, e)
	}
	if m.Baseline != "none" {
		raw, e := os.ReadFile(m.Baseline)
		if e != nil {
			return nil, e
		}
		src := report.NewSource(m.Baseline, raw)
		pinned := m.Inputs[len(m.Inputs)-1]
		if src.SHA256 != pinned.SHA256 {
			return nil, fmt.Errorf("baseline changed during projection")
		}
	}
	result := &Coverage{Baseline: m.Baseline, baselineItems: b.items, sourceOf: original.sourceOf}
	var order []Pair
	ids := map[Pair]string{}
	selected := pairSet{}
	type key struct {
		src     config.MatrixSource
		profile string
	}
	checked := map[key]error{}
	for _, t := range original.Targets {
		src := original.SourceFor(t.Pair)
		k := key{src, t.Profile}
		problem, ok := checked[k]
		if !ok {
			_, problem = config.LoadScopedSelection(src.Config, "", src.Suite, o.EnvironmentPath, func(p string, _ map[string]string, _ []string) bool { return p == t.Profile })
			checked[k] = problem
		}
		if problem != nil {
			if !errors.As(problem, &config.ResourceGap{}) {
				return nil, problem
			}
			result.Gaps = append(result.Gaps, runadapt.Gap{Task: runadapt.Task{Case: t.Case, Profile: t.Profile, ScenarioID: t.ID, Config: src.Config, Suite: src.Suite}, Reason: problem.Error()})
			continue
		}
		ids[t.Pair] = t.ID
		selected[t.Pair] = true
		order = append(order, t.Pair)
	}
	extra, e := result.subtract(order, selected, ids, b)
	if e != nil {
		return nil, e
	}
	if len(extra) == 0 {
		return result, fmt.Errorf("no executable supplement: %d target, %d already scheduled, %d unsupported", len(original.Targets), result.Covered, len(result.Gaps))
	}
	compiled, e := compile(m, extra)
	if e != nil {
		return nil, e
	}
	plan, e := runner.Plan(ctx, runner.Options{RunFile: o.RunFile, MatrixRun: compiled, EnvironmentPath: o.EnvironmentPath, StrictCoverage: true, DryRun: true, FsyncExecution: o.FsyncExecution})
	if e != nil {
		return nil, e
	}
	if _, e = verify(plan, extra, ids); e != nil {
		return nil, e
	}
	used := map[config.MatrixSource]bool{}
	for _, pair := range extra {
		used[result.SourceFor(pair)] = true
	}
	for _, src := range m.Sources {
		if used[src] {
			result.SelectedSources = append(result.SelectedSources, src)
		}
	}
	result.Summary = plan.DryRun
	o.MatrixRun = compiled
	o.ExpectedDigest = plan.SelectionDigest
	return result, nil
}
