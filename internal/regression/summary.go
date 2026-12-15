package regression

import (
	"bytes"
	"encoding/json"
	"html/template"
	"path/filepath"
	"time"

	"dingofs-test/internal/report"
)

type row struct {
	Batch    int           `json:"batch"`
	Source   string        `json:"source"`
	Profile  string        `json:"profile"`
	Case     string        `json:"case"`
	Group    string        `json:"group"`
	First    report.Status `json:"first"`
	Last     report.Status `json:"last"`
	Verdict  report.Status `json:"verdict"`
	Executed bool          `json:"executed"`
	Attempts int           `json:"attempts"`
	Known    string        `json:"known_issue,omitempty"`
	Reason   string        `json:"reason,omitempty"`
}

type Summary struct {
	First           map[report.Status]int    `json:"first_task_counts"`
	FirstExecuted   int                      `json:"first_executed_tasks"`
	ResumeArgs      []string                 `json:"resume_args,omitempty"`
	Latest          map[report.Status]int    `json:"latest_task_counts"`
	Problem         string                   `json:"controller_error,omitempty"`
	Cancelled       bool                     `json:"cancelled,omitempty"`
	RunID           string                   `json:"run_id"`
	ExitCode        int                      `json:"exit_code"`
	Statuses        map[report.Status]int    `json:"task_counts"`
	Cases           map[string]report.Status `json:"cases"`
	CaseCounts      map[report.Status]int    `json:"case_counts"`
	ExecutedCases   int                      `json:"executed_cases"`
	ExecutedTasks   int                      `json:"executed_tasks"`
	ExecutedPairs   int                      `json:"executed_case_profiles"`
	Tasks           []row                    `json:"tasks"`
	Known           int                      `json:"known_failures"`
	NewFailures     int                      `json:"new_failures"`
	CleanupProblems int                      `json:"unverified_cleanups"`
	Recovered       int                      `json:"passed_after_retry"`
	FirstTime       time.Duration            `json:"initial_duration_ns"`
	RetryTime       time.Duration            `json:"retry_duration_ns"`
	Mounts          int                      `json:"ready_mounts"`
	Unmounts        int                      `json:"released_mounts"`
}

const pendingStatus report.Status = "PENDING"

func severity(s report.Status) int {
	switch s {
	case report.Pass:
		return 1
	case report.Observed:
		return 2
	case report.Inconclusive:
		return 3
	case pendingStatus, report.Skip:
		return 4
	case report.Blocked:
		return 5
	case report.Error, report.Timeout, report.CancelledStatus:
		return 6
	case report.Fail:
		return 7
	default:
		return 8
	}
}
func (s *State) summary() Summary {
	x := Summary{First: map[report.Status]int{}, RunID: s.ID, Problem: s.Problem, Cancelled: s.Cancelled, Latest: map[report.Status]int{}, Statuses: map[report.Status]int{}, Cases: map[string]report.Status{}, CaseCounts: map[report.Status]int{}}
	cases := map[string]bool{}
	pairs := map[[2]string]bool{}
	starts := map[int]int{}
	for i, b := range s.Plan.Batches {
		starts[i+1] = len(x.Tasks)
		for _, t := range b.Tasks {
			v := row{Batch: i + 1, Source: filepath.Base(b.Config) + "/" + b.Suite, Case: t.Case, Profile: t.Profile, Group: t.Group, First: pendingStatus, Last: pendingStatus, Verdict: pendingStatus}
			if t.Unsupported != "" {
				v.First = report.Blocked
				v.Last = report.Blocked
				v.Verdict = report.Blocked
				v.Reason = t.Unsupported
			}
			x.Tasks = append(x.Tasks, v)
		}
	}
	infra := s.Problem != ""
	for _, a := range s.Attempts {
		if a.Ended.IsZero() {
			continue
		}
		if a.Cleanup == "unverified" {
			x.CleanupProblems++
			infra = true
		}
		if a.Kind == "initial" {
			x.FirstTime += a.Ended.Sub(a.Started)
		} else {
			x.RetryTime += a.Ended.Sub(a.Started)
		}
		x.Mounts += a.Efficiency.ReadyMounts
		x.Unmounts += a.Efficiency.ReleasedMounts
		allFinal := true
		for k, r := range a.Results {
			v := &x.Tasks[starts[a.Batch]+a.Indices[k]]
			if v.Attempts == 0 {
				v.First = r.Status
				if r.Executed {
					x.FirstExecuted++
				}
			}
			v.Attempts++
			v.Last = r.Status
			v.Executed = v.Executed || r.Executed
			if r.Status != report.Pass && r.Status != report.Observed && r.Status != report.Fail {
				allFinal = false
			}
			// A later pass or known issue cannot erase a new assertion failure.
			if v.Verdict != report.Fail || r.Status == report.Fail && r.Known == "" {
				v.Verdict = r.Status
				v.Known = r.Known
				v.Reason = r.Reason
			}
		}
		if a.EvidenceError || allFinal && a.Problem != "" {
			infra = true
		}
	}
	for _, v := range x.Tasks {
		if v.Executed {
			x.ExecutedTasks++
			cases[v.Case] = true
			pairs[[2]string{v.Case, v.Profile}] = true
		}
		if v.Attempts > 1 && v.First != report.Pass && v.Last == report.Pass {
			x.Recovered++
		}
		x.First[v.First]++
		x.Statuses[v.Verdict]++
		x.Latest[v.Last]++
		switch v.Last {
		case report.Blocked, report.Timeout, report.CancelledStatus, report.Error:
			infra = true
		}
		if old, ok := x.Cases[v.Case]; !ok || severity(v.Verdict) > severity(old) {
			x.Cases[v.Case] = v.Verdict
		}
		switch v.Verdict {
		case report.Pass:
		case report.Fail:
			if v.Known != "" {
				x.Known++
			} else {
				x.NewFailures++
			}
		case report.Inconclusive, report.Observed, pendingStatus, report.Skip:
			if x.ExitCode == 0 {
				x.ExitCode = 3
			}
		default:
			infra = true
		}
	}
	x.ExecutedCases = len(cases)
	x.ExecutedPairs = len(pairs)
	for _, status := range x.Cases {
		x.CaseCounts[status]++
	}
	if x.NewFailures+x.Known > 0 {
		x.ExitCode = 1
	}
	if infra {
		x.ExitCode = 2
	}
	if s.Ended.IsZero() && x.ExitCode == 0 {
		x.ExitCode = 3
	}
	if s.Cancelled {
		x.ExitCode = 130
	}
	s.checkRelease(&x)
	if x.ExitCode != 0 && validID.MatchString(s.ID) && x.CleanupProblems == 0 {
		for i, b := range s.Plan.Batches {
			if len(pending(b, s.latest(i+1), true)) != 0 {
				x.ResumeArgs = []string{"resume", "--run-id", s.ID, "--retry-failed"}
				break
			}
		}
	}
	return x
}

