package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/testscope"
)

func TestBusinessCatalog(t *testing.T) {
	var buf bytes.Buffer
	if Main(t.Context(), []string{"modules", "list", "--format", "json"}, &buf, &buf) != 0 {
		t.Fatal(buf.String())
	}
	var ms []testscope.Module
	if err := json.Unmarshal(buf.Bytes(), &ms); err != nil || len(ms) == 0 {
		t.Fatal(err, len(ms))
	}
	seen := map[string]bool{}
	for _, m := range ms {
		for _, id := range m.Cases {
			if _, ok := cases.Lookup(id); !ok || seen[id] {
				t.Fatal("unknown or repeated", id)
			}
			seen[id] = true
		}
	}
	if len(seen) != len(cases.Definitions()) {
		t.Fatal("incomplete catalog")
	}
	// Check exact membership, including aliases, independently of historical counts.
	catalog, err := testscope.Load()
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string][]string{}
	for _, m := range ms {
		expected[m.Domain] = append(expected[m.Domain], m.Cases...)
	}
	for alias, name := range catalog.Aliases {
		if len(expected[name]) == 0 {
			t.Fatalf("unknown alias target %s", name)
		}
		expected[alias] = expected[name]
	}
	for domain, want := range expected {
		buf.Reset()
		if Main(t.Context(), []string{"cases", "list", "--domain", domain, "--format", "json"}, &buf, &buf) != 0 {
			t.Fatal(buf.String())
		}
		var rows []struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(buf.Bytes(), &rows); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, row := range rows {
			got = append(got, row.ID)
		}
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", domain, got, want)
		}
	}
	for id, want := range map[string]string{"fs.smoke": "io", "data.fsync_visibility": "consistency", "cache.remote_read": "distributed-cache"} {
		if _, module := testscope.Ownership(id); module != want {
			t.Errorf("%s: got %s, want %s", id, module, want)
		}
	}

}
func TestReservedBusinessScopes(t *testing.T) {
	for _, q := range []struct {
		args  string
		count int
		flag  string
	}{{"modules pending", 0, "--module"}, {"specials list", 3, "--special"}} {
		var buf bytes.Buffer
		if Main(t.Context(), strings.Fields(q.args+" --format json"), &buf, &buf) != 0 {
			t.Fatal(buf.String())
		}
		var entries []testscope.Entry
		if err := json.Unmarshal(buf.Bytes(), &entries); err != nil || len(entries) != q.count {
			t.Fatal(err, len(entries))
		}
		for _, e := range entries {
			want := "planned"
			if e.ID == "fault" {
				want = "available"
			}
			if e.Status != want {
				t.Fatal(e)
			}
			for _, command := range []string{"run", "plan"} {
				if Main(t.Context(), []string{command, "--environment", "missing", "--smoke", q.flag, e.ID}, io.Discard, io.Discard) != 2 {
					t.Fatal(e)
				}
			}
		}
	}
}
func TestBusinessSelection(t *testing.T) {
	t.Chdir("../..")
	t.Setenv("DINGOFS_TEST_ENVIRONMENT", "configs/environments/40-dingofs-DingoStore.yaml")
	for _, q := range []struct {
		args  string
		count int
	}{
		{"--smoke", 14}, {"--domain filesystem --module meta-cache", 33},
		{"--module namespace --tag exception", 5}, {"--tag concurrency", 38},
		{"--smoke --module distributed-cache", 20}, {"--tag exception", 8},
		{"--smoke --domain management", 0}, {"--module wrong", 0}, {"--tag exception --module io", 0},
	} {
		var out, log bytes.Buffer
		code := Main(t.Context(), strings.Fields("plan --dry-run "+q.args), &out, &log)
		if q.count == 0 {
			if code != 2 {
				t.Fatal(q.args, code)
			}
			continue
		}
		var result struct {
			Dry struct {
				Count  int `json:"selected_tasks"`
				Unique int `json:"unique_scenarios"`
			} `json:"dry_run"`
		}
		if err := json.Unmarshal(out.Bytes(), &result); code != 0 || err != nil || result.Dry.Count != q.count || result.Dry.Unique != q.count {
			t.Fatal(q.args, result, err, log.String())
		}
	}
}
func TestBusinessRunPreflightsAll(t *testing.T) {
	t.Chdir("../..")
	steps, err := businessSequence(businessFlags{modules: []string{"namespace"}, caseIDs: []string{"fs.failed_operations_preserve_state"}}, false, "exception", "configs/environments/40-dingofs-DingoStore.yaml", io.Discard)
	if err != nil || len(steps) != 1 {
		t.Fatal(err, len(steps))
	}
	calls := 0
	run := func(_ context.Context, o runner.Options) (report.Report, error) {
		calls++
		if o.ExpectedDigest == "" || len(o.BusinessCases) != 1 || o.BusinessCases[0] != "fs.failed_operations_preserve_state" {
			t.Fatal("unbound execution")
		}
		return report.Report{}, nil
	}
	bad := steps[0]
	bad.ids = []string{"missing"}
	if executeSequence(t.Context(), "run", runner.Options{}, append(steps, bad), io.Discard, io.Discard, false, run) != 2 || calls != 0 {
		t.Fatal("ran an incomplete selection")
	}
	executeSequence(t.Context(), "run", runner.Options{}, steps, io.Discard, io.Discard, false, run)
	if calls != 1 {
		t.Fatal(calls)
	}
}

