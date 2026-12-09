package cli

import (
	"context"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/runner"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usage = "DingoFS Test Runner\nUsage: dingofs-test-runner run|plan --mount PATH [--output DIR] [--seed N] [--timeout 30s]\n       dingofs-test-runner run|plan --config FILE (--group NAME | --suite NAME) [--timeout 30s]\n       dingofs-test-runner cases list|show|validate\n       dingofs-test-runner cache recover --journal ABSOLUTE_PATH\n       dingofs-test-runner environment status|recover --id ID --lock-dir DIR [--expected-run ID --reason TEXT]\n       dingofs-test-runner validate --config FILE [--environment FILE]\n       dingofs-test-runner groups|suites list --config FILE\nOptions: --task-id NAME, --lock-wait 10m, --environment FILE, --upgrade (explicit unified upgrade), --allow-filesystem-control (explicit per-run filesystem management permission), --case ID (with --mount), --fsync-execution operations|stages (data.fsync_visibility)\n"

func Main(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Fprint(stdout, usage)
		fmt.Fprintln(stdout, "Multi-suite: dingofs-test-runner run|plan|validate --run-file FILE [--environment FILE]")
		return 0
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Fprintf(stdout, "dingofs-test-runner dev (protocol %d)\n", executor.Protocol)
		return 0
	}
	if args[0] == "environment" {
		return environmentLockMain(args[1:], stdout, stderr)
	}
	if args[0] == "cases" {
		return casesMain(args[1:], stdout, stderr)
	}
	if args[0] == "validate" || args[0] == "groups" || args[0] == "suites" {
		return configurationMain(args, stdout, stderr)
	}
	if args[0] != "run" && args[0] != "plan" {
		fmt.Fprintln(stderr, "unknown command")
		return 2
	}
	f := flag.NewFlagSet("run", flag.ContinueOnError)
	f.SetOutput(stderr)
	var o runner.Options
	f.StringVar(&o.FsyncExecution, "fsync-execution", "operations", "execution mode for data.fsync_visibility: operations or stages")
	f.StringVar(&o.RunFile, "run-file", "", "multi-suite run selection file")
	o.LockNotify = func(message string) { fmt.Fprintln(stderr, message) }
	o.OnRunDirectoryCreated = func(runID, outputDir string) {
		fmt.Fprintf(stderr, "run_id=%s output=%s\n", runID, outputDir)
	}
	f.StringVar(&o.TaskID, "task-id", "", "task label shown to environment lock waiters")
	f.DurationVar(&o.LockWait, "lock-wait", 0, "override environment lock wait (0s fails immediately)")
	f.StringVar(&o.EnvironmentPath, "environment", "", "existing environment file (overrides config environment)")
	f.StringVar(&o.CaseName, "case", "", "single Attached case with --mount")
	f.BoolVar(&o.AllowFilesystemControl, "allow-filesystem-control", false, "authorize selected filesystem management cases for this invocation")
	f.BoolVar(&o.Upgrade, "upgrade", false, "explicitly upgrade inventoried environment before run; plan only previews")
	f.StringVar(&o.Mount, "mount", "", "existing mount root")
	f.StringVar(&o.OutputDir, "output", "output", "artifact parent directory")
	f.Uint64Var(&o.Seed, "seed", 1, "payload seed")
	f.DurationVar(&o.Timeout, "timeout", 0, "run timeout (overrides YAML; default 30s)")
	f.StringVar(&o.ConfigPath, "config", "", "explicit YAML config")
	f.StringVar(&o.GroupName, "group", "", "run one named group from YAML")
	f.StringVar(&o.SuiteName, "suite", "", "select a named acceptance suite")
	f.BoolVar(&o.Describe, "describe", false, "include case descriptions in plan output")
	for _, name := range []string{"run-file", "mount", "config", "group", "suite", "describe", "environment", "case", "upgrade", "allow-filesystem-control", "task-id", "lock-wait", "fsync-execution"} {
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
	timeoutSpecified, groupSpecified, suiteSpecified, describeSpecified := false, false, false, false
	f.Visit(func(flag *flag.Flag) {
		if flag.Name == "lock-wait" {
			o.LockWaitSet = true
		}
		if flag.Name == "timeout" {
			timeoutSpecified = true
		}
		if flag.Name == "group" {
			groupSpecified = true
		}
		if flag.Name == "suite" {
			suiteSpecified = true
		}
		if flag.Name == "describe" {
			describeSpecified = true
		}
	})
	if o.RunFile != "" && (o.Mount != "" || o.ConfigPath != "" || groupSpecified || suiteSpecified || o.CaseName != "") {
		fmt.Fprintln(stderr, "--run-file cannot be combined with mount/config/group/suite/case")
		return 2
	}
	if f.NArg() != 0 || o.RunFile == "" && (o.Mount == "") == (o.ConfigPath == "") || o.Mount != "" && (groupSpecified || suiteSpecified) || o.ConfigPath != "" && (groupSpecified == suiteSpecified || groupSpecified && o.GroupName == "" || suiteSpecified && o.SuiteName == "") || o.Timeout < 0 || timeoutSpecified && o.Timeout == 0 || args[0] == "run" && describeSpecified {
		fmt.Fprintln(stderr, "one explicit mount/config and exactly one nonempty --group or --suite with --config, positive timeout required")
		return 2
	}
	if o.ConfigPath != "" && o.CaseName != "" || o.Mount != "" && (o.EnvironmentPath != "" || o.Upgrade || o.AllowFilesystemControl) {
		fmt.Fprintln(stderr, "--case requires --mount; --environment, --upgrade and --allow-filesystem-control require --config")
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
	o.HelperPath, err = os.Executable()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if o.RunFile != "" && o.EnvironmentPath == "" {
		return runSequence(ctx, args[0], o, stdout, stderr)
	}
	if args[0] == "plan" {
		p, e := runner.Plan(ctx, o)
		if err = json.NewEncoder(stdout).Encode(p); err != nil {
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
	return r.ExitCode()
}
