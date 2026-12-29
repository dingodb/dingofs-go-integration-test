package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/payload"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runadapt"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/steptrace"
)

func TestTargetCoverageSourceIdentity(t *testing.T) {
	x := executionRecord{Frozen: true, Expected: []plannedOccurrence{{1, "one", "a", false}, {2, "one", "a", false}}, Final: []taskRecord{
		{Batch: 1, ID: "one", ScenarioID: "a", Executed: true, Status: report.Pass},
		{Batch: 2, ID: "one", ScenarioID: "a", Executed: true, Status: report.Fail},
	}}
	x.Kind = "regression"
	if c := x.measure(); c.State != "COMPLETE" || c.Executed != 2 || c.Passed != 1 {
		t.Fatal(c)
	}
	x.ByCase = true
	if c := x.measure(); c.Target != 1 || c.Executed != 1 || c.Passed != 0 {
		t.Fatal(c)
	}
	x.Final[1].Batch = 1
	if x.measure().State != "UNKNOWN" {
		t.Fatal("duplicate source accepted")
	}
	x.Final = x.Final[:1]
	if c := x.measure(); c.Executed != 0 || c.State != "PARTIAL" {
		t.Fatal(c)
	}
	x.ByCase = false
	x.Outside = []scopeGap{{Case: "other"}}
	x.Adaptation = &runCoverage{Target: 3, Selected: 2, Gaps: []runadapt.Gap{{}}}
	if c := x.measure(); c.Target != 3 || c.Executed != 1 || c.Gaps != 1 {
		t.Fatal(c)
	}
	x.Frozen = false
	x.Adaptation = nil
	if x.coverageSummary().State != "UNKNOWN" || x.gateError() == nil {
		t.Fatal("accepted legacy report")
	}
}

func TestTargetCoverageStrictEvidence(t *testing.T) {
	t.Chdir(t.TempDir())
	now := time.Now().UTC()
	id := runner.ID()
	x := executionRecord{executionSummary: freshSummary(id, "suite", now), Frozen: true}
	x.Name = "smoke"
	x.Finished = now.Add(time.Minute)
	r := report.Report{RunID: id, RunInfo: report.RunInfo{ExecutionID: id, RunEnvironment: "16-tikv"}, StartedAt: now, FinishedAt: x.Finished,
		EnvironmentLock: &envlock.State{Owner: envlock.Owner{RunID: id}, EnvironmentID: "16-tikv", Status: "ready"}}
	tc, _ := cases.Lookup("fs.smoke")
	r.Groups = []report.GroupResult{{GroupID: "g", SessionID: "s", State: "Closed"}}
	item := report.CaseResult{ID: tc.ID, GroupID: "g", SessionID: "s", InstanceID: "i", ScenarioID: "smoke", Status: report.Pass, CaseDefinitionVersion: tc.Definition.Version, CaseDefinitionSHA256: tc.DefinitionDigest, CaseContractSHA256: tc.ContractDigest, Required: tc.Spec.Required}
	item.WorkloadSeed = payload.WorkloadSeed(r.Seed, item.GroupID, item.ID)
	item.ClientWindowStart, item.ClientWindowEnd = now, x.Finished
	for i := range tc.Definition.Steps {
		step := steptrace.Record{Identity: steptrace.Identity{RunID: id, GroupID: "g", CaseID: item.ID, InstanceID: "i", SessionID: "s"}, Info: tc.Definition.StepInfo(i), Status: "PASS", StartedAt: now, At: now}
		for _, key := range step.Checks {
			step.Results = append(step.Results, steptrace.Check{Key: key, Passed: true})
			item.Checks = append(item.Checks, report.CheckResult{Key: key, Passed: true})
		}
		item.StepExecutions = append(item.StepExecutions, step)
	}
	r.Cases = []report.CaseResult{item}
	if err := saveRecord(".", "report.json", r); err != nil {
		t.Fatal(err)
	}
	x.rememberSelection(r.Cases)
	x.add(r, "report.json")
	x.conclude(0)
	if err := x.gateError(); err != nil {
		t.Fatal(err, x.State, x.Problems, x.Coverage)
	}
	if err := x.write(); err != nil {
		t.Fatal(err)
	}
	cmd := "devtest coverage --require-complete --format json " + id
	if !strings.Contains(directQuery(t, cmd, 0), "COMPLETE") {
		t.Fatal("missing gate output")
	}
	for _, state := range []string{"UNKNOWN", "QUARANTINED", "UNCONFIRMED"} {
		bad := x
		bad.Resources = state
		if bad.gateError() == nil {
			t.Fatal(state)
		}
	}
	x.ByCase = true
	x.Outside = []scopeGap{{Case: "other1"}, {Case: "other2"}, {Case: "other3"}}
	x.conclude(0)
	if x.Code != 0 || x.Verdict != "PASS" || x.Coverage.Executed != 1 || x.Coverage.Target != 4 || x.Coverage.State != "PARTIAL" {
		t.Fatal(x.Coverage)
	}
	if err := x.write(); err != nil {
		t.Fatal(err)
	}
	directQuery(t, cmd, 2)
	for _, file := range []string{"summary.json", "execution.json", "report.html"} {
		data, err := os.ReadFile(filepath.Join(x.Dir(), file))
		if err != nil || !bytes.Contains(data, []byte("PARTIAL")) {
			t.Fatal(file, err)
		}
	}
	x.Outside = nil
	x.conclude(0)
	r.Cases[0].Checks = nil
	if err := saveRecord(".", "report.json", r); err != nil {
		t.Fatal(err)
	}
	if x.gateError() == nil {
		t.Fatal("accepted a missing assertion ledger")
	}
	if err := os.Remove("report.json"); err != nil {
		t.Fatal(err)
	}
	if x.gateError() == nil {
		t.Fatal("accepted removed report")
	}
}

