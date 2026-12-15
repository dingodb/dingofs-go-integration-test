package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"dingofs-test/internal/evidence"
	"dingofs-test/internal/report"
)

func auditReport(args []string, stdout, stderr io.Writer) int {
	f := flag.NewFlagSet("audit", flag.ContinueOnError)
	f.SetOutput(stderr)
	path := f.String("report", "", "ordinary run or regression child report.json")
	if f.Parse(args) != nil || duplicateOption(args, "report") || *path == "" || f.NArg() != 0 {
		fmt.Fprintln(stderr, "audit requires --report PATH")
		return 2
	}
	file, err := os.Open(*path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	defer file.Close()
	var r report.Report
	d := json.NewDecoder(file)
	if d.Decode(&r) != nil || d.Decode(new(any)) != io.EOF || r.SchemaVersion != 3 {
		fmt.Fprintln(stderr, "expected a single version 3 runner report.json (use a child report for regressions)")
		return 2
	}
	x := evidence.Inspect(r)
	if err = json.NewEncoder(stdout).Encode(x); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return x.ExitCode
}
