package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/evidence"
	"dingofs-test/internal/regression"
	"dingofs-test/internal/report"
)

// Execution pages are projections. Only the original RunID directory is
// authoritative for recovery, replays and the acceptance ledger.
type executionSummary struct {
	Coverage  *targetCoverage       `json:"target_coverage,omitempty"`
	Progress  *executionProgress    `json:"progress,omitempty"`
	ID        string                `json:"execution_id"`
	Name      string                `json:"name"`
	Kind      string                `json:"kind"`
	Type      string                `json:"type"`
	Scope     string                `json:"scope"`
	Pairs     [][2]string           `json:"case_profiles,omitempty"`
	UID       int                   `json:"uid"`
	Targets   []string              `json:"targets"`
	Started   time.Time             `json:"started_at"`
	Finished  time.Time             `json:"finished_at,omitzero"`
	State     string                `json:"execution_state"`
	Test      string                `json:"test_verdict"`
	Resources string                `json:"resource_state"`
	Verdict   string                `json:"verdict"`
	Code      int                   `json:"exit_code"`
	Planned   int                   `json:"planned_batches"`
	Runs      []string              `json:"run_ids"`
	Counts    map[report.Status]int `json:"statuses"`
	Page      string                `json:"report"`
	Imported  bool                  `json:"imported,omitempty"`
}
type executionRecord struct {
	Expected        []plannedOccurrence `json:"planned_occurrences,omitempty"`
	Frozen          bool                `json:"plan_frozen,omitempty"`
	ByCase          bool                `json:"count_cases,omitempty"`
	Unsupported     int                 `json:"unsupported_tasks,omitempty"`
	Adaptation      *runCoverage        `json:"adaptation,omitempty"`
	FollowupSources map[string]string   `json:"followup_sources,omitempty"`
	Gate            *report.MatrixGate  `json:"gate,omitempty"`
	RecoveredAt     *time.Time          `json:"recovered_at,omitempty"`
	executionSummary
	Source    string           `json:"source,omitempty"`
	Outside   []scopeGap       `json:"outside,omitempty"`
	RetryHint string           `json:"retry_hint,omitempty"`
	RetryOf   string           `json:"retry_of,omitempty"`
	Problems  []string         `json:"problems,omitempty"`
	Batches   []executionBatch `json:"batches"`
	Final     []taskRecord     `json:"final_tasks,omitempty"`
}
type executionBatch struct {
	ID, Environment, Suite, Source, Verdict, Resources, Attempt string
	Number                                                      int
	Clients                                                     []report.ClientView
	Cases                                                       []taskRecord
	Retention                                                   []string
}
type taskRecord struct {
	Batch                                                                                         int    `json:"batch,omitempty"`
	ScenarioID                                                                                    string `json:"scenario_id,omitempty"`
	Executed                                                                                      bool   `json:"executed,omitempty"`
	ID, Instance, Session, Profile, Group, Step, Actor, Check, Reason, Expected, Actual, Previous string
	Status                                                                                        report.Status
	Clients                                                                                       []int
	SessionOnly                                                                                   bool
	Cache                                                                                         []string
}

type recordKey struct{}

func recording(ctx context.Context) *executionRecord {
	x, _ := ctx.Value(recordKey{}).(*executionRecord)
	return x
}

