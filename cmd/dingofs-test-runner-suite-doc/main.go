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
	check := flag.Bool("check", false, "fail if generated coverage is stale")
	flag.Parse()
	if flag.NArg() != 0 || *root == "" || *output == "" {
		fmt.Fprintln(os.Stderr, "nonempty --root and --output and no positional arguments required")
		os.Exit(2)
	}
	path := *output
	if !filepath.IsAbs(path) {
		path = filepath.Join(*root, path)
	}
	if err := config.UpdateSuiteCoverageMarkdown(*root, path, *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
