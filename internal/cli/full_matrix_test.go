package cli

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

func TestImportFullMatrix(t *testing.T) {
	for _, base := range []string{"results/round", "output/full-matrix/round"} {
		t.Run(base, func(t *testing.T) { testImportFullMatrix(t, base) })
	}
}

func testImportFullMatrix(t *testing.T, base string) {
	t.Chdir(t.TempDir())
	write := func(path, body string) {
		t.Helper()
		path = filepath.Join(base, path)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("full.start", "2026-12-19T08:11:07+08:00")
	write("full.end", "2026-12-19T10:35:42+08:00")
	write("all.json", `{"run_file":"/archive/configs/runs/all.yaml","environment_id":"cluster40","matrix_sha256":"`+strings.Repeat("1", 64)+`","tasks":2,"batches":[{"config":"/archive/configs/suites/io/src.yaml","suite":"test","tasks":[{"case":"read","profile":"cold","group":"g","scenario_id":"one"},{"case":"quota","profile":"cold","group":"g","scenario_id":"two"}]}]}`)
	const ledger = "\ufeffbatch,source,suite,group,profile,case,scenario_id,phase,status,executed,reason\n1,suites/io/src.yaml,test,g,cold,read,one,tail,FAIL,True,mismatch\n1,suites/io/src.yaml,test,g,cold,quota,two,tail,BLOCKED,False,unsupported\n"
	write("comparison.csv", ledger)
	id, run := strings.Repeat("a", 32), strings.Repeat("b", 32)
	start := time.Date(2026, 12, 19, 1, 0, 0, 0, time.UTC)
	worker := "regression-" + strings.Repeat("c", 32) + ".json"
	raw := report.Report{RunID: run, RunInfo: report.RunInfo{ExecutionID: id}, StartedAt: start, FinishedAt: start.Add(time.Minute), Cases: []report.CaseResult{{ID: "read", GroupID: "g", ScenarioID: "one", EnvironmentProfile: "cold", Status: report.Fail, StepExecutions: []steptrace.Record{{Info: steptrace.Info{ID: "verify"}, Status: "FAIL", StartedAt: start}}}}}
	phase := executionRecord{executionSummary: executionSummary{ID: id, Name: "tail", Targets: []string{"cluster40"}, Started: start, Finished: raw.FinishedAt}, Batches: []executionBatch{{ID: run, Source: worker, Resources: "RELEASED", Verdict: "FAIL", Cases: []taskRecord{{ID: "read", Group: "g", Profile: "cold", Status: report.Fail}}}}}
	for dir, data := range map[string]any{"executions/day/round": phase, "regressions/" + id: raw} {
		name := "execution.json"
		if strings.HasPrefix(dir, "regressions") {
			name = worker
		}
		path := filepath.Join(base, "output", dir)
		if err := privateTree(path); err != nil {
			t.Fatal(err)
		}
		if err := saveRecord(path, name, data); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := importFull(base); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := executionList()
	if err != nil || len(rows) != 1 || rows[0].Type != "regression" || rows[0].Scope != "run" || rows[0].Total() != 2 || rows[0].Verdict != "FAIL" {
		t.Fatal(rows, err)
	}
	h, err := report.ScanHistory("output", time.Now())
	if err != nil || len(h.Portal().Reviews) != 1 || h.Portal().Reviews[0].Executed != 1 || h.Portal().Reviews[0].Scenarios.Total != 2 {
		t.Fatal(err, h.Warnings)
	}
	x, err := loadExecution(rows[0])
	if err != nil {
		t.Fatal(err)
	}
	for path, code := range map[string]int{"report.html": 200, "state.json": 404, "report.json": 404} {
		w := httptest.NewRecorder()
		report.ServeIndexedArtifact(w, httptest.NewRequest("GET", "/", nil), x.Batches[0].Source, run, path)
		if w.Code != code {
			t.Fatalf("worker %s: %d", path, w.Code)
		}
	}
	for _, bad := range []string{strings.Replace(ledger, "suites/io/", "suites/other/", 1), strings.Replace(ledger, "True", "False", 1), strings.Replace(ledger, "FAIL", "PASS", 1), strings.Replace(ledger, "one", "two", 1), strings.TrimSuffix(ledger, "1,suites/io/src.yaml,test,g,cold,quota,two,tail,BLOCKED,False,unsupported\n")} {
		write("comparison.csv", bad)
		if importFull(base) == nil {
			t.Fatal("accepted conflicting or incomplete ledger")
		}
	}
}

func TestFullMatrixRecoveryOwnerAndTime(t *testing.T) {
	dir := t.TempDir()
	start := time.Date(2026, 12, 19, 2, 0, 0, 0, time.UTC)
	at, end := start.Add(time.Minute), start.Add(2*time.Minute)
	lock := map[string]any{"status": "ready", "environment_id": "target", "owner": map[string]string{"run_id": "owner"}, "held": false, "updated": at}
	write := func() {
		t.Helper()
		if err := saveRecord(dir, "tail.pre", lock); err != nil {
			t.Fatal(err)
		}
	}
	write()
	if got := verifiedRecovery(dir, "tail", "owner", "target", start, end); got == nil || !got.Equal(at) {
		t.Fatal(got)
	}
	if verifiedRecovery(dir, "tail", "another", "target", start, end) != nil ||
		verifiedRecovery(dir, "tail", "owner", "other", start, end) != nil ||
		verifiedRecovery(dir, "tail", "owner", "target", at, end) != nil ||
		verifiedRecovery(dir, "tail", "owner", "target", start, start) != nil {
		t.Fatal("unrelated or stale recovery accepted")
	}
	lock["held"] = true
	write()
	if verifiedRecovery(dir, "tail", "owner", "target", start, end) != nil {
		t.Fatal("accepted a held lock")
	}
}

func TestFullMatrixFollowupMatchesUniqueScenarioAndBuild(t *testing.T) {
	t.Chdir(t.TempDir())
	const dir = "results/round"
	id, exec := strings.Repeat("a", 32), strings.Repeat("b", 32)
	base := filepath.Join(dir, "output/runs", id)
	if err := privateTree(base); err != nil {
		t.Fatal(err)
	}
	end := time.Now().UTC()
	item := report.MatrixItem{ID: "read", Profile: "cold", ScenarioID: "one", Run: "original", Status: report.Fail, Disposition: "required"}
	m := report.FullMatrix{End: end, Environment: "cluster40", ScopeVerified: true, Items: []report.MatrixItem{item, item}}
	raw := report.Report{RunID: id, RunnerSHA256: "build", StartedAt: end.Add(time.Minute), FinishedAt: end.Add(2 * time.Minute),
		Cases: []report.CaseResult{{ID: "read", EnvironmentProfile: "cold", ScenarioID: "one", Status: report.Pass,
			StepExecutions: []steptrace.Record{{Info: steptrace.Info{ID: "verify"}, Status: "PASS", StartedAt: end.Add(time.Minute)}}}}}
	raw.ExecutionID, raw.RunEnvironment = exec, m.Environment
	if err := saveRecord(base, "report.json", raw); err != nil {
		t.Fatal(err)
	}
	var x executionRecord
	link := func(build string) { x.linkFollowup(dir, exec, id, map[string]string{"original": build}, &m) }
	link("build")
	m.Items[1].ScenarioID = "other"
	link("different")
	if len(x.FollowupSources) > 0 || len(m.Items[0].Followups) > 0 {
		t.Fatal("matched ambiguous or different build")
	}
	link("build")
	link("build")
	a := m.Items[0].Followups
	if len(a) != 1 || a[0].Status != report.Pass || a[0].Run != id || m.Items[0].Status != report.Fail || m.Gate().Failed != 2 || len(x.Runs) != 0 || len(x.FollowupSources) != 1 {
		t.Fatal("incorrect follow-up projection", a)
	}
}
