package matrixrun

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"dingofs-test/internal/config"
	"dingofs-test/internal/regression"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runadapt"
	"dingofs-test/internal/runner"
	"go.yaml.in/yaml/v3"
)

type Scenario struct {
	Pair
	ID      string `json:"scenario_id"`
	Covered bool   `json:"covered"`
}

type Coverage struct {
	Gaps          []runadapt.Gap `json:"gaps,omitempty"`
	baselineItems []baselineItem
	sourceOf      map[Pair]config.MatrixSource
	// Index only the sources and tasks remaining after baseline subtraction.
	SelectedSources []config.MatrixSource `json:"-"`
	Summary         *runner.DryRunSummary `json:"-"`
	Baseline        string                `json:"baseline"`
	Tasks           int                   `json:"baseline_tasks"`
	Mounts          int                   `json:"baseline_mounts"`
	Targets         []Scenario            `json:"targets"`
	Covered         int                   `json:"covered"`
}

// SourceFor identifies the original suite before the selected pairs are merged.
func (c *Coverage) SourceFor(pair Pair) config.MatrixSource {
	return c.sourceOf[pair]
}

type baselineItem struct {
	Pair
	id, disposition string
	sources         []string
}

type baseline struct {
	items  []baselineItem
	source report.ProfileSource
	// Presence means scheduled, true means required. Observations and
	// unsupported tasks cannot silently become required supplemental tasks.
	required      map[string]bool
	tasks, mounts int
}

func readBaseline(ctx context.Context, path, env string) (baseline, error) {
	b := baseline{required: map[string]bool{}}
	if path == "none" {
		return b, nil
	}
	switch config.RunFileVersion(path) {
	case 1:
		p, err := runner.Plan(ctx, runner.Options{RunFile: path, EnvironmentPath: env, DryRun: true, StrictCoverage: true})
		if err != nil {
			return b, err
		}
		if p.DryRun == nil || p.DryRun.UnmetRequiredSelections != 0 || len(p.Errors) > 0 {
			return b, fmt.Errorf("invalid baseline plan")
		}
		for _, item := range p.Items {
			if item.Applicability == "SKIP" {
				continue
			}
			if item.Applicability != "PENDING_PROBE" || item.ScenarioID == "" {
				return b, fmt.Errorf("invalid baseline task %s", item.CaseID)
			}
			entry := baselineItem{Pair: Pair{item.CaseID, item.EnvironmentProfile}, id: item.ScenarioID, disposition: "required"}
			if item.Observation {
				entry.disposition = "observation"
			}
			for _, src := range item.SelectionSources {
				entry.sources = append(entry.sources, suiteLabel(src.Source.Path, src.Suite))
			}
			b.items = append(b.items, entry)
			b.required[item.ScenarioID] = b.required[item.ScenarioID] || !item.Observation
			b.tasks++
		}
		if b.tasks != p.DryRun.SelectedTasks {
			return b, fmt.Errorf("inconsistent baseline task count")
		}
		b.mounts = p.DryRun.EstimatedInitialMounts
		b.source = p.Sources[0]
	case 3:
		p, err := regression.Build(ctx, path, env)
		if err != nil {
			return b, err
		}
		raw, err := os.ReadFile(p.RunFile)
		if err != nil {
			return b, err
		}
		b.source = report.NewSource(p.RunFile, raw)
		if b.source.SHA256 != p.Hashes[p.RunFile] {
			return b, fmt.Errorf("baseline changed during planning")
		}
		b.tasks = p.Tasks
		for _, batch := range p.Batches {
			b.mounts += batch.InitialMounts
			for _, task := range batch.Tasks {
				if task.ScenarioID == "" {
					return b, fmt.Errorf("missing baseline scenario ID")
				}
				b.items = append(b.items, baselineItem{Pair{task.Case, task.Profile}, task.ScenarioID, task.Disposition, []string{suiteLabel(batch.Config, batch.Suite)}})
				b.required[task.ScenarioID] = b.required[task.ScenarioID] || task.Disposition == "required"
			}
		}
	default:
		return b, fmt.Errorf("baseline must be none or a readable version 1 or 3 Run")
	}
	return b, nil
}

