package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/steptrace"
)

func regressionRun(id string, at time.Time, status Status) Report {
	return Report{RunID: id, SuiteName: "smoke", SelectionScope: "suite", Seed: 1, SelectionDigest: "selection",
		StartedAt: at.Add(-time.Minute), FinishedAt: at, SuiteComplete: status == Pass,
		EnvironmentLock: &envlock.State{EnvironmentID: "test-lab"},
		Cases: []CaseResult{{ID: "fs.smoke", GroupID: "pair", Suite: "smoke", EnvironmentProfile: "no-cache", CaseDefinitionSHA256: "definition", CaseContractSHA256: "contract", Status: status,
			StepExecutions: []steptrace.Record{{Info: steptrace.Info{ID: "read-v1", Operation: "read", Actor: "reader", Path: "a"}, StartedAt: at.Add(-time.Second), At: at, Status: string(status),
				Results: []steptrace.Check{{Key: "content/v1", Passed: status == Pass, Expected: "version-1", Actual: "<untrusted>"}}}}}}}
}

func artifact(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestIssueEvidenceAndAllure(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "context.yaml")
	good := `version: 1
components:
  client: build-1
known_issues:
  - case: fs.smoke
    environment_profile: no-cache
    step: read-v1
    check: content/v1
    issue: BUG-88
    reason: wrong generation
`
	for _, data := range []string{"version: 2", good + "extra: true", good + "---\nversion: 1", strings.Replace(good, "read-v1", "", 1), good + good[strings.Index(good, "  - case"):]} {
		if err := os.WriteFile(input, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadContext(input); err == nil {
			t.Fatalf("accepted invalid context %q", data)
		}
	}
	if err := os.WriteFile(input, []byte(good), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, err := LoadContext(input)
	if err != nil {
		t.Fatal(err)
	}
	r := regressionRun("fixture", time.Now(), Fail)
	r.Context = ctx
	r.ClientConfigs = []ClientConfigEvidence{{Role: "client1", Version: "build-2"}}
	c := &r.Cases[0]
	c.DefinitionSnapshot = &DefinitionSnapshot{Steps: []StepSnapshot{{ID: "read-v1", Expectations: map[string]string{"content/v1": "must match payload"}}}}
	c.StepJournal = "pair-steps.jsonl"
	c.EventJournals = []string{"../bad-events.json"}
	c.Observations = make([]VisibilityObservation, 12)
	c.Observations[0].Phase = "drop-old"
	ev := cachegroup.SessionEvidence{SessionID: "cache1", Resources: []cachegroup.NodeResource{{Role: "node", MemberID: "member1", Running: true}}}
	c.CaptureMembers(ev)
	ev.Resources[0].Running = false
	c.CacheSession = &ev
	s := r.Summary()
	if s.Verdict != "FAIL" || r.ExitCode() != 1 || len(s.IssueMatches) != 1 || len(s.Versions) != 2 || !c.Members[0].Running {
		t.Fatalf("%+v %+v", s, c.Members)
	}
	if err := WriteFinal(dir, &r); err != nil {
		t.Fatal(err)
	}
	html := artifact(t, filepath.Join(dir, "report.html"))
	for _, value := range []string{"BUG-88", "must match payload", "&lt;untrusted&gt;", "version-1", "build-2", "diagnostics.json", `class="trace" open`} {
		if !strings.Contains(html, value) {
			t.Errorf("missing %s", value)
		}
	}
	diag := artifact(t, filepath.Join(dir, "diagnostics.json"))
	if !strings.Contains(diag, "pair-steps.jsonl") || !strings.Contains(diag, "member1") || strings.Contains(diag, "drop-old") || strings.Contains(diag, "bad-events.json") {
		t.Fatal(diag)
	}
	if junit := artifact(t, filepath.Join(dir, "junit.xml")); !strings.Contains(junit, "BUG-88") || !strings.Contains(junit, "<failure") {
		t.Fatal(junit)
	}
	out := filepath.Join(dir, "allure")
	if err = WriteAllure(out, r); err != nil {
		t.Fatal(err)
	}
	if err = WriteAllure(out, r); err == nil {
		t.Fatal("reused an existing directory")
	}
	if props := artifact(t, filepath.Join(out, "environment.properties")); !strings.Contains(props, "build-2") || !strings.Contains(props, "verdict=FAIL") {
		t.Fatal(props)
	}
	files, _ := filepath.Glob(filepath.Join(out, "*-result.json"))
	if len(files) != 1 {
		t.Fatal(files)
	}
	var result allureEntry
	if err = json.Unmarshal([]byte(artifact(t, files[0])), &result); err != nil {
		t.Fatal(err)
	}
	if result.Status != "failed" || len(result.Steps) != 1 || result.Steps[0].Status != "failed" || len(result.Steps[0].Attachments) != 4 {
		t.Fatalf("business failure lost in Allure %+v", result)
	}
	for _, a := range result.Steps[0].Attachments {
		body := artifact(t, filepath.Join(out, a.Source))
		if a.Name == "Expected" && !strings.Contains(body, "must match payload") {
			t.Fatal(body)
		}
		if a.Name == "Actual Output" && !strings.Contains(body, "<untrusted>") {
			t.Fatal(body)
		}
	}
	for _, mutate := range []func(*KnownIssue){func(k *KnownIssue) { k.Case += "x" }, func(k *KnownIssue) { k.Profile += "x" }, func(k *KnownIssue) { k.Step += "x" }, func(k *KnownIssue) { k.Check += "x" }} {
		before := ctx.KnownIssues[0]
		mutate(&ctx.KnownIssues[0])
		if len(r.Matches(*c)) != 0 {
			t.Fatal("different failure matched")
		}
		ctx.KnownIssues[0] = before
	}
	pass := regressionRun("after", time.Now(), Pass)
	pass.Context = ctx
	if len(pass.Matches(pass.Cases[0])) != 1 || pass.ExitCode() != 0 || pass.HasDiagnostics() {
		t.Fatal("unexpected recovered status")
	}
	pass.FinishedAt = time.Time{}
	if len(pass.Summary().IssueMatches) > 0 || pass.Summary().Verdict != "UNFINISHED" {
		t.Fatal("matched unfinished run")
	}
}

func TestHistoryScopeAndChanges(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	save := func(dir string, r Report) {
		t.Helper()
		path := filepath.Join(root, dir)
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
		if err := WriteJSON(path, r); err != nil {
			t.Fatal(err)
		}
	}
	add := func(id string, hours int, status Status, mutate func(*Report)) {
		r := regressionRun(id, now.Add(-time.Duration(hours)*time.Hour), status)
		if mutate != nil {
			mutate(&r)
		}
		save(id, r)
	}
	add("first", 200, Pass, nil)
	add("new", 100, Fail, nil)
	add("subset", 90, Pass, func(r *Report) { r.SelectionScope = "group" })
	add("retry", 88, Pass, func(r *Report) { r.ParentRun = "new" })
	add("mount", 85, Pass, func(r *Report) { r.SelectionScope = "mount" })
	add("config", 82, Pass, func(r *Report) { r.SelectionDigest = "other" })
	add("persist", 60, Fail, nil)
	add("unfinished", 45, Pass, func(r *Report) { r.FinishedAt = time.Time{} })
	add("fixed", 4, Pass, func(r *Report) { r.Context = &Context{Version: 1, Revision: "private-revision"} })
	add("changed", 1, Fail, func(r *Report) { r.Cases[0].CaseContractSHA256 = "next" })
	add(".archive", 1, Pass, nil)
	save("fixed-copy", regressionRun("persist", now.Add(-60*time.Hour), Fail))
	save("clash", regressionRun("conflict", now, Fail))
	save("clash2", regressionRun("conflict", now, Pass))
	h, err := ScanHistory(root, now)
	if err != nil {
		t.Fatal(err)
	}
	if h.Archive.Runs != 10 || len(h.Runs) != 10 || len(h.Warnings) != 1 || h.Month.Runs != 6 || h.Week.Runs != 5 || h.Week.Passed != 2 {
		t.Fatalf("runs=%d warnings=%v 7d=%+v 30d=%+v", len(h.Runs), h.Warnings, h.Week, h.Month)
	}
	runs := map[string]HistoryRun{}
	for _, r := range h.Runs {
		runs[r.ID] = r
	}
	if len(runs["new"].Problems) != 1 || !strings.Contains(runs["new"].Problems[0], "content/v1") {
		t.Fatal(runs["new"])
	}
	if len(runs["new"].New) != 1 || runs["persist"].Baseline != "new" || len(runs["persist"].Persistent) != 1 || len(runs["fixed"].Recovered) != 1 || runs["changed"].Compared != 0 || !runs["changed"].Latest || runs["fixed"].Latest || !runs["config"].Latest {
		t.Fatal(runs)
	}
	if len(h.Failures) != 2 || h.Failures[0].Failures != 2 || h.Failures[0].Changes != 2 {
		t.Fatal(h.Failures)
	}
	if err = h.Write(root); err != nil {
		t.Fatal(err)
	}
	if _, e := os.Stat(filepath.Join(root, "daily")); !os.IsNotExist(e) || strings.Contains(artifact(t, filepath.Join(root, "index.html")), "daily/daily.md") {
		t.Fatal("unexpected daily export")
	}
	if err = h.WriteWithDaily(root, true); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(artifact(t, filepath.Join(root, "index.html")), "ZgotmplZ") {
		t.Fatal("unsafe link or style")
	}
	for _, name := range []string{"daily.eml", "wecom.json"} {
		v := artifact(t, filepath.Join(root, "daily", name))
		if strings.Contains(v, "private-revision") || strings.Contains(v, "test-lab") || !strings.Contains(v, "恢复 1 项") {
			t.Fatal(v)
		}
	}
	other := t.TempDir()
	if err = os.WriteFile(filepath.Join(other, "index.html"), []byte("mine"), 0600); err != nil {
		t.Fatal(err)
	}
	if h.Write(other) == nil || artifact(t, filepath.Join(other, "index.html")) != "mine" {
		t.Fatal("overwrote unrelated homepage")
	}
}
