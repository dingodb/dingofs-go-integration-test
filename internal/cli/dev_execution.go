package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/evidence"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/steptrace"
)

type executionKey struct{}
type devExecution struct {
	RetryPage      string        `json:"-"`
	Diagnosis      *devDiagnosis `json:",omitempty"`
	PreviousBuilds []retryBuild  `json:",omitempty"`
	RetryOf        string        `json:",omitempty"`
	RetryHint      string        `json:",omitempty"`
	retry          *retryRecipe

	Request                *requestCoverage `json:",omitempty"`
	VerifiedCachePaths     int
	ID, State, Phase, Root string
	Environment            string
	Statuses               map[report.Status]int
	Pending                []steptrace.Record
	Completed              []completedStep `json:",omitempty"`
	saveErr                error
	Started, Finished      time.Time
	ExitCode               int
	Scope                  []string
	Planned                []plannedSelection
	Pair                   *report.MountPair
	Checks                 []buildCheck
	Workspaces             []*workspace
	Batches                []devBatch
	Problems               []string
	Verified               map[string]int
	dir                    string
	required               map[string]bool
}
type plannedSelection struct {
	Suite, Profile string
	Cases          []string
	Tasks          int
	Components     []string
}
type workspace struct {
	Host, Identity, State string
	ep                    executor.RemoteEndpoint
}
type buildCheck struct {
	address                                   string
	Host, Component, Binary, Expected, Actual string
	Defaults, Requested, Overrides            map[string]string
}
type devBatch struct {
	RunID, HTML, Suite                      string
	LockEnvironment, LockStatus, LockReason string
	Clean                                   bool
	Groups                                  []report.GroupResult
	Mounts                                  []report.AttachedMount
	Cases                                   []devCase
	Problems                                []string
}
type devCase struct {
	Clients                                                []report.ClientView `json:",omitempty"`
	Profile                                                string
	CacheGroup                                             string                        `json:",omitempty"`
	Bindings                                               []report.CacheBindingEvidence `json:",omitempty"`
	Paths                                                  []devCachePath                `json:",omitempty"`
	LocalPath                                              *cachepath.LocalEvidence      `json:",omitempty"`
	Sources                                                []report.SelectionSource
	CacheUse                                               string
	ID, Module, Group, Session, Scenario, Instance, Reason string
	Status                                                 report.Status
	Steps                                                  []steptrace.Record
	Assertions                                             []report.CheckResult
	Launches                                               []devLaunch
}
type devLaunch struct {
	Parameters                     []devParameter `json:",omitempty"`
	Verified                       bool
	Component, Host, Role, Version string
	Proof                          executor.LaunchProof
	Base, Generated                map[string]string
}

