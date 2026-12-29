package external

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"
)

const (
	dingoStoreContract = "dingostore_external_chaos_v1"
	tikvContract       = "tikv_external_chaos_v1"
)

//go:embed applicability.yaml
var applicabilityYAML []byte

type rule struct {
	Scope, Capability, Dependency string
	Environments                  []string
	Cases                         []string
}

// The original contract is part of the historical workflow digest. Keep it
// intact, and classify the workload separately from the live target bindings.
var faultRules = sync.OnceValues(func() (map[string]rule, error) {
	return parseRules(applicabilityYAML, AllCases())
})

func parseRules(raw []byte, catalog []Case) (map[string]rule, error) {
	var groups []rule
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&groups); err != nil {
		return nil, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("expected one fault applicability document")
	}
	byID := map[string]rule{}
	seen := map[string]bool{}
	for _, g := range groups {
		if !slices.Contains([]string{"common", "dingostore", "tikv", "cluster"}, g.Scope) ||
			(g.Scope == "cluster") != (len(g.Environments) > 0) || g.Capability == "" || seen[g.Capability] || g.Dependency == "" || len(g.Cases) == 0 {
			return nil, fmt.Errorf("invalid fault capability %q", g.Capability)
		}
		seen[g.Capability] = true
		for _, id := range g.Cases {
			if _, ok := byID[id]; ok {
				return nil, fmt.Errorf("duplicate fault classification %s", id)
			}
			byID[id] = g
		}
	}
	for _, c := range catalog {
		r, ok := byID[c.ID]
		if !ok || c.EnvironmentContract == "" || (c.EnvironmentContract == tikvContract) != (r.Scope == "tikv") ||
			(c.EnvironmentContract == "env79_mds_alias_v1" && r.Scope != "cluster") ||
			(c.Reference != nil && strings.HasPrefix(c.Reference.Source, "external_chaos/metadata_dingostore/") && r.Scope != "dingostore") {
			return nil, fmt.Errorf("missing or inconsistent fault classification for %s", c.ID)
		}
	}
	if len(byID) != len(catalog) {
		return nil, fmt.Errorf("unknown case in fault classification")
	}
	return byID, nil
}

func (e environment) validateSelection() error {
	if strings.TrimSpace(e.ID) == "" || (e.Contract != dingoStoreContract && e.Contract != tikvContract) || len(e.Capabilities) == 0 {
		return fmt.Errorf("expected fault environment id, backend contract and capabilities")
	}
	rules, err := faultRules()
	if err != nil {
		return err
	}
	allowed := map[string]bool{}
	for _, r := range rules {
		if r.supports(e) {
			allowed[r.Capability] = true
		}
	}
	for i, k := range e.Capabilities {
		if !allowed[k] || slices.Contains(e.Capabilities[:i], k) {
			return fmt.Errorf("%s: unsupported or duplicate fault capability %q", e.ID, k)
		}
	}
	return nil
}

func (r rule) supports(e environment) bool {
	switch r.Scope {
	case "cluster":
		return slices.Contains(r.Environments, e.ID) && e.Contract == dingoStoreContract
	case "common":
		return true
	case "dingostore":
		return e.Contract == dingoStoreContract
	case "tikv":
		return e.Contract == tikvContract
	}
	return false
}

func (r rule) applies(e environment) bool {
	return r.supports(e) && slices.Contains(e.Capabilities, r.Capability)
}

// MatrixRow describes eligibility only. It never carries a target, execution
// state, or authorization and cannot be passed to Run or Recover as a Plan.
type MatrixRow struct {
	ID, Name, RunLevel, Scope, Capability, Dependency string
	Environment                                       string
	Applicable, HighRisk, PlanOnly                    bool
	Blocked                                           string `json:",omitempty"`
}

func (s Selection) Matrix(path string) ([]MatrixRow, error) {
	e, err := readEnvironment(path)
	if err != nil {
		return nil, err
	}
	_, items, err := s.selectCatalog(e.ID)
	if err != nil {
		return nil, err
	}
	rules, err := faultRules()
	if err != nil {
		return nil, err
	}
	rows := make([]MatrixRow, 0, len(items))
	for _, c := range items {
		r := rules[c.ID]
		row := MatrixRow{ID: c.ID, Name: c.Name, RunLevel: c.RunLevel, Scope: r.Scope, Capability: r.Capability, Dependency: r.Dependency,
			Environment: e.ID, Applicable: r.applies(e), HighRisk: c.HighRisk, PlanOnly: e.PlanOnly}
		if row.Applicable {
			if c.machineRestart() {
				row.Blocked = noReboot
			} else if c.Reference != nil && c.Reference.Mode == "validation" {
				row.Blocked = "real_execution_enabled=false"
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}