func TestBusinessExactCases(t *testing.T) {
	t.Chdir("../..")
	t.Setenv("DINGOFS_TEST_ENVIRONMENT", devInventory)
	const fill = "cache.joint_remote_fill_write_read"
	const hit = "cache.joint_remote_repeated_hit"
	for _, q := range []struct {
		args              string
		unique, scenarios int
		required          []string
	}{
		{"--module distributed-cache --case cache.joint_remote_delete_recreate", 1, 1, []string{"cache.joint_remote_delete_recreate"}},
		{"--module distributed-cache --case " + fill + " --case=" + hit + " --case " + fill, 2, 2, []string{fill, hit}},
		{"--module distributed-cache --case cache.remote_read", 1, 2, []string{"cache.remote_read"}},
		{"--module client-cache --module distributed-cache --case cache.local_disk_read --case " + hit, 2, 2, []string{"cache.local_disk_read", hit}},
		{"--smoke --module consistency --case data.fsync_visibility", 9, 14, []string{"data.fsync_visibility"}},
		{"--smoke --module distributed-cache --case " + fill + " --case " + hit + " --cache-flag log_v=3 --cache-binary /opt/cache", 11, 16, []string{fill, hit, "data.fsync_visibility"}},
	} {
		t.Run(q.args, func(t *testing.T) {
			var out, log bytes.Buffer
			if code := Main(t.Context(), strings.Fields("devtest plan "+q.args), &out, &log); code != 0 {
				t.Fatal(code, log.String())
			}
			var result struct {
				Batches []struct {
					Plan runner.PlanReport `json:"plan"`
				} `json:"batches"`
			}
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			ids, scenarios := map[string]bool{}, map[string]bool{}
			for _, batch := range result.Batches {
				for _, item := range batch.Plan.Items {
					if item.ScenarioID == "" || scenarios[item.ScenarioID] {
						t.Fatalf("missing or repeated scenario %s/%s", item.CaseID, item.EnvironmentProfile)
					}
					scenarios[item.ScenarioID] = true
					ids[item.CaseID] = true
				}
			}
			if len(ids) != q.unique || len(scenarios) != q.scenarios {
				t.Fatalf("cases %v, scenarios %d", ids, len(scenarios))
			}
			for _, id := range q.required {
				if !ids[id] {
					t.Errorf("missing %s", id)
				}
			}
		})
	}
}

func TestBusinessExactCasesRejectIncompleteSelection(t *testing.T) {
	t.Chdir("../..")
	t.Setenv("DINGOFS_TEST_ENVIRONMENT", devInventory)
	for _, q := range []struct{ args, reason string }{
		{"--module distributed-cache --case missing", "unknown case"},
		{"--smoke --module distributed-cache --case data.fsync_visibility", "outside the selected scope"},
		{"--smoke --module distributed-cache --case cache.remote_read --case cache.joint_remote_writeback_pending_restart", "no ordinary development route"},
		{"--module cache-capacity --case cache_node.free_space_threshold_10pct", "no ordinary development route"},
		{"--module distributed-cache --case cache.joint_remote_fill_write_read --tag exception", "does not match"},
		{"--module client-cache --case=", "nonempty"},
		{"--smoke --case data.fsync_visibility", "requires --module"},
		{"--mount /tmp --case fs.smoke --case fs.smoke", "duplicate target option"},
		{"--config missing --suite smoke --case x --case y", "duplicate target option"},
	} {
		for _, command := range []string{"plan", "run"} {
			var log bytes.Buffer
			if code := Main(t.Context(), strings.Fields(command+" "+q.args), io.Discard, &log); code != 2 || !strings.Contains(log.String(), q.reason) || strings.Contains(log.String(), "running selection") {
				t.Errorf("%s %s: %d %s", command, q.args, code, log.String())
			}
		}
	}
}

func TestBusinessExactCasesRunPreflight(t *testing.T) {
	t.Chdir("../..")
	ids := []string{"cache.joint_remote_repeated_hit", "cache.joint_remote_fill_write_read"}
	steps, err := businessSequence(businessFlags{modules: []string{"distributed-cache"}, caseIDs: ids}, false, "", devInventory, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	var o runner.Options
	if err := (developmentFlags{cache: componentFlags{binary: "/opt/cache", flags: []string{"log_v=3"}}}).resolve(&o); err != nil {
		t.Fatal(err)
	}
	calls := 0
	executeSequence(t.Context(), "run", o, steps, io.Discard, io.Discard, false, func(ctx context.Context, b runner.Options) (report.Report, error) {
		calls++
		if b.ExpectedDigest == "" || b.CaseName != "" || len(b.BusinessCases) != 2 || b.Development.Cache.Binary != "/opt/cache" {
			t.Fatalf("wrong selection %v", b.BusinessCases)
		}
		b.DryRun = true
		p, err := runner.Plan(ctx, b)
		if err != nil || len(p.Items) != 2 {
			t.Fatal(err, len(p.Items))
		}
		return report.Report{}, nil
	})
	if calls != 1 {
		t.Fatal(calls)
	}
}
