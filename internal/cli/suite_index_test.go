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
	const path = "../../configs/suites/consistency/visibility.yaml"
	// Single-file mode continues to return the legacy JSON object from outside the repo root.
	var single map[string][]string
	if err := json.Unmarshal([]byte(run(0, "suites", "list", "--config="+path)), &single); err != nil || len(single["cache-smoke"]) == 0 {
		t.Fatal(err, single)
	}
	var rows []suiteindex.Suite
	if err := json.Unmarshal([]byte(run(0, "suites", "list", "--root", "../..", "--domain", "consistency", "--format", "json")), &rows); err != nil || len(rows) != 10 {
		t.Fatal(err, len(rows))
	}
	for _, s := range rows {
		if s.Config == "configs/suites/data/concurrent-io.yaml" && s.Name == "data-transitions" {
			continue
		}
		var selections map[string][]string
		if err := json.Unmarshal([]byte(run(0, "suites", "list", "--config=../../"+s.Config)), &selections); err != nil {
			t.Fatal(err)
		}
		if s.Domain != "consistency" || len(selections[s.Name]) == 0 {
			t.Fatal(s)
		}
	}
	var domain []suiteindex.Suite
	if err := json.Unmarshal([]byte(run(0, "suites", "list", "--root", "../..", "--domain", "client", "--format", "json")), &domain); err != nil {
		t.Fatal(err)
	}
	files := map[string]bool{}
	for _, s := range domain {
		if !s.MatchesDomain("client") {
			t.Fatal(s)
		}
		files[filepath.Base(s.Config)] = true
	}
	if files["cache.yaml"] || !files["read-path.yaml"] || !files["invalidation.yaml"] || !files["layered.yaml"] || !files["namespace.yaml"] || !files["writeback.yaml"] {
		t.Fatalf("client files %v", files)
	}
	data := run(0, "plan", "--dry-run", "--config", path, "--suite", "cache-smoke", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml")
	file := filepath.Join(t.TempDir(), "plan.json")
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if s := run(0, "plan", "diff", "--before", file, "--after", file); !strings.Contains(s, "added=0 removed=0 reordered=false schedule_changed=false exclusions_changed=false") {
		t.Fatal(s)
	}
}

func TestSuiteTopics(t *testing.T) {
	for _, test := range []struct{ topic, yes, no string }{
		{"cache", "invalidation.yaml", "read-write.yaml"},
		{"data", "read-write.yaml", "invalidation.yaml"},
		{"consistency", "close-to-open", "read-path.yaml"},
		{"filesystem", "namespace-races", "close-to-open"},
		{"recovery", "writeback.yaml", "read-write.yaml"},
		{"management", "accounting", "writeback.yaml"},
		{"application", "tools", "writeback.yaml"},
	} {
		var out, log bytes.Buffer
		if code := Main(t.Context(), []string{"suites", "list", "--root", "../..", "--topic", test.topic, "--format", "json"}, &out, &log); code != 0 {
			t.Fatal(log.String())
		}
		var rows []suiteindex.Suite
		if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, s := range rows {
			if s.Topic != test.topic || s.Goal == "" || strings.Contains(s.Config+"#"+s.Name, test.no) {
				t.Fatalf("wrong topic %+v", s)
			}
			found = found || strings.Contains(s.Config+"#"+s.Name, test.yes)
		}
		if !found {
			t.Error(test.topic, test.yes)
		}
	}
	for _, args := range [][]string{{"--topic", "missing"}, {"--topic", "cache", "--domain", "cache"}, {"--topic="}, {"--topic", "cache", "--topic", "data"}} {
		var out, log bytes.Buffer
		if Main(t.Context(), append([]string{"suites", "list", "--root", "../.."}, args...), &out, &log) != 2 {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestSevenDirectoryMigration(t *testing.T) {
	t.Chdir("../..")
	const prefix = "configs/suites/"
	for _, tc := range []struct{ file, suite, want string }{
		{"client/cache-file-io", "cache-file-io", "data/read-write"},
		{"client/consistency", "data-transitions", "data/concurrent-io"},
		{"client/consistency", "close-to-open", "consistency/close-to-open"},
		{"filesystem/basic-operations", "tools", "application/tools"},
		{"filesystem/basic-operations", "continuous", "consistency/concurrent"},
		{"filesystem/basic-operations", "integration", "filesystem/file"},
		{"filesystem/publication", "joint-publication", "consistency/publication"},
		{"distributed-cache/integration", "remote-metadata", "consistency/metadata-isolation"},
		{"distributed-cache/integration", "fault", "cache/fallback"},
	} {
		file := prefix + "managed/" + tc.file + ".yaml"
		want := prefix + tc.want + ".yaml"
		args := []string{"plan", "--config", file, "--suite=" + tc.suite}
		if got := suitePathArgs(args); got[2] != want || args[2] != file {
			t.Errorf("%s#%s: %v", file, tc.suite, got)
		}
		if got := suitePathArgs([]string{"plan", "--suite", tc.suite, "--config=" + file}); got[3] != "--config="+want {
			t.Error(got)
		}
	}
}
