package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/report"
)

func TestRefreshInterruptedRun(t *testing.T) {
	t.Chdir(t.TempDir())
	id := strings.Repeat("a", 32)
	start := time.Now().UTC()
	dir := filepath.Join("output/runs", id)
	for _, d := range []string{activityRoot, dir} {
		if err := privateTree(d); err != nil {
			t.Fatal(err)
		}
	}
	marker := freshSummary(id, "suite", start)
	marker.Name = "smoke"
	if err := saveRecord(activityRoot, id+".json", marker); err != nil {
		t.Fatal(err)
	}
	raw := report.Report{RunID: id, StartedAt: start, RunInfo: report.RunInfo{ExecutionID: id}, SelectionScope: "run-file"}
	if err := saveRecord(dir, "report.json", raw); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(activityRoot, id+".json")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	refresh := func() {
		t.Helper()
		if err := withCatalogLock(refreshExecutionIndex); err != nil {
			t.Fatal(err)
		}
	}
	refresh()
	if rows, e := executionList(); e != nil || len(rows) != 0 {
		t.Fatal("live marker imported", rows, e)
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	refresh()
	refresh()
	if _, e := os.Stat(path); !os.IsNotExist(e) {
		t.Fatal("stale marker", e)
	}
	x, e := queryExecution(id, "", "")
	if e != nil || x.Verdict != "UNFINISHED" || x.Resources != "UNCONFIRMED" || !x.Finished.IsZero() || x.Scope != "run" || len(x.Runs) != 1 {
		t.Fatal(x, e)
	}
	var h report.History
	if err := readRecord("output/history.json", &h); err != nil || len(h.Runs) != 1 {
		t.Fatal(err, len(h.Runs))
	}
}

func TestExcludeOnlyAuditedLegacyCheckpoints(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := privateTree("output/.index"); err != nil {
		t.Fatal(err)
	}
	a, b := strings.Repeat("a", 32), strings.Repeat("b", 32)
	for _, id := range []string{a, b} {
		dir := filepath.Join(legacyDevRoot, id)
		if err := privateTree(dir); err != nil {
			t.Fatal(err)
		}
		if err := saveRecord(dir, "report.json", devExecution{ID: id, State: "BLOCKED", ExitCode: 2, Started: time.Now(), Finished: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveRecord("output/.index", "excluded-legacy-devtest.json", []string{a}); err != nil {
		t.Fatal(err)
	}
	if err := importExecutions(io.Discard); err != nil {
		t.Fatal(err)
	}
	rows, err := executionList()
	if err != nil || len(rows) != 1 || rows[0].ID != b {
		t.Fatal(rows, err)
	}
}

func TestRetireOnlyGeneratedAliases(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := privateTree("output/latest"); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"cluster40": "<a id=\"next\" href=\"./../executions/old/report.html\">location.replace(document.getElementById(\"next\").href)", "40-dingostore": "custom"} {
		if err := os.WriteFile("output/latest/"+name+".html", []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := retireLatestAliases(map[string]string{store40ID: store40ID}, map[string]bool{store40ID: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("output/latest/cluster40.html"); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if _, err := os.Stat("output/latest/40-dingostore.html"); err != nil {
		t.Fatal(err)
	}
}