func (x *executionRecord) target(name string) {
	if name != "" && !slices.Contains(x.Targets, name) {
		x.Targets = append(x.Targets, name)
	}
}
func (x *executionRecord) problem(msg string) {
	if msg = diagnosticText(msg); msg != "" && !slices.Contains(x.Problems, msg) {
		x.Problems = append(x.Problems, msg)
	}
}
func (x *executionRecord) add(r report.Report, source string) {
	if x == nil {
		return
	}
	if source == "" && len(r.Cases) == 0 {
		return
	}
	if !clientRunID.MatchString(r.RunID) {
		return
	}
	if slices.Contains(x.Runs, r.RunID) {
		return
	}
	if r.ExecutionID != "" && x.ID != r.ExecutionID {
		x.problem("批次的执行编号不匹配")
		return
	}
	s := r.Summary()
	b := executionBatch{ID: r.RunID, Environment: r.RunEnvironment, Suite: s.Suite, Number: r.Batch, Source: source, Attempt: r.AttemptKind, Verdict: s.Verdict, Resources: "UNKNOWN"}
	if b.Environment == "" {
		b.Environment = s.EnvironmentID
	}
	x.target(b.Environment)
	if x.Name == "" {
		x.Name = r.RunLabel
	}
	if x.Planned < r.Batches {
		x.Planned = r.Batches
	}
	if r.ParentRun != "" {
		x.RetryOf = r.ParentRun
	}
	switch {
	case s.LockStatus == "quarantined":
		b.Resources = "QUARANTINED"
	case len(r.CleanupErrors) > 0 || evidence.Resources(r) != nil:
		b.Resources = "UNCONFIRMED"
	case evidence.Released(r, b.Environment):
		b.Resources = "RELEASED"
	case r.EnvironmentLock == nil && len(r.Groups) == 0:
		b.Resources = "UNALLOCATED"
	}
	// A recovered startup failure belongs to its attempt. The regression
	// controller alone determines whether that failure remains unresolved.
	if x.Kind != "regression" {
		for _, msg := range s.Errors {
			x.problem(msg)
		}
	}
	for k, raw := range r.Environment {
		if !strings.HasPrefix(k, "retention.") {
			continue
		}
		var v struct {
			Removed, Retained int
			Warnings          []string
		}
		if json.Unmarshal([]byte(raw), &v) == nil {
			b.Retention = append(b.Retention, fmt.Sprintf("%s · 清理 %d 项，保留 %d 项，提示 %d 项", strings.TrimPrefix(k, "retention."), v.Removed, v.Retained, len(v.Warnings)))
		}
	}
	slices.Sort(b.Retention)
	for _, e := range r.ClientConfigs {
		if e.Status == "planned" {
			continue
		}
		v := e.View()
		v.Reason = diagnosticText(v.Reason)
		b.Clients = append(b.Clients, v)
	}
	for _, c := range r.Cases {
		row := taskRecord{ScenarioID: c.ScenarioID, Executed: c.Executed(), ID: c.ID, Status: c.Status, Instance: c.InstanceID, Group: c.GroupID, Profile: c.EnvironmentProfile, Session: c.SessionID}
		if c.Status != report.Pass {
			i := c.Issue()
			row.Step, row.Actor, row.Check = i.Step, i.Actor, i.Check
			row.Reason, row.Expected, row.Actual = diagnosticText(i.Reason), diagnosticText(i.Expected), diagnosticText(i.Actual)
		}
		if c.Previous != nil {
			row.Previous = string(c.Previous.Status)
		}
		if s := c.CacheSession; s != nil {
			row.Cache = append(row.Cache, "缓存组 "+s.GroupName)
			for _, n := range s.Resources {
				row.Cache = append(row.Cache, strings.TrimSpace(n.Role+" "+n.Node.Host+" "+n.Endpoint+" "+n.ArtifactDir))
			}
		}
		for _, v := range c.CacheBindings {
			row.Cache = append(row.Cache, v.RenderedGroup)
		}
		for i, v := range b.Clients {
			if v.MatchesCase(c) {
				row.Clients = append(row.Clients, i)
				row.SessionOnly = row.SessionOnly || c.ClientWindowStart.IsZero() || v.Started.IsZero()
			}
		}
		b.Cases = append(b.Cases, row)
	}
	x.Runs = append(x.Runs, r.RunID)
	x.Batches = append(x.Batches, b)
}
func (x *executionRecord) capture(r report.Report, err error) {
	if x == nil {
		return
	}
	if err != nil {
		x.problem(err.Error())
	}
	var src string
	if dir := r.Environment["output"]; dir != "" {
		src = filepath.Join(dir, "report.json")
	}
	x.add(r, src)
}
func (x *executionRecord) tasks() []taskRecord {
	if x.Kind == "regression" || x.Kind == "full-matrix" {
		return x.Final
	}
	var rows []taskRecord
	for _, b := range x.Batches {
		rows = append(rows, b.Cases...)
	}
	return rows
}
func (x *executionRecord) conclude(code int) {
	x.Code = code
	defer func() { c := x.coverageSummary(); x.Coverage = &c }()
	if x.Planned == 0 && len(x.Batches) > 0 {
		x.Planned = len(x.Batches)
	}
	x.Counts = map[report.Status]int{}
	for _, t := range x.tasks() {
		x.Counts[t.Status]++
	}
	x.Test = "UNDECIDED"
	switch {
	case x.Counts[report.Fail] > 0:
		x.Test = "FAIL"
	case x.Counts[report.Pass] > 0 && len(x.Counts) == 1:
		x.Test = "PASS"
	case x.Counts[report.Pass] > 0:
		x.Test = "PARTIAL"
	}
	resources := "RELEASED"
	incomplete := len(x.Batches) == 0 || (x.Kind != "full-matrix" && len(x.Batches) < x.Planned)
	if len(x.Batches) == 0 {
		resources = "UNKNOWN"
	}
	for _, b := range x.Batches {
		if b.Resources == "QUARANTINED" {
			resources = b.Resources
		}
		if b.Resources == "UNCONFIRMED" && resources != "QUARANTINED" {
			resources = b.Resources
		}
		if resources == "RELEASED" && b.Resources != "RELEASED" {
			resources = "UNKNOWN"
		}
		if x.Kind != "regression" && b.Verdict != "PASS" && b.Verdict != "FAIL" && b.Verdict != "ERROR" {
			incomplete = true
		}
	}
	if x.Resources != "UNCONFIRMED" || resources == "QUARANTINED" {
		x.Resources = resources
	}
	x.State = "COMPLETED"
	x.Verdict = "PASS"
	switch {
	case code == 130:
		x.State = "CANCELLED"
		x.Verdict = "CANCELLED"
	case code == 2 || x.Resources == "QUARANTINED" || x.Resources == "UNCONFIRMED":
		x.State = "ERROR"
		if len(x.Batches) == 0 {
			x.State = "BLOCKED"
		}
		x.Verdict = "ERROR"
	case code == 1 || x.Test == "FAIL":
		x.Verdict = "FAIL"
	case x.Adaptation != nil && len(x.Adaptation.Gaps) > 0 && code == 0 && !incomplete && len(x.Problems) == 0 && x.Counts[report.Pass] > 0:
		x.Verdict = "PARTIAL"
	case code != 0 || incomplete || x.Counts[report.Pass] == 0 || len(x.Problems) > 0:
		x.Verdict = "INCOMPLETE"
	}
	if (incomplete || x.Verdict == "INCOMPLETE") && x.State == "COMPLETED" {
		x.State = "INCOMPLETE"
	}
	if x.Finished.IsZero() {
		x.State = "UNFINISHED"
		x.Verdict = "UNFINISHED"
	}
}

