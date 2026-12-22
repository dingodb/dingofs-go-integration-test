package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func TestDevTargetRoutingAndCoverage(t *testing.T) {
	attachedWorkspace(t)
	for _, tc := range []struct {
		args  string
		count int
		msg   string
	}{
		{"--target 16-tikv --smoke", 0, "cache_group_bindings"},
		{"--target 16-tikv --attached --smoke", 6, ""},
		{"--target 40-dingofs-DingoStore --case data.fsync_visibility", 2, ""},
		{"--target 40-dingofs-DingoStore --managed --smoke --module consistency --case data.fsync_visibility", 14, ""},
		{"--target 16-tikv --managed --attached --smoke", 0, "conflicts"},
		{"--target 16-tikv --attached --module consistency --require-all", 0, "--require-all"},
		{"--target 16-tikv --environment missing --case fs.smoke", 0, "mutually exclusive"},
		{"--target 16-tikv --attached --case data.fsync_visibility --case data.fsync_visibility", 1, ""},
	} {
		t.Run(tc.args, func(t *testing.T) {
			var out, log bytes.Buffer
			code := Main(t.Context(), strings.Fields("devtest plan "+tc.args), &out, &log)
			if tc.msg != "" {
				if code != 2 || !strings.Contains(log.String(), tc.msg) {
					t.Fatal(code, log.String())
				}
				return
			}
			var data struct {
				Request requestCoverage `json:"request_coverage"`
			}
			if code != 0 || json.Unmarshal(out.Bytes(), &data) != nil || len(data.Request.Required) != tc.count {
				t.Fatal(code, log.String(), len(data.Request.Required))
			}
			ids := map[string]bool{}
			for _, r := range data.Request.Required {
				if r.Scenario == "" || ids[r.Scenario] || len(r.Reasons) == 0 {
					t.Fatal(r)
				}
				ids[r.Scenario] = true
				if tc.count == 14 && r.Case == "data.fsync_visibility" && len(r.Reasons) != 3 {
					t.Fatal(r)
				}
			}
		})
	}
}

func TestDevAliasSelectionAndPrivacy(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(devEnvironmentDir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(devEnvironmentDir, "test.yaml")
	data := []byte("version: 3\nenvironment:\n  id: lab\n  driver: dingofs\n  hosts:\n    n: {address: secret-user@example.com}\ndevtest:\n  attached:\n    writer: {host: n, mount: /a}\n    reader: {host: n, mount: /b}\n")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if Main(t.Context(), strings.Fields("devtest environments show test"), &b, &b) != 0 || !strings.Contains(b.String(), "attached(2)") || strings.Contains(b.String(), "secret-user") {
		t.Fatal(b.String())
	}
	var opt devOptions
	opt.target = "test"
	var resolved string
	if err := resolveDevMode(&opt, &resolved, false); err != nil || !opt.attached || !strings.HasSuffix(resolved, path) {
		t.Fatal(opt, resolved, err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(".local", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".local/dev-selftest-test.yaml", []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := publicEnvironment("test"); err != nil || got != resolved {
		t.Fatal("legacy alias shadowed a public target")
	}
}

func TestRequestCannotSubstituteOrRepeatScenarios(t *testing.T) {
	steps := []sequenceStep{{profile: "profile", ids: []string{"a", "b"}}}
	plan := runner.PlanReport{Items: []runner.PlanItem{{CaseID: "a", ScenarioID: "s1"}, {CaseID: "b", ScenarioID: "s2"}}}
	a := report.CaseResult{ID: "a", ScenarioID: "s1", EnvironmentProfile: "profile", Status: report.Pass}
	b := report.CaseResult{ID: "b", ScenarioID: "s2", EnvironmentProfile: "profile", Status: report.Pass}
	bad := b
	bad.ScenarioID = "different"
	for _, cs := range [][]report.CaseResult{{a}, {a, a}, {a, bad}, {b, a}} {
		q := freezeRequest(steps)
		if err := q.bind(1, plan); err != nil {
			t.Fatal(err)
		}
		if err := q.reconcile(1, cs); (err == nil) != (len(cs) == 2 && cs[0].ID == "b") {
			t.Fatal(cs, err)
		}
	}
}

func TestJointUsageRequiresBindingAndPath(t *testing.T) {
	c := report.CaseResult{ID: "cache.joint_remote_fill_write_read", CacheSession: &cachegroup.SessionEvidence{GroupName: "owned"}}
	for _, k := range []string{"initial-online", "group-binding", "write-path", "read-path"} {
		c.Checks = append(c.Checks, report.CheckResult{Key: k, Passed: true})
	}
	if checkJointUsage(c) == nil {
		t.Fatal("launch alone accepted")
	}
	c.CacheSession.Resources = []cachegroup.NodeResource{{GroupName: "owned", Launches: []executor.LaunchProof{{PID: 42}}}}
	c.CacheBindings = []report.CacheBindingEvidence{{ExpectedGroup: "owned", RenderedGroup: "owned", MountID: 1, HostID: "host"}}
	c.JointPhases = []cachepath.JointPhaseEvidence{{Status: "PASS", StepID: "write"}, {Status: "PASS", StepID: "read"}}
	if err := checkJointUsage(c); err != nil {
		t.Fatal(err)
	}
	c.CacheBindings[0].RenderedGroup = "shared"
	if checkJointUsage(c) == nil {
		t.Fatal("wrong group accepted")
	}
}

func TestRequireAllBlocksBeforeRunning(t *testing.T) {
	attachedWorkspace(t)
	var log bytes.Buffer
	code := Main(t.Context(), strings.Fields("devtest run --attached --target 16-tikv --module consistency --require-all"), io.Discard, &log)
	if code != 2 || strings.Contains(log.String(), "running selection") {
		t.Fatal(code, log.String())
	}
	paths, _ := filepath.Glob("results/devtest/*/report.json")
	if len(paths) != 1 {
		t.Fatal(paths)
	}
	b, _ := os.ReadFile(paths[0])
	var x devExecution
	if json.Unmarshal(b, &x) != nil || x.Request == nil || len(x.Request.Outside) == 0 || x.Request.State != "BLOCKED" || len(x.Batches) != 0 {
		t.Fatal(log.String())
	}
}

func TestIntegrationIOResourceGap(t *testing.T) {
	attachedWorkspace(t)
	for _, extra := range []string{"", " --require-all", " --case data.overlap_ranges"} {
		var out, log bytes.Buffer
		code := Main(t.Context(), strings.Fields("devtest plan --target 16-tikv --integration --module io"+extra), &out, &log)
		if extra != "" {
			if code != 2 {
				t.Fatalf("explicit request should fail: %s", extra)
			}
			continue
		}
		var plan struct {
			Request requestCoverage `json:"request_coverage"`
		}
		if code != 0 || json.Unmarshal(out.Bytes(), &plan) != nil || len(plan.Request.Required) != 2 {
			t.Fatalf("unexpected plan: %d %s", code, log.String())
		}
		found := false
		for _, gap := range plan.Request.Outside {
			if gap.Case == "data.overlap_ranges" && strings.Contains(gap.Reason, "requires 3 hosts") {
				found = true
			}
		}
		if !found {
			t.Fatal("missing inventory gap in plan")
		}
	}
}
