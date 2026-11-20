package main

import (
	"dingofs-test/internal/cases"
	"flag"
	"fmt"
	"os"
)

func main() {
	output := flag.String("output", "docs/generated/case-catalog.md", "generated catalog path")
	check := flag.Bool("check", false, "fail when generated output is stale")
	flag.Parse()
	if flag.NArg() != 0 || *output == "" {
		fmt.Fprintln(os.Stderr, "nonempty --output and no positional arguments required")
		os.Exit(2)
	}
	if err := cases.UpdateCatalogMarkdown(*output, *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
