// dingofs-test-runner-report renders a saved report without consulting case definitions.
package main

import (
	"dingofs-test/internal/report"
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

func main() {
	input := flag.String("input", "", "saved report.json")
	output := flag.String("output", "", "Markdown output (default stdout)")
	flag.Parse()
	if *input == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "--input report.json required")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var r report.Report
	if err = json.Unmarshal(raw, &r); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	text := report.RenderMarkdown(r)
	if *output == "" {
		fmt.Print(text)
		return
	}
	if err = os.WriteFile(*output, []byte(text), 0644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