func scenarios(p runner.PlanReport) ([]Pair, map[Pair]string, error) {
	if p.DryRun == nil || len(p.Errors) > 0 || p.DryRun.UnmetRequiredSelections != 0 || p.DryRun.InapplicableTasks != 0 || len(p.Items) == 0 || len(p.Items) != p.DryRun.SelectedTasks {
		return nil, nil, fmt.Errorf("matrix requires a nonempty fully applicable plan")
	}
	var order []Pair
	ids := map[Pair]string{}
	seen := map[string]bool{}
	for _, item := range p.Items {
		pair := Pair{item.CaseID, item.EnvironmentProfile}
		if item.Applicability != "PENDING_PROBE" || item.Observation || item.ScenarioID == "" || ids[pair] != "" || seen[item.ScenarioID] {
			return nil, nil, fmt.Errorf("invalid or duplicate matrix scenario %v", pair)
		}
		order = append(order, pair)
		ids[pair] = item.ScenarioID
		seen[item.ScenarioID] = true
	}
	return order, ids, nil
}

func verify(p runner.PlanReport, pairs []Pair, reference map[Pair]string) (map[Pair]string, error) {
	_, ids, err := scenarios(p)
	if err != nil {
		return nil, err
	}
	if len(ids) != len(pairs) {
		return nil, fmt.Errorf("compiled matrix changed the number of selected scenarios")
	}
	for _, pair := range pairs {
		if ids[pair] == "" || reference[pair] != "" && ids[pair] != reference[pair] {
			return nil, fmt.Errorf("compiled matrix changed scenario ID for %v", pair)
		}
	}
	return ids, nil
}

func (c *Coverage) subtract(order []Pair, target pairSet, ref map[Pair]string, b baseline) ([]Pair, error) {
	var extra []Pair
	c.Tasks, c.Mounts = b.tasks, b.mounts
	for _, p := range order {
		if !target[p] {
			continue
		}
		id := ref[p]
		covered, exists := b.required[id]
		if exists && !covered {
			return nil, fmt.Errorf("%v: baseline only lists observation or unsupported task", p)
		}
		c.Targets = append(c.Targets, Scenario{p, id, covered})
		if covered {
			c.Covered++
		} else {
			extra = append(extra, p)
		}
	}
	return extra, nil
}

