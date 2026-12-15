package cases

import (
	"context"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

func TestAppendExecutableStepsKeepFailureAtAppend(t *testing.T) {
	tc, ok := Lookup("data.append_visibility")
	if !ok || tc.Definition.Version != 2 {
		t.Fatal("append plan is not executable")
	}
	writer := appendLocal{treeLocal{localMetadata{localClient{t.TempDir()}}}}
	reader := &appendReader{appendLocal: writer, fault: "suffix", stale: 1}
	ledger, err := check.New(tc.Spec)
	if err != nil {
		t.Fatal(err)
	}
	recorder := &steptrace.Recorder{Checks: ledger.StepChecks}
	ctx := steptrace.WithRecorder(context.Background(), recorder)
	c := &CaseContext{Client: writer, Reader: reader, ReaderMetadata: reader, WriterAppend: writer, Checks: ledger, Seed: 7, ConsistencyWindow: time.Millisecond, ConsistencyContract: "close-to-open"}
	err = tc.Run(ctx, c)
	records := recorder.Snapshot()
	if err == nil || len(records) != 3 || records[0].Status != "PASS" ||
		records[1].ID != "append" || records[1].Status != "FAIL" ||
		records[2].ID != "cleanup" || records[2].Status != "NOT_RUN" {
		t.Fatalf("error=%v steps=%+v", err, records)
	}
	if got := ledger.Finish(); got.Status != report.Fail || !strings.Contains(err.Error(), "append") {
		t.Fatalf("result=%+v error=%v", got, err)
	}
}

func TestAppendOperationsCompose(t *testing.T) {
	tc, ok := Lookup("data.append_visibility")
	if !ok {
		t.Fatal("append definition missing")
	}
	d := cloneDefinition(tc.Definition)
	baseline, cleanup := d.Steps[0], d.Steps[2]
	d.Steps = []StepDefinition{baseline, cleanup}
	if err := validateExecutable(d); err != nil {
		t.Fatal(err)
	}
	d.Steps = []StepDefinition{cleanup}
	if err := validateExecutable(d); err == nil {
		t.Fatal("cleanup accepted without baseline")
	}
}
