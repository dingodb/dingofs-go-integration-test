package cli

import (
	"dingofs-test/internal/config"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
)

func configurationMain(args []string, stdout, stderr io.Writer) int {
	command := args[0]
	args = args[1:]
	if command != "validate" {
		if len(args) == 0 || args[0] != "list" {
			fmt.Fprintln(stderr, "expected groups|suites list --config FILE")
			return 2
		}
		args = args[1:]
	}
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	f.SetOutput(stderr)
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
	if *runFile != "" {
		if command != "validate" || *path != "" || f.NArg() != 0 {
			fmt.Fprintln(stderr, "validate --run-file excludes --config")
			return 2
		}
		if *external == "" {
			selections, cases, err := config.LoadRunSequence(*runFile)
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
	if *path == "" || f.NArg() != 0 || command != "validate" && *external != "" {
		fmt.Fprintln(stderr, "--config required; --environment is validate-only")
		return 2
	}
	if command == "validate" {
		if _, err := config.ValidateFile(*path, *external); err != nil {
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
	var v any = listing.Groups
	if command == "suites" {
		v = listing.Suites
	}
	if err = json.NewEncoder(stdout).Encode(v); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}
