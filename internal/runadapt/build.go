package runadapt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"dingofs-test/internal/config"
	"go.yaml.in/yaml/v3"
)

type selection struct {
	CTOMode  string `yaml:"cto_mode,omitempty"`
	Config   string
	Suite    string   `yaml:"suite,omitempty"`
	Suites   []string `yaml:"suites,omitempty"`
	Route    string   `yaml:"route,omitempty"`
	Profiles []string `yaml:"profiles,omitempty"`
	Cases    []string `yaml:"cases,omitempty"`
}
type routeSpec struct {
	Worker      string                  `yaml:"worker,omitempty"`
	Controller  string                  `yaml:"controller,omitempty"`
	Environment string                  `yaml:"environment,omitempty"`
	Resources   *config.WorkerResources `yaml:"resources,omitempty"`
	Other       map[string]any          `yaml:",inline"`
}

func (r routeSpec) check(inv config.RoutingInventory, env string) error {
	if r.Environment != "" {
		return errors.New("adaptation does not support external route inventories")
	}
	host := r.Controller
	if r.Worker != "" {
		h, err := inv.WorkerHost(r.Worker)
		if err != nil {
			return err
		}
		host = h
	}
	if host == "" {
		return nil
	}
	if r.Resources == nil {
		return errors.New("missing worker resources")
	}
	_, _, _, err := config.ProjectWorker(env, host, *r.Resources)
	return err
}

type manifest struct {
	Version    int
	Selections []selection
	Routes     map[string]routeSpec `yaml:"routes,omitempty"`
	Other      map[string]any       `yaml:",inline"`
}

type coordinate struct{ file, suite, route, profile string }

// Build validates the complete reference before projecting any selections.
// The returned RunFile must be retained for execution/retry. Call Close
// after preview only. A completely unavailable plan has no runnable file.
func Build(ctx context.Context, run, env, reference string) (*Plan, error) {
	if env == "" {
		return nil, errors.New("adaptation requires an environment")
	}
	path, err := filepath.Abs(run)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc manifest
	if err = yaml.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	target, err := TargetTasks(ctx, path, reference)
	if err != nil {
		return nil, fmt.Errorf("reference plan: %w", err)
	}
	p := &Plan{TargetTasks: target, Target: len(target), TargetCases: caseIDs(target), RunFile: run}
	actual, err := TargetTasks(ctx, path, env)
	reasons := map[coordinate]string{}
	if err != nil {
		if _, release := doc.Other["release"]; release {
			return nil, err
		}
		if !errors.As(err, &config.ResourceGap{}) {
			return nil, err
		}
		root, e := runRoot(path)
		if e != nil {
			return nil, e
		}
		sub := filepath.Join(root, ".adapted")
		if e = doc.project(ctx, path, sub, env, reasons); e != nil {
			return nil, e
		}
		if len(reasons) == 0 {
			return nil, err
		}
		p.RunFile = ""
		if len(doc.Selections) > 0 {
			file, e := doc.save(sub)
			if e != nil {
				return nil, e
			}
			p.RunFile, p.temp = file, file
			actual, e = TargetTasks(ctx, file, env)
			if e != nil {
				p.Close()
				return nil, e
			}
		}
	}
	// Compare the ordered subsequence, including repeated selections. Only
	// a typed resource gap for that exact coordinate can remove a task.
	selected := 0
	for _, t := range target {
		if selected < len(actual) && actual[selected] == t {
			selected++
			if t.Unsupported != "" {
				p.Unsupported++
			}
			continue
		}
		reason := reasons[coordinate{t.Config, t.Suite, t.Route, t.Profile}]
		if reason == "" {
			p.Close()
			return nil, fmt.Errorf("scenario differs from reference: %s#%s %s %s", t.Config, t.Suite, t.Profile, t.Case)
		}
		p.Gaps = append(p.Gaps, Gap{t, reason})
	}
	if selected != len(actual) {
		p.Close()
		return nil, errors.New("adaptation introduced unexpected tasks")
	}
	p.Selected, p.Tasks = selected, actual
	return p, nil
}

func (d *manifest) project(ctx context.Context, path, sub, env string, reasons map[coordinate]string) error {
	inv, err := config.ReadRoutingInventory(env)
	if err != nil {
		return err
	}
	var kept []selection
	used := map[string]bool{}
	for _, s := range d.Selections {
		if err = ctx.Err(); err != nil {
			return err
		}
		file := s.Config
		if !filepath.IsAbs(file) {
			file = filepath.Join(filepath.Dir(path), file)
		}
		s.Config, err = filepath.Rel(sub, file)
		if err != nil {
			return err
		}
		route := s.Route
		if route == "" {
			route = "main"
		}
		r := d.Routes[route]
		unavailable := r.check(inv, env)
		if unavailable != nil && !errors.As(unavailable, &config.ResourceGap{}) {
			return unavailable
		}
		suites := s.Suites
		if d.Version == 1 {
			suites = []string{s.Suite}
		}
		for _, suite := range suites {
			out := s
			if d.Version == 3 {
				out.Suites = []string{suite}
			}
			profiles := s.Profiles
			if len(profiles) == 0 {
				listing, e := config.ListFile(file)
				if e != nil {
					return e
				}
				for _, g := range listing.Selections[suite] {
					if !slices.Contains(profiles, g.EnvironmentProfile) {
						profiles = append(profiles, g.EnvironmentProfile)
					}
				}
			}
			if len(profiles) == 0 {
				return fmt.Errorf("missing profiles for %s#%s", file, suite)
			}
			var available []string
			for _, profile := range profiles {
				problem := unavailable
				if problem == nil && r.Controller == "" && r.Worker == "" {
					_, problem = config.LoadScopedSelection(file, "", suite, env, func(p string, _ map[string]string, _ []string) bool { return profile == p })
				}
				if problem == nil {
					available = append(available, profile)
					continue
				}
				if !errors.As(problem, &config.ResourceGap{}) {
					return fmt.Errorf("%s#%s %s: %w", file, suite, profile, problem)
				}
				reasons[coordinate{file, suite, route, profile}] = problem.Error()
			}
			if len(available) == 0 {
				continue
			}
			if len(available) < len(profiles) {
				out.Profiles = available
			}
			kept = append(kept, out)
			used[route] = true
		}
	}
	d.Selections = kept
	for name := range d.Routes {
		if !used[name] {
			delete(d.Routes, name)
		}
	}
	delete(d.Other, "require_all_cases")
	if rel, ok := d.Other["report_context"].(string); ok {
		d.Other["report_context"], err = filepath.Rel(sub, filepath.Join(filepath.Dir(path), rel))
	}
	return err
}

func (d manifest) save(dir string) (string, error) {
	data, err := yaml.Marshal(d)
	if err != nil {
		return "", err
	}
	if err = os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return "", err
	}
	if st, e := os.Lstat(dir); e != nil || !st.IsDir() || st.Mode().Perm()&0022 != 0 {
		return "", fmt.Errorf("unsafe adaptation directory %s", dir)
	}
	f, err := os.CreateTemp(dir, "subset-*.yaml")
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