// Resolve always uses fresh offline options, never forwarding permission,
// upgrade, replay, or probe flags to sources or the baseline.
func Resolve(ctx context.Context, o *runner.Options) (*Coverage, error) {
	if o.EnvironmentPath == "" {
		return nil, fmt.Errorf("version 4 Run requires --environment")
	}
	m, err := config.ReadMatrixManifest(o.RunFile)
	if err != nil {
		return nil, err
	}
	sources := map[config.MatrixSource][]Pair{}
	original := map[Pair]string{}
	var order []Pair
	for _, src := range m.Sources {
		p, err := runner.Plan(ctx, runner.Options{ConfigPath: src.Config, SuiteName: src.Suite, EnvironmentPath: o.EnvironmentPath, RequireSuite: true, StrictCoverage: true, DryRun: true})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", src.Suite, err)
		}
		pairs, ids, err := scenarios(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", src.Suite, err)
		}
		if err := addImports(m, src, p.Sources[0]); err != nil {
			return nil, fmt.Errorf("%s: %w", src.Config, err)
		}
		m.Inputs = append(m.Inputs, p.Sources[0])
		for pair, id := range ids {
			original[pair] = id
		}
		sources[src] = pairs
		order = append(order, pairs...)
	}
	target, err := selectPairs(sources, m.Selections)
	if err != nil {
		return nil, err
	}
	preview := func(pairs []Pair, reference map[Pair]string) (*config.MatrixRun, runner.PlanReport, map[Pair]string, error) {
		compiled, err := compile(m, pairs)
		if err != nil {
			return nil, runner.PlanReport{}, nil, err
		}
		p, err := runner.Plan(ctx, runner.Options{RunFile: o.RunFile, MatrixRun: compiled, EnvironmentPath: o.EnvironmentPath, StrictCoverage: true, DryRun: true, FsyncExecution: o.FsyncExecution, ServerInventory: o.ServerInventory})
		if err != nil {
			return nil, p, nil, err
		}
		ids, err := verify(p, pairs, reference)
		return compiled, p, ids, err
	}
	compiled, p, ref, err := preview(order, original)
	if err != nil {
		return nil, fmt.Errorf("complete matrix: %w", err)
	}
	b, err := readBaseline(ctx, m.Baseline, o.EnvironmentPath)
	if err != nil {
		return nil, fmt.Errorf("baseline %s: %w", m.Baseline, err)
	}
	if b.source.Path != "" {
		m.Inputs = append(m.Inputs, b.source)
	}
	coverage := &Coverage{Baseline: m.Baseline, baselineItems: b.items, sourceOf: map[Pair]config.MatrixSource{}}
	extra, err := coverage.subtract(order, target, ref, b)
	if err != nil {
		return nil, err
	}
	if len(extra) != len(order) {
		compiled, p, _, err = preview(extra, ref)
		if err != nil {
			return nil, fmt.Errorf("supplement: %w", err)
		}
	}
	for _, src := range m.Sources {
		selected := false
		for _, pair := range sources[src] {
			coverage.sourceOf[pair] = src
			if target[pair] && !b.required[ref[pair]] {
				selected = true
			}
		}
		if selected {
			coverage.SelectedSources = append(coverage.SelectedSources, src)
		}
	}
	coverage.Summary = p.DryRun
	o.MatrixRun = compiled
	o.ExpectedDigest = p.SelectionDigest
	return coverage, nil
}

// Use the exact input parsed by the planner. A merged session needs a
// stable union of topology and client libraries. The loader checks name conflicts.
func addImports(m *config.MatrixManifest, src config.MatrixSource, input report.ProfileSource) error {
	raw, err := input.PortableYAML()
	if err != nil {
		return err
	}
	type imports struct {
		File  string   `yaml:"environment_profiles_file"`
		Files []string `yaml:"environment_profiles_files"`
	}
	var header struct {
		Profiles []string           `yaml:"profile_files"`
		Imports  imports            `yaml:",inline"`
		Suites   map[string]imports `yaml:"suites"`
	}
	if err := yaml.Unmarshal(raw, &header); err != nil {
		return err
	}
	selected := header.Imports
	if v := header.Suites[src.Suite]; v.File != "" || v.Files != nil {
		selected = v
	}
	if selected.File != "" {
		if selected.Files != nil {
			return fmt.Errorf("suite %s has conflicting topology imports", src.Suite)
		}
		selected.Files = []string{selected.File}
	}
	if len(selected.Files) == 0 {
		return fmt.Errorf("suite %s requires external topology files for a merged run", src.Suite)
	}
	relative := func(file string) (string, error) {
		if !filepath.IsAbs(file) {
			file = filepath.Join(filepath.Dir(src.Config), file)
		}
		base, err := filepath.Abs(filepath.Dir(m.Source.Path))
		if err != nil {
			return "", err
		}
		abs, err := filepath.Abs(file)
		if err != nil {
			return "", err
		}
		return filepath.Rel(base, abs)
	}
	for _, ref := range selected.Files {
		path, err := relative(ref)
		if err != nil {
			return err
		}
		if !slices.Contains(m.EnvironmentProfiles, path) {
			m.EnvironmentProfiles = append(m.EnvironmentProfiles, path)
		}
	}
	for _, file := range header.Profiles {
		path, err := relative(file)
		if err != nil {
			return err
		}
		if !slices.Contains(m.ProfileFiles, path) {
			m.ProfileFiles = append(m.ProfileFiles, path)
		}
	}
	return nil
}
