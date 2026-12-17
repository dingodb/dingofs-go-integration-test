package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunIndexLookupAndManifest(t *testing.T) {
	root := t.TempDir()
	stamp := time.Date(2026, 12, 14, 16, 1, 0, 0, time.UTC)
	id1 := "12345678aaaa" + strings.Repeat("0", 20)
	id2 := "12345678bbbb" + strings.Repeat("1", 20)
	for i, id := range []string{id1, id2} {
		dir := filepath.Join(root, id)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		r := regressionRun(id, stamp, Pass)
		r.RunInfo = RunInfo{RunLabel: "缺陷-123", RunEnvironment: "test-lab", RunType: "smoke", ExecutionID: "batch", Batch: i + 1, Batches: 2}
		if err := r.NameRun(root); err != nil {
			t.Fatal(err)
		}
		want := "20261215-000000_test-lab_缺陷-123_" + id[:8+i*4]
		if r.RunName != want {
			t.Fatal(r.RunName, want)
		}
		r.FinishedAt = time.Time{}
		if err := WriteJSON(dir, r); err != nil {
			t.Fatal(err)
		}
		manifest := filepath.Join(dir, "manifest.json")
		var meta map[string]any
		if err := json.Unmarshal([]byte(artifact(t, manifest)), &meta); err != nil || meta["status"] != "UNFINISHED" || meta["finished_at"] != nil {
			t.Fatal(err, meta)
		}
		r.FinishedAt = stamp
		if err := WriteFinal(dir, &r); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(artifact(t, manifest)), &meta); err != nil || meta["status"] != "PASS" || meta["run_name"] != want || meta["duration_seconds"] != 60.0 {
			t.Fatal(err, meta)
		}
		for _, file := range []string{"report.html", "summary.json", "report.json", "manifest.json", "junit.xml"} {
			if !strings.Contains(artifact(t, filepath.Join(dir, file)), want) {
				t.Fatalf("%s missing name", file)
			}
		}
		if path, err := FindRun(root, want); err != nil || path != filepath.Join(dir, "report.json") {
			t.Fatalf("lookup %s %v", path, err)
		}
	}
	for _, key := range []string{"12345678", "缺陷-123", "1234", "nonexistent"} {
		if _, err := FindRun(root, key); err == nil {
			t.Fatalf("unexpected match for %s", key)
		}
	}
	if p, err := FindRun(root, id2[:12]); err != nil || filepath.Base(filepath.Dir(p)) != id2 {
		t.Fatal(p, err)
	}
	for i := 0; i < 2; i++ {
		h, err := ScanHistory(root, stamp)
		if err != nil || len(h.Runs) != 2 {
			t.Fatal(err, h)
		}
		if err = h.Write(root); err != nil {
			t.Fatal(err)
		}
		for _, r := range h.Runs {
			alias := filepath.Join(root, "by-name", "smoke", "2026-12-15", r.RunName)
			if path, err := filepath.EvalSymlinks(alias); err != nil || path != filepath.Join(root, r.ID) {
				t.Fatal(path, err)
			}
		}
	}
}

func TestRunSnapshotRedaction(t *testing.T) {
	dir := t.TempDir()
	src := NewSource("../suite.yaml", []byte(`# do-not-copy
version: 4
minio:
  s3:
    s3_ak: do-not-copy
    s3_sk: do-not-copy
    credentials_file: do-not-copy
clients:
  client1:
    ssh_password: do-not-copy
    base_config_overrides: {foo: do-not-copy}
    enable_cache: true
    adapter: [bash, do-not-copy]
    backend: "https://do-not-copy"
`))
	r := regressionRun("fixture", time.Now(), Pass)
	r.EffectiveGroups = map[string]json.RawMessage{"pair": []byte(`{"SSHPasswordFile":"do-not-copy","mode":"managed"}`)}
	if err := r.ArchiveInputs(dir, CommandLine([]string{"run", "--task-id", "token=do-not-copy"}), map[string][]ProfileSource{"suites": {src, src}}); err != nil {
		t.Fatal(err)
	}
	if len(r.ConfigFiles) != 2 {
		t.Fatal(r.ConfigFiles)
	}
	for _, file := range []string{"command.txt", "configs/suites/01-suite.yaml", "configs/effective-config.json"} {
		body := artifact(t, filepath.Join(dir, file))
		if strings.Contains(body, "do-not-copy") || !strings.Contains(body, "[REDACTED]") {
			t.Fatal(file, body)
		}
	}
	if !strings.Contains(artifact(t, filepath.Join(dir, "configs/suites/01-suite.yaml")), "enable_cache: true") {
		t.Fatal("useful setting omitted")
	}
	if r.ConfigFiles[0].Source.SHA256 == r.ConfigFiles[0].SHA256 {
		t.Fatal("source hash was replaced with archive hash")
	}
}

func TestAliasesRejectUntrustedPaths(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "by-name")); err != nil {
		t.Fatal(err)
	}
	r := HistoryRun{RunInfo: RunInfo{RunType: "dev", RunEnvironment: "lab", RunLabel: "abc"}, ID: strings.Repeat("a", 32), Start: time.Now(), reportPath: "run/report.json"}
	r.RunName = r.Name(r.Start, r.ID[:8])
	if err := (History{Runs: []HistoryRun{r}}).writeAliases(root); err == nil {
		t.Fatal("followed index symlink")
	}
	files, err := os.ReadDir(outside)
	if err != nil || len(files) != 0 {
		t.Fatal(err, files)
	}
	for _, name := range []string{"", "..", "./a", "/absolute", "a b", "a\nx", strings.Repeat("a", 65)} {
		if ValidLabel(name) {
			t.Fatal("accepted", name)
		}
	}
}

func TestHistoryLinksOnlyCommittedArchives(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, ".archive")
	for _, batch := range []string{"legacy-20261214", "retention-20261214-110000", "experiments", "unknown"} {
		dir := filepath.Join(base, batch)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		for _, file := range []string{"index.html", "SHA256SUMS", "report.json"} {
			if file == "SHA256SUMS" && batch == "retention-20261214-110000" {
				continue
			}
			if err := os.WriteFile(filepath.Join(dir, file), []byte("test"), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.Symlink("legacy-20261214", filepath.Join(base, "legacy-20261215")); err != nil {
		t.Fatal(err)
	}
	h, err := ScanHistory(root, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Runs) != 0 || len(h.Warnings) != 0 || strings.Join(h.Archives, ",") != "experiments,legacy-20261214" {
		t.Fatalf("unexpected history: %+v", h)
	}
	if err := h.Write(root); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(root, "index.html"))
	if err != nil || !strings.Contains(string(page), `href="./.archive/legacy-20261214/index.html"`) || !strings.Contains(string(page), `href="./.archive/experiments/index.html"`) {
		t.Fatalf("missing archive link: %v", err)
	}
}
