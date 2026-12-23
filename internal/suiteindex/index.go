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
	Topic        string `json:"topic,omitempty"`
	Goal         string `json:"goal,omitempty"`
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
	// Preserve historical --domain filters. --topic selects the complete
	// business category including suites split across the old directories.
	if name == "" {
		return true
	}
	// Several old files may share a destination. Match the Suite as well as
	// its path so historical filters don't depend on map iteration order.
	file := path.Base(s.Config)
	switch name {
	case "client-cache", "cache":
		if strings.HasPrefix(s.Config, managedPrefix+"client/") {
			return slices.Contains([]string{"cache-read-path.yaml", "cache-refresh.yaml", "cache-layered-read.yaml"}, file)
		}
		return s.Domain == "cache" && slices.Contains([]string{"read-path.yaml", "invalidation.yaml", "layered.yaml"}, file)
	case "filesystem":
		return s.Domain == "filesystem" || s.Domain == "application" || s.Name == "continuous" || s.Name == "joint-publication"
	case "basic-operations", "semantics":
		return s.Name == "continuous" || s.Name == "tools" || s.Domain == "filesystem" && slices.Contains([]string{"file.yaml", "namespace.yaml", "attribute.yaml", "permission.yaml"}, file)
	case "consistency":
		return s.Name == "data-transitions" || s.Domain == "consistency" && (file == "namespace.yaml" || slices.Contains([]string{"multi-reader", "close-to-open", "metadata-cache", "metadata-single", "regression", "cache-consistency", "cache-smoke"}, s.Name))
	case "recovery":
		return s.Domain == "recovery" && (s.Name == "fault" || s.Name == "diagnostics" || file == "writeback.yaml" && s.Name != "recovery")
	case "cache-integration":
		return s.Name == "remote-metadata" || s.Name == "writeback-recovery" || s.Domain == "cache" && slices.Contains([]string{"fill-policy.yaml", "isolation.yaml", "eviction.yaml", "fallback.yaml"}, file)
	case "cache-member":
		return s.Domain == "cache" && file == "member.yaml"
	case "cache-capacity":
		return s.Domain == "cache" && file == "capacity.yaml"
	case "client":
		return s.MatchesDomain("cache") || s.MatchesDomain("consistency") || s.MatchesDomain("recovery") || s.Name == "cache-file-io" || s.Name == "cross-client-visibility"
	case "distributed-cache":
		return s.MatchesDomain("cache-integration") || s.MatchesDomain("cache-member") || s.MatchesDomain("cache-capacity")
	}
	if file == name+".yaml" || s.Domain == name {
		return true
	}
	for old, dest := range topicPaths {
		if s.Config == dest && (path.Base(old) == name+".yaml" || path.Base(path.Dir(old)) == name) {
			return true
		}
	}
	for old, dest := range splitPaths {
		source, suite, _ := strings.Cut(old, "#")
		if s.Config == dest && s.Name == suite && (path.Base(source) == name+".yaml" || path.Base(path.Dir(source)) == name) {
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
	Suites []string     `json:"suites"`
	Matrix *MatrixScope `json:"matrix,omitempty"`
}

type Index struct {
	Suites        []Suite
	Runs          []Run
	CacheMatrices []Run
	DevRuns       []Run
	matches       []Match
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
		if !list.Info[name].Subset {
			s.Topic = s.Domain
			s.Goal = list.Info[name].Description
			if s.Goal == "" {
				s.Goal = name
			}
		}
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
	if header.Version == 4 {
		entry, tasks, err := matrixEntry(ctx, root, file)
		if err != nil {
			return err
		}
		if strings.HasPrefix(entry.Name, "cache/") {
			x.CacheMatrices = append(x.CacheMatrices, entry)
			return nil
		}
		entry.Suites = nil // Rebuild from exact matches, excluding baseline pairs.
		return x.linkRun(entry, tasks, lookup)
	}
	rel, err := filepath.Rel(root, file)
	if err != nil {
		return err
	}
	r := Run{File: filepath.ToSlash(rel), Name: strings.TrimSuffix(strings.TrimPrefix(filepath.ToSlash(rel), "configs/runs/"), ".yaml"), Version: header.Version}
	env := filepath.Join(root, "configs/environments/40-dingofs.yaml")
	if r.Name == "fault/process-fault" {
		// The generic v1 run requires a local writer. Cluster 40 uses a v3 route.
		env = filepath.Join(root, "configs/environments/dedicated/local-fault.yaml")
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
	return x.linkRun(r, p.tasks, lookup)
}

func (x *Index) linkRun(r Run, tasks []task, lookup map[coordinate]membership) error {
	dev := strings.HasPrefix(r.Name, "selftest/")
	for _, t := range tasks {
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
			if dev {
				if !slices.Contains(r.Suites, s.Label()) {
					r.Suites = append(r.Suites, s.Label())
				}
				r.add(m.needs)
				continue
			}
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
	if dev {
		x.DevRuns = append(x.DevRuns, r)
	} else {
		x.Runs = append(x.Runs, r)
	}
	return nil
}

// Load resolves the checked-in inventory without contacting a cluster.
// Join on all four fields so a profile filter, release exclusion or merged
// group cannot silently assign a case to the wrong Run.
// LoadSuites keeps suite membership available when a run (for example the
// release matrix after adding a case) is still awaiting review.
func LoadSuites(root string) (Index, error) {
	var x Index
	err := x.loadSuites(root, make(map[coordinate]membership))
	return x, err
}

func (x *Index) loadSuites(root string, lookup map[coordinate]membership) error {
	files, err := config.FormalSuiteFiles(root)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no formal suites under %s (specify --root)", root)
	}
	for _, file := range files {
		if err := x.addSuites(root, file, lookup); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}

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
	lookup := map[coordinate]membership{}
	if err = x.loadSuites(root, lookup); err != nil {
		return x, err
	}
	dir := filepath.Join(root, "configs/runs")
	err = filepath.WalkDir(dir, func(file string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || filepath.Ext(file) != ".yaml" {
			return nil
		}
		if err := x.addRun(ctx, root, file, lookup); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		return nil
	})
	if err != nil {
		return x, err
	}
	if len(x.Runs) == 0 {
		return x, fmt.Errorf("no run files under %s", root)
	}
	// Keep the four top-level regression entry points together.
	slices.SortStableFunc(x.Runs, func(a, b Run) int {
		if strings.Contains(a.Name, "/") == strings.Contains(b.Name, "/") {
			return 0
		}
		if strings.Contains(a.Name, "/") {
			return 1
		}
		return -1
	})
	return x, nil
}
