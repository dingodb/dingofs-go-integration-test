package report

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func portalPayload(t *testing.T, page []byte) portalData {
	t.Helper()
	_, rest, ok := bytes.Cut(page, []byte(`<script id="portal-data" type="application/json">`))
	raw, _, end := bytes.Cut(rest, []byte("</script>"))
	var data portalData
	if !ok || !end || json.Unmarshal(raw, &data) != nil {
		t.Fatal("missing or invalid embedded JSON")
	}
	return data
}

func portalFixture(t *testing.T) (string, Report) {
	t.Helper()
	root := t.TempDir()
	r := regressionRun("test-run", time.Now().Add(-time.Minute), Fail)
	r.Cases[0].CaseName = "</script><img src=x onerror=alert(1)>"
	r.Cases[0].StepJournal = "task-steps.jsonl"
	r.Cases[0].SelectionSources = []SelectionSource{{Suite: "smoke", EnvironmentProfile: "no-cache"}, {Suite: "daily", EnvironmentProfile: "other"}}
	dir := filepath.Join(root, "runs", "one")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "report.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	return root, r
}

func TestPortalSingleAndReviewedHistory(t *testing.T) {
	root, r := portalFixture(t)
	page, err := RenderHTML(r)
	if err != nil || bytes.Contains(page, []byte("</script><img")) {
		t.Fatalf("unsafe HTML: %v", err)
	}
	view := portalPayload(t, page)
	if !reflect.DeepEqual(view.Domains, portalDomains()) {
		t.Fatal("missing domain catalog in standalone report")
	}
	row := view.Runs[0].Tasks[0]
	if view.History != nil || row.Name != r.Cases[0].CaseName || row.Number != 1 || len(row.Sources) != 2 || row.Steps[0].Results[0].Actual != "<untrusted>" || row.Steps[0].Start == 0 {
		t.Fatalf("missing task evidence: %+v", row)
	}
	const csv = "\ufeffsource,id,profile,status,first,history,detail,run_id,evidence\n" +
		"fs,fs.smoke,no-cache,FAIL,ERROR,ERROR > FAIL,why,test-run,ignored\n" +
		"metadata,quota,second,BLOCKED,BLOCKED,BLOCKED,preflight,,ignored\n"
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("tasks.csv", csv)
	write("case-summary.csv", "")
	h, err := ScanHistory(root, time.Now())
	if err != nil || h.Archive.Runs != 1 || h.Month.Runs != 1 || len(h.reviews) != 1 {
		t.Fatalf("reviews changed run counts: %v %v", err, h.Warnings)
	}
	if err = h.Write(root); err != nil {
		t.Fatal(err)
	}
	page = []byte(artifact(t, filepath.Join(root, "index.html")))
	view = portalPayload(t, page)
	if !reflect.DeepEqual(view.Domains, portalDomains()) {
		t.Fatal("missing domain catalog in history index")
	}
	if bytes.Contains(page, []byte("</script><img")) || len(view.Reviews) != 1 || len(view.Runs) != 1 || len(view.Reviews[0].Tasks) != 2 ||
		view.Reviews[0].Tasks[0].Number != 1 || view.Reviews[0].Tasks[1].Number != 0 || view.Reviews[0].Tasks[1].Status != Blocked {
		t.Fatal("invalid review or unsafe output")
	}
	if strings.Contains(artifact(t, filepath.Join(root, "history.json")), "ERROR > FAIL") {
		t.Fatal("review must not change machine-readable history")
	}
	for _, invalid := range []string{strings.Replace(csv, "test-run", "missing-run", 1), csv + "fs,fs.smoke,no-cache,FAIL,ERROR,FAIL,,test-run,ignored\n", "source,id\nfs,fs.smoke\n"} {
		write("tasks.csv", invalid)
		h, err := ScanHistory(root, time.Now())
		if err != nil || len(h.reviews) != 0 || len(h.Warnings) != 1 || len(h.Runs) != 1 {
			t.Fatal("must reject the whole ambiguous review and keep independent runs")
		}
	}
}

