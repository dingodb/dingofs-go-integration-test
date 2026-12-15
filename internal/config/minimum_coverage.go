package config

import (
	"fmt"
	"slices"
	"strings"

	"dingofs-test/internal/environment"
)

// Every explicitly selected case must have at least one configured match in
// its suite. Runtime capabilities and probes are checked by the runner.
func validateMinimumSuiteCoverage(cfg environment.Config, doc document) error {
	groups := make(map[string]environment.GroupSpec, len(cfg.Groups))
	for _, group := range cfg.Groups {
		groups[group.ID] = group
	}
	var problems []string
	for suite, selection := range doc.Suites {
		matched := map[string]bool{}
		reasons := map[string][]string{}
		for _, batch := range selection.Groups {
			g := groups[batch]
			for _, id := range g.Cases {
				matched[id] = true
			}
			for _, item := range cfg.ProfileExclusions[batch] {
				reasons[item.CaseID] = append(reasons[item.CaseID], doc.setupNames[batch].name+": "+item.Reason)
			}
		}
		for id, excluded := range reasons {
			if !matched[id] {
				problems = append(problems, fmt.Sprintf("suite %q case %q has no compatible configuration (%s)", suite, id, strings.Join(excluded, "; ")))
			}
		}
	}
	if len(problems) == 0 {
		return nil
	}
	slices.Sort(problems)
	return fmt.Errorf("unmet minimum coverage: %s", strings.Join(problems, "; "))
}
