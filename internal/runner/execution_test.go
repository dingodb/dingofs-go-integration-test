package runner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/config"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

func TestRetentionSeparateFromRunType(t *testing.T) {
	for _, tt := range []struct {
		options Options
		config  environment.Config
		kind    string
		keep    bool
	}{
		{Options{Mount: "/mnt", KeepReport: true}, environment.Config{}, "dev", true},
		{Options{RunName: "release-acceptance"}, environment.Config{SuiteName: "special"}, "integration", false},
		{Options{RunType: "fault"}, environment.Config{KeepReport: true}, "fault", true},
		{Options{}, environment.Config{PriorReport: &report.Report{RunInfo: report.RunInfo{RunType: "acceptance"}}}, "integration", true},
		{Options{}, environment.Config{PriorReport: &report.Report{RunInfo: report.RunInfo{RunType: "smoke", KeepReport: true}}}, "smoke", true},
	} {
		info := executionInfo(tt.options, tt.config, "id")
		if info.RunType != tt.kind || info.KeepReport != tt.keep {
			t.Fatal(info)
		}
	}
}

func TestRegressionAttemptKindInReport(t *testing.T) {
	for _, kind := range []string{"", "initial", "retry", "resume"} {
		info := executionInfo(Options{AttemptKind: kind}, environment.Config{}, "id")
		data, err := json.Marshal(report.Report{RunInfo: info})
		if err != nil {
			t.Fatal(err)
		}
		var got report.Report
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if got.AttemptKind != kind || strings.Contains(string(data), `"attempt_kind"`) != (kind != "") || got.Retry != 0 {
			t.Fatalf("regression attempt %q encoded incorrectly: %+v", kind, got.RunInfo)
		}
	}
}

func TestManagedRunArchiveAtValidation(t *testing.T) {
	const input = "../../configs/runs/smoke.yaml"
	cfg, err := config.LoadRunFile(input, "../../configs/environments/40-dingofs-DingoStore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	opt := Options{RunFile: input, RunName: "issue-123"}
	if err := resolveSelection(&cfg, opt); err != nil {
		t.Fatal(err)
	}
	info := executionInfo(opt, cfg, "generated")
	if info.RunLabel != "issue-123" || info.RunType != "smoke" || info.RunEnvironment != "40-dingofs" || info.ExecutionID != "generated" {
		t.Fatal(info)
	}
	r := report.Report{RunInfo: info}
	recordEffectiveProfiles(&r, cfg)
	for _, g := range cfg.Groups {
		for _, id := range g.Cases {
			r.Cases = append(r.Cases, pendingCaseResult(id, g.ID, "pending"))
		}
	}
	dir := t.TempDir()
	if err = archiveInputs(dir, opt, cfg, &r); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"environment.yaml", "run.yaml", "effective-config.json"} {
		if _, err = os.Stat(filepath.Join(dir, "configs", name)); err != nil {
			t.Fatal(err)
		}
	}
	for kind, want := range map[string]int{"suites": 2, "cases": 9, "profiles": len(cfg.ProfileSources)} {
		entries, err := os.ReadDir(filepath.Join(dir, "configs", kind))
		if err != nil || len(entries) == 0 || len(entries) > want || kind != "profiles" && len(entries) != want {
			t.Fatalf("invalid %s count %d: %v", kind, len(entries), err)
		}
	}
	if b, err := json.Marshal(r); err != nil || strings.Contains(string(b), "profile_files:") {
		t.Fatal("serialized private YAML content", err)
	}
}

func TestShortIDReplayAndRetryNames(t *testing.T) {
	root := t.TempDir()
	makeCfg := func() environment.Config {
		return environment.Config{OutputDir: root, Seed: 5, SuiteName: "smoke", Required: map[string][]string{}, Groups: []environment.GroupSpec{{ID: "g", Cases: []string{"fs.smoke"}}}}
	}
	cfg := makeCfg()
	if err := resolveSelection(&cfg, Options{}); err != nil {
		t.Fatal(err)
	}
	binaryHash, err := runnerBinaryDigest()
	if err != nil {
		t.Fatal(err)
	}
	orig := ID()
	c := pendingCaseResult("fs.smoke", "g", "failed")
	c.Status = report.Fail
	r := report.Report{RunInfo: report.RunInfo{RunLabel: "issue-123", RunType: "smoke"}, RunnerSHA256: binaryHash, RunID: orig, Seed: cfg.Seed, SelectionDigest: cfg.SelectionDigest, Cases: []report.CaseResult{c}}
	for i := 1; i <= 2; i++ {
		dir := filepath.Join(root, r.RunID)
		if err = os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err = report.WriteJSON(dir, r); err != nil {
			t.Fatal(err)
		}
		o := Options{FailedFrom: r.RunID[:8]}
		cfg = makeCfg()
		if err = resolveSelection(&cfg, o); err != nil {
			t.Fatal(err)
		}
		next := ID()
		info := executionInfo(o, cfg, next)
		if cfg.ParentRun != r.RunID || info.ExecutionID != next || info.RootRun != orig || info.Retry != i || info.RunLabel != "issue-123" || info.RunType != "smoke" {
			t.Fatal(info)
		}
		r.RunInfo, r.RunID, r.ParentRun = info, next, cfg.ParentRun
	}
	cfg = makeCfg()
	cfg.Seed++
	if err = resolveSelection(&cfg, Options{FailedFrom: orig[:8]}); err == nil {
		t.Fatal("short lookup bypassed replay check")
	}
}
