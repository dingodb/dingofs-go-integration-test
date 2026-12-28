package config

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"go.yaml.in/yaml/v3"
)

// RunFileVersion only dispatches to a reader. That reader validates the entire document.
func RunFileVersion(path string) int {
	if path == "" {
		return 0
	}
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	var header struct{ Version int }
	if yaml.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&header) != nil {
		return 0
	}
	return header.Version
}

type MatrixSource struct {
	Config string `yaml:"config"`
	Suite  string `yaml:"suite"`
}

type MatrixSelection struct {
	MatrixSource `yaml:",inline"`
	Profiles     MatrixNames `yaml:"profiles"`
	Cases        MatrixNames `yaml:"cases"`
}

// Omitted filters and the explicit wildcard "all" both select all applicable names.
type MatrixNames struct {
	Names []string
}

func (s *MatrixNames) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode && node.Value == "all" {
		return nil
	}
	if node.Kind != yaml.SequenceNode || len(node.Content) == 0 {
		return fmt.Errorf("line %d: expected all or a non-empty list", node.Line)
	}
	seen := map[string]bool{}
	for _, n := range node.Content {
		if n.ShortTag() != "!!str" || strings.TrimSpace(n.Value) == "" || seen[n.Value] {
			return fmt.Errorf("line %d: empty, invalid or duplicate name %q", n.Line, n.Value)
		}
		s.Names = append(s.Names, n.Value)
		seen[n.Value] = true
	}
	return nil
}

type MatrixLimits struct {
	Timeout        string `yaml:"timeout"`
	Seed           uint64 `yaml:"seed"`
	ParallelGroups bool   `yaml:"parallel_groups,omitempty"`
	Jobs           int    `yaml:"jobs,omitempty"`
	GroupJobs      int    `yaml:"group_jobs,omitempty"`
}

type MatrixManifest struct {
	Version             int                    `yaml:"version"`
	Name                string                 `yaml:"name"`
	Description         string                 `yaml:"description"`
	Baseline            string                 `yaml:"baseline"`
	SelectionsFrom      string                 `yaml:"selections_from"`
	Selections          []MatrixSelection      `yaml:"selections"`
	Run                 MatrixLimits           `yaml:"run"`
	Sources             []MatrixSource         `yaml:"-"`
	ProfileFiles        []string               `yaml:"-"`
	EnvironmentProfiles []string               `yaml:"-"`
	Source              report.ProfileSource   `yaml:"-"`
	Inputs              []report.ProfileSource `yaml:"-"`
}

func matrixPath(parent, child string) string {
	if filepath.IsAbs(child) {
		return child
	}
	return filepath.Join(filepath.Dir(parent), child)
}

func readMatrixFile(path string, doc any) (report.ProfileSource, error) {
	f, err := os.Open(path)
	if err != nil {
		return report.ProfileSource{}, err
	}
	defer f.Close()
	raw, err := decodeDocument(f, doc)
	if err != nil {
		return report.ProfileSource{}, fmt.Errorf("%s: %w", path, err)
	}
	return report.NewSource(path, raw), nil
}

func ReadMatrixManifest(path string) (*MatrixManifest, error) {
	var m MatrixManifest
	manifestPath := path
	source, err := readMatrixFile(path, &m)
	if err != nil {
		return nil, err
	}
	if m.SelectionsFrom != "" {
		if m.Selections != nil {
			return nil, fmt.Errorf("selections_from cannot be combined with selections")
		}
		// Import only complete, unfiltered targets. Never inherit scheduling,
		// permissions or another baseline. Limit imports to one level.
		pathFrom := matrixPath(path, m.SelectionsFrom)
		var input report.ProfileSource
		switch RunFileVersion(pathFrom) {
		case 1:
			var src runFileDocument
			input, err = readMatrixFile(pathFrom, &src)
			if err != nil {
				return nil, err
			}
			if src.Version != 1 || src.Run.Schedule != "" {
				return nil, fmt.Errorf("selections_from requires an unscheduled v1 Run")
			}
			for _, sel := range src.Selections {
				if sel.Cases != nil || sel.Profiles != nil || sel.Suite == "" {
					return nil, fmt.Errorf("selections_from requires complete v1 suites")
				}
				m.Selections = append(m.Selections, MatrixSelection{MatrixSource: MatrixSource{Config: sel.Config, Suite: sel.Suite}})
			}
		case 4:
			var src MatrixManifest
			input, err = readMatrixFile(pathFrom, &src)
			if err != nil {
				return nil, err
			}
			if src.Version != 4 || src.Baseline != "none" || src.SelectionsFrom != "" {
				return nil, fmt.Errorf("selections_from requires a standalone v4 target without nested imports")
			}
			m.Selections = src.Selections
		default:
			return nil, fmt.Errorf("selections_from requires a v1 or standalone v4 Run: %s", pathFrom)
		}
		m.Inputs = append(m.Inputs, input)
		path = pathFrom
	}
	if m.Version != 4 || m.Name == "" || m.Baseline == "" || len(m.Selections) == 0 || m.Run.Timeout == "" || m.Run.Jobs < 0 || m.Run.GroupJobs < 0 || m.Run.Jobs > 4 || m.Run.GroupJobs > 4 {
		return nil, fmt.Errorf("matrix run requires version 4, name, baseline (or none), selections and run.timeout and valid concurrency limits")
	}
	// Matrix comparisons keep the original serial Case order.
	if m.Run.Jobs == 0 {
		m.Run.Jobs = 1
	}
	m.Source = source
	if m.Baseline != "none" {
		m.Baseline = matrixPath(manifestPath, m.Baseline)
	}
	// A Run can filter the same suite several times. Resolve it once and
	// preserve first occurrence order for scheduling and input provenance.
	seen := map[MatrixSource]bool{}
	for i := range m.Selections {
		r := &m.Selections[i]
		if strings.TrimSpace(r.Config) == "" {
			return nil, fmt.Errorf("selection %d requires config", i+1)
		}
		r.Config = matrixPath(path, r.Config)
		if r.Suite == "" {
			r.Suite, err = SoleSuite(r.Config)
			if err != nil {
				return nil, fmt.Errorf("selection %d: %w", i+1, err)
			}
		}
		if !seen[r.MatrixSource] {
			seen[r.MatrixSource] = true
			m.Sources = append(m.Sources, r.MatrixSource)
		}
	}
	return &m, nil
}

// MatrixRun holds only the resolved subset. Load it through the same v4
// suite parser as --config, with paths relative to the Run on disk.
type MatrixRun struct {
	Manifest  *MatrixManifest
	SuiteYAML []byte
}

func (r *MatrixRun) Load(path, env string) (environment.Config, error) {
	m := r.Manifest
	if path != m.Source.Path || env == "" {
		return environment.Config{}, fmt.Errorf("matrix run requires matching --run-file and --environment")
	}
	cfg, err := loadScopedReader(bytes.NewReader(r.SuiteYAML), m.Source.Path, "", m.Name, env, nil, nil, nil, false, nil)
	if err != nil {
		return cfg, err
	}
	// Archive the exact in-memory expansion alongside its source files.
	resolved := cfg.SuiteSource
	resolved.Path = "resolved-suite.yaml"
	cfg.SuiteSources = append([]report.ProfileSource{resolved}, m.Inputs...)
	cfg.SuiteSource = m.Source
	for id, src := range cfg.GroupSources {
		src.Source = m.Source
		cfg.GroupSources[id] = src
	}
	return cfg, nil
}
