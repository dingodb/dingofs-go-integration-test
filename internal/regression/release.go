package regression

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"dingofs-test/internal/report"
)

const (
	requiredTask   = "required"
	diagnosticTask = "observation"
	gapTask        = "unsupported"
)

type releasePolicy struct {
	Source      string   `yaml:"source"`
	Matrix      string   `yaml:"matrix_sha256"`
	Diagnostics []string `yaml:"observations"`
	Gaps        []string `yaml:"unsupported"`
}

type ReleaseScope struct {
	Source      string `json:"source"`
	Diagnostics int    `json:"observations"`
	Gaps        int    `json:"unsupported"`
	Excluded    []Task `json:"excluded"`
}

// Freeze task coordinates, resolved scenario, classification and both digests without tying
// the matrix to the absolute checkout directory or run-specific credentials.
// The plan fingerprint separately pins the actual environment and all inputs.
func (p Plan) matrixDigest() string {
	var rows [][]string
	for _, b := range p.Batches {
		path, err := filepath.Rel(filepath.Dir(p.RunFile), b.Config)
		if err != nil {
			path = b.Config
		}
		for _, t := range b.Tasks {
			rows = append(rows, []string{b.Route, filepath.ToSlash(path), b.Suite, t.Group, t.Profile, t.Case, t.Disposition, t.Definition, t.Contract, t.ScenarioID})
		}
	}
	data, _ := json.Marshal(rows)
	return digest(data)
}

func (m releasePolicy) compile(ctx context.Context, target Plan, hash string) (Plan, error) {
	if !filepath.IsLocal(m.Source) {
		return Plan{}, errors.New("release requires a relative regression source")
	}
	p, err := build(ctx, filepath.Join(filepath.Dir(target.RunFile), m.Source), target.Environment, true)
	if err != nil {
		return Plan{}, err
	}
	return m.selectRequired(p, target.RunFile, hash)
}

// CheckReleaseScope checks a saved plan against the same frozen policy as the
// controller. It never starts an execution or qualifies a release.
func (p Plan) CheckReleaseScope(policy []byte) error {
	doc, err := decodeManifest(policy, false)
	if err != nil {
		return err
	}
	if doc.Release == nil || !filepath.IsLocal(doc.Release.Source) || p.Release != nil || p.MatrixSHA256 != p.matrixDigest() {
		return errors.New("冻结清单或全量计划摘要不匹配")
	}
	p.Hashes = map[string]string{}
	_, err = doc.Release.selectRequired(p, "release.yaml", digest(policy))
	return err
}

func (m releasePolicy) selectRequired(p Plan, file, hash string) (Plan, error) {
	if p.MatrixSHA256 != m.Matrix {
		return Plan{}, fmt.Errorf("release matrix changed: review the full plan before updating matrix_sha256 (current %s)", p.MatrixSHA256)
	}
	expected := map[string]string{}
	for kind, ids := range map[string][]string{diagnosticTask: m.Diagnostics, gapTask: m.Gaps} {
		for _, id := range ids {
			if id == "" || expected[id] != "" {
				return Plan{}, fmt.Errorf("invalid or duplicate release exception %q", id)
			}
			expected[id] = kind
		}
	}
	r := &ReleaseScope{Source: p.RunFile}
	p.Release, p.RunFile, p.Hashes[file] = r, file, hash
	ids, pairs, found := map[string]bool{}, map[[2]string]bool{}, map[string]bool{}
	full := p.Batches
	p.Batches, p.Tasks, p.Unsupported = nil, 0, 0
	for _, b := range full {
		selected := 0
		for _, t := range b.Tasks {
			if t.Disposition == requiredTask {
				if expected[t.Case] != "" {
					return Plan{}, fmt.Errorf("release cannot exclude required case %s", t.Case)
				}
				ids[t.Case], pairs[[2]string{t.Case, t.Profile}] = true, true
				selected++
				continue
			}
			if expected[t.Case] != t.Disposition {
				return Plan{}, fmt.Errorf("unreviewed %s case %s", t.Disposition, t.Case)
			}
			found[t.Case] = true
			r.Excluded = append(r.Excluded, t)
			if t.Disposition == diagnosticTask {
				r.Diagnostics++
			} else {
				r.Gaps++
			}
		}
		if selected == 0 {
			continue
		}
		// Never dispatch the full original selection when it includes a task
		// outside the required set. Mixed suites need separate selections.
		if selected != len(b.Tasks) {
			return Plan{}, fmt.Errorf("release selection %s mixes required tasks and exceptions", b.Suite)
		}
		p.Batches = append(p.Batches, b)
		p.Tasks += selected
	}
	if p.Tasks == 0 || len(found) != len(expected) {
		return Plan{}, errors.New("empty release selection or stale release exceptions")
	}
	p.Unique, p.Pairs = len(ids), len(pairs)
	p.countScenarios()
	return p, nil
}

// Release qualification is deliberately narrower than a full product sign-off.
// An incomplete attempt with executed tasks needs an explicit release record.
func (s *State) checkRelease(x *Summary) {
	if s.Plan.Release == nil {
		return
	}
	if x.ExitCode == 0 && (s.Plan.Tasks == 0 || len(x.Tasks) != s.Plan.Tasks || x.Statuses[report.Pass] != s.Plan.Tasks || x.ExecutedTasks != s.Plan.Tasks) {
		x.ExitCode = 3
	}
	for _, a := range s.Attempts {
		if a.Cleanup == "ready" || ((a.Cleanup == "not-started" || a.Cleanup == "not-acquired") && !slices.ContainsFunc(a.Results, func(v Result) bool { return v.Executed })) {
			continue
		}
		if x.ExitCode != 130 {
			x.ExitCode = 2
		}
	}
}
