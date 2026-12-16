package cli

import (
	"context"
	"dingofs-test/internal/config"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
)

func runBatches(ctx context.Context, command string, options runner.Options, stdout, stderr io.Writer, textSummary bool, execute func(context.Context, runner.Options) (report.Report, error)) int {
	selections, _, err := config.LoadRunSequence(options.RunFile)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	// Check all batches before the first one can modify the environment.
	if command == "run" {
		for i, selection := range selections {
			o := options
			o.RunFile, o.ConfigPath, o.EnvironmentPath, o.SuiteName = "", selection.Config, selection.Environment, selection.Suite
			o.DryRun = true
			plan, err := runner.Plan(ctx, o)
			if err != nil {
				fmt.Fprintf(stderr, "selection %d: %v\n", i+1, err)
				return 2
			}
			if !options.AllowDiskFixture && plan.UsesDiskFixture {
				fmt.Fprintf(stderr, "selection %d requires --allow-disk-fixture\n", i+1)
				return 2
			}
			if plan.RequiresWorker {
				fmt.Fprintf(stderr, "selection %d requires a node-local worker route in a version 3 run file\n", i+1)
				return 2
			}
			if !options.AllowProcessFault && len(plan.ProcessFaultCases) > 0 {
				fmt.Fprintf(stderr, "selection %d requires --allow-process-fault for %v\n", i+1, plan.ProcessFaultCases)
				return 2
			}
		}
	}
	type batchResult struct {
		config.RunSequenceSelection
		SuiteComplete *bool              `json:"suite_complete,omitempty"`
		ExitCode      int                `json:"exit_code"`
		RunName       string             `json:"run_name,omitempty"`
		RunID         string             `json:"run_id,omitempty"`
		Verdict       string             `json:"verdict,omitempty"`
		HTML          string             `json:"html,omitempty"`
		Summary       string             `json:"summary,omitempty"`
		Report        string             `json:"report,omitempty"`
		Statuses      map[string]int     `json:"statuses,omitempty"`
		Plan          *runner.PlanReport `json:"plan,omitempty"`
	}
	var results []batchResult
	if command == "run" {
		options.ExecutionID = runner.ID()
		options.Batches = len(selections)
	}
	code := 0
	for i, selection := range selections {
		if ctx.Err() != nil {
			code = 130
			break
		}
		o := options
		o.RunFile = ""
		o.ConfigPath, o.EnvironmentPath = selection.Config, selection.Environment
		o.SuiteName = selection.Suite
		result := batchResult{RunSequenceSelection: selection}
		if command == "plan" {
			plan, planErr := runner.Plan(ctx, o)
			result.Plan, err = &plan, planErr
			if err != nil {
				result.ExitCode = 2
			}
		} else {
			label := o.TaskID
			if label == "" {
				label = filepath.Base(options.RunFile)
			}
			o.Batch = i + 1
			o.SequenceSource = selection.ManifestSource
			o.TaskID = fmt.Sprintf("%s/%d", label, i+1)
			fmt.Fprintf(stderr, "running selection %d/%d: %s\n", i+1, len(selections), selection.Config)
			report, runErr := execute(ctx, o)
			err = runErr
			result.SuiteComplete = &report.SuiteComplete
			result.ExitCode = report.ExitCode()
			if err != nil && result.ExitCode == 0 {
				result.ExitCode = 2
			}
			if output := report.Environment["output"]; output != "" {
				result.Report = filepath.Join(output, "report.json")
				result.Summary = filepath.Join(output, "summary.json")
				result.HTML = filepath.Join(output, "report.html")
			}
			summary := report.Summary()
			result.RunName = report.RunName
			fmt.Fprintf(stderr, "run_name=%s %s\n", report.RunName, summary.Line())
			result.RunID, result.Verdict, result.Statuses = report.RunID, summary.Verdict, summary.Statuses
		}
		results = append(results, result)
		if err != nil {
			fmt.Fprintf(stderr, "selection %d: %v\n", i+1, err)
		}
		code = max(code, result.ExitCode)
		if command == "run" && (result.ExitCode == 2 || result.ExitCode == 130) {
			break
		}
	}
	var summary *runner.DryRunSummary
	if options.DryRun && code == 0 && len(results) == len(selections) {
		summary = &runner.DryRunSummary{InapplicableReasons: map[string]int{}}
		unique := map[string]struct{}{}
		var items []runner.PlanItem
		for _, batch := range results {
			s := batch.Plan.DryRun
			items = append(items, batch.Plan.Items...)
			for _, item := range batch.Plan.Items {
				unique[item.CaseID] = struct{}{}
			}
			summary.EnvironmentCombinations += s.EnvironmentCombinations
			summary.CandidateTasks += s.CandidateTasks
			summary.SelectedTasks += s.SelectedTasks
			summary.InapplicableTasks += s.InapplicableTasks
			summary.UnmetRequiredSelections += s.UnmetRequiredSelections
			summary.Batches += s.Batches
			summary.EstimatedInitializations += s.EstimatedInitializations
			summary.EstimatedInitialMounts += s.EstimatedInitialMounts
			summary.EstimatedFinalUnmounts += s.EstimatedFinalUnmounts
			for reason, n := range s.InapplicableReasons {
				summary.InapplicableReasons[reason] += n
			}
		}
		summary.CountSelected(items)
		summary.UniqueCases = len(unique)
	}
	var complete *bool
	if command == "run" {
		ok := code == 0 && len(results) == len(selections)
		for _, result := range results {
			ok = ok && result.SuiteComplete != nil && *result.SuiteComplete
		}
		complete = &ok
		if !ok && options.StrictCoverage && code == 0 {
			code = 3
		}
	}
	if textSummary {
		for i, batch := range results {
			if _, err := fmt.Fprintf(stdout, "环境 %d/%d · %s\n%s", i+1, len(selections), batch.Environment, planSummary(*batch.Plan)); err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
		}
		if summary != nil {
			if _, err := fmt.Fprintln(stdout, "全部环境 · "+dryRunTotals(summary)); err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
		}
		return code
	}
	if err := json.NewEncoder(stdout).Encode(struct {
		SuiteComplete *bool                 `json:"suite_complete,omitempty"`
		Batches       []batchResult         `json:"batches"`
		DryRun        *runner.DryRunSummary `json:"dry_run,omitempty"`
		Selected      int                   `json:"selected_batches"`
		ExecutionID   string                `json:"execution_id,omitempty"`
	}{complete, results, summary, len(selections), options.ExecutionID}); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return code
}
