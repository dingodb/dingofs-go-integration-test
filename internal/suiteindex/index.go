package suiteindex

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/control"
	"dingofs-test/internal/environment"
	"go.yaml.in/yaml/v3"
)

type Requirements struct {
	Clients     int      `json:"max_clients_per_group"`
	Resources   []string `json:"resources,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

type Suite struct {
	Config       string `json:"config"`
	Domain       string `json:"domain"`
	Name         string `json:"suite"`
	Environment  string `json:"environment"`
	Groups       int    `json:"groups"`
	Tasks        int    `json:"tasks"`
	Observations int    `json:"observations"`
	Unsupported  int    `json:"unsupported"`
	Requirements
	Runs []string `json:"runs"`
}

func (s Suite) Label() string {
	return strings.TrimSuffix(strings.TrimPrefix(s.Config, "configs/suites/"), ".yaml") + "#" + s.Name
}

// MatchesDomain also accepts current and historical file stems.
func (s Suite) MatchesDomain(name string) bool {
	if name == "filesystem" {
		return s.Domain == name
	}
	if name == "" || name == s.Domain || path.Base(s.Config) == name+".yaml" {
		return true
	}
	for old, current := range movedSuites {
		if current == s.Config && path.Base(old) == name+".yaml" {
			return true
		}
	}
	return false
}

type Match struct {
	Config  string   `json:"config"`
	Suite   string   `json:"suite"`
	Profile string   `json:"profile"`
	Case    string   `json:"case"`
	Runs    []string `json:"runs"`
}

type Run struct {
	Name         string   `json:"run"`
	File         string   `json:"file"`
	Version      int      `json:"version"`
	Environments []string `json:"environments"`
	Counts
	Requirements
	Suites []string `json:"suites"`
}

type Index struct {
	Suites  []Suite
	Runs    []Run
	matches []Match
}

func (x Index) Find(id string) []Match {
	var out []Match
	for _, m := range x.matches {
		if m.Case == id {
			out = append(out, m)
		}
	}
	return out
}

func unique(values []string) []string {
	slices.Sort(values)
	return slices.Compact(values)
}

func (r *Requirements) add(o Requirements) {
	r.Clients = max(r.Clients, o.Clients)
	r.Resources = unique(append(r.Resources, o.Resources...))
	r.Permissions = unique(append(r.Permissions, o.Permissions...))
}

func requirements(g environment.GroupSpec, placement string, c cases.Case) (Requirements, bool) {
	r := Requirements{Clients: len(g.Clients)}
	if placement == "same-host" && r.Clients > 1 {
		r.Resources = append(r.Resources, placement)
	}
	for _, res := range g.CacheResources {
		switch res.Request.Mode {
		case "isolated":
			r.Resources = append(r.Resources, "pool="+res.Request.Pool)
		case "borrowed":
			r.Resources = append(r.Resources, "shared")
		}
	}
	for _, client := range g.Clients {
		if len(g.CacheResources) == 0 && g.Profiles[client.Profile].CacheGroup != "" {
			r.Resources = append(r.Resources, "shared")
		}
	}
	if c.Execution.ProcessFault() {
		r.Permissions = append(r.Permissions, "--allow-process-fault")
	}
	gap := false
	for _, capability := range c.Execution.Capabilities {
		switch {
		case strings.HasPrefix(capability, "control."):
			r.Resources = append(r.Resources, "dedicated-fs")
			r.Permissions = append(r.Permissions, "--allow-filesystem-control")
			gap = gap || control.CapabilityError(capability) != nil
		case capability == "cache.disk-fixture":
			r.Permissions = append(r.Permissions, "--allow-disk-fixture")
			r.Resources = append(r.Resources, "local-disk")
		case capability == "client.crash":
			r.Resources = append(r.Resources, "local-writer")
		}
	}
	for _, tag := range cases.QueryTags(c.Definition) {
		if tag == "tar" || tag == "rsync" {
			r.Resources = append(r.Resources, tag)
		}
	}
	return r, gap
}

type coordinate struct {
	source
	id string
}

type membership struct {
	suite, match int
	needs        Requirements
}

func (x *Index) addSuites(root, file string, lookup map[coordinate]membership) error {
	rel, err := filepath.Rel(root, file)
	if err != nil {
		return err
	}
	rel = filepath.ToSlash(rel)
	env := config.FormalSuiteEnvironment(file)
	list, err := config.ListFile(file)
	if err != nil {
		return err
	}
	cfg, err := config.ValidateFile(file, filepath.Join(root, env))
	if err != nil {
		return err
	}
	groups := map[string]environment.GroupSpec{}
	for _, g := range cfg.Groups {
		groups[g.ID] = g
	}
	for _, name := range slices.Sorted(maps.Keys(list.Selections)) {
		s := Suite{Config: rel, Domain: path.Base(path.Dir(rel)), Name: name, Environment: env, Runs: []string{}}
		for _, session := range list.Selections[name] {
			g, ok := groups[session.Session]
			if !ok {
				return fmt.Errorf("unknown session %s", session.Session)
			}
			// Required excludes statically inapplicable profile/case combinations.
			ids := cfg.Required[g.ID]
			if len(ids) == 0 {
				continue
			}
			s.Groups++
			for _, id := range ids {
				c, ok := cases.Lookup(id)
				if !ok {
					return fmt.Errorf("unknown case %s", id)
				}
				needs, gap := requirements(g, list.ClientPlacement, c)
				s.add(needs)
				s.Tasks++
				if gap {
					s.Unsupported++
				}
				if cases.CrashDiagnosticBoundary(id) != "" {
					s.Observations++
				}
				k := coordinate{source{rel, name, session.EnvironmentProfile}, id}
				if _, ok := lookup[k]; ok {
					return fmt.Errorf("duplicate selection %+v", k)
				}
				lookup[k] = membership{len(x.Suites), len(x.matches), needs}
				x.matches = append(x.matches, Match{rel, name, session.EnvironmentProfile, id, []string{}})
			}
		}
		x.Suites = append(x.Suites, s)
	}
	return nil
}

func (x *Index) addRun(ctx context.Context, root, file string, lookup map[coordinate]membership) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var header struct {
		Version int `yaml:"version"`
	}
	if err := yaml.Unmarshal(raw, &header); err != nil {
		return err
	}
	rel, err := filepath.Rel(root, file)
	if err != nil {
		return err
	}
	r := Run{File: filepath.ToSlash(rel), Name: strings.TrimSuffix(filepath.Base(file), ".yaml"), Version: header.Version}
	env := filepath.Join(root, "configs/environments/40-dingostore.yaml")
	if r.Name == "process-fault" {
		// The generic v1 run requires a local writer. Cluster 40 uses a v3 route.
		env = filepath.Join(root, "examples/joint-cache/environment.yaml")
	}
	p, envs, err := offlinePlan(ctx, file, env, r.Version)
	if err != nil {
		return err
	}
	for _, e := range envs {
		path, err := filepath.Rel(root, e)
		if err != nil {
			return err
		}
		r.Environments = append(r.Environments, filepath.ToSlash(path))
	}
	r.Environments = unique(r.Environments)
	r.Counts = p.counts
	for _, t := range p.tasks {
		if len(t.sources) == 0 {
			return fmt.Errorf("missing selection source for %s", t.id)
		}
		for _, src := range t.sources {
			m, ok := lookup[coordinate{src, t.id}]
			if !ok {
				return fmt.Errorf("cannot match %s#%s %s %s to formal suites", src.config, src.suite, src.profile, t.id)
			}
			s := &x.Suites[m.suite]
			match := &x.matches[m.match]
			if !slices.Contains(s.Runs, r.Name) {
				s.Runs = append(s.Runs, r.Name)
				r.Suites = append(r.Suites, s.Label())
			}
			if !slices.Contains(match.Runs, r.Name) {
				match.Runs = append(match.Runs, r.Name)
			}
			r.add(m.needs)
		}
	}
	x.Runs = append(x.Runs, r)
	return nil
}

// Load resolves the checked-in inventory without contacting a cluster.
// Join on all four fields so a profile filter, release exclusion or merged
// group cannot silently assign a case to the wrong Run.
func Load(ctx context.Context, root string) (Index, error) {
	var x Index
	root, err := filepath.Abs(root)
	if err != nil {
		return x, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return x, err
	}
	files, err := config.FormalSuiteFiles(root)
	if err != nil {
		return x, err
	}
	if len(files) == 0 {
		return x, fmt.Errorf("no formal suites under %s (specify --root)", root)
	}
	lookup := map[coordinate]membership{}
	for _, file := range files {
		if err := x.addSuites(root, file, lookup); err != nil {
			return x, fmt.Errorf("%s: %w", file, err)
		}
	}
	runs, err := filepath.Glob(filepath.Join(root, "configs/runs/[^.]*.yaml"))
	if err != nil {
		return x, err
	}
	if len(runs) == 0 {
		return x, fmt.Errorf("no run files under %s", root)
	}
	for _, file := range runs {
		if err := x.addRun(ctx, root, file, lookup); err != nil {
			return x, fmt.Errorf("%s: %w", file, err)
		}
	}
	return x, nil
}
