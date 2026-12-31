package cli

import (
	"context"
	"dingofs-test/internal/config"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runadapt"
	"dingofs-test/internal/runner"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
)

type projectedSequenceKey struct{}

// The default inventory validates the complete target only. All selected
// batches bind the requested inventory, including existing mounts.
func adaptSequence(ctx context.Context, command string, o runner.Options, text bool, out, log io.Writer) (context.Context, bool) {
	steps, p, err := projectSequence(ctx, o)
	if err != nil {
		fmt.Fprintln(log, err)
		return ctx, false
	}
	if p == nil {
		return ctx, true
	}
	next, ok := applyProjection(ctx, &o, p, command, text, out, log)
	if !ok {
		return ctx, false
	}
	return context.WithValue(next, projectedSequenceKey{}, steps), true
}

func projectSequence(ctx context.Context, o runner.Options) ([]sequenceStep, *runadapt.Plan, error) {
	target, _, err := config.LoadRunSequence(o.RunFile)
	if err != nil {
		return nil, nil, err
	}
	if !target[0].Replaceable {
		return nil, nil, fmt.Errorf("cannot override a fixed environment in a version 2 run")
	}
	env, err := filepath.Abs(o.EnvironmentPath)
	if err != nil {
		return nil, nil, err
	}
	original, err := filepath.Abs(target[0].Environment)
	if err != nil || env == original {
		return nil, nil, err
	}
	p := &runadapt.Plan{RunFile: o.RunFile}
	var kept []sequenceStep
	for i, s := range target {
		step := sequenceStep{RunSequenceSelection: s}
		opts := step.options(o)
		opts.DryRun = true
		ref, e := runner.Plan(ctx, opts)
		if e != nil {
			return nil, nil, fmt.Errorf("reference selection %d: %w", i+1, e)
		}
		ids := sequenceIDs(ref)
		if len(ids) == 0 || slices.Contains(ids, "") {
			return nil, nil, fmt.Errorf("reference selection %d has no executable scenarios", i+1)
		}
		p.Target += len(ids)
		opts.EnvironmentPath = env
		actual, e := runner.Plan(ctx, opts)
		if e != nil {
			if !errors.As(e, &config.ResourceGap{}) {
				return nil, nil, fmt.Errorf("selection %d: %w", i+1, e)
			}
			for _, item := range ref.Items {
				if item.Applicability == "SKIP" {
					continue
				}
				p.Gaps = append(p.Gaps, runadapt.Gap{
					Task: runadapt.Task{
						Case: item.CaseID, Profile: item.EnvironmentProfile, ScenarioID: item.ScenarioID,
						Suite: s.Suite, Config: s.Config, Route: "main",
					},
					Reason: fmt.Sprintf("整批未选中（selection %d）: %v", i+1, e),
				})
			}
			continue
		}
		if !slices.Equal(ids, sequenceIDs(actual)) {
			return nil, nil, fmt.Errorf("selection %d scenario identity changed", i+1)
		}
		step.Environment = env
		step.expected = ids
		kept = append(kept, step)
		p.Selected += len(ids)
	}
	return kept, p, nil
}

func sequenceIDs(plan runner.PlanReport) []string {
	var ids []string
	for _, x := range plan.Items {
		if x.Applicability != "SKIP" {
			ids = append(ids, x.ScenarioID)
		}
	}
	return ids
}

func runBatches(ctx context.Context, command string, options runner.Options, stdout, stderr io.Writer, textSummary bool, execute func(context.Context, runner.Options) (report.Report, error)) int {
	if steps, ok := ctx.Value(projectedSequenceKey{}).([]sequenceStep); ok {
		return executeSequence(ctx, command, options, steps, stdout, stderr, textSummary, execute)
	}
	selections, _, err := config.LoadRunSequenceFor(options.RunFile, options.EnvironmentPath)
	if err != nil {
		if x := recording(ctx); x != nil {
			x.problem(err.Error())
		}
		fmt.Fprintln(stderr, err)
		return 2
	}
	steps := make([]sequenceStep, len(selections))
	for i, s := range selections {
		steps[i].RunSequenceSelection = s
	}
	return executeSequence(ctx, command, options, steps, stdout, stderr, textSummary, execute)
}

