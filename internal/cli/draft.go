package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/runner"
)

func draftCommand(ctx context.Context, args []string, out, log io.Writer) int {
	f := flag.NewFlagSet("cases "+args[0], flag.ContinueOnError)
	f.SetOutput(log)
	o := runner.Options{RunType: "dev", StrictCoverage: true, CommandArgs: append([]string{"cases"}, args...)}
	file := f.String("file", "", "standalone reusable YAML case")
	f.StringVar(&o.DraftProfile, "profile", "", "one environment profile")
	f.StringVar(&o.EnvironmentPath, "environment", "", "environment YAML")
	summary := false
	if args[0] == "plan" {
		o.DryRun = true
		f.BoolVar(&summary, "summary", false, "show offline scheduling summary")
		f.BoolVar(&o.Describe, "describe", false, "include expanded steps")
	} else {
		f.DurationVar(&o.Timeout, "timeout", 0, "override configured timeout")
		f.DurationVar(&o.LockWait, "lock-wait", 0, "override environment lock wait")
		f.StringVar(&o.RunName, "run-name", "", "development run label")
	}
	if err := f.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	invalid := false
	f.Visit(func(opt *flag.Flag) {
		if opt.Name == "timeout" && o.Timeout == 0 {
			invalid = true
		}
		if opt.Name == "lock-wait" {
			o.LockWaitSet = true
		}
	})
	if invalid || f.NArg() != 0 || duplicateOption(args[1:], "file", "profile", "environment", "summary", "describe", "timeout", "lock-wait", "run-name") ||
		strings.TrimSpace(*file) == "" || strings.TrimSpace(o.DraftProfile) == "" || strings.TrimSpace(o.EnvironmentPath) == "" || summary && o.Describe || o.Timeout < 0 || o.LockWait < 0 {
		fmt.Fprint(log, casesUsage)
		return 2
	}
	data, err := os.ReadFile(*file)
	if err == nil {
		o.Draft, err = cases.CompileDraft(*file, data)
	}
	if err == nil {
		o.HelperPath, err = os.Executable()
	}
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	bindProgress(&o, log)
	return executeSelection(ctx, args[0], "devtest", o, summary, nil, out, log)
}
