package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/evidence"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func TestAuditCommandsRejectIncompleteReportWithoutReadingAttachments(t *testing.T) {
	var out, log bytes.Buffer
	if Main(t.Context(), []string{"cases", "audit"}, &out, &log) != 0 {
		t.Fatal(log.String())
	}
	var review runner.CatalogReview
	if json.Unmarshal(out.Bytes(), &review) != nil || review.Invalid != 0 || len(review.Cases) != review.Count || review.Checks < review.Count {
		t.Fatal("invalid catalog")
	}
	r := report.Report{SchemaVersion: 3, RunID: "run", Cases: []report.CaseResult{{ID: "fs.smoke", Status: report.Pass, StepJournal: "/never-open"}}}
	data, _ := json.Marshal(r)
	path := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := Main(t.Context(), []string{"audit", "--report", path}, &out, &log); code != 2 {
		t.Fatal("invalid pass accepted", code)
	}
	var v evidence.Audit
	if json.Unmarshal(out.Bytes(), &v) != nil || v.VerifiedPass != 0 || len(v.Problems) == 0 || v.ExitCode != 2 {
		t.Fatal(out.String())
	}
}

func TestRunSequencePreflightsLaterDiskFixtureBeforeAnyBatch(t *testing.T) {
	root, err := filepath.Abs("../../configs")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "run.yaml")
	raw := fmt.Sprintf("version: 2\nselections:\n  - {config: %s/suites/managed/client/consistency.yaml, environment: %s/environments/40-dingostore.yaml, suite: smoke}\n  - {config: %s/suites/managed/distributed-cache/capacity.yaml, environment: %s/environments/40-dingostore.yaml, suite: privileged-integration}\n", root, root, root, root)
	if err = os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	var out, log bytes.Buffer
	calls := 0
	run := func(ctx context.Context, o runner.Options) (report.Report, error) {
		calls++
		return report.Report{}, nil
	}
	code := runBatches(t.Context(), "run", runner.Options{RunFile: path, AllowProcessFault: true}, &out, &log, false, run)
	if code != 2 || calls != 0 || !strings.Contains(log.String(), "selection 2 requires --allow-disk-fixture") {
		t.Fatalf("exit=%d calls=%d %s", code, calls, &log)
	}
}