func (x *executionRecord) dev(xd *devExecution, dir string) {
	x.Source = filepath.Join(dir, "report.html")
	x.RetryOf = xd.RetryOf
	x.RetryHint = xd.RetryHint
	if xd.Request != nil {
		x.Outside = xd.Request.Outside
	}
	if len(xd.Scope) > 0 {
		x.Name = strings.Join(xd.Scope, " · ")
	}
	x.Planned = max(x.Planned, len(xd.Planned))
	for _, p := range xd.Problems {
		x.problem(p)
	}
	for _, b := range xd.Batches {
		for _, p := range b.Problems {
			x.problem(p)
		}
		if slices.Contains(x.Runs, b.RunID) {
			continue
		}
		if b.HTML != "" && clientRunID.MatchString(b.RunID) {
			src := filepath.Join(dir, filepath.Dir(b.HTML), "report.json")
			if filepath.Base(filepath.Dir(src)) == b.RunID && x.readBatch(src, b.RunID) {
				continue
			}
		}
		if !clientRunID.MatchString(b.RunID) {
			continue
		}
		row := executionBatch{ID: b.RunID, Environment: b.LockEnvironment, Suite: b.Suite, Resources: "UNKNOWN", Verdict: xd.State}
		if b.Clean {
			row.Resources = "RELEASED"
		}
		if b.LockStatus == "quarantined" {
			row.Resources = "QUARANTINED"
		}
		x.target(row.Environment)
		for _, c := range b.Cases {
			item := taskRecord{ID: c.ID, Status: c.Status, Group: c.Group, Instance: c.Instance, Session: c.Session, Profile: c.Profile, Reason: diagnosticText(c.Reason)}
			for _, v := range c.Clients {
				v.Reason = diagnosticText(v.Reason)
				v.Flags = configfile.Redact(v.Flags)
				item.Clients = append(item.Clients, len(row.Clients))
				row.Clients = append(row.Clients, v)
			}
			row.Cases = append(row.Cases, item)
		}
		x.Batches = append(x.Batches, row)
		x.Runs = append(x.Runs, row.ID)
	}
	if len(x.Targets) == 0 && xd.Environment != "" {
		x.target(envStem(xd.Environment))
	}
}

func envStem(p string) string {
	if p == "" {
		return ""
	}
	return strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
}

func (x *executionRecord) readBatch(path, id string) bool {
	if x.Imported && !archivedPathAllowed(path) {
		return false
	}
	var r report.Report
	if err := readRecord(path, &r); err != nil || r.RunID != id {
		return false
	}
	x.add(r, path)
	return slices.Contains(x.Runs, id)
}

// Use the controller's final task table for regression verdicts. Counting
// attempt rows would count automatic retries and resumed batches twice.
func (x *executionRecord) regressionSummary(s regression.Summary, p regression.Plan, attempts []regression.Attempt, dir string) {
	x.Source = filepath.Join(dir, "report.html")
	x.Name = envStem(p.RunFile)
	x.target(p.EnvironmentID)
	x.Planned = len(p.Batches)
	x.Unsupported = p.Unsupported
	for i, b := range p.Batches {
		for _, v := range b.Tasks {
			x.Expected = append(x.Expected, plannedOccurrence{i + 1, v.Case, v.ScenarioID, v.Disposition == "observation"})
		}
	}
	x.Frozen = len(x.Expected) == p.Tasks
	if s.CleanupProblems > 0 {
		x.Resources = "UNCONFIRMED"
	}
	x.problem(s.Problem)
	for _, a := range attempts {
		if a.Path == "" || !clientRunID.MatchString(a.RunID) {
			continue
		}
		path := a.Path
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		if !x.readBatch(path, a.RunID) {
			x.problem("部分批次原始证据不可用 " + a.RunID)
		}
	}
	for _, t := range s.Tasks {
		row := taskRecord{Batch: t.Batch, ScenarioID: t.ScenarioID, Executed: t.Executed, ID: t.Case, Group: t.Group, Profile: t.Profile, Status: t.Verdict, Reason: diagnosticText(t.Reason)}
		if t.Attempts > 1 {
			row.Previous = string(t.First)
		}
		x.Final = append(x.Final, row)
	}
}
func freshSummary(id, kind string, at time.Time) executionSummary {
	return executionSummary{ID: id, Started: at, Kind: kind, UID: os.Geteuid()}
}
