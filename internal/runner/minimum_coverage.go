package runner

import (
	"fmt"
	"slices"
	"strings"

	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

// Check after per-invocation authorization. A case present in multiple suites
// must have a runnable instance in each suite that selected it.
func missingSuiteCoverage(cfg environment.Config, strict bool) []string {
	if strict {
		var gaps []string
		for _, g := range cfg.Groups {
			for _, id := range g.Cases {
				c, ok := cases.Lookup(id)
				if !ok {
					continue
				}
				if missing := applicability.Missing(c, g); len(missing) > 0 {
					gaps = append(gaps, fmt.Sprintf("required task %s/%s missing %s", g.ID, id, strings.Join(missing, ", ")))
				}
			}
			for _, ex := range cfg.ProfileExclusions[g.ID] {
				if ex.Required {
					gaps = append(gaps, fmt.Sprintf("required profile %s/%s: %s", g.ID, ex.CaseID, ex.Reason))
				}
			}
		}
		return gaps
	}
	type goal struct{ source, suite, id string }
	failures := map[goal][]string{}
	runnable := map[goal]bool{}
	for _, g := range cfg.Groups {
		for _, id := range g.Cases {
			c, ok := cases.Lookup(id)
			if !ok {
				continue
			}
			missing := applicability.Missing(c, g)
			for _, src := range cfg.CaseSources(g.ID, id) {
				if src.EnvironmentProfile == "" {
					continue
				}
				key := goal{src.Source.Path, src.Suite, id}
				if len(missing) == 0 {
					runnable[key] = true
				} else {
					failures[key] = append(failures[key], src.EnvironmentProfile+": "+strings.Join(missing, ", "))
				}
			}
		}
	}
	// A profile-only selection can legitimately omit incompatible specialties.
	// If the entire requested slice has no applicable task, explain the gap.
	if len(runnable) == 0 {
		for _, g := range cfg.Groups {
			for _, e := range cfg.ProfileExclusions[g.ID] {
				for _, src := range e.Sources {
					key := goal{src.Source.Path, src.Suite, e.CaseID}
					failures[key] = append(failures[key], src.EnvironmentProfile+": "+e.Reason)
				}
			}
		}
	}
	var result []string
	for k, reasons := range failures {
		if !runnable[k] {
			result = append(result, fmt.Sprintf("unmet minimum coverage for %s suite %s case %s (%s)", k.source, k.suite, k.id, strings.Join(reasons, "; ")))
		}
	}
	slices.Sort(result)
	return result
}
