package cli

import (
	"bytes"
	"context"
	"dingofs-test/internal/config"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/runner"
)

func TestDryRunUsesSelectedSuiteWithoutContactingTarget(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DINGOFS_ENV_LOCK_DIR", filepath.Join(dir, "locks"))
	path := filepath.Join(dir, "suite.yaml")
	src := "version: 4\nenvironment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /never-mounted}}}}\nenvironment_profiles: {base: {clients: {client1: {}}}}\nsuites: {smoke: {run_on_profiles: all, cases: [fs.smoke,data.overwrite]}}\n"
	if err := os.WriteFile(path, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	args := []string{"plan", "--dry-run", "--describe", "--config", path, "--suite", "smoke", "--case", "data.overwrite"}
	if code := Main(context.Background(), args, &out, &stderr); code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, &stderr)
	}
	var p runner.PlanReport
	if err := json.Unmarshal(out.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.DryRun == nil || p.DryRun.UniqueCases != 1 || p.DryRun.SelectedTasks != 1 || p.DryRun.EnvironmentCombinations != 1 || p.DryRun.Batches != 1 || p.DryRun.EstimatedInitialMounts != 0 || p.EnvironmentLock != nil {
		t.Fatalf("unexpected offline prediction: %+v", p)
	}
	if len(p.Items) != 1 || p.Items[0].CaseID != "data.overwrite" || p.Items[0].Applicability != "PENDING_PROBE" || len(p.Items[0].Steps) == 0 {
		t.Fatalf("items=%+v", p.Items)
	}
	if _, err := os.Stat(filepath.Join(dir, "locks")); !os.IsNotExist(err) {
		t.Fatalf("dry-run touched environment lock path (%v)", err)
	}
}

func TestDryRunIsPlanOnly(t *testing.T) {
	var out bytes.Buffer
	if code := Main(context.Background(), []string{"run", "--dry-run", "--mount", "/tmp"}, &out, &out); code != 2 {
		t.Fatalf("exit=%d output=%s", code, &out)
	}
}

