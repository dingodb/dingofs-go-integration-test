package runner

import (
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"path/filepath"
	"strings"
	"testing"
)

func TestFailedSelectionPinsOriginalTasksAndSeed(t *testing.T) {
	makeCfg := func() environment.Config {
		return environment.Config{Seed: 31, Required: map[string][]string{}, Groups: []environment.GroupSpec{{ID: "a", Cases: []string{"fs.smoke", "data.overwrite"}}, {ID: "b", Cases: []string{"fs.smoke"}}}}
	}
	cfg := makeCfg()
	if err := resolveSelection(&cfg, Options{}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	failed := pendingCaseResult("fs.smoke", "b", "failed")
	failed.Status = report.Fail
	binaryHash, err := runnerBinaryDigest()
	if err != nil {
		t.Fatal(err)
	}
	if err := report.WriteJSON(dir, report.Report{RunnerSHA256: binaryHash, RunID: "original", Seed: 31, SelectionDigest: cfg.SelectionDigest, Cases: []report.CaseResult{failed}}); err != nil {
		t.Fatal(err)
	}
	opts := Options{FailedFrom: filepath.Join(dir, "report.json")}
	cfg = makeCfg()
	if err := resolveSelection(&cfg, opts); err != nil || len(cfg.Groups) != 1 || cfg.Groups[0].ID != "b" || cfg.ParentRun != "original" {
		t.Fatalf("wrong replay %v: %+v", err, cfg.Groups)
	}
	cfg = makeCfg()
	cfg.Seed++
	if err := resolveSelection(&cfg, opts); err == nil {
		t.Fatal("accepted a different seed")
	}
}

func TestFailedSelectionBindsOnlyProvableOriginalSlot(t *testing.T) {
	binaryHash, err := runnerBinaryDigest()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name                string
		candidates          []string
		prior               []report.GroupResult
		wantSlot, wantError string
	}{
		{"unassigned-single", []string{"alpha"}, nil, "alpha", ""},
		{"unassigned-many", []string{"", "beta"}, []report.GroupResult{{GroupID: "batch", State: "Blocked"}}, "", "before a resource slot was assigned"},
		{"recorded-default", []string{"", "beta"}, []report.GroupResult{{GroupID: "batch", SessionID: "original-session"}}, "", ""},
		{"recorded-named", []string{"alpha", "beta"}, []report.GroupResult{{GroupID: "batch", SlotID: "beta", SessionID: "original-session"}}, "beta", ""},
		{"unavailable", []string{"alpha"}, []report.GroupResult{{GroupID: "batch", SlotID: "beta", SessionID: "original-session"}}, "", "slot \"beta\" unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := environment.GroupSpec{ID: "batch", Cases: []string{"fs.smoke", "data.overwrite"}}
			cfg := environment.Config{Groups: []environment.GroupSpec{g}, Required: map[string][]string{g.ID: g.Cases}, GroupCandidates: map[string][]environment.GroupSpec{}}
			for _, s := range tc.candidates {
				c := g
				c.SlotID = s
				cfg.GroupCandidates[g.ID] = append(cfg.GroupCandidates[g.ID], c)
			}
			if err := resolveSelection(&cfg, Options{}); err != nil {
				t.Fatal(err)
			}
			failed := pendingCaseResult("fs.smoke", "batch", "not executed")
			failed.Status = report.Blocked
			dir := t.TempDir()
			r := report.Report{RunnerSHA256: binaryHash, RunID: "original", SelectionDigest: cfg.SelectionDigest, Groups: tc.prior, Cases: []report.CaseResult{failed}}
			if err := report.WriteJSON(dir, r); err != nil {
				t.Fatal(err)
			}
			err := resolveSelection(&cfg, Options{FailedFrom: filepath.Join(dir, "report.json")})
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("expected %q, got %v", tc.wantError, err)
				}
				return
			}
			if err != nil || len(cfg.GroupCandidates[g.ID]) != 1 || cfg.Groups[0].SlotID != tc.wantSlot || len(cfg.Groups[0].Cases) != 1 {
				t.Fatalf("slot=%q candidates=%d err=%v", cfg.Groups[0].SlotID, len(cfg.GroupCandidates[g.ID]), err)
			}
		})
	}
}
