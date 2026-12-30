package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"dingofs-test/internal/fault/external"
)

const faultUsage = `       dingofs-test-runner fault list [--environment FILE] [filters]
       dingofs-test-runner fault matrix|plan [--environment FILE] [filters]
       dingofs-test-runner fault precheck --environment FILE [filters]
       dingofs-test-runner fault status|baseline --environment FILE
       dingofs-test-runner fault run --environment FILE (--case ID | --suite FILE) [filters] --allow-external-fault [--allow-high-risk] [--output DIR]
       dingofs-test-runner fault recover --environment FILE --case ID --run-id ID --allow-external-fault [--allow-high-risk]
       filters: [--suite FILE] [--case ID ...] [--category TAG] [--run-level LEVEL]
       remount control: --workflow-go --case TC-FAULT-DUR-DIR-01 --remount-control
       external tool: --chaos-tool-path DIR or DINGOFS_CHAOS_TOOL_PATH
       reference workflows: DINGOFS_FAULT_REFERENCE_PATH (default ../auto/dingofs-integration-test)
`

func faultMain(ctx context.Context, args []string, out, log io.Writer) int {
	if len(args) == 0 || !oneOf(args[0], "list", "matrix", "plan", "precheck", "status", "baseline", "run", "recover") {
		fmt.Fprint(log, faultUsage)
		return 2
	}
	op := args[0]
	f := flag.NewFlagSet("fault "+op, flag.ContinueOnError)
	f.SetOutput(log)
	var sel external.Selection
	var path, root, output, run string
	var allow, high bool
	if op == "list" {
		f.StringVar(&path, "environment", "", "limit the catalog to applicable cases")
	} else {
		if op != "status" && op != "baseline" {
			f.BoolVar(&sel.WorkflowGo, "workflow-go", false, "use embedded Go workflows for historical cases")
		}
		if oneOf(op, "plan", "precheck", "run", "recover") {
			f.BoolVar(&sel.MDSSwitch, "mds-switch", false, "verify Client3 request rerouting and seven mutations in case 006")
			f.BoolVar(&sel.RemountControl, "remount-control", false, "replace the single MDS restart with a clean dual-client remount")
		}
		defaultEnv := ""
		if op == "plan" || op == "matrix" {
			defaultEnv = "configs/environments/dedicated/79-dingostore.yaml"
		}
		f.StringVar(&path, "environment", defaultEnv, "dedicated fault inventory")
		f.StringVar(&root, "chaos-tool-path", os.Getenv("DINGOFS_CHAOS_TOOL_PATH"), "external dingofs-chaos-tool checkout")
	}
	if op != "status" && op != "baseline" {
		f.Func("case", "external fault ID", func(id string) error { sel.IDs = append(sel.IDs, id); return nil })
		if op != "recover" {
			f.StringVar(&sel.Suite, "suite", "", "fault suite YAML")
			f.StringVar(&sel.Category, "category", "", "fault category or tag")
			f.StringVar(&sel.RunLevel, "run-level", "", "fault run level")
		}
	}
	if op == "run" || op == "recover" {
		f.BoolVar(&allow, "allow-external-fault", false, "authorize external fault operation")
		f.BoolVar(&high, "allow-high-risk", false, "authorize high-risk scenes")
	}
	if op == "recover" {
		f.StringVar(&run, "run-id", "", "original owner run ID")
	}
	if op == "run" || op == "baseline" {
		f.StringVar(&output, "output", "output/fault", "fault evidence directory")
	}
	if f.Parse(args[1:]) != nil || f.NArg() != 0 || op != "list" && path == "" ||
		op == "recover" && (!allow || run == "" || len(sel.IDs) != 1) ||
		op == "run" && (!allow || len(sel.IDs) == 0 && sel.Suite == "") ||
		(op == "run" || op == "baseline") && output == "" {
		fmt.Fprint(log, faultUsage)
		return 2
	}
	if op == "list" {
		items, err := sel.List(path)
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		for _, c := range items {
			if c.Reference != nil {
				c.Scene = c.Reference.Mode + " " + c.Reference.Source + " " + c.Reference.Bindings
			}
			fmt.Fprintf(out, "%s\t%s\t%s\thigh_risk=%t\t%s\t%v\n", c.ID, c.Name, c.Scene, c.HighRisk, c.RunLevel, c.Tags)
		}
		return 0
	}
	if op == "matrix" || op == "plan" {
		rows, err := sel.Matrix(path)
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		if op == "matrix" {
			return faultResult(out, log, rows, nil)
		}
		if rows[0].PlanOnly {
			selected := rows[:0]
			for _, row := range rows {
				if row.Applicable {
					selected = append(selected, row)
				}
			}
			if len(selected) == 0 {
				fmt.Fprintln(log, "selected fault cases are not applicable to this environment")
				return 2
			}
			return faultResult(out, log, selected, nil)
		}
	}
	if op == "status" {
		state, err := external.Status(ctx, path, root)
		return faultResult(out, log, state, err)
	}
	if op == "baseline" {
		sel.IDs = []string{"TC-FAULT-EXTERNAL-CHAOS-001"}
	}
	plans, err := sel.Preview(ctx, path, root)
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	if op == "run" || op == "recover" {
		for _, p := range plans {
			if p.HighRisk && !high {
				fmt.Fprintln(log, p.ID, "also requires --allow-high-risk")
				return 2
			}
		}
	}
	if op == "plan" {
		return faultResult(out, log, plans, nil)
	}
	var data any
	status := func(ctx context.Context) (external.State, error) { return external.Status(ctx, path, root) }
	err = withFaultSite(ctx, faultSiteSpec(), op, run, status, func(ctx context.Context) error {
		var err error
		switch op {
		case "precheck":
			data, err = external.Precheck(ctx, plans)
		case "recover":
			err = plans[0].Recover(ctx, run, allow, high)
			if err == nil {
				fmt.Fprintln(out, "recovered", run)
			}
		case "run", "baseline":
			var dir string
			if op == "baseline" {
				dir, err = plans[0].Baseline(ctx, output)
			} else {
				dir, err = external.Run(ctx, plans, output, allow, high)
			}
			if dir != "" {
				for _, name := range []string{"fault.json", "report.html"} {
					file := filepath.Join(dir, name)
					if _, e := os.Stat(file); e == nil {
						fmt.Fprintln(out, file)
					}
				}
			}
		}
		return err
	})
	return faultResult(out, log, data, err)
}

func faultResult(out, log io.Writer, data any, err error) int {
	if data != nil {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if e := enc.Encode(data); e != nil {
			fmt.Fprintln(log, e)
			return 1
		}
	}
	if err != nil {
		fmt.Fprintln(log, err)
		return 1
	}
	return 0
}