func currentExecution(ctx context.Context) *devExecution {
	x, _ := ctx.Value(executionKey{}).(*devExecution)
	return x
}
func newExecution(scope []string) (*devExecution, error) {
	x := &devExecution{ID: runner.ID(), Statuses: map[report.Status]int{}, State: "INCOMPLETE", Started: time.Now().UTC(), Scope: scope, Phase: "选择与配置", Verified: map[string]int{}, required: map[string]bool{}}
	x.dir = filepath.Join(devReportRoot, x.ID)
	if err := privateTree(devReportRoot); err != nil {
		return nil, err
	}
	if err := os.Mkdir(x.dir, 0700); err != nil {
		return nil, err
	}
	return x, x.save()
}
func (x *devExecution) problem(e error) {
	if e == nil || x == nil {
		return
	}
	msg, _ := configfile.RedactConsole([]byte(e.Error()))
	if msg == "" {
		msg = "诊断过长或包含敏感信息，已隐藏"
	}
	x.Problems = append(x.Problems, msg)
}
func (x *devExecution) save() error {
	x.Diagnosis = x.diagnosis()
	data, err := json.MarshalIndent(x, "", "  ")
	if err != nil {
		return err
	}
	if err = report.AtomicWrite(x.dir, "report.json", data); err != nil {
		return err
	}
	var b bytes.Buffer
	if err = devPage.Execute(&b, x); err != nil {
		return err
	}
	return report.AtomicWrite(x.dir, "report.html", b.Bytes())
}
func (x *devExecution) finish(code int, log io.Writer) int {
	if x.saveErr != nil {
		x.problem(x.saveErr)
		code = 2
	}
	if code == 0 && len(x.Pending) > 0 {
		x.Problems = append(x.Problems, "存在未确认结束的步骤")
	}
	if code == 0 && len(x.Problems) > 0 {
		code = 2
	}
	if code == 0 {
		for k := range x.required {
			if x.Verified[k] == 0 {
				x.Problems = append(x.Problems, k+" 未发现使用本次构建或参数的成功场景")
				code = 3
			}
		}
		if len(x.Planned) == 0 || len(x.Planned) != len(x.Batches) {
			code = 3
		}
	}
	if q := x.Request; q != nil {
		if code == 0 && q.Passed != len(q.Required) {
			x.Problems = append(x.Problems, "必测场景未全部通过")
			code = 3
		}
		q.State = "INCOMPLETE"
		if code == 0 {
			q.State = "COMPLETE"
		} else if code == 2 && len(x.Batches) == 0 {
			q.State = "BLOCKED"
		}
		fmt.Fprintf(log, "请求达成 %s · %d/%d 个场景通过 · 另有 %d 个模块用例未选中\n", q.State, q.Passed, len(q.Required), len(q.Outside))
	}
	if code == 0 {
		for _, w := range x.Workspaces {
			_, err := executor.DevWorkspace(context.Background(), w.ep, x.Root, w.Identity)
			if err != nil {
				w.State = "回收未确认"
				x.problem(err)
				code = 2
			} else {
				w.State = "已清理"
			}
		}
	}
	if code == 0 {
		x.Phase = "执行和回收完成"
	}
	x.ExitCode = code
	x.State = map[int]string{0: "PASS", 1: "FAIL", 2: "BLOCKED", 3: "INCOMPLETE", 130: "INTERRUPTED"}[code]
	if code == 2 && len(x.Batches) > 0 {
		x.State = "ERROR"
	}
	if x.State == "" {
		x.State = "ERROR"
	}
	x.Finished = time.Now().UTC()
	if x.retry != nil && x.Request != nil && slices.ContainsFunc(x.Request.Required, func(i requestItem) bool { return i.Status == string(report.Fail) }) {
		if err := x.persistRetry(); err != nil {
			x.RetryHint = "无法自动重跑 · " + err.Error()
		} else {
			x.RetryHint = "./devtest rerun " + x.ID
		}
		fmt.Fprintln(log, x.RetryHint)
	}
	if x.RetryOf != "" && x.Request != nil {
		for _, item := range x.Request.Required {
			fmt.Fprintf(log, "重跑 %s / %s · FAIL → %s\n", item.Case, item.Profile, item.Status)
		}
	}
	if err := x.save(); err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	fmt.Fprintf(log, "选测结果 %s · %v", x.State, x.Statuses)
	if len(x.Checks) > 0 {
		fmt.Fprintf(log, " · 已核实进程的通过场景：客户端 %d，独立缓存 %d", x.Verified["client"], x.Verified["cache"])
	}
	fmt.Fprintln(log, "\n报告", filepath.Join(x.dir, "report.html"))
	if code != 0 && len(x.Workspaces) > 0 {
		fmt.Fprintln(log, "保留排障目录", x.Root)
	}
	return code
}
func (x *devExecution) reserve(ctx context.Context, d *config.Development, targets []runner.DevelopmentTarget) error {
	if d == nil {
		return nil
	}
	x.Root = d.Root
	x.Phase = "准备私有目录"
	seen := map[string]bool{}
	for _, t := range targets {
		if seen[t.Endpoint.Host] {
			continue
		}
		seen[t.Endpoint.Host] = true
		id, err := executor.DevWorkspace(ctx, t.Endpoint, d.Root, "")
		if err != nil || id == "" {
			return fmt.Errorf("%s workspace %s: %v", t.Host, d.Root, err)
		}
		x.Workspaces = append(x.Workspaces, &workspace{Host: t.Host, Identity: id, State: "保留", ep: t.Endpoint})
	}
	x.Phase = "分发构建"
	return x.save()
}
func (x *devExecution) inspect(ctx context.Context, d *config.Development, targets []runner.DevelopmentTarget) error {
	if d == nil {
		return nil
	}
	x.Phase = "检查程序和启动参数"
	d.Client.Pins = map[string]string{}
	d.Cache.Pins = map[string]string{}
	for _, t := range targets {
		c := &d.Client
		if t.Component == "cache" {
			c = &d.Cache
		}
		if c.Requested() {
			x.required[t.Component] = true
		}
		key := t.Endpoint.Host + "\x00" + t.Binary
		if c.Pins[key] != "" {
			continue
		}
		req := map[string]string{}
		for k, v := range c.Flags {
			req[k] = v.Literal
		}
		digest, defaults, err := executor.InspectDevBuild(ctx, t.Endpoint, t.Binary, slices.Sorted(maps.Keys(req)))
		expected := c.SHA256
		if expected == "" {
			expected = digest
		}
		x.Checks = append(x.Checks, buildCheck{t.Endpoint.Host, t.Host, t.Component, t.Binary, expected, digest, defaults, configfile.Redact(req), t.Flags})
		if err != nil {
			return fmt.Errorf("%s %s %s: %w", t.Host, t.Component, t.Binary, err)
		}
		if digest != expected {
			return fmt.Errorf("%s %s SHA-256 mismatch", t.Host, t.Component)
		}
		if c.Binary != "" {
			for _, pin := range c.Pins {
				if pin != digest {
					return fmt.Errorf("%s %s SHA-256 differs between hosts", t.Host, t.Component)
				}
			}
		}
		c.Pins[key] = digest
	}
	return x.save()
}
func flags(s *configfile.Snapshot) map[string]string {
	if s == nil {
		return nil
	}
	return configfile.Redact(s.Flags)
}

