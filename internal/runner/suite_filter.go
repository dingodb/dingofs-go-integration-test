package runner

import (
	"fmt"
	"maps"
	"slices"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

// NoMatchingTasks identifies a valid filter with an empty selection.
type NoMatchingTasks struct{ error }

func (o Options) hasSuiteFilters() bool {
	return len(o.BusinessCases) > 0 || o.Tag != "" || o.EnvironmentProfile != "" || len(o.ClientProfiles) != 0
}

func (o Options) selectedSuiteFilters() *report.SuiteFilters {
	if o.SuiteName == "" || (o.CaseName == "" && !o.hasSuiteFilters()) {
		return nil
	}
	return &report.SuiteFilters{BusinessCases: slices.Clone(o.BusinessCases), Case: o.CaseName, Tag: o.Tag, EnvironmentProfile: o.EnvironmentProfile, ClientProfiles: maps.Clone(o.ClientProfiles)}
}

func (o Options) matchesBatch(profile string, presets map[string]string, ids []string) bool {
	return o.matchesProfile(profile, presets) && slices.ContainsFunc(ids, o.matchesCase)
}

func (o Options) matchesProfile(profile string, presets map[string]string) bool {
	if o.EnvironmentProfile != "" && o.EnvironmentProfile != profile {
		return false
	}
	for role, preset := range o.ClientProfiles {
		if presets[role] != preset {
			return false
		}
	}
	return true
}

func (o Options) matchesCase(id string) bool {
	if len(o.BusinessCases) > 0 && !slices.Contains(o.BusinessCases, id) {
		return false
	}
	if o.CaseName != "" && o.CaseName != id {
		return false
	}
	if o.Tag == "" {
		return true
	}
	c, ok := cases.Lookup(id)
	return ok && slices.Contains(cases.QueryTags(c.Definition), o.Tag)
}

// Filter the original batches in place so lifecycle boundaries and order survive
// narrower selections. Excluded case/profile pairs stay visible in the plan.
func filterSuiteTasks(cfg *environment.Config, o Options) error {
	var selected []environment.GroupSpec
	for _, g := range cfg.Groups {
		var ids []string
		var excluded []environment.ProfileExclusion
		// v4 has already removed unrelated batches before resource binding.
		// Legacy groups still require matching against their resolved clients.
		keep := true
		if cfg.ConfigVersion != 4 {
			presets := map[string]string{}
			for _, c := range g.Clients {
				presets[c.Role] = c.Profile
			}
			keep = o.matchesProfile(cfg.GroupSources[g.ID].EnvironmentProfile, presets)
		}
		if keep {
			for _, id := range g.Cases {
				if o.matchesCase(id) {
					ids = append(ids, id)
				}
			}
			for _, e := range cfg.ProfileExclusions[g.ID] {
				if o.matchesCase(e.CaseID) {
					excluded = append(excluded, e)
				}
			}
		}
		if len(excluded) > 0 {
			cfg.ProfileExclusions[g.ID] = excluded
		} else {
			delete(cfg.ProfileExclusions, g.ID)
		}
		if len(ids) == 0 && len(excluded) == 0 {
			delete(cfg.Required, g.ID)
			delete(cfg.GroupCandidates, g.ID)
			delete(cfg.GroupSources, g.ID)
			delete(cfg.TaskSources, g.ID)
			continue
		}
		if len(o.SequenceCases) > 0 && len(ids) < len(g.Cases) {
			// Selection can drop the case that required exclusive access for
			// the source session. Keep those claims in the plan and scheduler.
			g.PreserveExclusiveCache = groupNeedsExclusiveCacheEvidence(g)
			g.PreserveExclusiveGroup = resourceClaims(g, true).Exclusive
			for i := range cfg.GroupCandidates[g.ID] {
				candidate := &cfg.GroupCandidates[g.ID][i]
				candidate.PreserveExclusiveCache = g.PreserveExclusiveCache
				candidate.PreserveExclusiveGroup = g.PreserveExclusiveGroup
			}
		}
		g.Cases = ids
		selected = append(selected, g)
		cfg.Required[g.ID] = ids
		for i := range cfg.GroupCandidates[g.ID] {
			cfg.GroupCandidates[g.ID][i].Cases = ids
		}
	}
	cfg.Groups = selected
	if len(selected) == 0 {
		return NoMatchingTasks{fmt.Errorf("suite %q has no tasks matching case=%q tag=%q environment-profile=%q client-profiles=%v", cfg.SuiteName, o.CaseName, o.Tag, o.EnvironmentProfile, o.ClientProfiles)}
	}
	return nil
}