func TestLegacyReviewStartsRequireCompleteIndexedHistory(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []Status{Blocked, Fail, Pass} {
		r := regressionRun(string(s), time.Now(), s)
		r.Cases[0].InstanceID = "case-" + string(s)
		if s == Blocked {
			r.Cases[0].StepExecutions = nil
		}
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(dir, r.RunID), 0700); err != nil {
			t.Fatal(err)
		}
		write(filepath.Join(r.RunID, "report.json"), string(raw))
	}
	write("case-summary.csv", "")
	write("tasks.csv", "source,id,profile,status,first,history,detail,run_id\n"+
		"daily,fs.smoke,no-cache,FAIL,BLOCKED,BLOCKED > FAIL > PASS,,FAIL\n")
	read := func() review {
		t.Helper()
		h, err := ScanHistory(dir, time.Now())
		if err != nil || len(h.reviews) != 1 {
			t.Fatalf("lost review %v: %v", err, h.Warnings)
		}
		return h.reviews[0]
	}
	const header = "\ufeffselection,id,profile,dispatched,status,run_id,instance,report\n"
	const blocked = "daily,fs.smoke,no-cache,0,BLOCKED,BLOCKED,case-BLOCKED,absent\n"
	const failed = "daily,fs.smoke,no-cache,1,FAIL,FAIL,case-FAIL,../ignore\n"
	const passed = "daily,fs.smoke,no-cache,1,PASS,PASS,case-PASS,absent\n"
	const records = header + blocked + failed + passed
	before := read()
	stamp, err := siteStamp(dir)
	write("attempts.csv", records+"extra,fs.smoke,no-cache,1,PASS,PASS,case-PASS,absent\n")
	if after, e := siteStamp(dir); err != nil || e != nil || stamp == after {
		t.Fatal("attempts.csv changes should trigger a refresh")
	}
	want := []portalStart{{Order: 2, Status: Fail, Run: "FAIL", Number: 1}, {Order: 3, Status: Pass, Run: "PASS", Number: 1}}
	after := read()
	if !reflect.DeepEqual(after.Tasks[0].Starts, want) || !reflect.DeepEqual(after.Scenarios, before.Scenarios) || after.Tasks[0].Status != Fail {
		t.Fatalf("unverified starts or changed scenario verdict: %+v", after)
	}
	for _, invalid := range []string{
		header + failed + passed, records + passed, header + blocked + passed + failed,
		strings.Replace(records, "case-FAIL", "different", 1),
		strings.Replace(records, "0,BLOCKED", "1,BLOCKED", 1),
		records + "malformed\n",
	} {
		write("attempts.csv", invalid)
		if !reflect.DeepEqual(read(), before) {
			t.Fatal("invalid attempts changed the review")
		}
	}
	write("outside.csv", records)
	path := filepath.Join(dir, "attempts.csv")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("outside.csv", path); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(read(), before) {
		t.Fatal("followed a symlink to optional evidence")
	}
}

