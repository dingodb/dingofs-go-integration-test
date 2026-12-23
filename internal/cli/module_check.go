package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/tabwriter"

	"dingofs-test/internal/runner"
	"dingofs-test/internal/testscope"
)

// Use the ordinary offline planner for every cell. Never infer coverage from
// translated terminal messages or substitute a different execution mode.
type caseAvailability struct {
	Case    string `json:"case"`
	Sample  bool   `json:"sample"`
	Status  string `json:"status"`
	Tasks   int    `json:"tasks"`
	Reason  string `json:"reason,omitempty"`
	Preview string `json:"preview,omitempty"`
}
type modulePlan struct {
	Details   []caseAvailability `json:"details,omitempty"`
	Plannable *int               `json:"plannable_cases,omitempty"`
	Module    string             `json:"module"`
	Mode      string             `json:"mode"`
	Total     int                `json:"total"`
	Cases     []string           `json:"cases"`
	Tasks     int                `json:"tasks"`
	Reason    string             `json:"reason,omitempty"`
}
type modulePlanKey struct{}

func collectModulePlan(ctx context.Context, items []runner.PlanItem) {
	p, _ := ctx.Value(modulePlanKey{}).(*modulePlan)
	if p == nil {
		return
	}
	for _, item := range items {
		if item.Applicability == "SKIP" || item.Applicability == "BLOCKED" {
			continue
		}
		p.Tasks++
		if !slices.Contains(p.Cases, item.CaseID) {
			p.Cases = append(p.Cases, item.CaseID)
		}
	}
	slices.Sort(p.Cases)
}

func checkModules(ctx context.Context, args []string, out, log io.Writer) int {
	f := flag.NewFlagSet("modules check", flag.ContinueOnError)
	f.SetOutput(log)
	module := f.String("module", "", "show registered cases and check individual selections")
	target := f.String("target", "", "public environment")
	client := f.String("client-binary", "", "include Dev using a local build")
	cache := f.String("cache-binary", "", "include the Dev cache build for distributed-cache")
	format := f.String("format", "text", "text or json")
	if f.Parse(args) != nil || f.NArg() != 0 || *target == "" || !oneOf(*format, "text", "json") || *cache != "" && *client == "" || duplicateOption(args, "module", "target", "client-binary", "cache-binary", "format") {
		fmt.Fprintln(log, "usage: ./devtest modules check --target NAME [--module ID] [--client-binary PATH [--cache-binary PATH]] [--format json]")
		return 2
	}
	empty := false
	f.Visit(func(o *flag.Flag) {
		if o.Value.String() == "" {
			empty = true
		}
	})
	if empty {
		fmt.Fprintln(log, "参数不能为空")
		return 2
	}
	if _, err := publicEnvironment(*target); err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	for _, path := range []string{*client, *cache} {
		if path == "" {
			continue
		}
		info, err := os.Stat(strings.TrimPrefix(path, "local:"))
		if err != nil || !info.Mode().IsRegular() {
			fmt.Fprintln(log, "需要有效的本地二进制文件", path)
			return 2
		}
	}
	c, err := testscope.Load()
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	if *module != "" {
		c.Modules, err = c.Select(nil, []string{*module})
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
	}
	modes := []string{"attached", "integration"}
	if *client != "" {
		modes = append(modes, "dev")
	}
	var rows []modulePlan
	for _, m := range c.Modules {
		for _, mode := range modes {
			if ctx.Err() != nil {
				return 130
			}
			cmd := []string{"plan", "--target", *target, "--" + mode, "--module", m.ID, "--summary"}
			if mode == "dev" {
				cmd = append(cmd, "--client-binary", *client)
				if *cache != "" && m.ID == "distributed-cache" {
					cmd = append(cmd, "--cache-binary", *cache)
				}
			}
			row := modulePlan{Module: m.ID, Mode: mode, Total: len(m.Cases), Cases: []string{}}
			var diag bytes.Buffer
			code := planOrRun(context.WithValue(ctx, modulePlanKey{}, &row), cmd, io.Discard, &diag, true)
			if code == 130 || ctx.Err() != nil {
				return 130
			}
			if code != 0 || row.Tasks == 0 {
				row.Cases = []string{}
				row.Tasks = 0
				lines := strings.Split(strings.TrimSpace(diag.String()), "\n")
				row.Reason = diagnosticText(lines[len(lines)-1])
				if row.Reason == "" {
					row.Reason = "未选中可执行样本"
				}
			}
			if *module != "" {
				if !row.detail(ctx, c, m, *target) {
					return 130
				}
			}
			rows = append(rows, row)
		}
	}
	if *format == "json" {
		if err := json.NewEncoder(out).Encode(rows); err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
	} else {
		fmt.Fprintf(out, "%s · 离线预演（未连接集群） · 选中用例数 / 模块用例数\n", *target)
		if *client == "" {
			fmt.Fprintln(out, "提供 --client-binary PATH 可同时检查 Dev")
		}
		table := tabwriter.NewWriter(out, 0, 4, 3, ' ', 0)
		fmt.Fprintln(table, "module\t"+strings.Join(modes, "\t"))
		for i, m := range c.Modules {
			fmt.Fprint(table, m.ID)
			for j := range modes {
				row := rows[i*len(modes)+j]
				fmt.Fprintf(table, "\t%d/%d", len(row.Cases), row.Total)
			}
			fmt.Fprintln(table)
		}
		if err := table.Flush(); err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		for _, r := range rows {
			if len(r.Details) > 0 {
				fmt.Fprintf(out, "\n%s · %s · 注册 %d，默认选中 %d，单例可规划 %d\n", r.Module, r.Mode, r.Total, len(r.Cases), *r.Plannable)
				for _, v := range r.Details {
					label := map[string]string{"SAMPLE": "默认样本", "AVAILABLE": "未抽样，可单选", "DEDICATED": "专项", "BLOCKED": "受限", "PARTIAL": "部分样本可用"}[v.Status]
					fmt.Fprintf(out, "  [%s] %s", label, v.Case)
					if v.Reason != "" {
						fmt.Fprint(out, " · ", v.Reason)
					}
					if v.Preview != "" {
						fmt.Fprint(out, " · ", v.Preview)
					}
					fmt.Fprintln(out)
				}
			}
			if r.Reason != "" {
				fmt.Fprintf(out, "未覆盖 %s · %s · %s\n", r.Module, r.Mode, r.Reason)
			}
		}
	}
	return 0
}

