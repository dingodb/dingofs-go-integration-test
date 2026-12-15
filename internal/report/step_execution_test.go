package report

import (
	"dingofs-test/internal/executor"
	"dingofs-test/internal/steptrace"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCrossHostPreflightPreservesBothRolesInJSON(t *testing.T) {
	e := CrossHostAccessEvidence{
		Operation: "client2-write", DirectoryMode: 0770, FileMode: 0660,
		Client1: &executor.ProcessIdentity{UID: 101}, Client2: &executor.ProcessIdentity{UID: 202},
	}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var restored CrossHostAccessEvidence
	if err := json.Unmarshal(b, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Client1 == nil || restored.Client2 == nil || restored.Client1.UID != 101 || restored.Client2.UID != 202 ||
		restored.DirectoryMode != 0770 || restored.FileMode != 0660 {
		t.Fatalf("cross-host write evidence lost a client or access mode: %s", b)
	}
}

func TestReportsKeepStepFailureAndUnfinishedEvidence(t *testing.T) {
	const saved = `{"Cases":[{"ID":"fs.smoke","Status":"FAIL","step_journal":"i-steps.jsonl","step_executions":[
		{"id":"read-v1","actor":"client1","operation":"读回校验","path":"payload","status":"FAIL","checks":["content/v1"],"detail":"first mismatch at offset 19","helper_events":[{"actor":"client1","seq":7,"op":"read"}]},
		{"id":"cleanup","status":"NOT_RUN","detail":"stopped after read-v1"},
		{"id":"other/branch","status":"UNKNOWN","detail":"missing completion"}
	]}]}`
	var r Report
	if err := json.Unmarshal([]byte(saved), &r); err != nil {
		t.Fatal(err)
	}
	mdText := RenderMarkdown(r)
	tableText := strings.NewReplacer(`\_`, "_", `\#`, "#").Replace(mdText)
	dir := t.TempDir()
	if err := WriteJUnit(dir, r); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "junit.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var suite struct {
		Tests int `xml:"tests,attr"`
		Cases []struct {
			Failure string `xml:"failure"`
			Output  string `xml:"system-out"`
		} `xml:"testcase"`
	}
	if err := xml.Unmarshal(data, &suite); err != nil {
		t.Fatal(err)
	}
	if suite.Tests != 1 || len(suite.Cases) != 1 || !strings.Contains(suite.Cases[0].Failure, "read-v1") {
		t.Fatalf("expected one failed case naming the failed step, got %s", data)
	}
	for _, s := range []string{"read-v1", "content/v1", "payload", "client1#7", "offset 19", "NOT_RUN", "other/branch", "UNKNOWN"} {
		if !strings.Contains(tableText, s) || !strings.Contains(suite.Cases[0].Output, s) {
			t.Errorf("missing %q in Markdown or JUnit\n%s\n%s", s, mdText, data)
		}
	}
}

func TestSuccessfulStepRendersObservedResults(t *testing.T) {
	const saved = `{"Cases":[{"ID":"fs.smoke","Status":"PASS","step_executions":[
		{"id":"read-v1","status":"PASS","results":[{"key":"length/v1","passed":true,"expected":"65536","actual":"65536"}],
		 "helper_events":[{"actor":"client1","seq":3,"op":"read","bytes":65536}]}]}]}`
	var r Report
	if err := json.Unmarshal([]byte(saved), &r); err != nil {
		t.Fatal(err)
	}
	line := StepLine(r.Cases[0].StepExecutions[0])
	markdown := strings.ReplaceAll(RenderMarkdown(r), `\#`, "#")
	for _, text := range []string{line, markdown} {
		for _, want := range []string{"length/v1 PASS", "expected=65536 actual=65536", "client1#3 read errno=0 bytes=65536"} {
			if !strings.Contains(text, want) {
				t.Errorf("missing %q in step evidence", want)
			}
		}
	}
}

func TestLargeSuccessfulStepKeepsCompactSummaryAndFullJournal(t *testing.T) {
	r := steptrace.Record{}
	for i := 1; i <= 24; i++ {
		r.HelperEvents = append(r.HelperEvents, steptrace.HelperEvent{Actor: "client1", Op: "stat", Path: fmt.Sprintf("f-%02d", i), Seq: uint64(i)})
	}
	line := StepLine(r)
	for _, want := range []string{"client1#1 stat f-01", "另有 12 次成功调用", "client1#24 stat f-24"} {
		if !strings.Contains(line, want) {
			t.Fatalf("missing %q: %s", want, line)
		}
	}
	raw, err := json.Marshal(r)
	if err != nil || strings.Contains(line, "stat f-10") || !strings.Contains(string(raw), "f-10") {
		t.Fatal("full JSON and displayed evidence should preserve their respective detail", err)
	}
}
