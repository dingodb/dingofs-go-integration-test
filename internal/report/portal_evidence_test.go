package report

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
)

func TestPortalProjection(t *testing.T) {
	r := regressionRun("example", time.Now(), Fail)
	r.Groups = []GroupResult{{GroupID: "pair"}}
	r.EffectiveGroups = map[string]json.RawMessage{"pair": []byte(`{
		"ConsistencyWindow":10000000000, "SSHPasswordFile":"never-copy",
		"Clients":[{"Role":"client1","Profile":"local","Command":"never-copy"}],
		"Profiles":{"local":{"EnableCache":true,"EnableStage":false,"Secret":"never-copy"}}
	}`)}
	c := &r.Cases[0]
	c.StepExecutions[0].Detail = "hardlink mtime: expected 1, got 2"
	c.StepExecutions[0].Results[0].Detail = "expected=true actual=false"
	yes := true
	c.Observations = []VisibilityObservation{{Phase: "verify-rename", Elapsed: 10 * time.Second, OldExists: &yes,
		PathMismatches: []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"}}}
	c.Remount = &RemountEvidence{
		BeforeWriter: ClientLifecycleIdentity{PID: 1, MountID: 970, StartToken: "start-1"},
		AfterWriter:  ClientLifecycleIdentity{PID: 2, MountID: 970, StartToken: "start-2"},
		CacheBefore:  "never-copy", CacheAfter: "never-copy",
	}
	c.CachePath = &cachepath.Evidence{Status: "PASS", Reason: "no client cache path observed; object-store access unverified"}
	v := portalSnapshot(r, r.Summary(), "")
	b, err := json.Marshal(v)
	if err != nil || bytes.Contains(b, []byte("never-copy")) {
		t.Fatal("unsafe portal configuration")
	}
	g := v.Groups[0]
	if g.Window != 10000 || len(g.Clients) != 1 || g.Clients[0].Policy == nil || !*g.Clients[0].Policy.EnableCache || *g.Clients[0].Policy.EnableStage || g.Clients[0].Policy.Writeback != nil {
		t.Fatal("lost configuration or confused absent and disabled policies")
	}
	task := v.Tasks[0]
	if task.Finding != c.StepExecutions[0].Detail || task.Issue.Reason != c.StepExecutions[0].Results[0].Detail || task.Issue.Actor != "reader" {
		t.Fatal("lost assertion, actor or step evidence")
	}
	if o := task.Observations[0]; o.Total != 9 || len(o.Mismatches) != 8 || o.Millis != 10000 || !*o.OldExists {
		t.Fatal("incorrect observation summary")
	}
	if m := task.Mount; m.BeforeWriter.PID != 1 || m.AfterWriter.PID != 2 || m.AfterWriter.StartToken != "start-2" || m.Directory != "沿用原目录路径" {
		t.Fatal("mount ID reuse hid the process replacement")
	}
	if task.Paths[0].Layer != "已绕过客户端缓存" {
		t.Fatal("cache bypass reported as remote hit")
	}
	c.CachePath.Hits = 1
	if portalSnapshot(r, r.Summary(), "").Tasks[0].Paths[0].Layer == "已绕过客户端缓存" {
		t.Fatal("inconsistent metrics must not be interpreted as bypass")
	}
	r.FinishedAt = time.Time{}
	if task := portalSnapshot(r, r.Summary(), "").Tasks[0]; task.Status != "UNFINISHED" || task.Issue != nil || len(task.Known) > 0 {
		t.Fatal("interim results treated as final")
	}
}

func TestPortalSingleRunStartsUseStepEvidence(t *testing.T) {
	r := regressionRun("retry-run", time.Now(), Fail)
	r.AttemptKind, r.ParentRun = "retry", "previous"
	r.Cases = append(r.Cases, CaseResult{ID: "blocked", Status: Blocked})
	p := portalSnapshot(r, r.Summary(), "")
	if !p.Tasks[0].Started || p.Tasks[1].Started || p.S.Scenarios.Executions != 1 {
		t.Fatal("task status or selection was counted as a start")
	}
	for _, data := range []any{r, p.S} {
		raw, err := json.Marshal(data)
		if err != nil || !bytes.Contains(raw, []byte(`"attempt_kind":"retry"`)) || !bytes.Contains(raw, []byte(`"parent_run":"previous"`)) {
			t.Fatal("attempt context unavailable to browser")
		}
	}
}

func TestPortalRegressionStartsUseTheirOwnChildren(t *testing.T) {
	const raw = `{
		"run_id":"plan","plan":{"tasks":2,"batches":[{"suite":"smoke"},{"suite":"integration"}]},
		"tasks":[
			{"batch":1,"case":"fs.smoke","group":"pair","profile":"no-cache","scenario_id":"same","verdict":"FAIL"},
			{"batch":2,"case":"fs.smoke","group":"pair","profile":"no-cache","scenario_id":"same","verdict":"PASS"}
		],
		"attempts":[
			{"batch":1,"kind":"initial","task_indices":[0],"results":[{"status":"BLOCKED","executed":false}]},
			{"batch":1,"kind":"retry","task_indices":[0],"run_id":"failed","results":[{"status":"FAIL","executed":true}]},
			{"batch":2,"kind":"initial","task_indices":[0],"run_id":"missing","results":[{"status":"PASS","executed":true}]},
			{"batch":1,"kind":"resume","task_indices":[0],"run_id":"passed","results":[{"status":"PASS","executed":true}]}
		]} `
	v, ok := regressionReview([]byte(raw))
	if !ok || v.Scenarios.Total != 1 || v.Scenarios.Executions != 3 || v.Scenarios.Items[0].Verdict != Fail {
		t.Fatal("unexpected scenario verdict or starts")
	}
	h := History{reviews: []review{v}}
	for _, tc := range []struct {
		id, kind string
		status   Status
	}{{"failed", "retry", Fail}, {"passed", "resume", Pass}} {
		r := regressionRun(tc.id, time.Now(), tc.status)
		r.ExecutionID, r.Batch, r.AttemptKind = "plan", 1, tc.kind
		r.Cases[0].ScenarioID = "same"
		if tc.status == Fail {
			r.Cases = append([]CaseResult{{ID: "other", Status: Skip}}, r.Cases...)
		}
		h.Runs = append(h.Runs, HistoryRun{ID: tc.id, portal: portalSnapshot(r, r.Summary(), "")})
	}
	h.bindRegressions()
	items := h.Portal().Reviews[0].Tasks
	want := []portalStart{
		{Order: 1, Kind: "retry", Status: Fail, Run: "failed", Number: 2},
		{Order: 3, Kind: "resume", Status: Pass, Run: "passed", Number: 1},
	}
	if !slices.Equal(items[0].Starts, want) || items[0].Run != "failed" || items[0].Number != 2 || items[0].Attempts != "BLOCKED → FAIL → PASS" {
		t.Fatalf("lost attempts or mixed child evidence: %+v", items[0])
	}
	if !slices.Equal(items[1].Starts, []portalStart{{Order: 2, Kind: "initial", Status: Pass}}) {
		t.Fatalf("linked missing child to a different attempt: %+v", items[1])
	}
	old, ok := regressionReview([]byte(strings.Replace(raw, `,"executed":false`, "", 1)))
	if !ok || old.Tasks[0].Starts != nil || old.Tasks[0].Attempts != items[0].Attempts {
		t.Fatal("claimed a complete timeline from incomplete evidence")
	}
}

func TestPortalStartsDistinguishBlockedFromMissingHistory(t *testing.T) {
	v, ok := regressionReview([]byte(`{
		"run_id":"plan","plan":{"tasks":2,"batches":[{"suite":"smoke"}]},
		"tasks":[{"batch":1,"case":"a","verdict":"BLOCKED"},{"batch":1,"case":"b","verdict":"FAIL","executed":true}],
		"attempts":[{"batch":1,"kind":"initial","task_indices":[0],"results":[{"status":"BLOCKED","executed":false}]}]
	}`))
	if !ok || len(v.Tasks) != 2 {
		t.Fatal("could not read partial history")
	}
	for _, tc := range []struct {
		item reviewTask
		want string
	}{
		{v.Tasks[0], `"Starts":[]`},
		{v.Tasks[1], `"Starts":null`},
		{reviewTask{Attempts: "FAIL > PASS"}, `"Starts":null`},
	} {
		raw, err := json.Marshal(tc.item)
		if err != nil || !bytes.Contains(raw, []byte(tc.want)) {
			t.Fatalf("want %s in %s", tc.want, raw)
		}
	}
}

func TestPortalReplayIsReadOnly(t *testing.T) {
	args := []string{"plan", "--dry-run", "--failed-from", "output/a/report.json", "--run-file", "configs/my run.yaml"}
	if !slices.Equal(previewArgs(args), args) {
		t.Fatal("safe dry-run unavailable")
	}
	for _, invalid := range [][]string{
		append([]string{"run"}, args[1:]...), args[:4], append(slices.Clone(args), "--allow-process-fault", "true"),
		append(slices.Clone(args), "--output", "x;run"), append(slices.Clone(args), "--config", "/view/example/key"),
		append(slices.Clone(args), "--tag", "$(echo x)"), append(slices.Clone(args), "--run-file", "override"),
	} {
		if previewArgs(invalid) != nil {
			t.Fatal("accepted an unsafe plan")
		}
	}
}

func TestPortalOnlineEvidence(t *testing.T) {
	root, r := portalFixture(t)
	dir, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	site, err := loadSite(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	initial := portalPayload(t, site.index).Runs[0]
	if initial.DetailURL == "" || len(initial.Tasks[0].Steps) != 0 || initial.Tasks[0].Issue.Check == "" {
		t.Fatal("expected an index with the first issue and no steps")
	}
	const host = "10.0.0.2:8890"
	const prefix = "/view/example-key"
	handler := previewHandler(host, prefix, http.HandlerFunc(site.serveArtifacts))
	get := func(method, path, encoding string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "http://"+host+path, nil)
		req.RemoteAddr = "10.1.0.2:4020"
		req.Header.Set("Accept-Encoding", encoding)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Referrer-Policy") != "no-referrer" {
			t.Fatalf("%s %s: status %d, headers %v", method, path, w.Code, w.Header())
		}
		return w
	}
	for _, method := range []string{"GET", "HEAD"} {
		if w := get(method, prefix, "", 307); w.Header().Get("Location") != prefix+"/" {
			t.Fatal("wrong redirect")
		}
	}
	get("GET", "/view/wrong", "", 404)
	get("POST", prefix, "", 404)
	path := "/" + initial.DetailURL
	get("GET", path, "", 404)
	get("GET", "/view/wrong"+path, "", 404)
	get("GET", prefix+"/portal/missing.json", "", 404)
	get("POST", prefix+path, "", 405)
	if w := get("HEAD", prefix+path, "", 200); w.Body.Len() != 0 {
		t.Fatal("HEAD returned body")
	}
	w := get("GET", prefix+path, "", 200)
	var full portalRun
	if json.Unmarshal(w.Body.Bytes(), &full) != nil || full.S.RunID != r.RunID || full.Tasks[0].Steps[0].Results[0].Actual != "<untrusted>" || full.DetailURL != "" || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatal("lost indexed evidence")
	}
	if initial.DetailURL != fmt.Sprintf("portal/%x.json", sha256.Sum256(w.Body.Bytes())) {
		t.Fatal("snapshot key not bound to evidence")
	}
	w = get("GET", prefix+"/", "br, gzip", 200)
	if w.Header().Get("Content-Encoding") != "gzip" || w.Header().Get("Vary") != "Accept-Encoding" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "connect-src 'self'") {
		t.Fatal("missing encoding or same-origin policy")
	}
	z, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(z)
	if err != nil || z.Close() != nil || !bytes.Equal(b, site.index) {
		t.Fatal("different compressed index")
	}
	if !bytes.Equal(get("GET", prefix+"/", "gzip;q=0", 200).Body.Bytes(), site.index) {
		t.Fatal("unexpected encoding")
	}
}

