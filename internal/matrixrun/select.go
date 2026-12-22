// Package matrixrun resolves a v4 Run against source suites and an optional
// offline baseline. The runner still owns all execution and environment access.
package matrixrun

import (
	"bytes"
	"fmt"
	"slices"

	"dingofs-test/internal/config"
	"go.yaml.in/yaml/v3"
)

type Pair struct {
	Case    string `json:"case"`
	Profile string `json:"profile"`
}
type pairSet map[Pair]bool

// Preserve the sparse matrix. A wildcard projects existing pairs. Only two
// explicit lists require that every requested combination actually exists.
func selectPairs(sources map[config.MatrixSource][]Pair, selections []config.MatrixSelection) (pairSet, error) {
	target := pairSet{}
	for src, pairs := range sources {
		for _, p := range pairs {
			if target[p] {
				return nil, fmt.Errorf("%s: duplicate source pair %v", src.Suite, p)
			}
			target[p] = true
		}
	}
	clear(target)
	for i, r := range selections {
		rows, ok := sources[r.MatrixSource]
		if !ok {
			return nil, fmt.Errorf("selection %d: unknown suite %q", i+1, r.Suite)
		}
		found := pairSet{}
		cases, profiles := map[string]bool{}, map[string]bool{}
		for _, p := range rows {
			if len(r.Cases.Names) > 0 && !slices.Contains(r.Cases.Names, p.Case) || len(r.Profiles.Names) > 0 && !slices.Contains(r.Profiles.Names, p.Profile) {
				continue
			}
			if target[p] {
				return nil, fmt.Errorf("selection %d: duplicate pair %v", i+1, p)
			}
			found[p], target[p] = true, true
			cases[p.Case], profiles[p.Profile] = true, true
		}
		for _, id := range r.Cases.Names {
			if !cases[id] {
				return nil, fmt.Errorf("%s: unknown case %s", r.Suite, id)
			}
			for _, profile := range r.Profiles.Names {
				if !found[Pair{id, profile}] {
					return nil, fmt.Errorf("%s: undefined pair %s / %s", r.Suite, id, profile)
				}
			}
		}
		for _, profile := range r.Profiles.Names {
			if !profiles[profile] {
				return nil, fmt.Errorf("%s: unknown profile %s", r.Suite, profile)
			}
		}
	}
	return target, nil
}

type matrixRow struct {
	Profiles []string
	Cases    any
}

// Preserve execution order, including the order of cases within each mount.
func compile(m *config.MatrixManifest, pairs []Pair) (*config.MatrixRun, error) {
	if len(pairs) == 0 {
		return nil, fmt.Errorf("%s: no remaining scenarios, retire this supplemental Run", m.Name)
	}
	var profiles, cases []string
	byProfile := map[string][]string{}
	for _, p := range pairs {
		if byProfile[p.Profile] == nil {
			profiles = append(profiles, p.Profile)
		}
		byProfile[p.Profile] = append(byProfile[p.Profile], p.Case)
		if !slices.Contains(cases, p.Case) {
			cases = append(cases, p.Case)
		}
	}
	for _, profile := range profiles {
		if row := byProfile[profile]; len(row) == len(cases) {
			cases = row
			break
		}
	}
	var rows []matrixRow
	for i, profile := range profiles {
		ids := byProfile[profile]
		if i > 0 && slices.Equal(ids, byProfile[profiles[i-1]]) {
			prev := &rows[len(rows)-1]
			prev.Profiles = append(prev.Profiles, profile)
			continue
		}
		row := matrixRow{[]string{profile}, ids}
		if slices.Equal(ids, cases) {
			row.Cases = "all"
		}
		rows = append(rows, row)
	}
	suite := struct {
		Version           int
		Name, Description string
		ProfileFiles      []string `yaml:"profile_files"`
		Topology          []string `yaml:"environment_profiles_files"`
		Cases             []string
		Matrix            []matrixRow
		Run               config.MatrixLimits
	}{4, m.Name, m.Description, m.ProfileFiles, m.EnvironmentProfiles, cases, rows, m.Run}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(suite); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return &config.MatrixRun{Manifest: m, SuiteYAML: buf.Bytes()}, nil
}
