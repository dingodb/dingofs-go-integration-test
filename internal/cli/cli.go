package cli

import (
	"context"
	"dingofs-test/internal/config"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/regression"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/steptrace"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

const usage = "DingoFS Test Runner\nUsage: dingofs-test-runner run|plan --mount PATH [--case ID | --suite smoke] [--output DIR] [--seed N] [--timeout 30s]\n       dingofs-test-runner run|plan --config FILE --suite NAME [--timeout 30s]\n       dingofs-test-runner plan --config FILE --suite NAME --dry-run [--describe | --summary]\n       dingofs-test-runner resume --run-id ID [--retry-failed] [--allow-disk-fixture] [--allow-process-fault] [--allow-filesystem-control]\n" + casesUsage + "       dingofs-test-runner audit --report PATH\n       dingofs-test-runner cache recover --journal ABSOLUTE_PATH\n       dingofs-test-runner environment init --id ID [--mode attached|managed|both|cache] [--config FILE --suite NAME | --run-file FILE] [--cache-host NAME --cache-ip IP --cache-ports LIST --cache-work-root DIR] --output FILE\n       dingofs-test-runner environment inspect --environment FILE [--summary] [--config FILE --suite NAME | --run-file FILE]\n       dingofs-test-runner environment diff --environment FILE --other FILE\n       dingofs-test-runner environment status|recover --id ID --lock-dir DIR [--expected-run ID --reason TEXT]\n       dingofs-test-runner validate --environment FILE (shared inventory v2/v3)\n       dingofs-test-runner validate --config FILE [--environment FILE]\n       dingofs-test-runner validate --run-file FILE [--environment FILE]\n       dingofs-test-runner suites list --config FILE\nOptions: --run-name LABEL, --run-type dev|smoke|integration|fault, --keep-report, --failed-from PATH|NAME|ID [--history-root DIR], --report-context FILE (build information and known issues), --strict-coverage (complete suite or run file), --allow-disk-fixture (run only, dedicated disk fixtures), --allow-process-fault (run only, owned processes), --task-id NAME, --lock-wait 10m, --auto-recover (run only, verify a matching interrupted managed run), --environment FILE, --upgrade (explicit unified upgrade), --allow-filesystem-control (explicit per-run filesystem management permission), --case ID (with --suite or --mount), --tag TAG, --environment-profile NAME, --client-profile ROLE=PRESET (Suite filters), --fsync-execution operations|stages (data.fsync_visibility)\n"

func Main(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Fprint(stdout, usage)
		fmt.Fprint(stdout, indexUsage)
		fmt.Fprintln(stdout, "Multi-suite: dingofs-test-runner run|plan|validate --run-file FILE [--environment FILE]")
		return 0
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Fprintf(stdout, "dingofs-test-runner dev (protocol %d)\n", executor.Protocol)
		return 0
	}
	if args[0] == "resume" {
		return resume(ctx, args[1:], stdout, stderr)
	}
	if args[0] == "environment" {
		return environmentMain(ctx, args[1:], stdout, stderr)
	}
	if args[0] == "audit" {
		return auditReport(args[1:], stdout, stderr)
	}
	if args[0] == "cases" {
		return casesMain(args[1:], stdout, stderr)
	}
	if args[0] == "suites" || args[0] == "runs" || args[0] == "plan" && len(args) > 1 && args[1] == "diff" {
		return indexMain(ctx, args, stdout, stderr)
	}
	if args[0] == "validate" {
		return configurationMain(ctx, args, stdout, stderr)
	}
	if args[0] != "run" && args[0] != "plan" {
		fmt.Fprintln(stderr, "unknown command")
		return 2
	}
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	f.SetOutput(stderr)
	o := runner.Options{RequireSuite: true, CommandArgs: args}
	f.BoolVar(&o.KeepReport, "keep-report", false, "exclude this run from automatic report archiving")
	reportContext := f.String("report-context", "", "YAML build information and known issues for reporting only")
	summary := false
	if args[0] == "plan" {
		f.BoolVar(&summary, "summary", false, "print an offline lifecycle and concurrency summary in Chinese (implies --dry-run)")
		f.BoolVar(&o.DryRun, "dry-run", false, "predict batches, tasks and initial mounts from configuration without taking locks or probing hosts")
	}
	for _, option := range []struct {
		name   string
		target *string
		help   string
	}{
		{"run-name", &o.RunName, "description for this run, e.g. issue-123"},
		{"run-type", &o.RunType, "dev, smoke, integration or fault"},
		{"history-root", &o.HistoryRoot, "search this archive for --failed-from NAME or ID"},
		{"tag", &o.Tag, "select Suite cases with this exact tag"},
		{"environment-profile", &o.EnvironmentProfile, "select a named environment profile from the Suite"},
	} {
		f.Func(option.name, option.help, func(value string) error {
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("--%s requires a nonempty value", option.name)
			}
			*option.target = value
			return nil
		})
	}
	f.Func("client-profile", "select a role's client preset as ROLE=PRESET; repeat for distinct roles", func(value string) error {
		role, preset, ok := strings.Cut(value, "=")
		if !ok || strings.TrimSpace(role) == "" || strings.TrimSpace(preset) == "" || strings.Contains(preset, "=") {
			return fmt.Errorf("--client-profile requires ROLE=PRESET")
		}
		if o.ClientProfiles == nil {
			o.ClientProfiles = make(map[string]string)
		}
		if _, exists := o.ClientProfiles[role]; exists {
			return fmt.Errorf("--client-profile role %q selected more than once", role)
		}
		o.ClientProfiles[role] = preset
		return nil
	})
	f.StringVar(&o.FailedFrom, "failed-from", "", "select failed or incomplete tasks from an original report with identical configuration and seed")
	f.StringVar(&o.FsyncExecution, "fsync-execution", "operations", "execution mode for data.fsync_visibility: operations or stages")
	f.StringVar(&o.RunFile, "run-file", "", "multi-suite run selection file")
	var progressMu sync.Mutex
	progress := func(message string) {
		progressMu.Lock()
		defer progressMu.Unlock()
		fmt.Fprintln(stderr, message)
	}
	o.LockNotify = progress
	o.OnRunDirectoryCreated = func(runID, outputDir string) {
		progress(fmt.Sprintf("run_id=%s output=%s", runID, outputDir))
	}
	o.OnRunNamed = func(name, id string) { progress(fmt.Sprintf("run_name=%s execution_id=%s", name, id)) }
	o.OnStep = func(step steptrace.Record) { progress(report.StepLine(step)) }
	f.StringVar(&o.TaskID, "task-id", "", "task label shown to environment lock waiters")
	f.DurationVar(&o.LockWait, "lock-wait", 0, "override environment lock wait (0s fails immediately)")
	f.StringVar(&o.EnvironmentPath, "environment", "", "existing environment file (overrides config environment)")
	f.StringVar(&o.CaseName, "case", "", "select a case from --suite, or a single attached case with --mount")
	f.BoolVar(&o.StrictCoverage, "strict-coverage", false, "require each applicable task and explicitly requested profile in the complete suite")
	allowDisk := false
	if args[0] == "run" {
		f.BoolVar(&o.AutoRecover, "auto-recover", false, "checkpoint owned managed clients and recover an interrupted matching run under the environment lock")
		f.BoolVar(&allowDisk, "allow-disk-fixture", false, "authorize dedicated privileged disk fixtures for this run")
		f.BoolVar(&o.AllowProcessFault, "allow-process-fault", false, "authorize fault injection on owned clients and isolated cache members for this run")
	}
	f.BoolVar(&o.AllowFilesystemControl, "allow-filesystem-control", false, "authorize selected filesystem management cases for this invocation")
	f.BoolVar(&o.Upgrade, "upgrade", false, "explicitly upgrade inventoried environment before run; plan only previews")
	f.StringVar(&o.Mount, "mount", "", "existing mount root")
	f.StringVar(&o.OutputDir, "output", config.DefaultOutputDir, "artifact parent directory")
	f.Uint64Var(&o.Seed, "seed", 1, "payload seed")
	f.DurationVar(&o.Timeout, "timeout", 0, "run timeout (overrides YAML; default 30s)")
	f.StringVar(&o.ConfigPath, "config", "", "explicit YAML config")
	f.StringVar(&o.SuiteName, "suite", "", "select a named suite, or smoke with --mount")
	f.BoolVar(&o.Describe, "describe", false, "include case descriptions, parameters and expanded steps in plan output")
	for _, name := range []string{"run-name", "run-type", "keep-report", "history-root", "report-context", "tag", "environment-profile", "failed-from", "run-file", "mount", "config", "suite", "describe", "dry-run", "summary", "environment", "case", "upgrade", "strict-coverage", "allow-process-fault", "allow-filesystem-control", "allow-disk-fixture", "task-id", "lock-wait", "auto-recover", "fsync-execution"} {
		count := 0
		for _, arg := range args[1:] {
			if arg == "--"+name || strings.HasPrefix(arg, "--"+name+"=") || arg == "-"+name || strings.HasPrefix(arg, "-"+name+"=") {
				count++
			}
		}
		if count > 1 {
			fmt.Fprintln(stderr, "duplicate target option")
			return 2
		}
	}
	if err := f.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if summary {
		if o.Describe {
			fmt.Fprintln(stderr, "--summary and --describe are mutually exclusive")
			return 2
		}
		o.DryRun = true
	}
	if o.HistoryRoot != "" && o.FailedFrom == "" {
		fmt.Fprintln(stderr, "--history-root requires --failed-from")
		return 2
	}
	timeoutSpecified, suiteSpecified, describeSpecified, caseSpecified := false, false, false, false
	f.Visit(func(flag *flag.Flag) {
		if flag.Name == "lock-wait" {
			o.LockWaitSet = true
		}
		if flag.Name == "case" {
			caseSpecified = true
		}
		if flag.Name == "timeout" {
			timeoutSpecified = true
		}
		if flag.Name == "suite" {
			suiteSpecified = true
		}
		if flag.Name == "describe" {
			describeSpecified = true
		}
	})
	failedSpecified := false
	f.Visit(func(f *flag.Flag) {
		if f.Name == "failed-from" {
			failedSpecified = true
		}
	})
	if failedSpecified && o.FailedFrom == "" {
		fmt.Fprintln(stderr, "--failed-from requires a report path")
		return 2
	}
	if caseSpecified && o.CaseName == "" {
		fmt.Fprintln(stderr, "--case requires a nonempty Case ID")
		return 2
	}
	if (o.Tag != "" || o.EnvironmentProfile != "" || len(o.ClientProfiles) > 0) && (o.ConfigPath == "" || o.SuiteName == "" || o.RunFile != "" || o.Mount != "") {
		fmt.Fprintln(stderr, "--tag, --environment-profile and --client-profile require one --config and --suite")
		return 2
	}
	if o.RunFile != "" && (o.Mount != "" || o.ConfigPath != "" || suiteSpecified || o.CaseName != "") {
		fmt.Fprintln(stderr, "--run-file cannot be combined with mount/config/suite/case")
		return 2
	}
	if o.Mount != "" && suiteSpecified && (o.SuiteName != "smoke" || caseSpecified) {
		fmt.Fprintln(stderr, "--mount accepts --case ID or --suite smoke")
		return 2
	}
	if f.NArg() != 0 || o.RunFile == "" && (o.Mount == "") == (o.ConfigPath == "") || o.ConfigPath != "" && (!suiteSpecified || o.SuiteName == "") || o.Timeout < 0 || timeoutSpecified && o.Timeout == 0 || args[0] == "run" && describeSpecified {
		fmt.Fprintln(stderr, "one explicit mount/config and exactly one nonempty --suite with --config, positive timeout required")
		return 2
	}
	if o.AutoRecover && (o.Mount != "" || o.Upgrade || allowDisk || o.AllowFilesystemControl || o.AllowProcessFault || o.FailedFrom != "" || regression.IsManifest(o.RunFile)) {
		fmt.Fprintln(stderr, "--auto-recover requires an ordinary managed run without upgrades, control, faults or replay")
		return 2
	}
	if o.Mount != "" && (o.EnvironmentPath != "" || o.Upgrade || o.AllowFilesystemControl || o.AllowProcessFault || allowDisk) {
		fmt.Fprintln(stderr, "--environment, --upgrade, --allow-disk-fixture, --allow-process-fault and --allow-filesystem-control require --config or --run-file")
		return 2
	}
	conflict := false
	f.Visit(func(flag *flag.Flag) {
		if (o.ConfigPath != "" || o.RunFile != "") && (flag.Name == "seed" || flag.Name == "output") {
			conflict = true
		}
	})
	if conflict {
		fmt.Fprintln(stderr, "with --config, set seed/output in YAML")
		return 2
	}
	var err error
	if *reportContext != "" {
		o.ReportContext, err = report.LoadContext(*reportContext)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	o.HelperPath, err = os.Executable()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if regression.IsManifest(o.RunFile) {
		return regressionCommand(ctx, args[0], f, o, summary, allowDisk, stdout, stderr)
	}
	o.AllowDiskFixture = allowDisk
	if o.RunFile != "" && o.EnvironmentPath == "" {
		if o.FailedFrom != "" {
			fmt.Fprintln(stderr, "--failed-from requires one original selection, not a multi-environment sequence")
			return 2
		}
		return runBatches(ctx, args[0], o, stdout, stderr, summary, runner.Run)
	}
	if args[0] == "plan" {
		p, e := runner.Plan(ctx, o)
		if summary {
			_, err = io.WriteString(stdout, planSummary(p))
		} else {
			err = json.NewEncoder(stdout).Encode(p)
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		if e != nil {
			fmt.Fprintln(stderr, e)
			return 2
		}
		return 0
	}
	r, err := runner.Run(ctx, o)
	if err != nil {
		fmt.Fprintln(stderr, err)
	}
	if r.Environment["output"] != "" {
		fmt.Fprintf(stdout, "report: %s/report.json\n", r.Environment["output"])
	}
	for _, c := range r.Cases {
		fmt.Fprintf(stdout, "%s %s\n", c.Status, c.ID)
	}
	if output := r.Environment["output"]; output != "" {
		fmt.Fprintln(stderr, r.Summary().Line())
		fmt.Fprintf(stderr, "run_name=%s duration=%s\n", r.RunName, r.FinishedAt.Sub(r.StartedAt).Round(time.Millisecond))
		fmt.Fprintf(stderr, "report_html=%s/report.html\n", output)
	}
	return r.ExitCode()
}