func TestReleaseScopeInPortal(t *testing.T) {
	v, ok := regressionReview([]byte(`{"run_id":"one","started_at":"2026-01-01T00:00:00Z","executed_tasks":1,"plan":{"tasks":1,"batches":[{"suite":"release"}],"release":{"observations":4,"unsupported":3}},"tasks":[{"case":"fs.smoke","batch":1,"verdict":"PASS"}]}`))
	if !ok || v.Release == nil || v.Release.Diagnostics != 4 || v.Release.Gaps != 3 || v.Executed != 1 || v.Start.IsZero() || !v.End.IsZero() {
		t.Fatal("lost release scope or inferred final verdict")
	}
}

func TestPortalDailyKeepsBaselineAndKnownRulesSeparate(t *testing.T) {
	at := time.Date(2026, 12, 14, 16, 1, 0, 0, time.UTC)
	h := History{GeneratedAt: at.Add(time.Minute)}
	for i, status := range []Status{Pass, Fail, Fail, Pass} {
		r := regressionRun(fmt.Sprintf("run-%d", i), at.Add(time.Duration(i)*time.Second), status)
		if i == 2 {
			r.Context = &Context{KnownIssues: []KnownIssue{{Case: "fs.smoke", Profile: "no-cache", Step: "read-v1", Issue: "internal-ref"}}}
		}
		if i == 3 {
			r.ParentRun = "run-2"
		}
		row := historyRow(r, r.Summary(), "")
		row.portal = portalSnapshot(r, r.Summary(), "")
		h.Runs = append(h.Runs, row)
	}
	h.aggregate()
	_, message, _ := h.dailyDraft()
	for _, expected := range []string{"可比 2 项，新增失败 1 项，持续失败 1 项，恢复 0 项", "已知问题 1 次，未匹配规则 1 次", "2026-12-14 UTC"} {
		if !strings.Contains(message, expected) {
			t.Fatalf("unexpected aggregate: %s", message)
		}
	}
	if strings.Contains(message, "internal-ref") || strings.Contains(message, "test-lab") {
		t.Fatal("notification leaked source details")
	}
}

