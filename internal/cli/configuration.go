package cli

import (
	"context"
	"dingofs-test/internal/config"
	"dingofs-test/internal/matrixrun"
	"dingofs-test/internal/regression"
	"dingofs-test/internal/runner"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
)

func configurationMain(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	command := args[0]
	args = args[1:]
	if command != "validate" {
		if len(args) == 0 || args[0] != "list" {
			fmt.Fprintln(stderr, "expected suites list --config FILE")
			return 2
		}
		args = args[1:]
	}
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	f.SetOutput(stderr)
	var describe bool
	if command == "suites" {
		f.BoolVar(&describe, "describe", false, "show each environment profile, planned session and ordered case list without probing an environment")
	}
	path := f.String("config", "", "run configuration")
	runFile := f.String("run-file", "", "multi-suite run selection (validate only)")
	external := f.String("environment", "", "explicit environment file (validate only)")
	for _, name := range []string{"config", "environment", "run-file"} {
		n := 0
		for _, a := range args {
			if a == "--"+name || a == "-"+name || strings.HasPrefix(a, "--"+name+"=") || strings.HasPrefix(a, "-"+name+"=") {
				n++
			}
		}
		if n > 1 {
			fmt.Fprintln(stderr, "duplicate target option")
			return 2
		}
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	*runFile = resolveRunPath(*runFile)
	if *runFile != "" {
		if command != "validate" || *path != "" || f.NArg() != 0 {
			fmt.Fprintln(stderr, "validate --run-file excludes --config")
			return 2
		}
		if regression.IsManifest(*runFile) {
			return regressionCommand(ctx, command, f, runner.Options{RunFile: *runFile, EnvironmentPath: *external}, false, false, stdout, stderr)
		}
		if config.RunFileVersion(*runFile) == 4 {
			o := runner.Options{RunFile: *runFile, EnvironmentPath: *external}
			coverage, err := matrixrun.Resolve(ctx, &o)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
			fmt.Fprint(stdout, "VALID (offline) ", matrixRunSummary(coverage))
			return 0
		}
		if *external == "" || config.RunFileVersion(*runFile) == 2 {
			selections, cases, err := config.LoadRunSequenceFor(*runFile, *external)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
			fmt.Fprintf(stdout, "VALID (%d batches, %d unique cases; environment not probed)\n", len(selections), len(cases))
			for _, id := range cases {
				fmt.Fprintln(stdout, id)
			}
			return 0
		}
		if _, err := config.LoadRunFile(*runFile, *external); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, "VALID (configuration only; environment not probed)")
		return 0
	}
	if command == "validate" && *path == "" && *external != "" && f.NArg() == 0 {
		if err := config.ValidateInventory(*external); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, "VALID (shared inventory only; environment not probed)")
		return 0
	}
	if *path == "" || f.NArg() != 0 || command != "validate" && *external != "" {
		fmt.Fprintln(stderr, "--config required; --environment is validate-only")
		return 2
	}
	if command == "validate" {
		cfg, err := config.ValidateFile(*path, *external)
		if err == nil && cfg.ConfigVersion != 4 {
			err = fmt.Errorf("suite file requires version 4 with environment profiles and suites")
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, "VALID (configuration only; environment not probed)")
		return 0
	}
	listing, err := config.ListFile(*path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if listing.ConfigVersion != 4 {
		fmt.Fprintln(stderr, "suite file requires version 4 with environment profiles and suites")
		return 2
	}
	var v any = listing.Suites
	if describe {
		v = listing.Selections
	}
	if err = json.NewEncoder(stdout).Encode(v); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}
