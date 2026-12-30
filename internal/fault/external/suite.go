package external

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Selection struct {
	WorkflowGo, RemountControl, MDSSwitch bool
	Suite, Category, RunLevel             string
	IDs                                   []string
}

type suite struct {
	Version           int
	Name, Environment string
	Cases             []string
}

// List without an inventory is the complete catalog, including other backends.
func (s Selection) List(path string) ([]Case, error) {
	if path == "" {
		_, items, err := s.Select()
		return items, err
	}
	e, err := readEnvironment(path)
	if err != nil {
		return nil, err
	}
	_, items, err := s.selectForEnvironment(e)
	return items, err
}

// Keep the complete catalog available to list and validate all suite entries
// before removing backend-specific cases from the execution plan.
func (s Selection) selectForEnvironment(e environment) (string, []Case, error) {
	name, selected, err := s.selectCatalog(e.ID)
	if err != nil {
		return "", nil, err
	}
	rules, err := faultRules()
	if err != nil {
		return "", nil, err
	}
	selected = slices.DeleteFunc(selected, func(c Case) bool {
		return !rules[c.ID].applies(e)
	})
	if len(selected) == 0 {
		return "", nil, fmt.Errorf("selected fault cases are not applicable to environment %s (%s)", e.ID, e.Contract)
	}
	return name, selected, nil
}

// Resolve all references before applying filters. A stale suite must not
// silently turn into a smaller run, even when the bad entry is filtered out.
func (s Selection) Select() (string, []Case, error) {
	return s.selectCatalog("")
}

func (s Selection) selectCatalog(environmentID string) (string, []Case, error) {
	if s.MDSSwitch && (!s.WorkflowGo || s.RemountControl || s.Suite != "" || len(s.IDs) != 1 || s.IDs[0] != switchCaseID) {
		return "", nil, fmt.Errorf("--mds-switch requires --workflow-go and only --case %s", switchCaseID)
	}
	if s.RemountControl && (!s.WorkflowGo || s.Suite != "" || len(s.IDs) != 1 || s.IDs[0] != directoryRestartID) {
		return "", nil, fmt.Errorf("--remount-control requires --workflow-go and only --case %s", directoryRestartID)
	}
	catalog := AllCases()
	byID := map[string]Case{}
	var ids []string
	for _, c := range catalog {
		byID[c.ID] = c
		ids = append(ids, c.ID)
	}
	name := "env79-external-chaos"
	if s.Suite != "" {
		f, err := os.Open(s.Suite)
		if err != nil {
			return "", nil, err
		}
		defer f.Close()
		dec := yaml.NewDecoder(f)
		dec.KnownFields(true)
		var cfg suite
		if err = dec.Decode(&cfg); err != nil {
			return "", nil, err
		}
		if dec.Decode(new(any)) != io.EOF || cfg.Version != 1 || strings.TrimSpace(cfg.Environment) == "" || strings.TrimSpace(cfg.Name) == "" || len(cfg.Cases) == 0 {
			return "", nil, fmt.Errorf("invalid fault suite")
		}
		if environmentID != "" && cfg.Environment != "any" && cfg.Environment != environmentID {
			return "", nil, fmt.Errorf("suite %s requires environment %s", cfg.Name, cfg.Environment)
		}
		name, ids = cfg.Name, cfg.Cases
	}
	seen := map[string]bool{}
	var selected []Case
	for _, id := range ids {
		c, ok := byID[id]
		if !ok || seen[id] {
			return "", nil, fmt.Errorf("unknown or repeated fault case %q", id)
		}
		seen[id] = true
		if len(s.IDs) > 0 && !slices.Contains(s.IDs, id) || s.RunLevel != "" && s.RunLevel != c.RunLevel || s.Category != "" && s.Category != "fault" && !slices.Contains(c.Tags, s.Category) {
			continue
		}
		selected = append(selected, c)
	}
	for i, id := range s.IDs {
		if slices.Contains(s.IDs[:i], id) || !slices.ContainsFunc(selected, func(c Case) bool { return c.ID == id }) {
			return "", nil, fmt.Errorf("repeated or unselected fault case %q", id)
		}
	}
	if len(selected) == 0 {
		return "", nil, fmt.Errorf("no matching external fault cases")
	}
	return name, selected, nil
}

func Preview(ctx context.Context, path, root, id string) ([]Plan, error) {
	var s Selection
	if id != "" {
		s.IDs = []string{id}
	}
	return s.Preview(ctx, path, root)
}