type sequenceStep struct {
	ctoMode string
	byCase  bool
	config.RunSequenceSelection
	expected []string
	reasons  map[string][]string
	outside  []scopeGap
	profile  string
	ids      []string
	digest   string
	scenario string // pinned by direct Case selection before deduplication
}

func (s sequenceStep) options(o runner.Options) runner.Options {
	if s.ctoMode != "" {
		o.CTOMode = s.ctoMode
	}
	o.RunFile, o.ConfigPath, o.EnvironmentPath, o.SuiteName = "", s.Config, s.Environment, s.Suite
	o.SequenceProfile = s.EnvironmentProfile
	if len(s.Cases) > 0 {
		o.SequenceCases = s.Cases
		o.ExpectedDigest = s.digest
	}
	if o.Timeout == 0 {
		o.Timeout = s.Timeout
	}
	if len(s.ids) > 0 {
		o.ExpectedDigest = s.digest
		o.BusinessCases = s.ids
		o.EnvironmentProfile = s.profile
	}
	return o
}

// A changed suite must not silently drop a requested case or widen the selection.
func (s sequenceStep) verify(plan runner.PlanReport) error {
	if len(s.expected) > 0 && !slices.Equal(s.expected, sequenceIDs(plan)) {
		return fmt.Errorf("selection %s#%s changed after projection", s.Config, s.Suite)
	}
	if len(s.ids) == 0 {
		return nil
	}
	expected := map[string]bool{}
	for _, id := range s.ids {
		expected[id] = true
	}
	for _, item := range plan.Items {
		if item.Applicability == "SKIP" && !item.ConditionGap {
			continue
		}
		if s.scenario != "" && s.scenario != item.ScenarioID {
			return fmt.Errorf("scenario changed for %s/%s", item.CaseID, s.profile)
		}
		if item.EnvironmentProfile != s.profile || !expected[item.CaseID] {
			return fmt.Errorf("unexpected business case %s in profile %s", item.CaseID, item.EnvironmentProfile)
		}
		delete(expected, item.CaseID)
	}
	if len(expected) != 0 {
		return fmt.Errorf("missing business cases for %s: %v", s.profile, expected)
	}
	return nil
}

