package main

import (
	"dingofs-test/internal/config"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	root := flag.String("root", ".", "repository root")
	output := flag.String("output", "docs/generated/suite-coverage.md", "output path relative to root, or absolute")
	index := flag.String("index-output", "", "index path (defaults to docs/generated/suite-index.md when --output is omitted)")
	check := flag.Bool("check", false, "fail if a generated document is stale")
	flag.Parse()
	if flag.NArg() != 0 || *root == "" || *output == "" {
		fmt.Fprintln(os.Stderr, "nonempty --root and --output and no positional arguments required")
		os.Exit(2)
	}
	customOutput := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "output" {
			customOutput = true
		}
	})
	if !customOutput && *index == "" {
		*index = "docs/generated/suite-index.md"
	}
	resolve := func(path string) string {
		if filepath.IsAbs(path) {
			return filepath.Clean(path)
		}
		return filepath.Join(*root, path)
	}
	if *index != "" {
		if resolve(*output) == resolve(*index) {
			fmt.Fprintln(os.Stderr, "--output and --index-output must be different paths")
			os.Exit(2)
		}
		if err := updateIndex(*root, resolve(*index), *check); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if err := config.UpdateSuiteCoverageMarkdown(*root, resolve(*output), *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