func TestDryRunSequenceCountsUniqueCasesAndSeparateInitializations(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"suite.yaml":      "version: 4\nenvironment_profiles: {base: {clients: {client1: {}}}}\nsuites: {smoke: {run_on_profiles: all, cases: [fs.smoke]}}\n",
		"a.yaml":          "version: 1\nenvironment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /never-mounted/a}}}}\n",
		"b.yaml":          "version: 1\nenvironment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /never-mounted/b}}}}\n",
		"selections.yaml": "version: 2\nselections:\n  - {config: suite.yaml, environment: a.yaml, suite: smoke}\n  - {config: suite.yaml, environment: b.yaml, suite: smoke}\n",
	}
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := Main(context.Background(), []string{"plan", "--dry-run", "--run-file", filepath.Join(dir, "selections.yaml")}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, &stderr)
	}
	var sequence struct {
		Batches []struct{ Plan runner.PlanReport }
		DryRun  *runner.DryRunSummary `json:"dry_run"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &sequence); err != nil {
		t.Fatal(err)
	}
	s := sequence.DryRun
	if len(sequence.Batches) != 2 || s == nil || s.UniqueCases != 1 || s.EnvironmentCombinations != 2 || s.SelectedTasks != 2 || s.Batches != 2 || s.EstimatedInitialMounts != 0 {
		t.Fatalf("summary=%+v batches=%d", s, len(sequence.Batches))
	}
}

func TestOfflineLifecycleSummary(t *testing.T) {
	const env = "../../configs/environments/40-dingofs-DingoStore.yaml"
	locks := filepath.Join(t.TempDir(), "unused")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", locks)
	tests := []struct {
		args     []string
		expected []string
	}{
		{[]string{"--run-file", "../../configs/runs/regular.yaml", "--environment", env},
			[]string{"21 个批次，选中 75 项，不适用 89 项", "初始挂载 32 次", "dual.no-cache.stage-on · 23 项（允许并发 20，批次内独占 3", "meta.readdir_pagination_large_dir · 大目录元数据负载", "资源互斥 · cache-group:"}},
		{[]string{"--config", "../../configs/suites/consistency/namespace.yaml", "--suite", "integration", "--environment", env},
			[]string{"4 个批次，选中 26 项", "初始挂载 8 次", "批内复用客户端 · 2 个客户端", "client2=vfs-dentry-off"}},
		{[]string{"--config", "../../configs/suites/cache/fill-policy.yaml", "--suite", "integration", "--environment", env},
			[]string{"10 个批次，选中 10 项", "临时分布式缓存，独立会话", "同时 2 个批次", "lifecycle-tests-slot1", "lifecycle-tests-slot2"}},
		{[]string{"--config", "../../configs/suites/recovery/writeback.yaml", "--suite", "integration", "--environment", env},
			[]string{"本次批次串行（group_jobs=1）"}},
		{[]string{"--run-file", "../../configs/runs/16-tikv-regression.yaml"},
			[]string{"环境 1/", "环境 2/", "借用", "全部环境"}},
	}
	for _, tt := range tests {
		var out, stderr bytes.Buffer
		if rc := Main(context.Background(), append([]string{"plan", "--summary", "--strict-coverage"}, tt.args...), &out, &stderr); rc != 0 {
			t.Fatalf("args=%v code=%d err=%s", tt.args, rc, stderr.String())
		}
		for _, s := range tt.expected {
			if !strings.Contains(out.String(), s) {
				t.Errorf("missing %q in %s", s, out.String())
			}
		}
	}
	if _, err := os.Stat(locks); !os.IsNotExist(err) {
		t.Fatalf("summary touched the environment lock: %v", err)
	}
	for _, args := range [][]string{{"run", "--summary", "--mount", "/tmp"}, {"plan", "--summary", "--describe", "--mount", "/tmp"}} {
		var b bytes.Buffer
		if rc := Main(context.Background(), args, &b, &b); rc != 2 {
			t.Fatalf("unexpected exit %d for %v", rc, args)
		}
	}
}

func TestMatrixSummaryDistinguishesSelectedSkippedAndAbsent(t *testing.T) {
	var out strings.Builder
	writeSuiteMatrix(&out, []runner.PlanItem{
		{CaseID: "data.overwrite", EnvironmentProfile: "local", Applicability: "PENDING_PROBE"},
		{CaseID: "cache.remote_read", EnvironmentProfile: "local", Applicability: "SKIP"},
		{CaseID: "cache.remote_read", EnvironmentProfile: "remote", Applicability: "BLOCKED"},
	})
	rows := strings.Join(strings.Fields(out.String()), " ")
	if !strings.Contains(rows, "P01 local P02 remote Case P01 P02 data.overwrite + - cache.remote_read SKIP BLOCKED") {
		t.Fatal(out.String())
	}
}

func TestVisibilityPreviewAndFilters(t *testing.T) {
	args := []string{"plan", "--config", "../../configs/suites/consistency/visibility.yaml", "--suite", "cross-client-visibility", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml"}
	p, _ := testSelection(t, 0, append(args, "--dry-run", "--strict-coverage")...)
	var layered []string
	for _, item := range p.Items {
		if item.EnvironmentProfile == "dual.layered-cache" {
			layered = append(layered, item.CaseID)
		}
	}
	if len(layered) == 0 || len(layered) == len(p.Items) {
		t.Fatal("expected the pilot to include layered cache alongside other profiles")
	}
	var out, stderr bytes.Buffer
	if code := Main(context.Background(), append(args, "--summary", "--environment-profile", "dual.layered-cache"), &out, &stderr); code != 0 {
		t.Fatalf("plan: %d %s", code, stderr.String())
	}
	if p.SuiteDescription == "" || !strings.Contains(out.String(), p.SuiteDescription) || !strings.Contains(out.String(), "P01  dual.layered-cache") || strings.Contains(out.String(), "P02  ") {
		t.Fatal(out.String())
	}
	rows := strings.Join(strings.Fields(out.String()), " ")
	if !strings.Contains(rows, "Case P01 "+strings.Join(layered, " + ")+" +") {
		t.Fatalf("expected the layered-cache selection in plan order, got %s", out.String())
	}
	single, _ := testSelection(t, 0, append(args, "--dry-run", "--environment-profile", "dual.layered-cache", "--case", "data.fsync_visibility")...)
	if len(single.Items) != 1 || single.Items[0].CaseID != "data.fsync_visibility" || single.Items[0].EnvironmentProfile != "dual.layered-cache" {
		t.Fatalf("unexpected filtered plan: %+v", single.Items)
	}
}

func TestSingleSuiteCLISelection(t *testing.T) {
	const dir = "../../configs/suites/managed/client/"
	const name = "cross-client-visibility"
	args := []string{"plan", "--dry-run", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml", "--config", dir + name + ".yaml"}
	got, _ := testSelection(t, 0, args...)
	explicit, _ := testSelection(t, 0, append(args, "--suite", name)...)
	if got.SuiteName != name || got.SuiteDescription == "" || !reflect.DeepEqual(got, explicit) {
		t.Fatal("implicit and explicit selection differ")
	}
	old, _ := testSelection(t, 0, "plan", "--dry-run", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml", "--config", dir+"core-matrix.yaml", "--suite", "core-matrix")
	if !reflect.DeepEqual(old, explicit) {
		t.Fatal("legacy entry is not selectable")
	}
	for _, value := range []string{"", "missing"} {
		testSelection(t, 2, append(args, "--suite", value)...)
	}
	for _, cmd := range []string{"plan", "run"} {
		_, msg := testSelection(t, 2, cmd, "--config", dir+"consistency.yaml")
		if !strings.Contains(msg, "--suite") || !strings.Contains(msg, "integration") {
			t.Fatal(msg)
		}
	}
}

func TestSequenceCaseSubsetAndTimeout(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("suite.yaml", "version: 4\nenvironment_profiles: {base: {clients: {client1: {}}}}\nsuites: {smoke: {run_on_profiles: all, cases: [fs.smoke, data.overwrite]}}\n")
	write("env.yaml", "version: 1\nenvironment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /never-mounted/a}}}}\n")
	const prefix = "version: 2\nenvironment: env.yaml\nselections:\n  - config: suite.yaml\n    suite: smoke\n    "
	path := write("plan.yaml", prefix+"cases: [data.overwrite]\n    timeout: 150m\n")
	seq, ids, err := config.LoadRunSequence(path)
	if err != nil || !reflect.DeepEqual(ids, []string{"data.overwrite"}) {
		t.Fatal(ids, err)
	}
	step := sequenceStep{RunSequenceSelection: seq[0]}
	if step.options(runner.Options{}).Timeout != 150*time.Minute || step.options(runner.Options{Timeout: time.Hour}).Timeout != time.Hour {
		t.Fatal("incorrect timeout precedence")
	}
	var out, stderr bytes.Buffer
	if Main(context.Background(), []string{"plan", "--dry-run", "--strict-coverage", "--run-file", path}, &out, &stderr) != 0 {
		t.Fatal(stderr.String())
	}
	var doc struct {
		Batches []struct{ Plan runner.PlanReport }
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil || len(doc.Batches) != 1 || len(doc.Batches[0].Plan.Items) != 1 || doc.Batches[0].Plan.Items[0].CaseID != "data.overwrite" {
		t.Fatal(err, out.String())
	}
	for _, bad := range []string{"cases: []", "cases: [unknown]", "cases: [fs.smoke, fs.smoke]", "timeout: -1m", "timeout: 0s", "timeout: invalid"} {
		if _, _, err := config.LoadRunSequence(write("bad.yaml", prefix+bad+"\n")); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