func TestReadOnlyReportSite(t *testing.T) {
	root, _ := portalFixture(t)
	dir := filepath.Join(root, "runs", "one")
	for name, value := range map[string]string{"report.html": "untrusted HTML", "task-steps.jsonl": "step", "other.txt": "not an artifact", "configs/sample.yaml": "test", "summary.json": "{}"} {
		f := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(f), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("other.txt", filepath.Join(dir, "diagnostics.json")); err != nil {
		t.Fatal(err)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	before, err := siteStamp(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := loadSite(root, r)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path     string
		code     int
		contains string
	}{
		{"/", 200, "portal-data"}, {"/history.json", 200, "test-run"}, {"/daily/daily.md", 200, "DingoFS"},
		{"/runs/one/report.html", 200, "portal-data"}, {"/runs/one/report.json", 200, "test-run"},
		{"/runs/one/summary.json", 200, "{}"}, {"/runs/one/task-steps.jsonl", 200, "step"},
		{"/runs/one/configs/sample.yaml", 200, "test"},
		{"/runs/one/diagnostics.json", 404, ""}, {"/runs/one/other.txt", 404, ""},
		{"/runs/one/%2e%2e/other.txt", 404, ""}, {"/runs/one/", 404, ""}, {"/.archive/index.html", 404, ""},
	} {
		w := httptest.NewRecorder()
		site.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+tc.path, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.contains) || strings.Contains(w.Body.String(), "untrusted HTML") {
			t.Errorf("unexpected response for %s: %d", tc.path, w.Code)
		}
	}
	for _, tc := range []struct {
		method, host string
		code         int
	}{{"POST", "localhost", 405}, {"GET", "invalid.example", 403}, {"HEAD", "[::1]:8890", 200}} {
		w := httptest.NewRecorder()
		site.ServeHTTP(w, httptest.NewRequest(tc.method, "http://"+tc.host+"/", nil))
		if w.Code != tc.code {
			t.Errorf("%s %s %d", tc.method, tc.host, w.Code)
		}
	}
	after, err := siteStamp(root)
	if err != nil || after != before || artifact(t, filepath.Join(dir, "report.html")) != "untrusted HTML" {
		t.Fatal("server modified reports")
	}
	if err := os.WriteFile(filepath.Join(root, "tasks.csv"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if next, err := siteStamp(root); err != nil || next == after {
		t.Fatal("missed review update")
	}
	if err := ServeHistory(root, "0.0.0.0:0"); err == nil {
		t.Fatal("non-local listen should be rejected")
	}
}

func TestPrivateReportPreview(t *testing.T) {
	root, _ := portalFixture(t)
	for _, addr := range []string{"0.0.0.0:0", "127.0.0.1:0", "192.0.2.4:0", "example.org:8890", "[::]:0"} {
		if err := ServePreview(root, addr); err == nil {
			t.Errorf("preview should reject %q", addr)
		}
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	site, err := loadSite(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	const host = "10.0.0.20:8890"
	const prefix = "/view/example-access-key"
	const client = "10.1.2.3:1234"
	handler := previewHandler(host, prefix, http.HandlerFunc(site.serveArtifacts))
	for _, tc := range []struct {
		method, host, remote, path string
		status                     int
		contains                   string
	}{
		{"GET", host, client, prefix + "/", 200, "portal-data"},
		{"GET", host, "172.16.3.18:4321", prefix + "/", 200, "portal-data"},
		{"GET", host, client, prefix + "/history.json", 200, "test-run"},
		{"GET", host, client, prefix + "/runs/one/report.html", 200, "portal-data"},
		{"HEAD", host, client, prefix + "/", 200, ""},
		{"GET", host, client, "/", 404, ""},
		{"GET", host, client, "/history.json", 404, ""},
		{"GET", host, client, "/view/wrong/runs/one/report.json", 404, ""},
		{"GET", host, client, prefix + "x/", 404, ""},
		{"GET", host, client, prefix + "/runs/one/state.json", 404, ""},
		{"GET", host, client, prefix + "/.archive/index.html", 404, ""},
		{"POST", host, client, prefix + "/", 405, ""},
		{"GET", host, "192.0.2.1:42", prefix + "/", 403, ""},
		{"GET", "invalid.example", client, prefix + "/", 403, ""},
	} {
		req := httptest.NewRequest(tc.method, "http://"+tc.host+tc.path, nil)
		req.RemoteAddr = tc.remote
		req.Header.Set("X-Forwarded-For", "10.1.2.3")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s %s from %s: got %d, want %d with %q", tc.method, req.URL, tc.remote, w.Code, tc.status, tc.contains)
		}
		if w.Header().Get("Referrer-Policy") != "no-referrer" || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("missing preview privacy headers for %s", req.URL)
		}
	}
}
