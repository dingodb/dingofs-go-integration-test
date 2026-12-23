package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func TestSequenceCorrelatesIndependentRuns(t *testing.T) {
	var out, log bytes.Buffer
	var batches []runner.Options
	run := func(_ context.Context, o runner.Options) (report.Report, error) {
		batches = append(batches, o)
		return report.Report{RunInfo: report.RunInfo{RunName: "test-" + o.TaskID}, RunID: runner.ID(), SuiteComplete: true, Cases: []report.CaseResult{{Status: report.Pass}}}, nil
	}
	// The second selection includes member restart cases. Only plan them, using the in-memory execution stub above.
	opts := runner.Options{StrictCoverage: true, AllowProcessFault: true, TaskID: "ci-18", RunName: "daily", RunFile: "../../configs/runs/client/integration.yaml"}
	if rc := runBatches(context.Background(), "run", opts, &out, &log, false, run); rc != 0 {
		t.Fatal(rc, log.String())
	}
	var response struct {
		ExecutionID string `json:"execution_id"`
		Batches     []struct {
			ID   string `json:"run_id"`
			Name string `json:"run_name"`
		} `json:"batches"`
	}
	if err := json.Unmarshal(out.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.ExecutionID == "" || len(response.Batches) != 4 || len(batches) != 4 || response.Batches[0].ID == response.Batches[1].ID {
		t.Fatal(response)
	}
	for i, o := range batches {
		if o.Batch != i+1 || o.Batches != 4 || o.ExecutionID != response.ExecutionID || o.SequenceSource.Path != opts.RunFile || o.SequenceSource.SHA256 == "" || o.RunName != "daily" || response.Batches[i].Name != "test-"+o.TaskID {
			t.Fatal(i, response)
		}
	}
}

func TestRunLabelValidation(t *testing.T) {
	for _, flags := range [][]string{{"--run-name", "../bad"}, {"--run-name", ""}, {"--run-name", "one", "--run-name", "two"}, {"--run-type", "typo"}, {"--run-type", "acceptance"}, {"--run-type", "custom"}, {"--keep-report", "--keep-report"}, {"--history-root", "."}} {
		var out, log bytes.Buffer
		args := append([]string{"plan", "--dry-run", "--mount", "/tmp"}, flags...)
		if code := Main(context.Background(), args, &out, &log); code != 2 || !strings.Contains(log.String(), "--") && !strings.Contains(log.String(), "duplicate") {
			t.Fatal(code, args, out.String(), log.String())
		}
	}
}
