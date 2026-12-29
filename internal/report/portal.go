package report

import (
	_ "embed"
	"fmt"
	"html/template"
	"strings"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/steptrace"
)

// The shell is shared by offline runs and the history page. Only compiled-in
// assets are trusted. html/template JSON-encodes all recorded values separately.
//
//go:embed portal/app.js
var portalJS string

//go:embed portal/style.css
var portalCSS string

func jointGetCount(p cachepath.JointPhaseEvidence) string {
	a, b := p.Before.Read.Meter, p.After.Read.Meter
	if !a.HasGetCount || !b.HasGetCount || b.GetCount < a.GetCount {
		return "—"
	}
	return fmt.Sprint(b.GetCount - a.GetCount)
}

func portalAssets() template.FuncMap {
	return template.FuncMap{
		"portalJS":  func() template.JS { return template.JS(portalJS) },
		"portalCSS": func() template.CSS { return template.CSS(portalCSS) },
	}
}

// Keep the history index independent of raw logs, helper events, credentials
// and arbitrary journal paths. The original report remains the evidence store.
type portalData struct {
	History *History
	Runs    []*portalRun
	Reviews []review
	Domains []portalDomain
}

type portalRun struct {
	RulesChecked                       bool
	Instances                          []ClientView `json:",omitempty"`
	DetailURL                          string       `json:",omitempty"`
	UsesRemoteCache                    bool         `json:",omitempty"`
	VersionGap                         bool         `json:",omitempty"`
	Replay                             []string     `json:",omitempty"`
	Runner                             string       `json:",omitempty"`
	S                                  Summary
	URL, Environment, File, Mode, Seed string
	Groups                             []portalGroup `json:",omitempty"`
	Tasks                              []portalTask
	Excluded                           map[string][]ProfileExclusion `json:",omitempty"`
}

type portalGroup struct {
	Clients                              []portalClient
	Window                               int64
	ID, State, Session                   string
	Hosts                                map[string]string
	Start, End, Duration, Prepare, Close int64
	Restarts                             int
	Lifecycle                            *ClientLifecycleCounts
	Errors                               []string
}

type portalTask struct {
	PublicationMillis                                                  int64              `json:",omitempty"`
	CTOPolicy                                                          *CTOPolicy         `json:",omitempty"`
	CTOExpiryControls                                                  []CTOExpiryControl `json:",omitempty"`
	CacheBoundaries                                                    []CacheBoundary    `json:",omitempty"`
	RenameWindowMillis                                                 int64              `json:",omitempty"`
	Proof                                                              *SemanticEvidence  `json:",omitempty"`
	ClientIndexes                                                      []int              `json:",omitempty"`
	SessionOnly                                                        bool               `json:",omitempty"`
	BusinessDomain, BusinessModule                                     string             `json:",omitempty"`
	Observation                                                        bool               `json:",omitempty"`
	Started                                                            bool
	ScenarioID                                                         string
	Description                                                        string              `json:",omitempty"`
	Finding                                                            string              `json:",omitempty"`
	Mount                                                              *portalMount        `json:",omitempty"`
	Observations                                                       []portalObservation `json:",omitempty"`
	Paths                                                              []portalPath        `json:",omitempty"`
	ID, Name, Profile, Group, Suite, Mode, Session, Instance, Contract string
	Status                                                             Status
	Number                                                             int
	Millis                                                             float64
	Issue                                                              *Issue
	Previous                                                           *Issue
	Sources                                                            []SelectionSource
	Steps                                                              []portalStep  `json:",omitempty"`
	Checks                                                             []CheckResult `json:",omitempty"`
	Cache, Known, Files                                                []string      `json:",omitempty"`
	Remount                                                            string        `json:",omitempty"`
}

type portalStep struct {
	ID, Actor, Operation, Description, Path, Status, Detail, Parent string
	Start                                                           int64
	Millis                                                          float64
	Results                                                         []steptrace.Check
}

func (h *History) Portal() portalData {
	data := portalData{History: h, Reviews: h.reviews, Domains: portalDomains()}
	for i := range h.Runs {
		if r := h.Runs[i].portal; r != nil {
			data.Runs = append(data.Runs, r)
		}
	}
	return data
}