func executeSequence(ctx context.Context, command string, options runner.Options, selections []sequenceStep, stdout, stderr io.Writer, textSummary bool, execute func(context.Context, runner.Options) (report.Report, error)) int {
	var err error
	var targets []runner.DevelopmentTarget
	x := currentExecution(ctx)
	previous, _ := ctx.Value(retryKey{}).(*retryRecipe)
	if previous != nil {
		if x != nil {
			x.RetryOf = previous.ID
			if previous.reportRoot == legacyDevRoot {
				x.RetryPage, _ = filepath.Rel(x.dir, filepath.Join(legacyDevRoot, previous.ID, "report.html"))
			}
			x.PreviousBuilds = previous.previousBuilds
		}
		selections, err = previous.filter(options, selections)
		if err != nil {
			x.problem(err)
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	// A rerun only schedules the batches retained by the retry filter.
	byCase := previous == nil && len(selections) > 0 && selections[0].byCase
	record := recording(ctx)
	if record != nil {
		record.ByCase = byCase
		record.Planned = len(selections)
		for _, sel := range selections {
			if name := envStem(sel.Environment); targetName.MatchString(name) {
				record.target(targetID(name))
			}
		}
	}
	request := freezeRequest(selections)
	direct := len(selections) > 0 && selections[0].scenario != ""
	if previous != nil {
		for i := range request.Required {
			request.Required[i].Scenario = previous.Failed[i].Scenario
		}
	}
	if x != nil {
		x.Request = request
		if request != nil {
			request.State = "INCOMPLETE"
		}
		x.Environment = options.EnvironmentPath
		x.Phase = "离线计划"
		if request != nil {
			x.retry = captureRetry(options, selections)
		}
	}
	if previous != nil && len(previous.Mounts) > 0 {
		if err = options.DevTarget.RequireBorrowedSource(previous.Source, previous.MountRoot); err != nil {
			x.problem(err)
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	if x != nil {
		x.Pair = options.DevTarget.MountPair()
	}
	// Check all batches before the first one can modify the environment.
	if command == "run" || command == "preflight" {
		for i, selection := range selections {
			o := selection.options(options)
			o.DryRun = true
			plan, err := runner.Plan(ctx, o)
			if record != nil && command == "run" {
				record.rememberPlan(i+1, plan)
			}
			targets = append(targets, plan.DevelopmentTargets...)
			if x != nil {
				sel := plannedSelection{Suite: selection.Suite, Profile: selection.profile, Cases: selection.ids}
				if plan.DryRun != nil {
					sel.Tasks = plan.DryRun.SelectedTasks
				}
				for _, t := range plan.DevelopmentTargets {
					if !slices.Contains(sel.Components, t.Component) {
						sel.Components = append(sel.Components, t.Component)
					}
				}
				x.Planned = append(x.Planned, sel)
			}
			if err == nil {
				err = selection.verify(plan)
			}
			if err == nil {
				err = request.bind(i+1, plan)
			}
			if len(selection.ids) > 0 || len(selection.Cases) > 0 {
				selections[i].digest = plan.SelectionDigest
			}
			if err != nil {
				x.problem(err)
				if record != nil {
					record.problem(err.Error())
				}
				fmt.Fprintf(stderr, "selection %d: %v\n", i+1, err)
				return 2
			}
			if reason := sequenceRequirement(options, plan); reason != nil {
				err := fmt.Errorf("selection %d %w", i+1, reason)
				if record != nil {
					record.problem(err.Error())
				}
				x.problem(err)
				fmt.Fprintln(stderr, err)
				return 2
			}
		}
		if record != nil && command == "run" {
			record.Frozen = true
		}
		if command == "preflight" {
			if err := prepareDevelopment(ctx, options.Development, targets, true, stderr); err != nil {
				fmt.Fprintln(stderr, "devtest BLOCKED [publish]", err)
				return 2
			}
		}
		if command == "preflight" || options.DevTarget != nil && options.DevTarget.Attached() {
			if x != nil {
				x.Phase = "挂载预检"
			}
			ready, skipped := 0, 0
			// Probe only after all offline checks. Run rechecks the real
			// mount identities under the environment lock before writing.
			for i, step := range selections {
				o := step.options(options)
				o.DryRun = false
				p, err := runner.Plan(ctx, o)
				if err == nil {
					err = step.verify(p)
				}
				if err != nil {
					x.problem(err)
					fmt.Fprintln(stderr, "devtest BLOCKED [preflight]", err)
					if ctx.Err() != nil {
						return 130
					}
					return 2
				}
				selected, gaps := 0, 0
				for _, item := range p.Items {
					if item.ConditionGap {
						gaps++
						fmt.Fprintf(stderr, "SKIP %s · %s · %s\n", item.CaseID, step.profile, strings.Join(item.Missing, ", "))
					}
					if item.Applicability == "READY" {
						selected++
					}
				}
				ready += selected
				skipped += gaps
				if command == "preflight" && gaps > 0 {
					fmt.Fprintf(stdout, "预检 %d/%d · %s · 可执行 %d 项，跳过 %d 项\n", i+1, len(selections), step.profile, selected, gaps)
				} else if command == "preflight" {
					fmt.Fprintf(stdout, "预检通过 %d/%d · %s · %d 个场景\n", i+1, len(selections), step.profile, selected)
				}
			}
			if skipped > 0 && ready == 0 {
				err := fmt.Errorf("所有候选场景均缺少执行条件")
				x.problem(err)
				fmt.Fprintln(stderr, "devtest BLOCKED [preflight]", err)
				return 2
			}
			if command == "preflight" {
				if skipped > 0 {
					fmt.Fprintf(stdout, "preflight=PARTIAL ready=%d skipped=%d\n", ready, skipped)
					return 0
				}
				fmt.Fprintln(stdout, "preflight=PASS")
				return 0
			}
		}
		if x != nil && options.Development != nil {
			if err := prepareDevelopment(ctx, options.Development, targets, false, io.Discard); err != nil {
				x.problem(err)
				fmt.Fprintln(stderr, err)
				return 2
			}
			if err := x.reserve(ctx, options.Development, targets); err != nil {
				x.problem(err)
				fmt.Fprintln(stderr, err)
				return 2
			}
		}
		if err := prepareDevelopment(ctx, options.Development, targets, true, stderr); err != nil {
			x.problem(err)
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	if x != nil {
		if err := x.inspect(ctx, options.Development, targets); err != nil {
			x.problem(err)
			fmt.Fprintln(stderr, err)
			return 2
		}
		x.Phase = "执行用例"
		if err := x.save(); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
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
		if options.ExecutionID == "" {
			options.ExecutionID = runner.ID()
		}
		options.Batches = len(selections)
	}
	code := 0
	for i, selection := range selections {
		if ctx.Err() != nil {
			code = 130
			break
		}
		o := selection.options(options)
		result := batchResult{RunSequenceSelection: selection.RunSequenceSelection}
		if command == "plan" {
			plan, planErr := runner.Plan(ctx, o)
			targets = append(targets, plan.DevelopmentTargets...)
			if planErr == nil {
				planErr = selection.verify(plan)
			}
			if planErr == nil {
				planErr = request.bind(i+1, plan)
			}
			if planErr != nil {
				if m, _ := ctx.Value(modulePlanKey{}).(*modulePlan); m != nil && m.Reason == "" {
					m.Reason = diagnosticText(planErr.Error())
				}
			}
			result.Plan, err = &plan, planErr
			if err != nil {
				result.ExitCode = 2
			}
		} else {
			label := o.TaskID
			if label == "" {
				label = filepath.Base(options.RunFile)
				if options.RunFile == "" {
					label = "business"
				}
			}
			o.Batch = i + 1
			o.SequenceSource = selection.ManifestSource
			o.TaskID = fmt.Sprintf("%s/%d", label, i+1)
			fmt.Fprintf(stderr, "running selection %d/%d: %s\n", i+1, len(selections), selection.Config)
			batchReport, runErr := execute(ctx, o)
			if a := runCoverageFor(ctx); a != nil {
				for _, c := range batchReport.Cases {
					if c.Executed() {
						a.Executed++
						if c.Status == report.Pass {
							a.Passed++
						}
					}
				}
			}

			if direct && runErr == nil {
				runErr = request.reconcile(i+1, batchReport.Cases)
			}
			record.capture(batchReport, runErr)
			err = runErr
			result.SuiteComplete = &batchReport.SuiteComplete
			result.ExitCode = batchReport.ExitCode()
			if o.DevTarget != nil && o.DevTarget.Attached() {
				result.ExitCode = devResult(batchReport, runErr, len(selection.ids), false, stderr, stderr)
			}
			if err != nil && result.ExitCode == 0 {
				result.ExitCode = 2
			}
			if output := batchReport.Environment["output"]; output != "" {
				result.Report = filepath.Join(output, "batchReport.json")
				result.Summary = filepath.Join(output, "summary.json")
				result.HTML = filepath.Join(output, "batchReport.html")
			}
			if x != nil {
				x.problem(runErr)
				if e := x.record(batchReport, o); e != nil {
					x.problem(e)
					fmt.Fprintln(stderr, e)
					result.ExitCode = 2
				}
				if e := x.save(); e != nil {
					fmt.Fprintln(stderr, e)
					result.ExitCode = 2
				}
			}
			summary := batchReport.Summary()
			result.RunName = batchReport.RunName
			fmt.Fprintf(stderr, "run_name=%s %s\n", batchReport.RunName, summary.Line())
			result.RunID, result.Verdict, result.Statuses = batchReport.RunID, summary.Verdict, summary.Statuses
			if (x != nil || o.DevTarget != nil && o.DevTarget.Attached()) && result.ExitCode != 0 && result.Verdict == "PASS" {
				result.Verdict = "INCOMPLETE"
			}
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
	if command == "plan" && code == 0 {
		if err := prepareDevelopment(ctx, options.Development, targets, false, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	var scope *targetCoverage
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
		collectModulePlan(ctx, items)
		preview := executionRecord{ByCase: byCase, Frozen: true, Adaptation: runCoverageFor(ctx)}
		if request != nil {
			preview.Outside = request.Outside
		}
		for i, batch := range results {
			preview.rememberPlan(i+1, *batch.Plan)
		}
		c := preview.measure()
		if c.State != "UNKNOWN" {
			c.State = "PLANNED"
			scope = &c
		}
	}
	var complete *bool
	if command == "run" {
		ok := code == 0 && len(results) == len(selections) && runCoverageFor(ctx) == nil
		for _, result := range results {
			ok = ok && result.SuiteComplete != nil && *result.SuiteComplete
		}
		if direct {
			request.State = "INCOMPLETE"
			if ok && request.Passed == len(request.Required) {
				request.State = "COMPLETE"
			}
		}
		complete = &ok
		if !ok && options.StrictCoverage && code == 0 {
			code = 3
		}
	}
	if textSummary {
		if scope != nil {
			fmt.Fprintln(stdout, scope.Line())
		}
		if direct {
			fmt.Fprintf(stdout, "单用例 · %s · %d 个不同场景 · %s\n", request.Required[0].Case, len(selections), options.EnvironmentPath)
		} else if request != nil {
			feature := false
			for _, item := range request.Required {
				for _, reason := range item.Reasons {
					if strings.HasPrefix(reason, "feature:") {
						feature = true
						break
					}
				}
			}
			if feature {
				fmt.Fprintf(stdout, "请求范围 · %d 个场景，未纳入 %d 项\n", len(request.Required), len(request.Outside))
				for _, item := range request.Required {
					fmt.Fprintf(stdout, "  %s · %s · %s\n", item.Case, item.Profile, strings.Join(item.Reasons, ", "))
				}
			} else {
				fmt.Fprintf(stdout, "请求范围 · %d 个场景，模块范围外或未抽样 %d 个用例\n", len(request.Required), len(request.Outside))
			}
		}
		for i, batch := range results {
			heading := fmt.Sprintf("环境 %d/%d · %s", i+1, len(selections), batch.Environment)
			if direct {
				heading = fmt.Sprintf("场景 %d/%d · %s · %s#%s", i+1, len(selections), selections[i].profile, batch.Config, batch.Suite)
			}
			if _, err := fmt.Fprintf(stdout, "%s\n%s", heading, planSummary(*batch.Plan)); err != nil {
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
	var html string
	if x != nil {
		if ctx.Err() != nil {
			code = 130
		}
		code = x.finish(code, stderr)
		html = filepath.Join(x.dir, "report.html")
		if code != 0 && complete != nil {
			*complete = false
		}
	}
	if record != nil {
		html = filepath.Join(record.Dir(), "report.html")
	}
	if err := json.NewEncoder(stdout).Encode(struct {
		Coverage      *targetCoverage       `json:"target_coverage,omitempty"`
		Adaptation    *runCoverage          `json:"adaptation,omitempty"`
		Request       *requestCoverage      `json:"request_coverage,omitempty"`
		HTML          string                `json:"execution_html,omitempty"`
		SuiteComplete *bool                 `json:"suite_complete,omitempty"`
		Batches       []batchResult         `json:"batches"`
		DryRun        *runner.DryRunSummary `json:"dry_run,omitempty"`
		Selected      int                   `json:"selected_batches"`
		ExecutionID   string                `json:"execution_id,omitempty"`
	}{scope, runCoverageFor(ctx), request, html, complete, results, summary, len(selections), options.ExecutionID}); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return code
}

// Keep offline case discovery and run admission on the same permission checks.
func sequenceRequirement(o runner.Options, p runner.PlanReport) error {
	switch {
	case !o.AllowDiskFixture && p.UsesDiskFixture:
		return fmt.Errorf("requires --allow-disk-fixture")
	case p.RequiresWorker:
		return fmt.Errorf("requires a node-local worker route in a version 3 run file")
	case !o.AllowProcessFault && len(p.ProcessFaultCases) > 0:
		return fmt.Errorf("requires --allow-process-fault for %v", p.ProcessFaultCases)
	}
	return nil
}
