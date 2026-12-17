package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/suiteindex"
	"dingofs-test/internal/testscope"
)

func TestIndexCommands(t *testing.T) {
	var out, log bytes.Buffer
	run := func(status int, args ...string) string {
		t.Helper()
		out.Reset()
		log.Reset()
		if code := Main(t.Context(), args, &out, &log); code != status {
			t.Fatalf("%v: got %d, want %d: %s", args, code, status, log.String())
		}
		return out.String()
	}
	for _, args := range [][]string{
		{"suites", "list", "--domain="}, {"suites", "list", "--config="}, {"suites", "list", "--describe"},
		{"suites", "find", "--all", "--module", "io"}, {"suites", "find", "--module", "unknown"},
		{"suites", "find", "--case", "fs.smoke", "--module", "io"}, {"suites", "find"}, {"suites", "find", "--case", "unknown"}, {"runs", "list", "--format", "junk"},
		{"runs", "list", "--root=dir", "--root=dir2"}, {"plan", "diff", "--after", "after.json"},
	} {
		run(2, args...)
	}
	var links []suiteindex.Match
	raw := run(0, "suites", "find", "--module", "namespace", "--format", "json", "--root", "../..")
	if err := json.Unmarshal([]byte(raw), &links); err != nil || len(links) == 0 {
		t.Fatal(err)
	}
	for _, m := range links {
		if _, id := testscope.Ownership(m.Case); id != "namespace" {
			t.Fatal(m)
		}
	}
	for _, profile := range []string{"dual.shared-remote.fill-on-write", "dual.isolated-remote.cto"} {
		if !strings.Contains(raw, profile) {
			t.Fatal("missing cross-suite profile", profile)
		}
	}
	const path = "../../configs/suites/managed/client/consistency.yaml"
	// Single-file mode continues to return the legacy JSON object from outside the repo root.
	var single map[string][]string
	if err := json.Unmarshal([]byte(run(0, "suites", "list", "--config="+path)), &single); err != nil || len(single["cache-smoke"]) == 0 {
		t.Fatal(err, single)
	}
	var rows []suiteindex.Suite
	if err := json.Unmarshal([]byte(run(0, "suites", "list", "--root", "../..", "--domain", "consistency", "--format", "json")), &rows); err != nil || len(rows) != len(single) {
		t.Fatal(err, len(rows))
	}
	for _, s := range rows {
		if s.Domain != "client" || s.Config != "configs/suites/managed/client/consistency.yaml" || len(single[s.Name]) == 0 {
			t.Fatal(s)
		}
	}
	var domain []suiteindex.Suite
	if err := json.Unmarshal([]byte(run(0, "suites", "list", "--root", "../..", "--domain", "client", "--format", "json")), &domain); err != nil {
		t.Fatal(err)
	}
	files := map[string]bool{}
	for _, s := range domain {
		if s.Domain != "client" || !strings.HasPrefix(s.Config, "configs/suites/managed/client/") {
			t.Fatal(s)
		}
		files[filepath.Base(s.Config)] = true
	}
	if !files["cache.yaml"] || !files["consistency.yaml"] || !files["recovery.yaml"] {
		t.Fatalf("client files %v", files)
	}
	data := run(0, "plan", "--dry-run", "--config", path, "--suite", "cache-smoke", "--environment", "../../configs/environments/40-dingostore.yaml")
	file := filepath.Join(t.TempDir(), "plan.json")
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if s := run(0, "plan", "diff", "--before", file, "--after", file); !strings.Contains(s, "added=0 removed=0 reordered=false schedule_changed=false exclusions_changed=false") {
		t.Fatal(s)
	}
}