func dedicatedReason(c testscope.Catalog, id string) string {
	for _, r := range c.Excluded {
		if r.Case == id {
			return fmt.Sprintf("专项 %s · %s", r.Source, r.Reason)
		}
	}
	return ""
}

// Attached and Dev already use the full compatible selection for a module.
// Integration samples are narrower, so plan each explicit ID independently.
// A mixed-profile request is blocked if any of its original routes fail.
func (r *modulePlan) detail(ctx context.Context, c testscope.Catalog, m testscope.Module, target string) bool {
	r.Plannable = new(int)
	for _, id := range m.Cases {
		if ctx.Err() != nil {
			return false
		}
		v := caseAvailability{Case: id, Sample: slices.Contains(r.Cases, id), Status: "BLOCKED"}
		if r.Mode == "integration" {
			if !slices.ContainsFunc(c.Selections, func(route testscope.Route) bool { return route.Case == id }) {
				v.Status = "DEDICATED"
				v.Reason = dedicatedReason(c, id)
				if v.Reason == "" {
					v.Reason = "无普通自测路由，请查看 suites find --case " + id
				}
			} else {
				opt := []string{"plan", "--target", target, "--integration", "--case", id, "--summary"}
				var p modulePlan
				code := planOrRun(context.WithValue(ctx, modulePlanKey{}, &p), opt, io.Discard, io.Discard, true)
				if code == 130 || ctx.Err() != nil {
					return false
				}
				if code == 0 && len(p.Cases) == 1 && p.Cases[0] == id && p.Tasks > 0 {
					v.Tasks = p.Tasks
					v.Preview = "./devtest " + strings.Join(opt, " ")
				} else {
					v.Reason = p.Reason
					if v.Reason == "" {
						v.Reason = "该用例的默认场景未全部满足"
					}
					v.Preview = "./devtest cases profiles " + id + " --target " + target
					if v.Sample {
						v.Status = "PARTIAL"
					}
				}
			}
		} else if v.Sample {
			v.Tasks = 1
		} else if v.Reason = dedicatedReason(c, id); v.Reason != "" {
			v.Status = "DEDICATED"
		} else if r.Reason != "" {
			v.Reason = r.Reason
		} else if r.Mode == "dev" {
			v.Reason = "当前同机套件未包含此用例"
		} else {
			v.Reason = "已有挂载拓扑或套件不支持"
		}
		if v.Tasks > 0 {
			(*r.Plannable)++
			v.Status = "AVAILABLE"
			if v.Sample {
				v.Status = "SAMPLE"
			}
		}
		r.Details = append(r.Details, v)
	}
	return true
}
