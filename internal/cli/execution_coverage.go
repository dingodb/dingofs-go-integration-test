package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"text/tabwriter"

	"dingofs-test/internal/report"
	"dingofs-test/internal/testscope"
)

type moduleCounts struct {
	Recorded int `json:"recorded"`
	Executed int `json:"executed"`
	Passed   int `json:"passed"`
	Missing  int `json:"resource_gaps"`
	Outside  int `json:"unmatched_cases"`
}
type coverageView struct {
	Coverage    *targetCoverage            `json:"target_coverage,omitempty"`
	Rejection   string                     `json:"gate_error,omitempty"`
	Execution   string                     `json:"execution_id"`
	Environment string                     `json:"environment"`
	Name        string                     `json:"name"`
	Verdict     string                     `json:"verdict"`
	Resources   string                     `json:"resources"`
	Modules     map[string]*moduleCounts   `json:"modules"`
	Scenarios   map[string][]report.Status `json:"scenarios"`
}

// Use final controller rows for regressions. For older suite records recover
// execution evidence from the matching raw report, never from PASS alone.
func executionCoverage(x executionRecord) (coverageView, error) {
	v := coverageView{Coverage: x.Coverage, Execution: x.ID, Environment: x.Target(), Name: x.Name, Verdict: x.Verdict, Resources: x.Resources, Modules: map[string]*moduleCounts{}, Scenarios: map[string][]report.Status{}}
	bucket := func(id string) *moduleCounts {
		_, name := testscope.Ownership(id)
		if name == "" {
			name = "other"
		}
		if v.Modules[name] == nil {
			v.Modules[name] = &moduleCounts{}
		}
		return v.Modules[name]
	}
	add := func(id, scenario string, executed bool, status report.Status) {
		row := bucket(id)
		row.Recorded++
		if executed {
			row.Executed++
			if status == report.Pass {
				row.Passed++
			}
		}
		if executed && scenario != "" {
			v.Scenarios[scenario] = append(v.Scenarios[scenario], status)
		}
	}
	if x.Kind == "regression" || x.Kind == "full-matrix" {
		for _, t := range x.Final {
			if t.ScenarioID == "" {
				return v, fmt.Errorf("%s 缺少最终场景证据，请查看原始汇总", x.ID)
			}
			add(t.ID, t.ScenarioID, t.Executed, t.Status)
		}
	} else {
		for _, b := range x.Batches {
			var r report.Report
			if b.Source == "" || (x.Imported && !archivedPathAllowed(b.Source)) || readRecord(b.Source, &r) != nil || r.RunID != b.ID || (r.ExecutionID != "" && r.ExecutionID != x.ID) {
				return v, fmt.Errorf("%s 原始报告不可用或执行编号不匹配", b.ID)
			}
			for _, c := range r.Cases {
				if c.Status == report.Skip {
					continue
				}
				add(c.ID, c.ScenarioID, c.Executed(), c.Status)
			}
		}
	}
	if x.Adaptation != nil {
		for _, g := range x.Adaptation.Gaps {
			bucket(g.Case).Missing++
		}
	} else {
		for _, g := range x.Outside {
			bucket(g.Case).Outside++
		}
	}
	return v, nil
}

func coverageCommand(args []string, out, log io.Writer) int {
	f := flag.NewFlagSet("coverage", flag.ContinueOnError)
	f.SetOutput(log)
	strict := f.Bool("require-complete", false, "fail unless the frozen target passed and resources were released")
	format := f.String("format", "text", "text or json")
	if f.Parse(args) != nil || duplicateOption(args, "require-complete", "format") || f.NArg() == 0 || !oneOf(*format, "text", "json") {
		fmt.Fprintln(log, "usage: ./devtest coverage [--require-complete] [--format json] EXECUTION_ID ...")
		return 2
	}
	code := 0
	var views []coverageView
	for _, id := range f.Args() {
		if id == "" {
			return 2
		}
		x, err := queryExecution(id, "", "")
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		v, err := executionCoverage(x)
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		if *strict {
			if err := x.gateError(); err != nil {
				v.Rejection = err.Error()
				fmt.Fprintf(log, "%s · %v\n", x.ID, err)
				code = 2
			}
		}
		views = append(views, v)
	}
	if *format == "json" {
		if err := json.NewEncoder(out).Encode(views); err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		return code
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, v := range views {
		fmt.Fprintf(w, "%s · %s · %s · %s · %s\n", v.Execution, v.Environment, v.Name, v.Verdict, v.Resources)
		if v.Coverage != nil {
			fmt.Fprintln(w, v.Coverage.Line())
		}
		fmt.Fprintln(w, "模块\t记录项\t实际执行\t通过\t资源缺口\t未匹配 Case")
		for _, name := range slices.Sorted(maps.Keys(v.Modules)) {
			m := v.Modules[name]
			fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\n", name, m.Recorded, m.Executed, m.Passed, m.Missing, m.Outside)
		}
	}
	if len(views) > 1 {
		common := 0
		for sid := range views[0].Scenarios {
			if !slices.ContainsFunc(views[1:], func(v coverageView) bool { return len(v.Scenarios[sid]) == 0 }) {
				common++
			}
		}
		fmt.Fprintf(w, "各记录共有 %d 个不同场景 ID。未匹配 Case 单列，不能抵扣正式场景。\n", common)
	}
	if err := w.Flush(); err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	return code
}
