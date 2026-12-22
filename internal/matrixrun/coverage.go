package matrixrun

import (
	"cmp"
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"dingofs-test/internal/config"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/testscope"
)

var Tiers = [...]string{"pr", "daily", "full", "release"}

// Cell counts actual planned occurrences. Target is the cache policy, which
// may be smaller than the baseline. An observation is never a required test.
type Cell struct {
	Target       bool `json:"target"`
	Baseline     int  `json:"baseline"`
	Supplement   int  `json:"supplement"`
	Observations int  `json:"observations"`
	Unsupported  int  `json:"unsupported"`
}

func (c Cell) Required() int { return c.Baseline + c.Supplement }

type Row struct {
	Case        string          `json:"case"`
	ID          string          `json:"scenario_id"`
	Module      string          `json:"module"`
	Profiles    []string        `json:"profiles"`
	Suites      []string        `json:"suites"`
	CacheSource string          `json:"cache_source,omitempty"`
	Plans       map[string]Cell `json:"plans"`
}
type Query struct {
	Case, Profile, Suite, Module string
	CacheOnly                    bool
	Gaps, Duplicates             string
}

func (q Query) matches(r *Row) bool {
	if q.CacheOnly && r.CacheSource == "" || q.Case != "" && r.Case != q.Case || q.Module != "" && r.Module != q.Module || q.Profile != "" && !slices.Contains(r.Profiles, q.Profile) {
		return false
	}
	if q.Suite != "" && q.Suite != r.CacheSource && !slices.ContainsFunc(r.Suites, func(label string) bool {
		return label == q.Suite || strings.HasSuffix(label, "#"+q.Suite)
	}) {
		return false
	}
	return true
}

func suiteLabel(file, name string) string {
	path := filepath.ToSlash(file)
	if i := strings.LastIndex(path, "configs/suites/"); i >= 0 {
		path = path[i+len("configs/suites/"):]
	}
	return strings.TrimSuffix(path, ".yaml") + "#" + name
}

type table map[string]*Row

func (t table) add(id string, p Pair, suites ...string) (*Row, error) {
	if id == "" || p.Case == "" || p.Profile == "" {
		return nil, fmt.Errorf("incomplete scenario %v", p)
	}
	r := t[id]
	if r == nil {
		_, module := testscope.Ownership(p.Case)
		r = &Row{Case: p.Case, Module: module, ID: id, Plans: map[string]Cell{}}
		for _, tier := range Tiers {
			r.Plans[tier] = Cell{}
		}
		t[id] = r
	} else if r.Case != p.Case {
		return nil, fmt.Errorf("scenario %s refers to different cases", id)
	}
	if !slices.Contains(r.Profiles, p.Profile) {
		r.Profiles = append(r.Profiles, p.Profile)
	}
	for _, s := range suites {
		if !slices.Contains(r.Suites, s) {
			r.Suites = append(r.Suites, s)
		}
	}
	return r, nil
}

// Include applicable designs even when no tier selects them. The integration
// inventory may be overridden, but keep dedicated attached inventories intact.
func (t table) designs(ctx context.Context, root, env string) error {
	files, err := config.FormalSuiteFiles(root)
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		ref := config.FormalSuiteEnvironment(file)
		inventory := filepath.Join(root, ref)
		if ref == "configs/environments/40-dingofs-DingoStore.yaml" {
			inventory = env
		}
		list, err := config.ListFile(file)
		if err != nil {
			return err
		}
		cfg, err := config.ValidateFile(file, inventory)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		ids, err := runner.OfflineScenarioIDs(&cfg)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		for name, sessions := range list.Selections {
			for _, s := range sessions {
				for _, id := range cfg.Required[s.Session] {
					if _, err := t.add(ids[s.Session][id], Pair{id, s.EnvironmentProfile}, suiteLabel(file, name)); err != nil {
						return fmt.Errorf("%s: %w", file, err)
					}
				}
			}
		}
	}
	return nil
}

func (t table) merge(tier string, c *Coverage) error {
	for _, item := range c.baselineItems {
		row, err := t.add(item.id, item.Pair, item.sources...)
		if err != nil {
			return err
		}
		cell := row.Plans[tier]
		switch item.disposition {
		case "required":
			cell.Baseline++
		case "observation":
			cell.Observations++
		case "unsupported":
			cell.Unsupported++
		default:
			return fmt.Errorf("unknown disposition %q", item.disposition)
		}
		row.Plans[tier] = cell
	}
	for _, target := range c.Targets {
		row := t[target.ID]
		if row == nil || row.CacheSource == "" || row.Case != target.Case || !slices.Contains(row.Profiles, target.Profile) {
			return fmt.Errorf("target %v missing from cache/all", target.Pair)
		}
		cell := row.Plans[tier]
		if cell.Target || target.Covered != (cell.Baseline > 0) {
			return fmt.Errorf("inconsistent coverage for %v", target.Pair)
		}
		cell.Target = true
		if !target.Covered {
			cell.Supplement++
		}
		row.Plans[tier] = cell
	}
	return nil
}

// Matrix combines the actual baseline and its supplement, keyed by scenario
// identity rather than profile names. The standalone all run is only a scope.
func Matrix(ctx context.Context, root, env string, q Query) ([]*Row, error) {
	for _, tier := range []string{q.Gaps, q.Duplicates} {
		if tier != "" && !slices.Contains(Tiers[:], tier) {
			return nil, fmt.Errorf("unknown tier %q (pr, daily, full, release)", tier)
		}
	}
	if q.Gaps != "" && q.Duplicates != "" {
		return nil, fmt.Errorf("choose either --gaps or --duplicates")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if env == "" {
		env = filepath.Join(root, "configs/environments/40-dingofs-DingoStore.yaml")
	}
	t := table{}
	if err := t.designs(ctx, root, env); err != nil {
		return nil, err
	}
	load := func(name string) (*Coverage, error) {
		o := runner.Options{RunFile: filepath.Join(root, "configs/runs/cache", name+".yaml"), EnvironmentPath: env}
		return Resolve(ctx, &o)
	}
	all, err := load("all")
	if err != nil {
		return nil, fmt.Errorf("cache/all: %w", err)
	}
	for _, s := range all.Targets {
		src := all.sourceOf[s.Pair]
		row, err := t.add(s.ID, s.Pair, suiteLabel(src.Config, src.Suite))
		if err != nil {
			return nil, err
		}
		row.CacheSource = src.Suite
	}
	for _, tier := range Tiers {
		c, err := load(tier)
		if err == nil {
			err = t.merge(tier, c)
		}
		if err != nil {
			return nil, fmt.Errorf("cache/%s: %w", tier, err)
		}
	}
	matched := false
	rows := []*Row{}
	for _, r := range t {
		if !q.matches(r) {
			continue
		}
		matched = true
		if q.Gaps != "" && r.Plans[q.Gaps].Required() > 0 || q.Duplicates != "" && r.Plans[q.Duplicates].Required() < 2 {
			continue
		}
		slices.Sort(r.Suites)
		slices.Sort(r.Profiles)
		rows = append(rows, r)
	}
	if !matched {
		return nil, fmt.Errorf("no declared scenario matches these filters; check case, module, suite, profile and scope")
	}
	slices.SortFunc(rows, func(a, b *Row) int {
		return cmp.Or(cmp.Compare(a.Case, b.Case), cmp.Compare(a.Profiles[0], b.Profiles[0]), cmp.Compare(a.ID, b.ID))
	})
	return rows, nil
}
