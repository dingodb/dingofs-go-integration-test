package config

import (
	"dingofs-test/internal/report"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type RunSequenceSelection struct {
	Replaceable    bool                 `json:"-" yaml:"-"`
	ManifestSource report.ProfileSource `json:"-" yaml:"-"`
	Config         string               `yaml:"config" json:"config"`
	Environment    string               `yaml:"environment" json:"environment"`

	EnvironmentProfile string        `yaml:"environment_profile" json:"environment_profile,omitempty"`
	Cases              []string      `yaml:"cases" json:"cases,omitempty"`
	TimeoutText        string        `yaml:"timeout" json:"timeout,omitempty"`
	Timeout            time.Duration `yaml:"-" json:"-"`
	Suite              string        `yaml:"suite" json:"suite,omitempty"`
}

type runSequenceDocument struct {
	DefaultEnvironment string                 `yaml:"default_environment"`
	Environment        string                 `yaml:"environment"`
	Version            int                    `yaml:"version"`
	Selections         []RunSequenceSelection `yaml:"selections"`
}

// LoadRunSequence validates all batches before any execution starts.
func LoadRunSequence(path string) ([]RunSequenceSelection, []string, error) {
	return LoadRunSequenceFor(path, "")
}

// LoadRunSequenceFor allows an explicit inventory only for sequences that
// declare a replaceable default. Fixed and multi-environment runs stay pinned.
func LoadRunSequenceFor(path, environment string) ([]RunSequenceSelection, []string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()
	var doc runSequenceDocument
	raw, err := decodeDocument(file, &doc)
	if err != nil {
		return nil, nil, err
	}
	if doc.Version != 2 || len(doc.Selections) == 0 {
		return nil, nil, fmt.Errorf("a run file without --environment requires version 2 and selections")
	}

	if doc.DefaultEnvironment != "" {
		if doc.Environment != "" {
			return nil, nil, fmt.Errorf("environment and default_environment are mutually exclusive")
		}
		doc.Environment = doc.DefaultEnvironment
		if environment != "" {
			doc.Environment, err = filepath.Abs(environment)
			if err != nil {
				return nil, nil, err
			}
		}
	} else if environment != "" {
		return nil, nil, fmt.Errorf("cannot override a fixed environment in a version 2 run")
	}
	manifest := report.NewSource(path, raw)
	var cases []string
	seen := map[string]bool{}
	for i := range doc.Selections {
		selection := &doc.Selections[i]
		selection.ManifestSource = manifest
		selection.Replaceable = doc.DefaultEnvironment != ""
		if doc.Environment != "" {
			if selection.Environment != "" {
				return nil, nil, fmt.Errorf("selection %d cannot override shared environment", i+1)
			}
			selection.Environment = doc.Environment
		}
		if selection.Config == "" || selection.Environment == "" || selection.Suite == "" {
			return nil, nil, fmt.Errorf("selection %d requires config, environment and a suite", i+1)
		}
		for _, name := range []*string{&selection.Config, &selection.Environment} {
			if !filepath.IsAbs(*name) {
				*name = filepath.Join(filepath.Dir(path), *name)
			}
		}
		selection.Environment = ResolveInventoryPath(selection.Environment)
		var match BatchFilter
		if selection.EnvironmentProfile != "" {
			match = func(profile string, _ map[string]string, _ []string) bool {
				return profile == selection.EnvironmentProfile
			}
		}
		cfg, err := LoadScopedEnvironment(selection.Config, "", selection.Suite, selection.Environment, match, nil)
		if err != nil {
			return nil, nil, fmt.Errorf("selection %d: %w", i+1, err)
		}
		if selection.EnvironmentProfile != "" && len(cfg.Groups) == 0 {
			return nil, nil, fmt.Errorf("selection %d: unknown environment profile %q", i+1, selection.EnvironmentProfile)
		}
		if cfg.ConfigVersion != 4 {
			return nil, nil, fmt.Errorf("selection %d requires a version 4 suite", i+1)
		}
		if selection.TimeoutText != "" {
			selection.Timeout, err = time.ParseDuration(selection.TimeoutText)
		}
		if err != nil || selection.TimeoutText != "" && selection.Timeout <= 0 {
			return nil, nil, fmt.Errorf("selection %d: timeout must be positive", i+1)
		}
		wanted := map[string]bool{}
		if selection.Cases != nil && len(selection.Cases) == 0 {
			return nil, nil, fmt.Errorf("selection %d: cases cannot be empty", i+1)
		}
		for _, id := range selection.Cases {
			if _, ok := wanted[id]; ok {
				return nil, nil, fmt.Errorf("selection %d: duplicate case %q", i+1, id)
			}
			wanted[id] = false
		}
		for _, group := range cfg.Groups {
			for _, id := range group.Cases {
				if len(wanted) > 0 {
					if _, ok := wanted[id]; !ok {
						continue
					}
					wanted[id] = true
				}
				if !seen[id] {
					cases = append(cases, id)
					seen[id] = true
				}
			}
		}
		for _, id := range selection.Cases {
			if !wanted[id] {
				return nil, nil, fmt.Errorf("selection %d: case %q not in suite %q", i+1, id, selection.Suite)
			}
		}
	}
	return doc.Selections, cases, nil
}