func TestTargetProfilePreview(t *testing.T) {
	moduleWorkspace(t)
	var rows []profilePreview
	cmd := "devtest cases profiles data.overwrite_visibility --target 16-tikv --format json"
	raw := directQuery(t, cmd, 0)
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		t.Fatal(err)
	}
	seen, blocked := false, false
	for _, r := range rows {
		if r.Status == "BLOCKED" {
			blocked = true
			if r.Preview != "" || r.Reason == "" {
				t.Fatal(r)
			}
		}
		if r.Profile == "dual.no-cache.stage-off" {
			if r.Scenario == "" || r.Mode != "managed" || len(r.Clients) != 2 || !strings.Contains(r.Clients[1], "node16") || r.Source == "" || !strings.HasPrefix(r.Preview, "./devtest plan ") {
				t.Fatal(r)
			}
			seen = true
			directQuery(t, strings.TrimPrefix(r.Preview, "./"), 0)
		}
	}
	if !seen || !blocked || strings.Contains(raw, "work_root") {
		t.Fatal(raw)
	}
	directQuery(t, "devtest plan --target 16-tikv --case data.overwrite_visibility --all-profiles --summary", 2)
	directQuery(t, cmd+" --target 40", 2)
	restricted := directQuery(t, "devtest cases profiles quota.fs_capacity_boundary --target 40-dingofs --format json", 0)
	if strings.Contains(restricted, "preview") || !strings.Contains(restricted, "BLOCKED") {
		t.Fatal(restricted)
	}
	if _, err := os.Stat(executionRoot); !os.IsNotExist(err) {
		t.Fatal("unexpected execution")
	}
}

func TestModuleDetailUsesIndividualPlans(t *testing.T) {
	moduleWorkspace(t)
	for _, tc := range []struct {
		target, module           string
		sample, available, total int
	}{
		{"16-tikv", "io", 2, 24, 46}, {"40-dingofs", "io", 3, 46, 46}, {"40-dingofs", "quota-stat", 0, 0, 8},
	} {
		var rows []modulePlan
		s := directQuery(t, "devtest modules check --target "+tc.target+" --module "+tc.module+" --format json", 0)
		if err := json.Unmarshal([]byte(s), &rows); err != nil || len(rows) != 2 {
			t.Fatal(s, err)
		}
		row := rows[1]
		if row.Mode != "integration" || len(row.Cases) != tc.sample || len(row.Details) != tc.total || row.Plannable == nil || *row.Plannable != tc.available {
			t.Fatal(row)
		}
		for _, v := range row.Details {
			if v.Tasks == 0 && v.Reason == "" {
				t.Fatal(v)
			}
		}
	}
	directQuery(t, "devtest modules check --target 16-tikv --module missing", 2)
}

func TestTargetCoveragePlans(t *testing.T) {
	moduleWorkspace(t)
	for _, tc := range []struct {
		args, unit       string
		target, selected int
	}{
		{"--module io", "case", 46, 2},
		{"--attached --run smoke", "case", 11, 8},
		{"--case data.fsync_visibility", "task", 2, 2},
		{"--case data.overwrite_visibility --profile dual.no-cache.stage-off", "task", 1, 1},
	} {
		var doc struct {
			Coverage *targetCoverage `json:"target_coverage"`
		}
		raw := directQuery(t, "devtest plan --target 16-tikv "+tc.args+" --dry-run", 0)
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			t.Fatal(tc.args, err)
		}
		c := doc.Coverage
		if c == nil || c.State != "PLANNED" || c.Unit != tc.unit || c.Target != tc.target || c.Selected != tc.selected || c.Gaps != tc.target-tc.selected || c.Executed != 0 {
			t.Fatal(tc.args, c)
		}
	}
}
