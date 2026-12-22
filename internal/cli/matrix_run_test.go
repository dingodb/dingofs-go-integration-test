package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/matrixrun"
	"dingofs-test/internal/runner"
)

const matrixRoot = "../../configs/runs/cache/"
const matrixEnv = "../../configs/environments/40-dingofs-DingoStore.yaml"

func TestMatrixRunCommands(t *testing.T) {
	locks := filepath.Join(t.TempDir(), "locks")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", locks)
	for _, tier := range []string{"pr", "daily", "full", "release", "all"} {
		t.Run(tier, func(t *testing.T) {
			var out, log bytes.Buffer
			args := []string{"plan", "--dry-run", "--strict-coverage", "--run-file", matrixRoot + tier + ".yaml", "--environment", matrixEnv}
			if rc := Main(context.Background(), args, &out, &log); rc != 0 {
				t.Fatal(log.String())
			}
			var p struct {
				runner.PlanReport
				Coverage matrixrun.Coverage `json:"matrix_run"`
			}
			if err := json.Unmarshal(out.Bytes(), &p); err != nil {
				t.Fatal(err)
			}
			c := p.Coverage
			mounts := 0
			for _, batch := range p.BatchPlans {
				if batch.Clients != 2 && batch.Clients != 3 {
					t.Fatalf("unexpected topology: %+v", batch)
				}
				mounts += batch.Clients
			}
			if len(p.Items) == 0 || len(p.Items) != len(c.Targets)-c.Covered || p.DryRun == nil || p.DryRun.EstimatedInitialMounts != mounts || p.SelectionScope != "run-file" || (tier == "all") != (c.Baseline == "none") {
				t.Fatalf("target=%d covered=%d tasks=%d scope=%s dry=%+v", len(c.Targets), c.Covered, len(p.Items), p.SelectionScope, p.DryRun)
			}
			expected := map[string]bool{}
			for _, row := range c.Targets {
				if !row.Covered {
					expected[row.ID] = true
				}
			}
			for _, item := range p.Items {
				if !expected[item.ScenarioID] {
					t.Fatalf("unexpected scenario %s", item.ScenarioID)
				}
				delete(expected, item.ScenarioID)
			}
			if len(expected) != 0 {
				t.Fatal("missing supplement")
			}
		})
	}
	for _, args := range [][]string{{"validate"}, {"plan", "--summary"}} {
		var out, log bytes.Buffer
		args = append(args, "--run-file", matrixRoot+"pr.yaml", "--environment", matrixEnv)
		if rc := Main(context.Background(), args, &out, &log); rc != 0 || !strings.Contains(out.String(), "仅补测") || args[0] == "plan" && (!strings.Contains(out.String(), "B 基线已有") || !strings.Contains(out.String(), "dual.no-cache.stage-on")) {
			t.Fatalf("%v %s %s", args, out.String(), log.String())
		}
	}
	if _, err := os.Stat(locks); !os.IsNotExist(err) {
		t.Fatalf("offline command created locks: %v", err)
	}
}

func TestMatrixRunRejectsInvalidInputBeforeExecution(t *testing.T) {
	file := filepath.Join(t.TempDir(), "invalid.yaml")
	raw, err := os.ReadFile(matrixRoot + "pr.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		"version: 4\n" + string(raw),
		strings.Replace(string(raw), "cases: [meta.rename_visibility, data.fsync_visibility]", "cases: null", 1),
		strings.Replace(string(raw), "config:", "unknown:", 1),
		strings.Replace(string(raw), "cases:", "case:", 1),
		strings.Replace(string(raw), "profiles: [dual.no-cache.stage-on]", "profiles: []", 1),
		strings.Replace(string(raw), "profiles: [dual.no-cache.stage-on]", "profiles: [a,a]", 1),
		strings.Replace(string(raw), "profiles: [dual.no-cache.stage-on]", "profiles: null", 1),
	} {
		if err := os.WriteFile(file, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		var log bytes.Buffer
		if rc := Main(context.Background(), []string{"run", "--run-file", file, "--environment", matrixEnv}, &log, &log); rc != 2 || strings.Contains(log.String(), "no such file") || strings.Contains(log.String(), "run_id=") {
			t.Fatalf("late validation: %s", log.String())
		}
	}
	for _, cmd := range []string{"plan", "run", "validate"} {
		var log bytes.Buffer
		if rc := Main(context.Background(), []string{cmd, "--run-file", matrixRoot + "pr.yaml"}, &log, &log); rc != 2 || !strings.Contains(log.String(), "requires --environment") {
			t.Fatalf("%s: %s", cmd, log.String())
		}
	}
}
