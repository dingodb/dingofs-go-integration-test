package cli

import (
	"dingofs-test/internal/report"
	"dingofs-test/internal/runadapt"
	"testing"
)

func TestExecutionCoverageRetainsMultiplicity(t *testing.T) {
	const id = "data.overwrite_visibility"
	x := executionRecord{Final: []taskRecord{
		{ID: id, ScenarioID: "same", Executed: true, Status: report.Pass},
		{ID: id, ScenarioID: "same", Executed: true, Status: report.Fail},
		{ID: id, ScenarioID: "blocked", Status: report.Blocked},
	}, Adaptation: &runCoverage{Gaps: []runadapt.Gap{{Task: runadapt.Task{Case: id}, Reason: "no worker"}}}}
	x.Kind = "regression"
	v, err := executionCoverage(x)
	if err != nil || len(v.Modules) != 1 || len(v.Scenarios) != 1 || len(v.Scenarios["same"]) != 2 {
		t.Fatal(v, err)
	}
	for _, m := range v.Modules {
		if m.Recorded != 3 || m.Executed != 2 || m.Passed != 1 || m.Missing != 1 || m.Outside != 0 {
			t.Fatal(m)
		}
	}
	x.Final[0].ScenarioID = ""
	if _, err := executionCoverage(x); err == nil {
		t.Fatal("missing evidence accepted")
	}
}
