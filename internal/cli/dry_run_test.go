package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	const env = "../../configs/environments/40-dingostore.yaml"
	locks := filepath.Join(t.TempDir(), "unused")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", locks)
	tests := []struct {
		args     []string
		expected []string
	}{
		{[]string{"--run-file", "../../configs/runs/regular.yaml", "--environment", env},
			[]string{"21 个批次，选中 75 项，不适用 89 项", "初始挂载 32 次", "dual.no-cache.stage-on · 23 项（允许并发 20，批次内独占 3", "meta.readdir_pagination_large_dir · 大目录元数据负载", "资源互斥 · cache-group:"}},
		{[]string{"--config", "../../configs/suites/managed/client/consistency.yaml", "--suite", "integration", "--environment", env},
			[]string{"4 个批次，选中 26 项", "初始挂载 8 次", "批内复用客户端 · 2 个客户端", "client2=vfs-dentry-off"}},
		{[]string{"--config", "../../configs/suites/managed/distributed-cache/integration.yaml", "--suite", "integration", "--environment", env},
			[]string{"10 个批次，选中 10 项", "临时分布式缓存，独立会话", "同时 2 个批次", "lifecycle-tests-slot1", "lifecycle-tests-slot2"}},
		{[]string{"--config", "../../configs/suites/managed/client/recovery.yaml", "--suite", "integration", "--environment", env},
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