type completedStep struct {
	Step steptrace.Record
	File string
}

// Run serializes callbacks. Keep summaries in the checkpoint and write each
// completed operation list once. Earlier batches have their own linked HTML.
func (x *devExecution) checkpoint(s steptrace.Record) {
	if x.saveErr != nil {
		return
	}
	s = safeStep(s)
	same := func(p steptrace.Record) bool {
		return p.Identity == s.Identity && p.ID == s.ID && p.Attempt == s.Attempt && p.ParentID == s.ParentID
	}
	x.Pending = slices.DeleteFunc(x.Pending, same)
	if s.Status == "START" {
		s.Status = "UNKNOWN"
		x.Pending = append(x.Pending, s)
	} else {
		var path string
		if len(s.HelperEvents) > 0 {
			var buf bytes.Buffer
			if err := devPage.ExecuteTemplate(&buf, "step", s); err != nil {
				x.saveErr = err
				return
			}
			path = fmt.Sprintf("step-%x.html", sha256.Sum256(buf.Bytes()))
			if err := report.AtomicWrite(x.dir, path, buf.Bytes()); err != nil {
				x.saveErr = err
				return
			}
			s.HelperEvents = nil
		}
		x.Completed = append(x.Completed, completedStep{s, path})
	}
	live := *x
	live.Batches = slices.Clone(x.Batches)
	for i := range live.Batches {
		live.Batches[i].Cases = nil
	}
	live.Phase = "执行中 · 未收到结束记录的步骤结果未知"
	x.saveErr = live.save()
}

