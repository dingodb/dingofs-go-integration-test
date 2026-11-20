package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestObservedCannotBecomePersistencePass(t *testing.T) {
	observed := CaseResult{ID: "diagnostic", Status: Status("OBSERVED")}
	for _, tc := range []struct {
		cases []CaseResult
		want  int
	}{
		{[]CaseResult{observed}, 3}, {[]CaseResult{{Status: Pass}, observed}, 3}, {[]CaseResult{observed, {Status: Fail}}, 1}, {[]CaseResult{observed, {Status: Error}}, 2},
	} {
		r := Report{Cases: tc.cases}
		if got := r.ExitCode(); got != tc.want {
			t.Fatalf("exit=%d want=%d", got, tc.want)
		}
		if r.Passed() {
			t.Fatal("diagnostic counted as passed")
		}
	}
	dir := t.TempDir()
	if e := WriteJUnit(dir, Report{Cases: []CaseResult{{Status: Pass}, observed}}); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, "junit.xml"))
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(b), `type="diagnostic"`) || !strings.Contains(string(b), `type="diagnostic-observation"`) {
		t.Fatalf("JUnit hides observed status: %s", b)
	}
}
func TestDiagnosticSummaryKeepsObservationsAndErrorsSeparate(t *testing.T) {
	r := Report{Cases: []CaseResult{{Status: Pass}, {Status: Observed, Diagnostic: &CrashDiagnostic{Boundary: "close-only", Completed: true, Outcome: "FULL"}}, {Status: Error, Diagnostic: &CrashDiagnostic{Boundary: "open-unsynced"}}, {Status: Inconclusive, Diagnostic: &CrashDiagnostic{Boundary: "close-only"}}}}
	got := r.SummarizeDiagnostics()
	if got.Total != 3 || got.Observed != 1 || got.Errors != 1 || got.Incomplete != 1 || got.Outcomes["FULL"] != 1 || len(got.Outcomes) != 1 {
		t.Fatalf("summary=%+v", got)
	}
	if (Report{Cases: []CaseResult{{Status: Pass}}}).SummarizeDiagnostics() != nil {
		t.Fatal("strict-only report acquired diagnostic summary")
	}
}
