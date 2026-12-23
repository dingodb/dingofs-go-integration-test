package report

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunLookupWithoutNameLinks(t *testing.T) {
	root := t.TempDir()
	id := strings.Repeat("f", 32)
	dir := filepath.Join(root, "runs", id)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	r := regressionRun(id, time.Now(), Pass)
	r.RunInfo = RunInfo{RunLabel: "suite", RunType: "integration", RunEnvironment: "lab"}
	if err := r.NameRun(filepath.Dir(dir)); err != nil {
		t.Fatal(err)
	}
	if err := WriteJSON(dir, r); err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		if _, err := os.Lstat(filepath.Join(root, "by-name")); !os.IsNotExist(err) {
			t.Fatalf("unexpected name index: %v", err)
		}
		for _, query := range []string{id, id[:8], r.RunLabel, r.RunName} {
			if got, err := FindRun(root, query); err != nil || got != filepath.Join(dir, "report.json") {
				t.Fatalf("lookup %q: %s %v", query, got, err)
			}
		}
	}
	check()
	h, err := ScanHistory(root, time.Now())
	if err != nil || len(h.Runs) != 1 {
		t.Fatal(err, h)
	}
	if err := h.Write(root); err != nil {
		t.Fatal(err)
	}
	check()

	// A legacy link must not redirect writes outside the report root.
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "by-name")); err != nil {
		t.Fatal(err)
	}
	if err := h.Write(root); err != nil {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(outside); err != nil || len(files) != 0 {
		t.Fatal(err, files)
	}
}

func TestLegacyDisplayRequiresBoundManifest(t *testing.T) {
	root := t.TempDir()
	id := strings.Repeat("c", 32)
	dir := filepath.Join(root, "runs", id)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	r := regressionRun(id, stamp, Pass)
	r.StartedAt, r.FinishedAt = time.Time{}, time.Time{}
	r.EnvironmentLock.Owner.RunID, r.EnvironmentLock.Owner.Started = id, stamp
	if err := WriteJSON(dir, r); err != nil {
		t.Fatal(err)
	}
	raw := artifact(t, filepath.Join(dir, "report.json"))
	info := RunInfo{RunEnvironment: "test-lab", RunType: "acceptance", RunLabel: "case"}
	info.RunName = info.Name(stamp, id[:8])
	for _, hash := range []string{fmt.Sprintf("%x", sha256.Sum256([]byte(raw))), "changed"} {
		data, err := json.Marshal(map[string]string{
			"run_id": id, "run_name": info.RunName, "run_type": info.RunType, "run_label": info.RunLabel,
			"run_environment": info.RunEnvironment, "report_sha256": hash, "migrated_from": "previous/run",
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := AtomicWrite(dir, "manifest.json", data); err != nil {
			t.Fatal(err)
		}
		h, err := ScanHistory(root, stamp)
		if err != nil || len(h.Runs) != 1 || h.Month.Runs != 0 || h.Runs[0].Verdict != "PASS" {
			t.Fatal(err, h)
		}
		row := h.Runs[0]
		if (hash != "changed") != row.Migrated || row.Migrated != (row.RunName == info.RunName) {
			t.Fatal(row)
		}
		if row.Migrated && (row.RunType != "integration" || !row.KeepReport) {
			t.Fatalf("legacy acceptance evidence lost its retention flag: %+v", row)
		}
	}
}

func TestHistoryLegacyTypesAndRetention(t *testing.T) {
	root := t.TempDir()
	stamp := time.Now().UTC()
	for n, kind := range []string{"acceptance", "custom", "integration", "smoke"} {
		id := fmt.Sprintf("%032x", n+1)
		dir := filepath.Join(root, "runs", id)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		r := regressionRun(id, stamp, Pass)
		r.RunInfo = RunInfo{RunLabel: "case", RunEnvironment: "lab", RunType: kind, KeepReport: kind == "smoke"}
		if err := r.NameRun(filepath.Dir(dir)); err != nil {
			t.Fatal(err)
		}
		if err := WriteFinal(dir, &r); err != nil {
			t.Fatal(err)
		}
		if kind == "smoke" {
			for _, file := range []string{"report.json", "summary.json", "manifest.json"} {
				var info RunInfo
				if err := json.Unmarshal([]byte(artifact(t, filepath.Join(dir, file))), &info); err != nil || !info.KeepReport {
					t.Fatalf("missing keep_report in %s: %v", file, err)
				}
			}
		}
	}
	h, err := ScanHistory(root, stamp)
	if err != nil || len(h.Runs) != 4 {
		t.Fatal(err, h)
	}
	for _, row := range h.Runs {
		if !ValidRunType(row.RunType) || row.KeepReport != (row.ID != fmt.Sprintf("%032x", 3)) {
			t.Fatal(row)
		}
	}
	if err := h.Write(root); err != nil {
		t.Fatal(err)
	}
	page := artifact(t, filepath.Join(root, "index.html"))
	if strings.Contains(page, `value="acceptance"`) || strings.Count(page, `data-kept="true"`) != 3 {
		t.Fatal("unexpected retention filter")
	}
}

func TestDailyDirectoryProtection(t *testing.T) {
	for _, symlink := range []bool{true, false} {
		root, other := t.TempDir(), t.TempDir()
		h, err := ScanHistory(root, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		daily := filepath.Join(root, "daily")
		if symlink {
			if err := os.Symlink(other, daily); err != nil {
				t.Fatal(err)
			}
		} else if err := os.Mkdir(daily, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(daily, "daily.md"), []byte("unrelated"), 0600); err != nil {
			t.Fatal(err)
		}
		if h.WriteWithDaily(root, true) == nil || artifact(t, filepath.Join(daily, "daily.md")) != "unrelated" {
			t.Fatal("unsafe daily write")
		}
	}
}
