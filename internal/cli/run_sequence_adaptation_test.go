package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func TestDefaultSequenceProjection(t *testing.T) {
	for _, tc := range []struct {
		run, environment          string
		target, selected, batches int
	}{
		{"client/integration", "40-dingofs", 90, 64, 3},
		{"selftest/smoke-distributed-cache", "16-tikv", 20, 4, 1},
		{"selftest/smoke-cache-consistency", "16-tikv", 29, 4, 1},
	} {
		t.Run(tc.run, func(t *testing.T) {
			file := "../../configs/runs/" + tc.run + ".yaml"
			env := "../../configs/environments/" + tc.environment + ".yaml"
			var out, log bytes.Buffer
			args := []string{"plan", "--dry-run", "--run-file", file, "--environment", env}
			if rc := Main(t.Context(), args, &out, &log); rc != 0 {
				t.Fatal(rc, log.String())
			}
			var result struct {
				Adaptation runCoverage
				Batches    []struct {
					Environment string
					Plan        runner.PlanReport
				}
			}
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			a := result.Adaptation
			if a.Target != tc.target || a.Selected != tc.selected || len(a.Gaps) != tc.target-tc.selected || len(result.Batches) != tc.batches {
				t.Fatalf("target/selected/gaps/batches: %d/%d/%d/%d", a.Target, a.Selected, len(a.Gaps), len(result.Batches))
			}
			for _, g := range a.Gaps {
				if g.ScenarioID == "" || g.Reason == "" || g.Case == "" {
					t.Fatalf("missing gap evidence: %+v", g)
				}
			}
			abs, err := filepath.Abs(env)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			for _, batch := range result.Batches {
				if batch.Environment != abs {
					t.Fatal("unexpected fallback to reference", batch.Environment)
				}
				n += len(sequenceIDs(batch.Plan))
			}
			if n != tc.selected {
				t.Fatalf("retained %d tasks", n)
			}
			out.Reset()
			log.Reset()
			if rc := Main(t.Context(), append(args, "--strict-coverage"), &out, &log); rc != 2 || !strings.Contains(log.String(), "BLOCKED") {
				t.Fatal(rc, log.String())
			}
		})
	}
}

func TestPartialSequenceCannotClaimComplete(t *testing.T) {
	o := runner.Options{RunFile: "../../configs/runs/selftest/smoke-distributed-cache.yaml", EnvironmentPath: "../../configs/environments/16-tikv.yaml"}
	ctx, ok := adaptSequence(t.Context(), "run", o, false, io.Discard, io.Discard)
	if !ok {
		t.Fatal("adaptation rejected")
	}
	var out, log bytes.Buffer
	called := 0
	execute := func(_ context.Context, actual runner.Options) (report.Report, error) {
		called++
		if !strings.HasSuffix(actual.EnvironmentPath, "/16-tikv.yaml") || actual.SuiteName != "smoke-io" {
			t.Fatal("wrong selection", actual.SuiteName, actual.EnvironmentPath)
		}
		return report.Report{RunID: runner.ID(), SuiteComplete: true, Cases: []report.CaseResult{{Status: report.Pass}}}, nil
	}
	if rc := runBatches(ctx, "run", o, &out, &log, false, execute); rc != 0 || called != 1 {
		t.Fatal(rc, called, log.String())
	}
	var result struct {
		Complete   *bool `json:"suite_complete"`
		Adaptation *runCoverage
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Complete == nil || *result.Complete || result.Adaptation == nil || len(result.Adaptation.Gaps) != 16 {
		t.Fatal(err, out.String())
	}
}
