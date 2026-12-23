package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dingofs-test/internal/report"
)

var noExecution = errors.New("没有匹配的执行记录，可用 ./devtest history --reindex 补录历史报告")

func selectRows(rows []executionSummary, id, run, target string, all bool) ([]executionSummary, error) {
	if id != "" && run != "" {
		return nil, fmt.Errorf("--execution 与 --run 只能选择一个")
	}
	if target != "" && !targetName.MatchString(target) {
		return nil, fmt.Errorf("无效的环境名")
	}
	if target != "" {
		target = canonicalTargetID(targetID(target))
	}
	var out []executionSummary
	for _, r := range rows {
		if target != "" && !slices.ContainsFunc(r.Targets, func(id string) bool { return canonicalTargetID(id) == target }) {
			continue
		}
		if id != "" && !strings.HasPrefix(r.ID, id) {
			continue
		}
		if run != "" {
			n := 0
			for _, v := range r.Runs {
				if strings.HasPrefix(v, run) {
					n++
				}
			}
			if n == 0 {
				continue
			}
			if n > 1 {
				return nil, fmt.Errorf("RunID 前缀不唯一，请使用完整 ID")
			}
		}
		if !all && id == "" && run == "" && (r.UID != os.Geteuid() || r.Finished.IsZero()) {
			continue
		}
		out = append(out, r)
	}
	if (id != "" || run != "") && len(out) > 1 {
		return nil, fmt.Errorf("编号前缀不唯一，请使用完整 ID")
	}
	return out, nil
}
func loadExecution(s executionSummary) (executionRecord, error) {
	var x executionRecord
	err := readRecord(filepath.Join(filepath.Dir(s.Page), "execution.json"), &x)
	if err == nil && x.ID != s.ID {
		err = fmt.Errorf("执行编号与索引不一致")
	}
	if err == nil {
		x.classify()
		if x.Coverage == nil {
			c := x.coverageSummary()
			x.Coverage = &c
		}
	}
	return x, err
}
func queryExecution(id, run, target string) (executionRecord, error) {
	rows, err := executionList()
	if err == nil {
		rows, err = selectRows(rows, id, run, target, false)
	}
	if err != nil {
		return executionRecord{}, err
	}
	if len(rows) == 0 {
		return executionRecord{}, noExecution
	}
	return loadExecution(rows[0])
}
func positionalID(args []string) (string, []string) {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		return args[0], args[1:]
	}
	return "", args
}
func executionCommand(action string, args []string, out, log io.Writer) int {
	f := flag.NewFlagSet("devtest "+action, flag.ContinueOnError)
	f.SetOutput(log)
	target := f.String("target", "", "集群名称或环境 ID")
	format := f.String("format", "text", "text 或 json")
	var pos, id, run, caseID string
	var failed, last, reindex, refresh bool
	var full, typ, scope, profile string
	limit := 10
	if action == "report" {
		pos, args = positionalID(args)
		f.StringVar(&id, "execution", "", "执行编号或唯一前缀")
		f.StringVar(&run, "run", "", "按子批次编号定位所属执行")
		f.StringVar(&caseID, "case", "", "用例 ID 或实例 ID")
		f.StringVar(&profile, "profile", "", "精确匹配 Profile")
		f.BoolVar(&failed, "failed", false, "所有失败、受阻或未判定项")
		f.BoolVar(&last, "last", false, "当前系统账号最近结束的执行（默认）")
	}
	if action == "history" {
		f.StringVar(&full, "import-full", "", "收录已完成的分阶段全量回归")
		f.StringVar(&typ, "type", "", "devtest、integration 或 regression")
		f.StringVar(&scope, "scope", "", "case、suite 或 run")
		f.StringVar(&caseID, "case", "", "精确匹配用例 ID")
		f.StringVar(&profile, "profile", "", "精确匹配 Profile")
		f.IntVar(&limit, "limit", 10, "显示最近 N 条记录")
		f.BoolVar(&refresh, "refresh-index", false, "刷新执行列表和首页，补录可核实的中断批次")
		f.BoolVar(&reindex, "reindex", false, "补录本工作区的旧报告并刷新索引")
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if f.NArg() != 0 || limit < 1 || !oneOf(*format, "text", "json") || pos != "" && id != "" || last && (pos != "" || id != "" || run != "") {
		f.Usage()
		return 2
	}
	if pos != "" {
		id = pos
	}
	var err error
	if action == "report" {
		var x executionRecord
		x, err = queryExecution(id, run, *target)
		if err == nil {
			err = x.show(caseID, profile, failed, *format, out)
		}
	} else {
		var rows []executionSummary
		if !oneOf(typ, "", "devtest", "integration", "regression") || !oneOf(scope, "", "case", "suite", "run") || full != "" && (reindex || refresh) || refresh && reindex {
			f.Usage()
			return 2
		}
		if full != "" {
			err = importFull(full)
		} else if refresh {
			err = withCatalogLock(refreshExecutionIndex)
		} else if reindex {
			err = importExecutions(log)
		}
		if err == nil {
			if action == "status" {
				rows, err = activeExecutions()
			} else {
				rows, err = executionList()
			}
		}
		if err == nil {
			rows, err = selectRows(rows, "", "", *target, true)
		}
		if err == nil {
			if action == "history" {
				rows = slices.DeleteFunc(rows, func(s executionSummary) bool {
					return typ != "" && s.Type != typ || scope != "" && s.Scope != scope || !s.matchesTask(caseID, profile)
				})
				rows = rows[:min(limit, len(rows))]
			}
			if *format == "json" {
				err = json.NewEncoder(out).Encode(append([]executionSummary{}, rows...))
			} else {
				if len(rows) == 0 {
					fmt.Fprintln(out, "暂无记录")
				}
				for _, s := range rows {
					count := fmt.Sprintf("%d/%d", s.Passed(), s.Total())
					if action == "status" {
						count = "进度未知"
						if p := s.Progress; p != nil {
							unit := "执行项"
							if p.Unit == "batch" {
								unit = "批次"
							}
							count = fmt.Sprintf("已记录 %d/%d %s", p.Recorded, p.Total, unit)
							if len(p.Running) > 0 {
								count += " · 执行中 " + strings.Join(p.Running, ", ")
							}
						}
					}
					fmt.Fprintf(out, "%s  %s  %-12s  %s  %s  %s  %s\n", s.Time(), s.Short(), s.Verdict, count, strings.Join(s.Targets, ","), s.Type+"/"+s.Scope+"  "+s.Name, s.Page)
				}
			}
		}
	}
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	return 0
}

func (x executionRecord) show(caseID, profile string, failed bool, format string, out io.Writer) error {
	if format == "json" && !failed && caseID == "" && profile == "" {
		return json.NewEncoder(out).Encode(x)
	}
	var tasks []taskRecord
	candidates := x.tasks()
	// A regression controller has logical tasks. Instance IDs refer to an
	// individual attempt and are available on the child batches only.
	if x.Kind == "regression" && clientRunID.MatchString(caseID) {
		candidates = nil
		for _, batch := range x.Batches {
			candidates = append(candidates, batch.Cases...)
		}
	}
	for _, row := range candidates {
		if profile != "" && row.Profile != profile {
			continue
		}
		if caseID != "" && row.ID != caseID && row.Instance != caseID {
			continue
		}
		if failed && (row.Status == report.Pass || row.Status == report.Observed || row.Status == report.Skip) {
			continue
		}
		tasks = append(tasks, row)
	}
	if profile != "" && len(tasks) == 0 {
		return fmt.Errorf("找不到匹配项 Case=%s Profile=%s", caseID, profile)
	}
	if caseID != "" && len(tasks) == 0 {
		return fmt.Errorf("找不到匹配用例 %s", caseID)
	}
	if format == "json" {
		return json.NewEncoder(out).Encode(struct {
			executionSummary
			Cases      []taskRecord `json:"cases"`
			Problems   []string     `json:"problems,omitempty"`
			Adaptation *runCoverage `json:"adaptation,omitempty"`
			Outside    []scopeGap   `json:"outside,omitempty"`
		}{x.executionSummary, tasks, x.Problems, x.Adaptation, x.Outside})
	}
	fmt.Fprintf(out, "%s · %s · %s · %s · %s/%s\n执行 %s  通过 %d/%d  资源 %s  耗时 %s\n报告 %s\n", x.Time(), strings.Join(x.Targets, ","), x.Name, x.Verdict, x.Type, x.Scope, x.ID, x.Passed(), x.Total(), x.Resources, x.Duration(), x.Page)
	if x.Coverage != nil {
		fmt.Fprintln(out, x.Coverage.Line())
	}
	if a := x.Adaptation; a != nil {
		fmt.Fprintf(out, "目标 %d 项，实际执行 %d 项，覆盖率 %.2f%%，环境缺口 %d 项\n", a.Target, a.Executed, a.Ratio(), len(a.Gaps))
	}
	if x.RetryHint != "" {
		fmt.Fprintln(out, x.RetryHint)
	}
	if !failed && caseID == "" && profile == "" {
		for _, g := range x.Outside {
			fmt.Fprintf(out, "未覆盖 %s · %s · %s\n", g.Module, g.Case, g.Reason)
		}
	}
	for _, msg := range x.Problems {
		fmt.Fprintln(out, "提示", msg)
	}
	for _, c := range tasks {
		if !failed && caseID == "" && profile == "" && c.Status == report.Pass {
			continue
		}
		fmt.Fprintln(out, c.Status, c.ID, c.Profile, c.Instance, c.Actor, c.Step, c.Check, c.Reason)
		if c.Expected != "" || c.Actual != "" {
			fmt.Fprintln(out, "预期", c.Expected, "实际", c.Actual)
		}
	}
	if caseID != "" {
		q := clientQuery{caseID: caseID, taskProfile: profile}
		if e := q.showExecution(x, out); e != nil && !errors.Is(e, noClientRows) {
			return e
		}
	}
	if failed && len(tasks) == 0 {
		fmt.Fprintln(out, "无异常用例记录，整体结论以执行状态为准")
	}
	return nil
}

// Use the captured, sanitized views. This also supports worker exports and
// retained summaries after the original journal has been archived.
func (q clientQuery) showExecution(x executionRecord, out io.Writer) error {
	var results []json.RawMessage
	var buf bytes.Buffer
	for _, b := range x.Batches {
		if q.run != "" && !strings.HasPrefix(b.ID, q.run) {
			continue
		}
		var selected []report.ClientView
		sessionOnly := false
		for i, v := range b.Clients {
			if q.caseID != "" {
				ok := false
				for _, c := range b.Cases {
					if (q.taskProfile == "" || c.Profile == q.taskProfile) && (c.ID == q.caseID || c.Instance == q.caseID) && slices.Contains(c.Clients, i) {
						ok = true
						sessionOnly = sessionOnly || c.SessionOnly
					}
				}
				if !ok {
					continue
				}
			}
			selected = append(selected, v)
		}
		var part bytes.Buffer
		if err := q.render(b.ID, filepath.Dir(b.Source), selected, sessionOnly, &part); err != nil {
			if errors.Is(err, noClientRows) {
				continue
			}
			return err
		}
		if q.format == "json" {
			results = append(results, part.Bytes())
		} else {
			buf.Write(part.Bytes())
		}
	}
	if q.format == "json" && len(results) > 0 {
		if len(results) == 1 {
			return json.NewEncoder(out).Encode(results[0])
		}
		return json.NewEncoder(out).Encode(results)
	}
	if buf.Len() == 0 {
		return noClientRows
	}
	_, err := io.Copy(out, &buf)
	return err
}

var noClientRows = errors.New("没有匹配的客户端启动记录，可能尚未启动或未采集")
