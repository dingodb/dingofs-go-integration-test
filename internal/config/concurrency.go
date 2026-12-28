package config

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

// These are inventory ceilings, never authorizations to overlap unsafe work.
type concurrencyBudget struct {
	Groups int `yaml:"max_groups"`
	Cases  int `yaml:"max_cases_per_group"`
}

func automaticWidth(ceiling int) int {
	if ceiling > 0 {
		return ceiling
	}
	return 2
}

func limitConcurrency(cfg *environment.Config) {
	if cfg.MaxGroups > 0 {
		cfg.GroupJobs = min(cfg.GroupJobs, cfg.MaxGroups)
	}
	if cfg.MaxCasesPerGroup > 0 {
		cfg.Jobs = min(cfg.Jobs, cfg.MaxCasesPerGroup)
	}
}

// Re-evaluate after merging a Run: individually serial selections can become
// neighbours in a shared session. The scheduler still enforces every barrier.
func resolveCaseConcurrency(cfg *environment.Config) {
	if cfg.ConfigVersion == 4 && !cfg.CaseLimitExplicit {
		cfg.Jobs = 1
		for _, g := range cfg.Groups {
			for _, id := range g.Cases {
				if c, ok := g.LookupCase(id); ok && cases.AllowsParallel(c) {
					cfg.Jobs = automaticWidth(cfg.MaxCasesPerGroup)
					break
				}
			}
		}
	}
	limitConcurrency(cfg)
}

// Old numeric settings are accepted for existing scripts and serial controls.
// Group overlap remains opt-in. Serial Case order is a hard constraint.
func applySuiteConcurrency(cfg *environment.Config, doc document, limits suiteLimits) {
	parallelGroups, serialCases := doc.Run.ParallelGroups, doc.Run.SerialCases
	if limits.ParallelGroups != nil {
		parallelGroups = *limits.ParallelGroups
	}
	if limits.SerialCases != nil {
		serialCases = *limits.SerialCases
	}
	if limits.GroupJobs != nil {
		cfg.GroupJobs = *limits.GroupJobs
	} else if parallelGroups && doc.Run.GroupJobs == 0 {
		cfg.GroupJobs = automaticWidth(cfg.MaxGroups)
	}
	if limits.Jobs != nil {
		cfg.Jobs = *limits.Jobs
		cfg.CaseLimitExplicit = true
	}
	if serialCases {
		cfg.Jobs = 1
		cfg.CaseLimitExplicit = true
	}
}