func (x *devExecution) attachOutput(p *executor.LaunchProof) error {
	p.Commands = slices.Clone(p.Commands)
	for i := range p.Commands {
		c := &p.Commands[i]
		for _, stream := range []struct{ body, path *string }{{&c.StdoutBody, &c.StdoutFile}, {&c.StderrBody, &c.StderrFile}} {
			*stream.path = ""
			if *stream.body == "" {
				continue
			}
			data := []byte(*stream.body)
			name := fmt.Sprintf("command-%x.txt", sha256.Sum256(data))
			*stream.body = ""
			if err := report.AtomicWrite(x.dir, name, data); err != nil {
				return err
			}
			*stream.path = name
		}
	}
	return nil
}
func (x *devExecution) record(r report.Report, o runner.Options) error {
	// Keep checkpoint evidence if the final batch is only partially available.
	type key struct {
		steptrace.Identity
		Parent, ID string
		Attempt    int
	}
	stepKey := func(s steptrace.Record) key { return key{s.Identity, s.ParentID, s.ID, s.Attempt} }
	confirmed := map[key]string{}
	for _, c := range r.Cases {
		for _, s := range c.StepExecutions {
			confirmed[stepKey(s)] = s.Status
		}
	}
	x.Completed = slices.DeleteFunc(x.Completed, func(v completedStep) bool { return confirmed[stepKey(v.Step)] == v.Step.Status })
	b := devBatch{RunID: r.RunID, Suite: o.SuiteName, Groups: r.Groups, Mounts: r.AttachedMounts, Clean: evidence.Released(r, r.RunEnvironment)}
	if l := r.EnvironmentLock; l != nil {
		b.LockEnvironment = l.EnvironmentID
		b.LockStatus = l.Status
		b.LockReason, _ = configfile.RedactConsole([]byte(l.Reason))
	}
	defer func() { x.Batches = append(x.Batches, b) }()
	if path := r.Environment["output"]; path != "" {
		if abs, e := filepath.Abs(x.dir); e == nil {
			dst, _ := filepath.Abs(path)
			b.HTML, _ = filepath.Rel(abs, filepath.Join(dst, "report.html"))
		}
	}
	var issue error
	reconciliation := x.Request.reconcile(len(x.Batches)+1, r.Cases)
	for _, reason := range append(slices.Clone(r.Errors), r.CleanupErrors...) {
		s, _ := configfile.RedactConsole([]byte(reason))
		b.Problems = append(b.Problems, s)
	}
	for _, c := range r.Cases {
		reason, _ := configfile.RedactConsole([]byte(strings.Join(append(slices.Clone(c.Errors), c.SkipReason), " ")))
		x.Statuses[c.Status]++
		row := devCase{Sources: c.SelectionSources, CacheUse: "未验证独立缓存", ID: c.ID, Module: c.BusinessModule, Status: c.Status, Group: c.GroupID, Session: c.SessionID, Instance: c.InstanceID, Scenario: c.ScenarioID, Reason: reason, Steps: slices.Clone(c.StepExecutions), Assertions: slices.Clone(c.Checks)}
		for i, s := range row.Steps {
			row.Steps[i] = safeStep(s)
		}
		for i := range row.Assertions {
			a := &row.Assertions[i]
			a.Detail, a.Expected, a.Actual = diagnosticText(a.Detail), diagnosticText(a.Expected), diagnosticText(a.Actual)
		}
		row.Profile = c.EnvironmentProfile
		for _, e := range r.ClientConfigs {
			if e.GroupID != c.GroupID {
				continue
			}
			v := e.View()
			if v.MatchesCase(c) {
				row.Clients = append(row.Clients, v)
			}
		}
		row.Bindings = c.CacheBindings
		row.Paths = cachePaths(c)
		if c.LocalCachePath != nil {
			local := *c.LocalCachePath
			local.Reason = diagnosticText(local.Reason)
			row.LocalPath = &local
		}
		if c.CacheSession != nil {
			row.CacheGroup = c.CacheSession.GroupName
		}
		var caseIssue error
		used := map[string]bool{}
		add := func(kind, role, host, version string, p executor.LaunchProof, base, generated *configfile.Snapshot) {
			p.Observed = configfile.Redact(p.Observed)
			final := flags(generated)
			var matched buildCheck
			valid := false
			for _, check := range x.Checks {
				if check.address != host || check.Component != kind || check.Binary != p.Binary {
					continue
				}
				matched = check
				host = check.Host
				valid = check.Actual == p.ActualSHA256 && check.Expected == p.ExpectedSHA256 && p.PID > 0 && p.Token != "" && p.ActualSHA256 != "" && p.ExpectedSHA256 == p.ActualSHA256
				for k, v := range check.Requested {
					observed, confirmed := p.Observed[k]
					if got, ok := final[k]; !ok || v == "[REDACTED]" || v != got || !confirmed || observed != v {
						valid = false
					}
				}
			}
			if !valid {
				caseIssue = fmt.Errorf("%s/%s %s process or generated configuration not verified", c.ID, role, kind)
			}
			if err := x.attachOutput(&p); err != nil {
				caseIssue = err
				x.saveErr = err
			}
			row.Launches = append(row.Launches, devLaunch{Component: kind, Host: host, Role: role, Version: version, Proof: p, Base: flags(base), Generated: final, Parameters: compareDevParameters(matched, final, p.Observed), Verified: valid})
			used[kind] = true
			if kind == "cache" && valid {
				row.CacheUse = "已核实独立缓存进程，场景未通过验证"
			}
		}
		if o.Development != nil {
			for _, cc := range r.ClientConfigs {
				if !cc.View().MatchesCase(c) {
					continue
				}
				if cc.Launch != nil {
					add("client", cc.Role, cc.Host, cc.Version, *cc.Launch, cc.BaseConfig, cc.Snapshot)
				} else if cc.Status == "generated" {
					caseIssue = fmt.Errorf("%s missing client identity", c.ID)
				}
			}
			if cs := c.CacheSession; cs != nil {
				for _, n := range cs.Resources {
					if len(n.Launches) == 0 && n.PID > 0 {
						caseIssue = fmt.Errorf("%s missing cache identity", c.ID)
					}
					for _, p := range n.Launches {
						add("cache", n.Role, n.Node.Host, strings.Join(n.BinaryVersions, " "), p, n.BaseConfig, n.ConfigFile)
					}
				}
			}
			if c.Status == report.Pass {
				if len(x.Planned) > len(x.Batches) {
					for _, kind := range x.Planned[len(x.Batches)].Components {
						if !used[kind] {
							caseIssue = fmt.Errorf("%s missing %s launch evidence", c.ID, kind)
						}
					}
				}
				if c.CacheSession != nil && !used["cache"] {
					caseIssue = fmt.Errorf("%s missing isolated cache launch", c.ID)
				}
				for _, g := range r.Groups {
					if g.GroupID == c.GroupID && g.ClientLifecycle != nil && g.ClientLifecycle.Started > 0 && !used["client"] {
						caseIssue = fmt.Errorf("%s missing client launch", c.ID)
					}
				}
				if len(c.StepExecutions) == 0 {
					caseIssue = fmt.Errorf("%s missing execution steps", c.ID)
				}
				requirements, _ := cases.ExecutionFor(c.ID)
				joint := requirements.JointMode != ""
				if joint && caseIssue == nil {
					caseIssue = checkJointUsage(c)
				}
				if caseIssue == nil {
					for k := range used {
						x.Verified[k]++
						if k == "cache" {
							row.CacheUse = "已核实独立缓存进程，场景通过"
							if joint {
								x.VerifiedCachePaths++
								row.CacheUse = "独立缓存进程、成员在线、客户端绑定、读写路径已核实"
							}
						}
					}
				}
			}
		}
		if caseIssue != nil {
			issue = caseIssue
			row.Reason = strings.TrimSpace(row.Reason + " " + caseIssue.Error())
		}
		b.Cases = append(b.Cases, row)
	}
	if reconciliation != nil {
		return reconciliation
	}
	if r.ExitCode() == 0 && len(x.Planned) > len(x.Batches) && x.Planned[len(x.Batches)].Tasks != len(b.Cases) {
		issue = fmt.Errorf("selected and executed task counts differ for %s", r.RunID)
	}
	if r.ExitCode() == 0 && (!b.Clean || len(b.Cases) == 0) {
		issue = fmt.Errorf("execution or cleanup unconfirmed for %s", r.RunID)
	}
	return issue
}

//go:embed dev_execution.html.tmpl
var devHTML string
var devPage = template.Must(template.New("dev").Funcs(template.FuncMap{
	"flagValue": func(v *string) string {
		if v == nil {
			return "—"
		}
		if *v == "" {
			return `""`
		}
		return *v
	},
	"stamp": func(t time.Time) string {
		if t.IsZero() {
			return "时间未记录"
		}
		return t.UTC().Format("2006-01-02 15:04:05.000 UTC")
	},
}).Parse(devHTML))
