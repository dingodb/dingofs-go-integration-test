package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTeamReportAccess(t *testing.T) {
	const addr = "10.0.0.1:8890"
	handler := teamHandler(addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("private")) }))

	call := func(method, p, body string, code int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "http://"+addr+p, strings.NewReader(body))
		r.RemoteAddr = "10.0.0.2:123"
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s got %d", p, w.Code)
		}
		return w
	}
	for _, path := range []string{"/", "/view"} {
		if loc := call("GET", path, "", 303).Header().Get("Location"); loc != "/view/" {
			t.Fatalf("%s redirected to %s", path, loc)
		}
	}
	res := call("GET", "/view/", "", 200)
	if len(res.Result().Cookies()) != 0 || res.Body.String() != "private" {
		t.Fatal("expected direct access without cookies")
	}
	call("HEAD", "/view/", "", 200)
	call("POST", "/view/", "key=test", 405)
	for _, path := range []string{"/view/history", "/view/executions", "/view/executions/", "/view/executions/index.html"} {
		if loc := call("GET", path, "", 302).Header().Get("Location"); loc != "/view/#executions" {
			t.Fatalf("%s redirected to %s", path, loc)
		}
	}
	call("GET", "/view/evidence/x/../summary.json", "", 404)
	call("GET", "/.runtime/report.key", "", 404)
}

func TestTeamReportPrivateHost(t *testing.T) {
	h := teamHandler("10.0.0.1:8890", http.NotFoundHandler())
	for _, host := range []string{"unknown:8890", "10.0.0.1:8890"} {
		r := httptest.NewRequest("GET", "http://"+host+"/view/", nil)
		if host == "unknown:8890" {
			r.RemoteAddr = "10.0.0.5:8888"
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
}

func TestTeamReportCatalog(t *testing.T) {
	t.Chdir(t.TempDir())
	run := strings.Repeat("a", 32)
	if err := os.MkdirAll("results/example", 0700); err != nil {
		t.Fatal(err)
	}
	source := "results/example/report.json"
	if err := os.WriteFile(source, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []string{"b", "c"} {
		x := executionRecord{executionSummary: executionSummary{ID: strings.Repeat(prefix, 32), Name: "suite", Started: time.Now(), Runs: []string{run}}, Batches: []executionBatch{{ID: run, Source: source}}}
		if err := x.write(); err != nil {
			t.Fatal(err)
		}
	}
	w := httptest.NewRecorder()
	serveCatalog(w)
	var rows []catalogEntry
	if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil || len(rows) != 2 || strings.Contains(w.Body.String(), source) {
		t.Fatal(w.Body.String())
	}
	for _, row := range rows {
		if len(row.Batches) != 1 || row.Batches[0].URL != "/view/evidence/"+row.ID+"/"+run+"/report.html" {
			t.Fatal(row)
		}
		x, err := webExecution("", run, "", row.ID)
		if err != nil || x.ID != row.ID {
			t.Fatal(x.ID, err)
		}
		if _, err := webExecution("", strings.Repeat("d", 32), "", row.ID); err == nil {
			t.Fatal("unrelated batch accepted")
		}
	}
}

func TestTeamFullMatrixHistoryLink(t *testing.T) {
	t.Chdir(t.TempDir())
	id := strings.Repeat("a", 32)
	x := executionRecord{executionSummary: executionSummary{ID: id, Kind: "full-matrix", Name: "round", Started: time.Now()}}
	if err := x.write(); err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(x.Page); err != nil || strings.Contains(string(raw), "/view/#compare") {
		t.Fatal("offline page should not depend on the live team service", err)
	}
	w := httptest.NewRecorder()
	serveTeamPage(w, httptest.NewRequest("GET", "/view/executions/"+id, nil), http.NotFoundHandler())
	if w.Code != 200 || !strings.Contains(w.Body.String(), "/view/#compare?scope=review%3A"+id) {
		t.Fatalf("comparison link missing, status %d", w.Code)
	}
}

func TestTeamWorkspaceEvidence(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	id, run, foreign := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	dir := "output/runs/" + run
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := root + "/" + dir + "/report.json"
	write := func(r, owner string) {
		if err := os.WriteFile(path, []byte(`{"RunID":"`+r+`","execution_id":"`+owner+`"}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(run, id)
	b := executionBatch{ID: run, Source: path}
	now := time.Now()
	x := executionRecord{executionSummary: executionSummary{ID: id, UID: os.Geteuid(), Name: "case", Started: now, Finished: now.Add(time.Minute), Runs: []string{run}}, Batches: []executionBatch{b}}
	if err := x.write(); err != nil {
		t.Fatal(err)
	}
	get := func(url string, code int) string {
		t.Helper()
		w := httptest.NewRecorder()
		serveTeamPage(w, httptest.NewRequest("GET", "/view/"+url, nil), http.NotFoundHandler())
		if w.Code != code {
			t.Fatalf("%s => %d", url, w.Code)
		}
		return w.Body.String()
	}
	url := "evidence/" + id + "/" + run + "/"
	for _, endpoint := range []string{"catalog.json", "executions/" + id} {
		body := get(endpoint, 200)
		if strings.Contains(body, root) || !strings.Contains(body, "/view/"+url+"report.html") {
			t.Fatalf("incorrect link on %s", endpoint)
		}
	}
	if !strings.Contains(get("latest.json", 200), id) {
		t.Fatal("latest missing")
	}
	get(url+"report.html", 200)
	get(url+"report.json", 200)
	get("evidence/"+foreign+"/"+run+"/report.html", 404)
	get(url+"private.key", 404)
	write(foreign, id)
	get(url+"report.html", 409)
	write(run, foreign)
	get(url+"report.html", 409)
	get(url+"report.json", 404)
	if err := os.Symlink(root+"/output", "results"); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{root + "/results/runs/" + run + "/report.json", root + "/output/../" + dir + "/report.json",
		root + "/../outside/report.json", "../" + dir + "/report.json", dir + "/summary.json", "output/missing/report.json"} {
		if e := resolveBatch(id, executionBatch{ID: run, Source: source}); e.url != "" || e.reason == "" {
			t.Fatal(source, e)
		}
	}
	if e := resolveBatch(id, executionBatch{ID: foreign, Source: path}); e.reason != "批次目录与编号不符" {
		t.Fatal(e)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(get("executions/"+id, 200), "证据文件缺失") {
		t.Fatal("missing reason")
	}
}

func TestTeamWorkerInControllerDirectory(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	id, run := strings.Repeat("a", 32), strings.Repeat("b", 32)
	dir := "results/regressions/" + id
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	file := dir + "/regression-" + run + ".json"
	if err := os.WriteFile(file, []byte(`{"RunID":"`+run+`"}`), 0600); err != nil {
		t.Fatal(err)
	}
	e := resolveBatch(id, executionBatch{ID: run, Source: root + "/" + file})
	if e.source != file || e.url == "" {
		t.Fatal(e)
	}
}

func TestTeamCatalogPreservesTargetID(t *testing.T) {
	e := catalogSummary(executionSummary{Targets: []string{"cluster40", "legacy"}}, map[string]string{"cluster40": "40-dingofs-DingoStore"})
	if strings.Join(e.TargetIDs, ",") != "cluster40,legacy" || strings.Join(e.Targets, ",") != "40-dingofs-DingoStore,legacy" {
		t.Fatal(e)
	}
}
