package runner

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/environment"
)

// Counts describe the configured selection, before inspecting any target.
// Mounts count managed clients acquired when a batch opens. Later case-driven
// mounts, retries and recovery depend on execution and are outside this estimate.
type DryRunSummary struct {
	SelectedCases            int            `json:"selected_cases"`
	UniqueScenarios          int            `json:"unique_scenarios"`
	AssertionScenarios       int            `json:"assertion_scenarios"`
	ObservationScenarios     int            `json:"observation_scenarios"`
	UniqueCases              int            `json:"unique_cases"`
	EnvironmentCombinations  int            `json:"environment_combinations"`
	CandidateTasks           int            `json:"candidate_tasks"`
	SelectedTasks            int            `json:"selected_tasks"`
	InapplicableTasks        int            `json:"inapplicable_tasks"`
	InapplicableReasons      map[string]int `json:"inapplicable_reasons,omitempty"`
	UnmetRequiredSelections  int            `json:"unmet_required_selections"`
	Batches                  int            `json:"batches"`
	EstimatedInitializations int            `json:"estimated_batch_initializations"`
	EstimatedInitialMounts   int            `json:"estimated_initial_managed_mounts"`
	EstimatedFinalUnmounts   int            `json:"estimated_final_managed_unmounts"`
}

// BatchPlan is keyed by the scheduler's logical group, not a resource candidate.
// A RunAlone case is a barrier inside this batch, not another initialization.
type BatchPlan struct {
	GroupID       string `json:"group_id"`
	Mode          string `json:"mode"`
	Clients       int    `json:"clients"`
	InitialMounts int    `json:"initial_managed_mounts"`
	Jobs          int    `json:"jobs"`
	SelectedTasks int    `json:"selected_tasks"`
	ParallelTasks int    `json:"parallel_tasks"`
	FreshClient   bool   `json:"fresh_client_session,omitempty"`
	JointCache    bool   `json:"joint_cache,omitempty"`
	NewFilesystem bool   `json:"new_filesystem,omitempty"`
}

// CountSelected excludes static exclusions and missing selections from the
// selected plan. UniqueCases retains its original candidate-based meaning.
func (s *DryRunSummary) CountSelected(items []PlanItem) {
	cases, scenarios := map[string]bool{}, map[string]bool{}
	for _, item := range items {
		if item.Applicability == "PENDING_PROBE" {
			cases[item.CaseID] = true
			scenarios[item.ScenarioID] = item.Observation
		}
	}
	s.SelectedCases, s.UniqueScenarios, s.ObservationScenarios = len(cases), len(scenarios), 0
	for _, observation := range scenarios {
		if observation {
			s.ObservationScenarios++
		}
	}
	s.AssertionScenarios = s.UniqueScenarios - s.ObservationScenarios
}

func fillDryRun(ctx context.Context, cfg environment.Config, describe bool, result *PlanReport) error {
	parallel := parallelJointBatch(cfg)
	totals := &DryRunSummary{InapplicableReasons: map[string]int{}}
	result.DryRun = totals
	result.ResourcePreview = newResourcePreview(cfg)
	selectedCases := map[string]struct{}{}
	var environments []environment.GroupSpec
	var problems []error
	for _, g := range cfg.Groups {
		if err := ctx.Err(); err != nil {
			result.Errors = append(result.Errors, err.Error())
			return err
		}
		if !slices.ContainsFunc(environments, func(other environment.GroupSpec) bool {
			return config.SameBatchEnvironment(g, other)
		}) {
			environments = append(environments, g)
		}
		batch := BatchPlan{GroupID: g.ID, Mode: g.Mode, Clients: len(g.Clients), Jobs: batchJobs(g, cfg.Jobs)}
		_, batch.JointCache = jointCacheResource(g)
		batch.NewFilesystem = g.FilesystemLifecycle != nil && g.FilesystemLifecycle.Mode == "create"
		for _, id := range g.Cases {
			selectedCases[id] = struct{}{}
			totals.CandidateTasks++
			item := setupPlanItem(cfg, g, id, "PENDING_PROBE")
			c, ok := cases.Lookup(id)
			if !ok {
				return fmt.Errorf("group %s: unknown case %q", g.ID, id)
			}
			if missing := applicability.Missing(c, g); len(missing) > 0 {
				item.Applicability, item.Missing = "SKIP", missing
				totals.InapplicableTasks++
				for _, reason := range missing {
					totals.InapplicableReasons[reason]++
				}
			} else {
				totals.SelectedTasks++
				batch.SelectedTasks++
				batch.FreshClient = batch.FreshClient || c.Definition.FreshClientSession
				if item.CaseConcurrency.Mode == parallelMode {
					batch.ParallelTasks++
				}
			}
			if describe {
				item.describe()
			}
			result.Items = append(result.Items, item)
		}
		for _, exclusion := range cfg.ProfileExclusions[g.ID] {
			item := exclusionPlanItem(cfg, g, exclusion, describe)
			result.Items = append(result.Items, item)
			selectedCases[exclusion.CaseID] = struct{}{}
			totals.CandidateTasks++
			totals.InapplicableTasks++
			totals.InapplicableReasons[exclusion.Reason]++
		}
		for _, id := range missingRequired(cfg, g) {
			item := setupPlanItem(cfg, g, id, "MISSING")
			item.Missing = []string{"required case not selected"}
			if describe {
				item.describe()
			}
			result.Items = append(result.Items, item)
			totals.UnmetRequiredSelections++
			problem := fmt.Errorf("group %s required case %s not selected", g.ID, id)
			result.Errors = append(result.Errors, problem.Error())
			problems = append(problems, problem)
		}
		if batch.SelectedTasks > 0 {
			result.ResourcePreview.add(cfg, g, parallel)
			totals.Batches++
			totals.EstimatedInitializations++
			if g.Mode == "managed" {
				for _, client := range g.Clients {
					if client.SubdirSourceRole == "" {
						batch.InitialMounts++
					}
				}
			}
			totals.EstimatedInitialMounts += batch.InitialMounts
			result.BatchPlans = append(result.BatchPlans, batch)
		}
	}
	totals.CountSelected(result.Items)
	totals.EnvironmentCombinations = len(environments)
	totals.UniqueCases = len(selectedCases)
	totals.EstimatedFinalUnmounts = totals.EstimatedInitialMounts
	return errors.Join(problems...)
}
