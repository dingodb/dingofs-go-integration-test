package report

import (
	"strings"
	"testing"
	"time"
)

func TestMatrixStepEvidenceAndRetainedVerdict(t *testing.T) {
	start := time.Now()
	id := strings.Repeat("a", 32)
	no := false
	m := FullMatrix{ID: strings.Repeat("b", 32), Start: start, End: start.Add(time.Minute), ScopeVerified: true}
	r := &portalRun{S: Summary{RunID: id}}
	m.Runs = []MatrixRun{{ID: id, Snapshot: r}}
	for i, status := range []Status{Fail, Pass, Pass, Blocked} {
		name := string(rune('a' + i))
		m.Items = append(m.Items, MatrixItem{ID: name, Run: id, Number: i + 1, Status: status, ScenarioID: name, Disposition: "required"})
		r.Tasks = append(r.Tasks, portalTask{ID: name, Number: i + 1, Status: status, ScenarioID: name, Started: i != 2})
	}
	m.Items = append(m.Items, MatrixItem{ID: "gap", ScenarioID: "gap", Disposition: "unsupported", Status: Blocked, LedgerExecuted: &no})
	m.Items[0].Definition, m.Items[0].Contract = "definition", "contract"
	m.Items[0].Followups = []MatrixFollowup{{Run: strings.Repeat("c", 32), Number: 1, Status: Pass, At: m.End.Add(time.Minute)}}
	r.Tasks[0].Known = []string{"known"}
	v, err := m.view()
	if err != nil {
		t.Fatal(err)
	}
	if v.Tasks[0].Definition != "definition" || v.Tasks[0].Contract != "contract" {
		t.Fatal("comparison lost frozen task identity")
	}
	if v.Executed != 3 || v.UnknownStarts != 1 || v.Tasks[2].Execution != "unknown" || v.Tasks[3].Execution != "started" || v.Tasks[4].Execution != "not-started" {
		t.Fatal("incorrect launch status", v.Tasks)
	}
	if !v.Gate.Verified || v.Gate.Passed != 1 || v.Gate.Failed != 1 || v.Gate.Other != 2 || v.Gate.Outstanding() != 3 || v.Gate.Unsupported != 1 || v.Tasks[0].Known != "known" || v.Tasks[0].Status != Fail || v.Tasks[0].Followups[0].Status != Pass {
		t.Fatal("wrong projection or lost original result", v.Gate, v.Tasks[0])
	}
	m.Items[3].LedgerExecuted = &no
	if _, err := m.view(); err == nil {
		t.Fatal("accepted a false unstarted flag")
	}
	m.Items[3].LedgerExecuted = nil
	r.Tasks[0].ScenarioID = "wrong"
	if _, err := m.view(); err == nil {
		t.Fatal("accepted unrelated evidence")
	}
}