func TestRegressionChildrenDoNotReplaceWholeRun(t *testing.T) {
	at := time.Now()
	h := History{GeneratedAt: at, reviews: []review{{Name: "plan", Native: true}}}
	for i, id := range []string{"first", "child", "retry", "last"} {
		r := regressionRun(id, at.Add(time.Duration(i-4)*time.Minute), Pass)
		if id == "child" {
			r.Batch = 1
			r.ExecutionID = "plan"
		}
		if id == "retry" {
			r.AttemptKind = "retry"
		}
		row := historyRow(r, r.Summary(), "")
		row.portal = portalSnapshot(r, r.Summary(), "")
		h.Runs = append(h.Runs, row)
	}
	h.bindRegressions()
	h.aggregate()
	if h.Archive.Runs != 4 || h.Week.Runs != 2 || h.Runs[0].Baseline != "first" || !h.Runs[1].RegressionChild || !h.Runs[2].RegressionChild {
		t.Fatal("partial runs entered baseline or disappeared from history")
	}
}

func TestRegressionHistoryComparisonScope(t *testing.T) {
	v, ok := regressionReview([]byte(`{
	  "run_id":"plan","plan":{"tasks":3,"batches":[{"suite":"smoke","tasks":[{"disposition":"required","definition_sha256":"def","contract_sha256":"check"},{"disposition":"unsupported"}]}]},
	  "tasks":[{"batch":1,"case":"a","verdict":"FAIL"},{"batch":1,"case":"b","verdict":"BLOCKED"},{"batch":1,"case":"c","observation":true,"verdict":"INCONCLUSIVE"}]
	}`))
	if !ok || v.Tasks[0].Definition != "def" || v.Tasks[0].Contract != "check" || v.Tasks[0].Disposition != "required" || v.Tasks[1].Disposition != "unsupported" || v.Tasks[2].Disposition != "observation" {
		t.Fatalf("lost task dispositions: %+v", v.Tasks)
	}
}

func TestCTOExpiryControlRendering(t *testing.T) {
	r := regressionRun("example", time.Now(), Fail)
	c := &r.Cases[0]
	c.CTOExpiryControls = []CTOExpiryControl{
		{Mode: "same-file", Phase: "v2", WindowS: 11, Started: 11 * time.Second, Status: Pass, Version: "current"},
		{Mode: "delayed-only", Phase: "v2", WindowS: 11, Started: 11 * time.Second, Status: Fail, Version: "previous"},
	}
	task := portalSnapshot(r, r.Summary(), "").Tasks[0]
	if task.Status != Fail || !slices.Equal(task.CTOExpiryControls, c.CTOExpiryControls) {
		t.Fatal("diagnostic data changed or obscured the verdict")
	}
	md := RenderMarkdown(r)
	for _, s := range []string{"原文件重读", "独立文件延迟首读", "11.000000", "current", "previous"} {
		if !strings.Contains(md, s) {
			t.Errorf("missing %s", s)
		}
	}
}
