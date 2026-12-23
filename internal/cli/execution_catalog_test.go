package cli

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/report"
)

func TestCatalogSingleRunCustomRootAndEarlyFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "sandbox")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	var out, log bytes.Buffer
	code := Main(t.Context(), []string{"run", "--config", "missing.yaml", "--suite", "integration"}, &out, &log)
	if code != 2 {
		t.Fatal(code, log.String())
	}
	x, err := queryExecution("", "", "")
	if err != nil || x.State != "BLOCKED" || x.Verdict != "ERROR" || len(x.Problems) == 0 {
		t.Fatalf("%v %+v", err, x)
	}
	for _, n := range []string{"execution.json", "summary.json", "report.html", "junit.xml"} {
		if _, err = os.Stat(filepath.Join(x.Dir(), n)); err != nil {
			t.Fatal(err)
		}
	}
}
func TestExecutionCatalogMultiBatch(t *testing.T) {
	t.Chdir(t.TempDir())
	start := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	ctx, finish := beginExecution(t.Context(), "", "suite", "smoke", "", start, io.Discard, "integration", "suite")
	x := recording(ctx)
	active, err := activeExecutions()
	if err != nil || len(active) != 1 || active[0].State != "RUNNING" {
		t.Fatal(active, err)
	}
	for i, role := range []string{"client1", "client2"} {
		host := []string{"cluster40", "cluster16"}[i]
		sid := strings.Repeat(string(rune('a'+i)), 32)
		r := report.Report{RunID: sid, RunInfo: report.RunInfo{ExecutionID: x.ID, RunEnvironment: host, Batch: i + 1, Batches: 2}, StartedAt: start, FinishedAt: start.Add(time.Minute), Cases: []report.CaseResult{{ID: "cache.read", GroupID: "group", InstanceID: sid, SessionID: sid, Status: report.Pass}}, ClientConfigs: []report.ClientConfigEvidence{{GroupID: "group", SessionID: sid, Role: role, Status: "generated", Generation: 1, Snapshot: &configfile.Snapshot{Path: "/demo/client.conf", Flags: map[string]string{"log_dir": "/demo/log", "password": "private-value"}}}}}
		if i == 1 {
			r.Cases[0].Status = report.Fail
			r.Cases[0].Errors = []string{"password=private-value"}
		}
		x.capture(r, nil)
	}
	code := 1
	finish(&code)
	if code != 1 || x.Verdict != "FAIL" || x.State != "COMPLETED" {
		t.Fatalf("%d %+v", code, x)
	}
	active, _ = activeExecutions()
	if len(active) != 0 {
		t.Fatal("active after completion")
	}
	for _, cmd := range [][]string{{"report", x.Short(), "--failed"}, {"report", "--run", "aaaa"}, {"report", "--target", "cluster16"}, {"history", "--target", "cluster40"}, {"clients", x.Short(), "--conf", "--case", "cache.read", "--format", "json"}} {
		var out, log bytes.Buffer
		if devMain(t.Context(), cmd, &out, &log) != 0 || strings.Contains(out.String(), "private-value") {
			t.Fatal(cmd, log.String())
		}
		if cmd[0] == "clients" {
			var rows []json.RawMessage
			if json.Unmarshal(out.Bytes(), &rows) != nil || len(rows) != 2 {
				t.Fatal(out.String())
			}
		}
	}
	var junit struct {
		Tests    int `xml:"tests,attr"`
		Failures int `xml:"failures,attr"`
	}
	raw, _ := os.ReadFile(filepath.Join(x.Dir(), "junit.xml"))
	if xml.Unmarshal(raw, &junit) != nil || junit.Tests != 2 || junit.Failures != 1 {
		t.Fatal(junit)
	}
	for _, f := range []string{"execution.json", "report.html"} {
		raw, _ := os.ReadFile(filepath.Join(x.Dir(), f))
		if bytes.Contains(raw, []byte("private-value")) {
			t.Fatal(f)
		}
	}
}
func TestExecutionOrderingAndResourceVerdict(t *testing.T) {
	t.Chdir(t.TempDir())
	now := time.Now().UTC()
	for i, id := range []string{strings.Repeat("f", 32), strings.Repeat("f", 31) + "a"} {
		x := executionRecord{executionSummary: freshSummary(id, "suite", now.Add(-time.Hour))}
		x.Finished = now.Add(-time.Duration(i) * time.Minute)
		x.Name = "task"
		x.target("lab")
		x.Batches = []executionBatch{{Resources: "QUARANTINED", Verdict: "PASS", Cases: []taskRecord{{Status: report.Pass}}}}
		x.conclude(0)
		if x.Verdict != "ERROR" || x.Test != "PASS" {
			t.Fatal(x)
		}
		if err := publishExecution(&x); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := queryExecution("ffff", "", ""); err == nil {
		t.Fatal("ambiguous prefix")
	}
	best, err := queryExecution("", "", "lab")
	if err != nil || best.ID != strings.Repeat("f", 32) {
		t.Fatal(err, best.ID)
	}
	data, _ := os.ReadFile("output/latest/lab.html")
	if !bytes.Contains(data, []byte(best.ID)) || bytes.Contains(data, []byte("../output/")) {
		t.Fatal("older completion overwrote latest")
	}
}
func TestExecutionImportIdempotent(t *testing.T) {
	t.Chdir(t.TempDir())
	id := strings.Repeat("b", 32)
	p := filepath.Join("results", "custom", "history1", "runs", id)
	if err := os.MkdirAll(p, 0700); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	r := report.Report{RunID: id, RunInfo: report.RunInfo{ExecutionID: id, RunEnvironment: "test"}, StartedAt: now, FinishedAt: now.Add(time.Second), Cases: []report.CaseResult{{ID: "cache.test", Status: report.Pass}}}
	if err := saveRecord(p, "report.json", r); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(p, "report.json"))
	for range 2 {
		if err := importExecutions(io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := executionList()
	if err != nil || len(rows) != 1 || !rows[0].Imported || rows[0].ID != id {
		t.Fatal(err, rows)
	}
	after, _ := os.ReadFile(filepath.Join(p, "report.json"))
	if !bytes.Equal(before, after) {
		t.Fatal("source mutated")
	}
}

func TestConcurrentExecutionPublish(t *testing.T) {
	t.Chdir(t.TempDir())
	start := time.Now().UTC()
	done := make(chan error, 4)
	for n := range 4 {
		go func() {
			x := executionRecord{executionSummary: freshSummary(strings.Repeat(string(rune('a'+n)), 32), "suite", start)}
			x.Name = "parallel"
			x.Finished = start.Add(time.Duration(4-n) * time.Minute)
			x.Verdict = "FAIL"
			x.target("demo")
			done <- publishExecution(&x)
		}()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	rows, err := executionList()
	if err != nil || len(rows) != 4 || rows[0].Short() != "aaaaaaaa" {
		t.Fatalf("%v %#v", err, rows)
	}
	page, err := os.ReadFile("output/latest/demo.html")
	if err != nil || !bytes.Contains(page, []byte(rows[0].ID)) {
		t.Fatal(err, string(page))
	}
}

func TestCatalogUnfinishedControllerRefresh(t *testing.T) {
	t.Chdir(t.TempDir())
	id := strings.Repeat("e", 32)
	dir := filepath.Join("output", "regressions", id)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	v := controllerReport{Start: now}
	v.RunID = id
	v.Plan.EnvironmentID = "sandbox"
	v.ExitCode = 3
	for n := range 2 {
		if n == 1 {
			v.End = now.Add(time.Minute)
			v.ExitCode = 2
		}
		if err := saveRecord(dir, "report.json", v); err != nil {
			t.Fatal(err)
		}
		if err := importExecutions(io.Discard); err != nil {
			t.Fatal(err)
		}
		x, err := queryExecution(id, "", "")
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			if x.State != "UNFINISHED" {
				t.Fatal(x.State)
			}
			if _, err = queryExecution("", "", "sandbox"); err == nil {
				t.Fatal("unfinished selected as latest")
			}
		} else if x.State != "BLOCKED" {
			t.Fatal(x.State)
		}
	}
}

func TestStore40TargetAliases(t *testing.T) {
	attachedWorkspace(t)
	rows := []executionSummary{{Targets: []string{"cluster40"}}, {Targets: []string{"40-dingofs"}}, {Targets: []string{"cluster16"}}}
	for _, name := range []string{"40-dingofs-DingoStore", "40-dingofs", "40-dingostore", "cluster40"} {
		if id := targetID(name); id != "40-dingofs" {
			t.Fatalf("%s resolves to %s", name, id)
		}
		got, err := selectRows(rows, "", "", name, true)
		if err != nil || len(got) != 2 {
			t.Fatalf("history for %s: %d, %v", name, len(got), err)
		}
	}
	e := catalogSummary(rows[0], knownTargets())
	if e.TargetIDs[0] != "40-dingofs" || e.Targets[0] != "40-dingofs" || rows[0].Targets[0] != "cluster40" {
		t.Fatalf("historical target projection: %+v", e)
	}
}

func TestDeploymentTargetNames(t *testing.T) {
	t.Chdir("../..")
	for name, id := range map[string]string{"cluster16": "16-tikv", "16-TiKV": "16-tikv", "40-dingofs-DingoStore": "40-dingofs", "79-rocky-TiKV": "79-rocky-tikv", "db-dingofs-DingoStore": "db-dingofs"} {
		a, err := publicEnvironment(name)
		if err != nil {
			t.Fatal(err)
		}
		b, err := publicEnvironment(id)
		if err != nil || a != b || targetID(name) != id {
			t.Errorf("%s and %s: %v", name, id, err)
		}
	}
}

func TestHistoryTaskFilter(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx, finish := beginExecution(t.Context(), "", "suite", "test", "", time.Now(), io.Discard, "integration", "case")
	x := recording(ctx)
	x.capture(report.Report{RunID: x.ID, Cases: []report.CaseResult{
		{ID: "read", EnvironmentProfile: "disk", Status: report.Pass},
		{ID: "write", EnvironmentProfile: "remote", Status: report.Pass},
	}}, nil)
	code := 0
	finish(&code)
	var output bytes.Buffer
	if executionCommand("report", []string{x.Short(), "--profile", "disk"}, &output, io.Discard) != 0 || !strings.Contains(output.String(), "PASS read disk") || strings.Contains(output.String(), "PASS write remote") {
		t.Fatalf("report profile filter: %s", output.String())
	}
	for args, want := range map[string]bool{
		"--refresh-index --type integration --scope case --case read --profile disk": true,
		"--case read --profile remote": false, "--scope suite": false, "--type regression": false, "--profile remote": true,
	} {
		var out, log bytes.Buffer
		if executionCommand("history", strings.Fields("--format json "+args), &out, &log) != 0 || strings.Contains(out.String(), x.ID) != want {
			t.Fatal(args, log.String(), out.String())
		}
	}
}

func TestStatusObservations(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx, finish := beginExecution(t.Context(), "", "suite", "smoke", "", time.Now(), io.Discard, "integration", "run")
	code := 0
	defer finish(&code)
	id := recording(ctx).ID
	dir := filepath.Join("output/runs", id)
	if err := privateTree(dir); err != nil {
		t.Fatal(err)
	}
	progress := map[string]any{"run_id": id, "tasks": []map[string]string{
		{"state": "recorded"}, {"state": "skipped"}, {"state": "running", "case_id": "read", "environment_profile": "remote"}, {"state": "pending"},
	}}
	if err := saveRecord(dir, "progress.json", progress); err != nil {
		t.Fatal(err)
	}
	rows, err := activeExecutions()
	if err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
	p := rows[0].Progress
	if p == nil || p.Recorded != 2 || p.Total != 4 || len(p.Running) != 1 || p.Running[0] != "read remote" || rows[0].Total() != 0 {
		t.Fatal(rows, p)
	}
	progress["run_id"] = strings.Repeat("a", 32)
	if err := saveRecord(dir, "progress.json", progress); err != nil {
		t.Fatal(err)
	}
	if liveProgress(rows[0]) != nil {
		t.Fatal("accepted unrelated progress")
	}
	devdir := filepath.Join(devReportRoot, id)
	if err := privateTree(devdir); err != nil {
		t.Fatal(err)
	}
	if err := saveRecord(devdir, "report.json", devExecution{ID: id, Planned: make([]plannedSelection, 3), Batches: make([]devBatch, 1)}); err != nil {
		t.Fatal(err)
	}
	if p := liveProgress(executionSummary{ID: id, Kind: "devtest"}); p == nil || p.Recorded != 1 || p.Total != 3 || p.Unit != "batch" {
		t.Fatal(p)
	}
}