func millis(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

func portalSnapshot(r Report, s Summary, link string) *portalRun {
	out := &portalRun{RulesChecked: r.Context != nil && len(r.Context.KnownIssues) > 0 && !r.unfinished(), S: s, URL: link, Environment: s.EnvironmentID, Mode: r.Environment["kind"], Seed: fmt.Sprint(r.Seed), Excluded: r.ProfileExclusions}
	out.Replay, out.Runner = previewArgs(r.ReplayPlan), r.RunnerSHA256
	out.S.Issues = nil // Individual issues are carried by the corresponding tasks.
	for _, c := range r.ClientConfigs {
		if c.Status != "planned" {
			out.Instances = append(out.Instances, c.View())
		}
		if c.Status == "generated" && strings.TrimSpace(c.Version) == "" {
			out.VersionGap = true
		}
	}
	if out.Environment == "" {
		out.Environment = r.RunEnvironment
	}
	if r.SuiteSource != nil {
		out.File = r.SuiteSource.Path
	}
	groups := map[string]GroupResult{}
	for _, g := range r.Groups {
		groups[g.GroupID] = g
		out.Groups = append(out.Groups, portalGroup{
			ID: g.GroupID, State: g.State, Session: g.SessionID, Hosts: g.ClientHosts,
			Start: g.ExecutionStartOffset.Milliseconds(), End: g.ExecutionEndOffset.Milliseconds(),
			Duration: g.WallDuration.Milliseconds(), Prepare: g.PrepareDuration.Milliseconds(),
			Close: g.CloseDuration.Milliseconds(), Restarts: g.RestartCount, Lifecycle: g.ClientLifecycle, Errors: g.Errors,
		})
		group := &out.Groups[len(out.Groups)-1]
		group.configuration(r.EffectiveGroups[g.GroupID])
		for _, c := range group.Clients {
			if c.Policy != nil && c.Policy.CacheGroup != "" {
				out.UsesRemoteCache = true
			}
		}
	}
	for i, c := range r.Cases {
		if c.CacheSession != nil {
			out.UsesRemoteCache = true
			for _, node := range c.CacheSession.Resources {
				if node.StartToken != "" && len(node.BinaryVersions) == 0 && node.NodeRead == nil && node.Flush == nil {
					out.VersionGap = true
				}
			}
		}
		t := portalTask{BusinessDomain: c.BusinessDomain, BusinessModule: c.BusinessModule, Observation: c.Observation || c.Diagnostic != nil, Started: c.Executed(), ScenarioID: c.ScenarioID, ID: c.ID, Name: c.CaseName, Profile: c.EnvironmentProfile, Group: c.GroupID, Suite: c.Suite,
			Mode: c.EnvironmentMode, Session: c.SessionID, Instance: c.InstanceID, Contract: c.ConsistencyContract,
			Status: c.Status, Number: i + 1, Millis: millis(c.RunDuration), Previous: c.Previous, Sources: c.SelectionSources,
			Checks: c.Checks, Files: journals(c, groups[c.GroupID]), Cache: cacheFacts(c)}
		for n, client := range out.Instances {
			if client.MatchesCase(c) {
				t.ClientIndexes = append(t.ClientIndexes, n)
				if c.ClientWindowStart.IsZero() || client.Started.IsZero() {
					t.SessionOnly = true
				}
			}
		}
		if t.Suite == "" {
			t.Suite = s.Suite
		}
		if r.unfinished() {
			t.Status = "UNFINISHED"
		}
		if c.Status != Pass && !r.unfinished() {
			issue := c.Issue()
			t.Issue = &issue
		}
		if m := c.Remount; m != nil {
			t.Remount = strings.Join([]string{
				mountSummary("写端", m.BeforeWriter, m.AfterWriter),
				mountSummary("读端", m.BeforeReader, m.AfterReader),
			}, " · ")
		}
		t.addEvidence(c)
		t.Proof = semanticEvidence(c, groups[c.GroupID], "")
		for _, m := range r.Matches(c) {
			t.Known = append(t.Known, m.Issue)
		}
		for _, step := range c.StepExecutions {
			item := portalStep{ID: step.ID, Actor: step.Actor, Operation: step.Operation, Description: step.Description, Path: step.Path, Status: step.Status, Detail: step.Detail, Parent: step.ParentID, Millis: millis(step.Duration), Results: step.Results}
			if !step.StartedAt.IsZero() {
				item.Start = step.StartedAt.UnixMilli()
			}
			t.Steps = append(t.Steps, item)
		}
		out.Tasks = append(out.Tasks, t)
	}
	return out
}

// Cache paths require recorded observations. A profile name alone is not evidence.
func cacheFacts(c CaseResult) []string {
	var facts []string
	add := func(format string, args ...any) {
		facts = append(facts, strings.TrimSpace(fmt.Sprintf(format, args...)))
	}
	if v := c.CacheClear; v != nil {
		scope := "本地清理"
		if c.ID == "cache.joint_remote_expire_refill" {
			scope = "独占成员缓存过期"
		}
		add("%s %v → %v B · 参数恢复 %t", scope, v.BeforeBytes, v.AfterBytes, v.FlagsRestored)
	}
	for _, v := range c.NodeReads {
		add("节点 %s · %s · 命中 %v · 未命中 %v · 回源 %v B %s", v.Phase, v.Status, v.Delta.Hits, v.Delta.Misses, v.Delta.GetBytes, v.Reason)
	}
	if v := c.ServerFlush; v != nil {
		add("节点上传 %s · %s %s", v.FaultWindow, v.Status, v.Reason)
	}
	for _, v := range c.JointPhases {
		add("%s · %s %s · 本地 %v B · 远程 %v B · 对象 GET %v B（%s 次） · 本地填充 %v B · PUT %v B", v.StepID, v.Phase, v.Status, v.ReadDelta.LocalBytes, v.ReadDelta.RemoteBytes, v.ObjectDelta.GetBytes, jointGetCount(v), v.WriteDelta.CacheBytes, v.ObjectDelta.PutBytes)
	}
	for _, v := range c.Members {
		add("清理前 %s · %s · 运行中 %t", v.Role, v.Member, v.Running)
	}
	return facts
}

// ExecutionRail mounts the portal navigation beside a server-rendered execution.
// All markup and scripts here are embedded build assets.
func ExecutionRail() template.HTML {
	return template.HTML(`<style>@media(min-width:1001px){body{padding-left:202px}}main{max-width:1440px}a{color:#087e71}</style><div id="portal"></div><template id="portal-style"><style>` + portalCSS + `</style></template><script id="portal-data" type="application/json">{"ExecutionDetail":true}</script><script>` + portalJS + `</script>`)
}
