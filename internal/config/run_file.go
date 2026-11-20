package config

import (
	"crypto/sha256"
	"dingofs-test/internal/environment"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"time"
)

// Run files select existing suites; they do not copy or redefine Groups.
type runFileDocument struct {
	Version    int `yaml:"version"`
	Selections []struct {
		Config string `yaml:"config"`
		Group  string `yaml:"group"`
		Suite  string `yaml:"suite"`
	} `yaml:"selections"`
	Run struct {
		Output    string `yaml:"output"`
		Timeout   string `yaml:"timeout"`
		Seed      uint64 `yaml:"seed"`
		GroupJobs int    `yaml:"group_jobs"`
	} `yaml:"run"`
}

// LoadRunFile resolves all selections against one explicit environment before
// the runner acquires its single environment lease. Paths are manifest-relative.
func LoadRunFile(path, env string) (environment.Config, error) {
	var out environment.Config
	if env == "" {
		return out, fmt.Errorf("run file requires an explicit environment")
	}
	f, err := os.Open(path)
	if err != nil {
		return out, err
	}
	defer f.Close()
	var d runFileDocument
	raw, err := decodeDocument(f, &d)
	if err != nil {
		return out, err
	}
	if d.Version != 1 || len(d.Selections) == 0 || d.Run.Output == "" {
		return out, fmt.Errorf("run file requires version 1, selections and run.output")
	}
	timeout, err := time.ParseDuration(d.Run.Timeout)
	if err != nil || timeout <= 0 {
		return out, fmt.Errorf("run file requires a positive run.timeout")
	}
	if d.Run.GroupJobs == 0 {
		d.Run.GroupJobs = 1
	}
	if d.Run.GroupJobs < 1 || d.Run.GroupJobs > 4 {
		return out, fmt.Errorf("group_jobs must be within [1, 4]")
	}
	if d.Run.Seed == 0 {
		d.Run.Seed = 1
	}
	seen := map[string]bool{}
	for i, selection := range d.Selections {
		if selection.Config == "" || (selection.Group == "") == (selection.Suite == "") {
			return out, fmt.Errorf("selection %d requires config and exactly one group or suite", i+1)
		}
		p := selection.Config
		if !filepath.IsAbs(p) {
			p = filepath.Join(filepath.Dir(path), p)
		}
		p, err = filepath.Abs(p)
		if err == nil {
			p, err = filepath.EvalSymlinks(p)
		}
		if err != nil {
			return out, err
		}
		cfg, err := LoadSelectionEnvironmentFile(p, selection.Group, selection.Suite, env)
		if err != nil {
			return out, fmt.Errorf("selection %d: %w", i+1, err)
		}
		if i == 0 {
			out = cfg
			out.Groups = nil
			out.Required = map[string][]string{}
			out.GroupCandidates = map[string][]environment.GroupSpec{}
			out.GroupSources = map[string]environment.GroupSource{}
			out.ProfileSources = nil
			out.ReservedClientPorts = nil
		} else if !reflect.DeepEqual(out.EnvironmentSource, cfg.EnvironmentSource) || !reflect.DeepEqual(out.Preparation, cfg.Preparation) || !reflect.DeepEqual(out.CacheGroups, cfg.CacheGroups) || !reflect.DeepEqual(out.CachePools, cfg.CachePools) || out.Jobs != cfg.Jobs {
			return out, fmt.Errorf("selection %d has incompatible environment, cache inventory, preparation or jobs", i+1)
		}
		out.ReservedClientPorts = append(out.ReservedClientPorts, cfg.ReservedClientPorts...)
		out.ProfileSources = append(out.ProfileSources, cfg.ProfileSources...)
		for _, g := range cfg.Groups {
			key := p + "#" + g.ID
			if seen[key] {
				return out, fmt.Errorf("duplicate group selection %s", key)
			}
			seen[key] = true
			original := g.ID
			// Hash the canonical source path, not the selection index: adding a
			// selection does not rename existing groups.
			id := fmt.Sprintf("%x-%s", sha256.Sum256([]byte(p)), original)
			out.GroupSources[id] = environment.GroupSource{Source: cfg.SuiteSource, Group: original}
			g.ID = id
			out.Groups = append(out.Groups, g)
			out.Required[id] = cfg.Required[original]
			for _, candidate := range cfg.GroupCandidates[original] {
				candidate.ID = id
				out.GroupCandidates[id] = append(out.GroupCandidates[id], candidate)
			}
		}
	}
	out.SuiteSource = environment.ProfileSource{Path: path, SHA256: fmt.Sprintf("%x", sha256.Sum256(raw))}
	out.SuiteName, out.GroupName = "run-file", ""
	out.OutputDir, out.Timeout, out.Seed, out.GroupJobs = d.Run.Output, timeout, d.Run.Seed, d.Run.GroupJobs
	return out, nil
}
