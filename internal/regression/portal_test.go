package regression

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

// Exercise the publisher's actual JSON schema, including a worker-side
// report and a later pass that must not erase a retained assertion failure.
func TestRegressionHistoryPortal(t *testing.T) {
	e := testEngine(t)
	state := e.state
	var ids []string
	for _, status := range []report.Status{report.Fail, report.Pass} {
		r := child(runner.Options{ExecutionID: state.ID, Batch: 1, SuiteName: "integration"})
		r.Cases = []report.CaseResult{pass(r, "g", "local")}
		r.Cases[0].Status = status
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(e.db.dir, "regression-"+runner.ID()+".json"), raw, 0600); err != nil {
			t.Fatal(err)
		}
		state.Attempts = append(state.Attempts, Attempt{RunID: r.RunID, Batch: 1, Started: time.Now(), Ended: time.Now(), Indices: []int{0}, Results: []Result{{Executed: true, Status: status}}})
		ids = append(ids, r.RunID)
	}
	state.Plan.Batches[0].Tasks[1].Unsupported = "missing capability"
	state.Ended = time.Now()
	if err := state.publish(e.db.dir); err != nil {
		t.Fatal(err)
	}
	h, err := report.ScanHistory(e.db.dir, time.Now())
	if err != nil || len(h.Warnings) > 0 || len(h.Runs) != 2 {
		t.Fatalf("history: %v %v, runs %d", err, h.Warnings, len(h.Runs))
	}
	v := h.Portal()
	if len(v.Reviews) != 1 || len(v.Reviews[0].Tasks) != 2 {
		t.Fatalf("missing review: %+v", v.Reviews)
	}
	a, b := v.Reviews[0].Tasks[0], v.Reviews[0].Tasks[1]
	if !v.Reviews[0].Native || a.Status != report.Fail || a.Last != "PASS" || a.Attempts != "FAIL → PASS" || a.Run != ids[0] || a.Number != 1 || b.Status != report.Blocked || b.Run != "" {
		t.Fatalf("changed review verdict or evidence: %+v", v.Reviews)
	}
}
