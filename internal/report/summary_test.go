package report

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/envlock"
	"dingofs-test/internal/steptrace"
)

func TestSummaryAndJUnitAgreeOnCoverage(t *testing.T) {
	pass := CaseResult{ID: "read", GroupID: "pair", Status: Pass, RunDuration: 2 * time.Second}
	skip := CaseResult{ID: "sync", GroupID: "pair", Status: Skip, MissingCapabilities: []string{"client.remount"}}
	for _, tc := range []struct {
		name    string
		report  Report
		verdict string
		exit    int
	}{
		{"single mount", Report{SelectionScope: "mount", Cases: []CaseResult{pass}}, "PASS", 0},
		{"suite", Report{SelectionScope: "suite", SuiteComplete: true, Cases: []CaseResult{pass}}, "PASS", 0},
		{"partial suite", Report{SelectionScope: "suite", Cases: []CaseResult{pass, skip}}, "INCOMPLETE", 0},
		{"strict skip", Report{StrictCoverage: true, Cases: []CaseResult{pass, skip}}, "INCOMPLETE", 3},
		{"strict missing task", Report{StrictCoverage: true, Cases: []CaseResult{pass}, Required: map[string][]string{"other": {"read"}}}, "INCOMPLETE", 3},
		{"strict required exclusion", Report{StrictCoverage: true, Cases: []CaseResult{pass}, ProfileExclusions: map[string][]ProfileExclusion{"x": {{Required: true, CaseID: "read", Reason: "wrong cache"}}}}, "INCOMPLETE", 3},
		{"diagnostic", Report{Cases: []CaseResult{{ID: "crash", Status: Observed}}}, "INCOMPLETE", 3},
		{"quarantined", Report{Cases: []CaseResult{pass}, EnvironmentLock: &envlock.State{EnvironmentID: "test", Status: "quarantined"}}, "ERROR", 2},
		{"cleanup failure", Report{Cases: []CaseResult{pass}, CleanupErrors: []string{"retained"}}, "ERROR", 2},
		{"cancelled", Report{Cases: []CaseResult{pass}, Cancelled: true}, "CANCELLED", 130},
		{"pending", Report{Cases: []CaseResult{pass}, StartedAt: time.Now()}, "UNFINISHED", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			s := tc.report.Summary()
			if s.Verdict != tc.verdict || s.ExitCode != tc.exit {
				t.Fatalf("summary %+v", s)
			}
			if err := WriteJUnit(dir, tc.report); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(filepath.Join(dir, "junit.xml"))
			if err != nil {
				t.Fatal(err)
			}
			var j junitSuite
			if err = xml.Unmarshal(b, &j); err != nil {
				t.Fatal(err)
			}
			if (j.Errors+j.Failures == 0) != (s.Verdict == "PASS") {
				t.Fatalf("inconsistent CI result: %s", b)
			}
			if tc.name == "strict required exclusion" && (s.RequiredExcluded != 1 || !strings.Contains(string(b), "wrong cache")) {
				t.Fatal("missing exclusion reason")
			}
			if tc.name == "pending" && len(s.Statuses) != 0 {
				t.Fatal("unfinished snapshot counted as results")
			}
		})
	}
}

func TestSummaryEvidenceAndReplayIdentity(t *testing.T) {
	step := steptrace.Record{Info: steptrace.Info{ID: "read-v2", Actor: "client2"}, Status: "FAIL", Results: []steptrace.Check{
		{Key: "length", Passed: true}, {Key: "content", Detail: "offset 17", Expected: "new", Actual: "old"},
	}}
	failed := CaseResult{ID: "read", InstanceID: "orig", GroupID: "remote", Status: Fail, StepExecutions: []steptrace.Record{
		{Status: "PASS"}, step, {Status: "NOT_RUN"},
	}}
	prev := Report{RunID: "parent", Cases: []CaseResult{failed, {ID: "read", GroupID: "local", Status: Timeout}},
		ProfileExclusions: map[string][]ProfileExclusion{"other": {{CaseID: "read", Reason: "unsupported"}}}}
	s := prev.Summary()
	i := s.Issues[0]
	if s.UniqueCases != 1 || s.Tasks != 2 || s.Excluded != 1 || i.Step != "read-v2" || i.Actor != "client2" || i.Check != "content" || i.Actual != "old" || i.Expected != "new" || i.Reason != "offset 17" {
		t.Fatalf("bad summary: %+v", s)
	}
	next := Report{RunID: "child", ParentRun: "parent", SelectionScope: "failed-tasks", Cases: []CaseResult{
		{ID: "read", GroupID: "local", Status: Pass}, {ID: "read", GroupID: "remote", Status: Fail},
	}}
	next.AttachPrevious(&prev)
	s = next.Summary()
	if len(s.Retests) != 2 || s.Retests[0].Before != Timeout || s.Retests[0].After != Pass || s.Retests[1].Before != Fail || next.Cases[1].Previous.Instance != "orig" || s.SuiteComplete {
		t.Fatalf("mixed replay %+v", s)
	}
	if md := RenderMarkdown(next); !strings.Contains(md, "复测对照") || !strings.Contains(md, "parent") {
		t.Fatal("missing replay evidence")
	}
}

func TestHTMLEscapesUntrustedReportAndRestrictsLinks(t *testing.T) {
	r := Report{RunID: "<script>alert(1)</script>", Groups: []GroupResult{{GroupID: "x", ResourceJournal: "/old/id-resources.json"}},
		Cases: []CaseResult{{ID: "failed", GroupID: "x", Status: Fail, EnvironmentProfile: "remote", StepJournal: "../unsafe-steps.jsonl", PhaseJournal: "id-phases.jsonl", EventJournals: []string{"javascript:evil-events.json", "id-client1-events.json"}, Errors: []string{"</div><img src=x onerror=evil>"}}}}
	b, err := RenderHTML(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"<script>alert(1)", "<img src=x", "../unsafe", "javascript:evil", "/old/"} {
		if strings.Contains(string(b), bad) {
			t.Errorf("unsafe text in report %q", bad)
		}
	}
	for _, want := range []string{`href="./id-resources.json"`, `href="./id-phases.jsonl"`, `href="./id-client1-events.json"`, "&lt;script&gt;", "remote"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestArtifactWriteFailureRevokesSuccess(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "report.html"), 0700); err != nil {
		t.Fatal(err)
	}
	r := Report{SelectionScope: "suite", SuiteComplete: true, Cases: []CaseResult{{ID: "test", Status: Pass}}}
	if err := WriteFinal(dir, &r); err == nil || r.SuiteComplete || r.ExitCode() != 2 {
		t.Fatalf("lost artifact failure: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s Summary
	if json.Unmarshal(b, &s) != nil || s.Verdict != "ERROR" || s.SuiteComplete {
		t.Fatalf("stale summary: %s", b)
	}
	b, err = os.ReadFile(filepath.Join(dir, "junit.xml"))
	if err != nil || !strings.Contains(string(b), "infrastructure") {
		t.Fatalf("stale JUnit: %v %s", err, b)
	}
}