type view struct {
	Summary
	Plan     Plan      `json:"plan"`
	Binary   string    `json:"runner_sha256"`
	Start    time.Time `json:"started_at"`
	End      time.Time `json:"finished_at,omitzero"`
	Attempts []Attempt `json:"attempts"`
}

func (s *State) publish(dir string) error {
	v := view{s.summary(), s.Plan, s.Binary, s.Started, s.Ended, append([]Attempt(nil), s.Attempts...)}
	for i, a := range v.Attempts {
		if a.Path != "" {
			rel, err := filepath.Rel(dir, a.Path)
			if err != nil {
				return err
			}
			v.Attempts[i].Path = rel
		}
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err = report.AtomicWrite(dir, "report.json", data); err != nil {
		return err
	}
	var page bytes.Buffer
	if err = htmlReport.Execute(&page, v); err != nil {
		return err
	}
	return report.AtomicWrite(dir, "report.html", page.Bytes())
}

var htmlReport = template.Must(template.New("regression").Funcs(template.FuncMap{
	"duration": func(a Attempt) string {
		if a.Ended.IsZero() {
			return "进行中"
		}
		return a.Ended.Sub(a.Started).Round(time.Millisecond).String()
	},
	"batch": func(p Plan, i int) Batch { return p.Batches[i-1] },
	"base":  filepath.Base,
}).Parse(`<!doctype html><html lang="zh"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>DingoFS {{if .Plan.Release}}发布必测{{else}}全量回归{{end}} · {{.Plan.EnvironmentID}}</title>
<style>
body{font:15px/1.55 system-ui;color:#142f42;background:#f4f7fa;padding:2vw;margin:auto;max-width:1480px}
h1,h2{letter-spacing:.02em}header{border-left:6px solid #187b76;padding:4px 20px;background:white}
table{font-size:14px;width:100%;border-collapse:collapse;background:white}td,th{text-align:left;padding:8px;border-bottom:1px solid #dde5ea;overflow-wrap:anywhere}th{background:#e4edf4}
.FAIL,.ERROR,.TIMEOUT,.unverified{color:#b22928;font-weight:bold}.PASS,.ready{color:#126956}.BLOCKED,.INCONCLUSIVE,.PENDING{color:#925500}
a{color:#165994}details{margin:1em 0}summary{font-size:18px;cursor:pointer}small{color:#566d79}
</style>
<header><h1>{{.Plan.EnvironmentID}} · {{if .Plan.Release}}发布必测{{else}}全量回归{{end}}</h1>
{{with .Plan.Release}}<details><summary>范围外单列 {{.Diagnostics}} 项诊断、{{.Gaps}} 项能力缺口，均未计入通过</summary>
<table><tr><th>用例</th><th>环境组合</th><th>原因</th></tr>{{range .Excluded}}<tr><td>{{.Case}}</td><td>{{.Profile}}</td><td>{{if .Unsupported}}{{.Unsupported}}{{else}}仅观察{{end}}</td></tr>{{end}}</table></details>{{end}}
<p>{{if .End.IsZero}}执行中{{else}}本轮结束 · 退出码 {{.ExitCode}}{{end}} · {{.RunID}} · <a href="report.json">下载 JSON</a></p>
<p>已执行 {{.ExecutedCases}} / {{.Plan.Unique}} 个独立用例 · {{.ExecutedPairs}} / {{.Plan.Pairs}} 个用例与配置组合 · {{.ExecutedTasks}} / {{.Plan.Tasks}} 个套件任务</p>
<p>新失败 {{.NewFailures}} · 已知问题 {{.Known}} · 补测通过 {{.Recovered}} · 清理未确认 {{.CleanupProblems}}</p>
<p>首次执行累计 {{.FirstTime}} · 补测累计 {{.RetryTime}} · 挂载 {{.Mounts}} · 卸载 {{.Unmounts}}</p></header>
{{if .Problem}}<p class="ERROR">{{.Problem}}</p>{{end}}
<p>按用例统计　{{range $k,$v:=.CaseCounts}}<b class="{{$k}}">{{$k}} {{$v}}</b>　{{end}}</p>
<p>首轮启动 {{.FirstExecuted}} / {{.Plan.Tasks}}　{{range $k,$v:=.First}}<b class="{{$k}}">{{$k}} {{$v}}</b>　{{end}}</p>
{{if .ResumeArgs}}<p>复测候选命令 <code>dingofs-test-runner{{range .ResumeArgs}} {{.}}{{end}}</code>。执行前复核环境和所需权限，已知失败保留。</p>{{end}}
<p>按任务统计　{{range $k,$v:=.Statuses}}<b class="{{$k}}">{{$k}} {{$v}}</b>　{{end}}</p>
<p>最近一次执行　{{range $k,$v:=.Latest}}<b class="{{$k}}">{{$k}} {{$v}}</b>　{{end}}</p>
<small>执行覆盖按实际启动的步骤统计。断言失败始终保留，已知问题仍计入失败。诊断观测单列。</small>
{{define "head"}}<tr><th>批次与套件</th><th>用例</th><th>环境组合</th><th>首轮 → 最新</th><th>结论</th><th>说明</th></tr>{{end}}
{{define "row"}}<tr><td>{{.Batch}} · {{.Source}}</td><td>{{.Case}}</td><td>{{.Profile}}</td><td>{{.First}} → {{.Last}}</td><td class="{{.Verdict}}">{{.Verdict}}</td><td>{{if .Known}}已知问题 {{.Known}} · {{end}}{{.Reason}}</td></tr>{{end}}
<h2>新失败</h2><table>{{template "head"}}{{range .Tasks}}{{if and (eq .Verdict "FAIL") (not .Known)}}{{template "row" .}}{{end}}{{end}}</table>
<h2>已知问题</h2><table>{{template "head"}}{{range .Tasks}}{{if .Known}}{{template "row" .}}{{end}}{{end}}</table>
<h2>阻塞、异常与证据不足</h2><table>{{template "head"}}{{range .Tasks}}{{if and (ne .Verdict "PASS") (ne .Verdict "OBSERVED") (ne .Verdict "FAIL") (ne .Verdict "PENDING")}}{{template "row" .}}{{end}}{{end}}</table>
<details><summary>全部任务与诊断观测</summary><table>{{template "head"}}{{range .Tasks}}{{template "row" .}}{{end}}</table></details>
<h2>执行记录与资源回收</h2><table><tr><th>批次</th><th>路由与套件</th><th>轮次</th><th>耗时</th><th>并发峰值 / 配置</th><th>挂载 / 卸载</th><th>清理</th><th>证据及异常</th></tr>
{{range .Attempts}}{{$b:=batch $.Plan .Batch}}<tr><td>{{.Batch}}</td><td>{{$b.Route}} · {{base $b.Config}}/{{$b.Suite}}</td><td>{{.Kind}}</td><td>{{duration .}}</td>
<td>组 {{.PeakGroups}} / {{$b.GroupJobs}}<br>用例 {{.PeakJobs}} / {{$b.Jobs}}</td><td>{{.Efficiency.ReadyMounts}} / {{.Efficiency.ReleasedMounts}}</td><td class="{{.Cleanup}}">{{.Cleanup}}</td>
<td>{{if .Path}}<a href="{{.Path}}">子报告</a>{{end}} {{.Problem}} {{.Remote}} {{.LockOwner}}</td></tr>{{end}}</table></html>`))
