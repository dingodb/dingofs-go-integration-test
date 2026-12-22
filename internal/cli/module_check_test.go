package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/testscope"
)

func moduleWorkspace(t *testing.T) {
	t.Helper()
	attachedWorkspace(t)
	dir := t.TempDir()
	t.Setenv("DINGOFS_CREDENTIALS_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "minio.yaml"), []byte("s3_ak: fixture\ns3_sk: fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestCheckModulesOffline(t *testing.T) {
	moduleWorkspace(t)
	var out, log bytes.Buffer
	if code := devMain(t.Context(), strings.Fields("modules check --target 16-tikv --client-binary /bin/true --cache-binary /bin/true --format json"), &out, &log); code != 0 {
		t.Fatal(code, log.String())
	}
	var rows []modulePlan
	c, err := testscope.Load()
	if err != nil || json.Unmarshal(out.Bytes(), &rows) != nil || len(rows) != len(c.Modules)*3 {
		t.Fatal(err, len(rows), log.String())
	}
	counts := map[string]int{}
	for _, row := range rows {
		if (row.Reason == "") != (row.Tasks > 0) || row.Tasks < len(row.Cases) || len(row.Cases) > row.Total {
			t.Fatal(row)
		}
		counts[row.Module+"/"+row.Mode] = len(row.Cases)
	}
	for key, n := range map[string]int{"io/attached": 5, "io/integration": 2, "io/dev": 3, "distributed-cache/dev": 4} {
		if counts[key] != n {
			t.Error(key, counts[key])
		}
	}
	if _, err := os.Stat("output/executions"); !os.IsNotExist(err) {
		t.Fatal("offline query recorded an execution")
	}
}

func TestModuleSelectionGuards(t *testing.T) {
	moduleWorkspace(t)
	for _, tc := range []struct {
		args string
		code int
		want string
	}{
		{"preflight --target 16-tikv --dev --client-binary /bin/true --module io --require-all", 2, "--require-all"},
		{"preflight --target 16-tikv --dev --client-binary /bin/true --module distributed-cache", 2, "--cache-binary"},
		{"preflight --config test.yaml", 2, "business selection"},
		{"preflight --integration --target 16-tikv --case data.overlap_ranges", 2, "requires 3 hosts"},
		{"plan --integration --target 16-tikv --domain cache --summary", 0, "cache.local_disk_writeback_read"},
		{"plan --integration --target 16-tikv --module distributed-cache --case cache.joint_remote_direct_read", 2, "unknown pool"},
		{"plan --integration --target 16-tikv --module trash", 2, "--allow-filesystem-control"},
		{"modules check --target 16-tikv --cache-binary /bin/true", 2, "usage"},
	} {
		var b bytes.Buffer
		if n := devMain(t.Context(), strings.Fields(tc.args), &b, &b); n != tc.code || !strings.Contains(b.String(), tc.want) {
			t.Errorf("%s code %d %.500s", tc.args, n, b.String())
		}
	}
}
func TestPreflightNeverDispatches(t *testing.T) {
	moduleWorkspace(t)
	o := runner.Options{EnvironmentPath: "configs/environments/16-TiKV.yaml", HelperPath: "/bin/false"}
	steps, err := businessSequence(businessFlags{caseIDs: []string{"data.fsync_visibility"}, standalone: true}, false, "", o.EnvironmentPath, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	code := executeSequence(t.Context(), "preflight", o, steps, io.Discard, &log, false, func(context.Context, runner.Options) (report.Report, error) {
		t.Fatal("preflight ran tests")
		return report.Report{}, nil
	})
	if code != 2 || !strings.Contains(log.String(), "BLOCKED [preflight]") {
		t.Fatal(code, log.String())
	}
}
func TestExecutionCoverageAndRetry(t *testing.T) {
	d := devOptions{client: "builds/a'b", cacheBuild: "cache", target: "16-tikv", suite: "smoke", module: "distributed-cache"}
	hint := d.retryCommand("cache.joint_remote_direct_read")
	if !strings.Contains(hint, `'builds/a'\''b'`) || !strings.Contains(hint, "--cache-binary='cache'") {
		t.Fatal(hint)
	}
	x := executionRecord{}
	x.dev(&devExecution{Request: &requestCoverage{Outside: []scopeGap{{"io", "data.overlap_ranges", "requires 3 hosts"}}}, RetryHint: hint}, t.TempDir())
	var out bytes.Buffer
	if err := executionTemplate.ExecuteTemplate(&out, "report", x); err != nil || !strings.Contains(out.String(), "requires 3 hosts") || !strings.Contains(out.String(), "./devtest run") {
		t.Fatal(err, len(out.String()))
	}
}

// Identical business selectors must reflect the selected inventory. In
// particular, the execution host alone does not identify the Dev MDS.
func TestCrossClusterModuleRouting(t *testing.T) {
	moduleWorkspace(t)
	for _, tc := range []struct {
		target, mode, module, want string
		selected                   bool
	}{
		{"16-tikv", "integration", "io", "data.overlap_ranges", false},
		{"40-dingofs-DingoStore", "integration", "io", "data.overlap_ranges", true},
		{"40-dingofs-DingoStore", "attached", "io", "data.overlap_ranges", false},
		{"40-dingofs-DingoStore", "integration", "distributed-cache", "cache.remote_read", true},
		{"40-dingofs-DingoStore", "integration", "distributed-cache", "cache.joint_remote_direct_read", true},
	} {
		var plan modulePlan
		var log bytes.Buffer
		ctx := context.WithValue(t.Context(), modulePlanKey{}, &plan)
		if code := devMain(ctx, []string{"plan", "--target", tc.target, "--" + tc.mode, "--module", tc.module, "--summary"}, io.Discard, &log); code != 0 || slices.Contains(plan.Cases, tc.want) != tc.selected {
			t.Errorf("%s %s %s: code %d cases %v %.250s", tc.target, tc.mode, tc.module, code, plan.Cases, log.String())
		}
	}
	out := devQuery(t, "plan --target 40-dingofs-DingoStore --dev --client-binary /bin/true --module io --summary", 0)
	for _, want := range []string{"environment=40-dingofs worker=node40", "mds_environment=16-tikv mds=10.220.32.16:6910 filesystem=create"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %.240s", want, out)
		}
	}
}
