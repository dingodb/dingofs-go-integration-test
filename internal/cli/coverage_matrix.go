package cli

import (
	"context"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"dingofs-test/internal/matrixrun"
)

//go:embed coverage_matrix.html
var matrixHTML string

const coverageUsage = "       dingofs-test-runner coverage matrix [--case ID] [--module ID] [--suite NAME] [--profile NAME] [--scope all|cache] [--gaps TIER | --duplicates TIER] [--format text|json|csv|markdown|html] [--root DIR] [--environment FILE]\n"

func coverageMain(ctx context.Context, args []string, out, log io.Writer) int {
	if len(args) == 0 || args[0] != "matrix" {
		if len(args) == 1 && args[0] == "--help" {
			fmt.Fprint(out, coverageUsage)
			return 0
		}
		fmt.Fprint(log, coverageUsage)
		return 2
	}
	var q matrixrun.Query
	f := flag.NewFlagSet("coverage matrix", flag.ContinueOnError)
	f.SetOutput(log)
	root := f.String("root", ".", "repository root")
	env := f.String("environment", "", "integration environment (default configs/environments/40-dingofs-DingoStore.yaml)")
	format := f.String("format", "text", "text, json, csv, markdown or html")
	scope := f.String("scope", "all", "all formal designs and planned scenarios, or cache for the cache/all target")
	f.StringVar(&q.Case, "case", "", "exact case ID")
	f.StringVar(&q.Module, "module", "", "business module ID")
	f.StringVar(&q.Suite, "suite", "", "suite name, path#suite or cache source alias")
	f.StringVar(&q.Profile, "profile", "", "environment profile")
	f.StringVar(&q.Gaps, "gaps", "", "no required task in tier: pr, daily, full or release")
	f.StringVar(&q.Duplicates, "duplicates", "", "repeated required tasks in tier: pr, daily, full or release")
	if err := f.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	invalid := false
	f.Visit(func(v *flag.Flag) {
		if strings.TrimSpace(v.Value.String()) == "" || duplicateOption(args[1:], v.Name) {
			invalid = true
		}
	})
	if invalid || f.NArg() > 0 || (*scope != "cache" && *scope != "all") || !slices.Contains([]string{"text", "csv", "markdown", "json", "html"}, *format) {
		fmt.Fprint(log, coverageUsage)
		return 2
	}
	q.CacheOnly = *scope == "cache"
	rows, err := matrixrun.Matrix(ctx, *root, *env, q)
	if err == nil {
		err = writeCoverage(out, *format, rows)
	}
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	return 0
}

func coverageMark(c matrixrun.Cell) string {
	var parts []string
	add := func(label string, n int) {
		if n > 1 {
			label += fmt.Sprintf("x%d", n)
		}
		if n > 0 {
			parts = append(parts, label)
		}
	}
	add("B", c.Baseline)
	add("+", c.Supplement)
	add("O", c.Observations)
	add("U", c.Unsupported)
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, "/")
}

func writeCoverage(out io.Writer, format string, rows []*matrixrun.Row) error {
	if format == "html" {
		page, err := template.New("matrix").Parse(matrixHTML)
		if err != nil {
			return err
		}
		return page.Execute(out, rows)
	}
	if format == "json" {
		return json.NewEncoder(out).Encode(rows)
	}
	header := []string{"Case", "Profile", "PR", "Daily", "Full", "Release", "Module", "Source", "Suite"}
	if format == "csv" {
		header = append(header, "ScenarioID")
	}
	values := func(r *matrixrun.Row) []string {
		fields := []string{r.Case, strings.Join(r.Profiles, ", ")}
		for _, tier := range matrixrun.Tiers {
			cell := r.Plans[tier]
			mark := coverageMark(cell)
			if r.CacheSource != "" && !cell.Target && cell.Baseline > 0 {
				mark += "*"
			}
			fields = append(fields, mark)
		}
		fields = append(fields, r.Module, r.CacheSource, strings.Join(r.Suites, ", "))
		if format == "csv" {
			fields = append(fields, r.ID)
		}
		return fields
	}
	if format == "csv" {
		w := csv.NewWriter(out)
		if err := w.Write(header); err != nil {
			return err
		}
		for _, r := range rows {
			if err := w.Write(values(r)); err != nil {
				return err
			}
		}
		w.Flush()
		return w.Error()
	}
	legend := fmt.Sprintf("离线计划共 %d 个场景。B 基线必测，+ 缓存补测，O 观察，U 能力缺口，- 未选中，xN 同档执行次数，* 基线另选的缓存场景。", len(rows))
	if format == "markdown" {
		if _, err := fmt.Fprintln(out, legend+"\n"); err != nil {
			return err
		}
		line := func(fields []string) error {
			for i, v := range fields {
				fields[i] = strings.ReplaceAll(v, "|", "\\|")
			}
			_, err := fmt.Fprintln(out, "| "+strings.Join(fields, " | ")+" |")
			return err
		}
		if err := line(header); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(out, "|"+strings.Repeat(" --- |", len(header))); err != nil {
			return err
		}
		for _, r := range rows {
			if err := line(values(r)); err != nil {
				return err
			}
		}
		return nil
	}
	if _, err := fmt.Fprintln(out, legend); err != nil {
		return err
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, strings.Join(header, "\t")); err != nil {
		return err
	}
	for _, r := range rows {
		if _, err := fmt.Fprintln(w, strings.Join(values(r), "\t")); err != nil {
			return err
		}
	}
	return w.Flush()
}
