package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"dingofs-test/internal/regression"
	"dingofs-test/internal/runner"
)

func regressionCommand(ctx context.Context, command string, f *flag.FlagSet, o runner.Options, summary, allowDisk bool, out, log io.Writer) int {
	var invalid string
	f.Visit(func(x *flag.Flag) {
		switch x.Name {
		case "run-file", "environment", "summary", "dry-run", "allow-process-fault", "allow-filesystem-control", "allow-disk-fixture", "task-id", "lock-wait", "keep-report":
		default:
			invalid = x.Name
		}
	})
	if invalid != "" {
		fmt.Fprintf(log, "unsupported --%s for version 3 regression\n", invalid)
		return 2
	}
	if command == "run" {
		return executeRegression(ctx, regression.Request{Options: o, AllowDiskFixture: allowDisk}, out, log)
	}
	p, err := regression.Build(ctx, o.RunFile, o.EnvironmentPath)
	if err == nil {
		switch {
		case command == "validate":
			_, err = fmt.Fprintf(out, "VALID (%d selections, %d unique cases, %d scenarios, %d planned items, %d unsupported; offline)\n", len(p.Batches), p.Unique, p.Scenarios, p.Tasks, p.Unsupported)
		case summary:
			err = p.Summary(out)
		default:
			err = json.NewEncoder(out).Encode(struct {
				regression.Plan
				Adaptation *runCoverage `json:"adaptation,omitempty"`
			}{p, runCoverageFor(ctx)})
		}
	}
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	return 0
}

func executeRegression(ctx context.Context, q regression.Request, out, log io.Writer) int {
	var finish func(*int)
	q.OnControllerStart = func(id string, start time.Time) {
		ctx, finish = beginExecution(ctx, id, "regression", envStem(q.Options.RunFile), envStem(q.Options.EnvironmentPath), start, log, "regression", "run")
	}
	q.OnControllerResult = func(s regression.Summary, p regression.Plan, a []regression.Attempt, dir string) {
		recording(ctx).regressionSummary(s, p, a, dir)
		if scope := runCoverageFor(ctx); scope != nil {
			scope.Executed = s.ExecutedTasks
			for _, t := range s.Tasks {
				if t.Executed && t.Verdict == "PASS" {
					scope.Passed++
				}
			}
		}
	}
	code, err := regression.Execute(ctx, q, out, log)
	if finish == nil && q.Resume == "" {
		ctx, finish = beginExecution(ctx, "", "regression", envStem(q.Options.RunFile), envStem(q.Options.EnvironmentPath), time.Now().UTC(), log, "regression", "run")
	}
	if finish != nil {
		if err != nil {
			recording(ctx).problem(err.Error())
		}
		finish(&code)
	}
	if err != nil {
		fmt.Fprintln(log, err)
	}
	return code
}

func resume(ctx context.Context, args []string, out, log io.Writer) int {
	f := flag.NewFlagSet("resume", flag.ContinueOnError)
	f.SetOutput(log)
	var q regression.Request
	o := &q.Options
	f.StringVar(&q.Resume, "run-id", "", "full regression ID")
	f.BoolVar(&q.AllowDiskFixture, "allow-disk-fixture", false, "authorize dedicated privileged disk fixtures for this invocation")
	f.BoolVar(&q.RetryFailed, "retry-failed", false, "also rerun new assertion failures, preserving original failures")
	f.BoolVar(&o.AllowProcessFault, "allow-process-fault", false, "authorize process faults for this invocation")
	f.BoolVar(&o.AllowFilesystemControl, "allow-filesystem-control", false, "authorize filesystem management for this invocation")
	f.StringVar(&o.TaskID, "task-id", "", "environment lock task label")
	f.DurationVar(&o.LockWait, "lock-wait", 0, "environment lock wait timeout")
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if duplicateOption(args, "run-id", "retry-failed", "allow-process-fault", "allow-filesystem-control", "allow-disk-fixture", "task-id", "lock-wait") || q.Resume == "" || f.NArg() != 0 || o.LockWait < 0 {
		fmt.Fprintln(log, "resume requires one --run-id and valid non-duplicate options")
		return 2
	}
	f.Visit(func(x *flag.Flag) {
		if x.Name == "lock-wait" {
			o.LockWaitSet = true
		}
	})
	helper, err := os.Executable()
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	o.HelperPath = helper
	return executeRegression(ctx, q, out, log)
}
