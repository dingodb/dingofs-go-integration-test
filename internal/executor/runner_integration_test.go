package executor_test

import (
	"context"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/steptrace"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAttachedRunnerWithRealHelper(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	bin, _ := os.Executable()
	r, err := runner.Run(context.Background(), runner.Options{Mount: t.TempDir(), OutputDir: t.TempDir(), HelperPath: bin, Timeout: 3 * time.Second})
	if err != nil || !r.Passed() {
		t.Fatalf("report=%+v err=%v", r, err)
	}
	if _, err = os.Stat(r.Environment["output"] + "/report.json"); err != nil {
		t.Fatal(err)
	}
	c := r.Cases[0]
	raw, err := os.ReadFile(filepath.Join(r.Environment["output"], c.InstanceID+"-events.json"))
	if err != nil {
		t.Fatal(err)
	}
	var events []executor.Event
	if err = json.Unmarshal(raw, &events); err != nil {
		t.Fatal(err)
	}
	linked := map[uint64]steptrace.Record{}
	details := map[uint64]steptrace.HelperEvent{}
	for _, step := range c.StepExecutions {
		if step.Status != "PASS" || len(step.HelperEvents) == 0 || len(step.Results) != len(step.Checks) {
			t.Fatalf("incomplete step evidence %+v", step)
		}
		for _, helper := range step.HelperEvents {
			if helper.Actor != "client1" {
				t.Fatal(helper)
			}
			linked[helper.Seq] = step
			details[helper.Seq] = helper
		}
	}
	if len(linked) == 0 {
		t.Fatal("no helper events linked to business steps")
	}
	for _, event := range events {
		if event.Op == "hello" || event.Op == "close" {
			if event.StepID != "" {
				t.Fatal(event)
			}
			continue
		}
		step, ok := linked[event.Seq]
		if !ok || event.StepID != step.ID {
			t.Fatalf("unlinked event %+v; steps=%+v", event, c.StepExecutions)
		}
		detail := details[event.Seq]
		if detail.Path != event.Path || detail.NewPath != event.NewPath || detail.Op != event.Op || detail.Bytes != event.Result.Bytes || detail.Errno != event.Result.Errno {
			t.Fatalf("step evidence differs from helper journal: %+v vs %+v", detail, event)
		}
		delete(linked, event.Seq)
	}
	if len(linked) != 0 {
		t.Fatalf("missing helper events: %v", linked)
	}

}

func TestAttachedSmokeReportsEqualLengthCorruption(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	mount := t.TempDir()
	helper, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var injectionErr error
	opts := runner.Options{Mount: mount, OutputDir: t.TempDir(), HelperPath: helper, CaseName: "fs.smoke", Timeout: 30 * time.Second}
	opts.OnStep = func(s steptrace.Record) {
		if s.ID != "write-v1" || s.Status != "PASS" {
			return
		}
		path := filepath.Join(posix.Namespace(mount, s.RunID, s.InstanceID), s.Path)
		data, err := os.ReadFile(path)
		if err != nil || len(data) != 65536 {
			injectionErr = fmt.Errorf("expected complete payload before injection, bytes=%d err=%v", len(data), err)
			return
		}
		data[19] ^= 0xff
		injectionErr = os.WriteFile(path, data, 0600)
	}
	r, err := runner.Run(context.Background(), opts)
	if injectionErr != nil || err != nil || len(r.Cases) != 1 {
		t.Fatalf("run=%v injection=%v cases=%d", err, injectionErr, len(r.Cases))
	}
	c := r.Cases[0]
	if c.Status != report.Fail || c.VerifiedBytes != 0 || len(c.StepExecutions) != 3 {
		t.Fatalf("case status=%s verified=%d steps=%+v", c.Status, c.VerifiedBytes, c.StepExecutions)
	}
	read := c.StepExecutions[1]
	if read.ID != "read-v1" || read.Status != "FAIL" || len(read.Results) != 2 || !read.Results[0].Passed ||
		read.Results[1].Key != "content/v1" || read.Results[1].Passed || !strings.Contains(read.Results[1].Detail, "offset=19") ||
		c.StepExecutions[2].ID != "cleanup" || c.StepExecutions[2].Status != "NOT_RUN" || len(c.StepExecutions[2].HelperEvents) != 0 {
		t.Fatalf("unexpected step evidence %+v", c.StepExecutions)
	}
}

func TestAttachedMixedCapabilitySkipsWithRealHelper(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	t.Setenv("DINGOFS_TEST_FIXTURE_DINGOFS", "1")
	bin, _ := os.Executable()
	dir := t.TempDir()
	path := filepath.Join(dir, "mixed.yaml")
	input := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: ` + t.TempDir() + `}
groups:
  mixed:
    clients:
      client1: {}
    cases: [data.remount_persistence, fs.smoke, data.fsync_crash_recovery]
suites:
  shared:
    groups: [mixed]
run: {output: ` + dir + `/results, timeout: 10s}
`
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := runner.Run(context.Background(), runner.Options{ConfigPath: path, SuiteName: "shared", HelperPath: bin})
	if err != nil || len(r.Cases) != 3 || r.ExitCode() != 0 || r.SuiteComplete {
		t.Fatalf("%+v %v", r, err)
	}
	if r.Cases[0].Status != report.Skip || r.Cases[1].Status != report.Pass || r.Cases[2].Status != report.Skip {
		t.Fatal(r.Cases)
	}
	if r.Cases[0].MissingCapabilities[0] != "client.remount" || r.Groups[0].PrepareCount != 1 || r.Groups[0].CloseCount != 1 {
		t.Fatal(r)
	}
	b, err := os.ReadFile(filepath.Join(r.Environment["output"], "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved report.Report
	if err = json.Unmarshal(b, &saved); err != nil || saved.SuiteComplete || saved.ExitCode() != 0 {
		t.Fatalf("saved %+v %v", saved, err)
	}
}
