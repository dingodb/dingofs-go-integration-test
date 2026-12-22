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
type modulePlan struct {
	Module string   `json:"module"`
	Mode   string   `json:"mode"`
	Total  int      `json:"total"`
	Cases  []string `json:"cases"`
	Tasks  int      `json:"tasks"`
	Reason string   `json:"reason,omitempty"`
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
	target := f.String("target", "", "public environment")
	client := f.String("client-binary", "", "include Dev using a local build")
	cache := f.String("cache-binary", "", "include the Dev cache build for distributed-cache")
	format := f.String("format", "text", "text or json")
	if f.Parse(args) != nil || f.NArg() != 0 || *target == "" || !oneOf(*format, "text", "json") || *cache != "" && *client == "" || duplicateOption(args, "target", "client-binary", "cache-binary", "format") {
		fmt.Fprintln(log, "usage: ./devtest modules check --target NAME [--client-binary PATH [--cache-binary PATH]] [--format json]")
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
