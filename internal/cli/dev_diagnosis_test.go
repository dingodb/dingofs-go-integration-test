package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

func TestDevDiagnosisFirstFailure(t *testing.T) {
	zero := int64(0)
	s := steptrace.Record{Info: steptrace.Info{ID: "read-v1", Actor: "client2", Attempt: 2}, At: time.Unix(10, 0), Status: "FAIL",
		Results:      []steptrace.Check{{Key: "length", Passed: true}, {Key: "content/v1", Detail: "offset=4096 expected_byte=0x51 actual_byte=0xae"}},
		HelperEvents: []steptrace.HelperEvent{{Op: "read", ResponseKnown: true, Calls: []steptrace.FileCall{{API: "File.Read", Returned: &zero, EOF: true}}}, {Op: "close", Unknown: true}}}
	later := s
	later.At = time.Unix(20, 0)
	x := devExecution{dir: t.TempDir(), State: "FAIL", Batches: []devBatch{{Cases: []devCase{
		{ID: "later", Status: report.Fail, Steps: []steptrace.Record{later}},
		{ID: "first", Status: report.Fail, Steps: []steptrace.Record{s, {Status: "NOT_RUN"}}},
	}}}}
	if err := x.save(); err != nil {
		t.Fatal(err)
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(x.dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var saved devExecution
	if err := json.Unmarshal(read("report.json"), &saved); err != nil {
		t.Fatal(err)
	}
	if d := saved.Diagnosis; d == nil || d.Case != "first" || d.Actor != "client2" || d.Attempt != 2 || d.Check == nil || d.Check.Key != "content/v1" {
		t.Fatalf("%+v", d)
	}
	page := string(read("report.html"))
	for _, v := range []string{"首个异常步骤", s.Results[1].Detail, `href="#step-0-1-0"`, `id="step-0-1-0"`, "File.Read", "EOF 0 字节", "结果未知", "本步骤未执行"} {
		if !strings.Contains(page, v) {
			t.Errorf("missing %q", v)
		}
	}
}

func TestDevDiagnosisFallback(t *testing.T) {
	x := devExecution{State: "INTERRUPTED", Pending: []steptrace.Record{{Info: steptrace.Info{ID: "sync"}}}, Problems: []string{"interrupted"}}
	if d := x.diagnosis(); d == nil || d.Status != "UNKNOWN" || d.Step != "sync" {
		t.Fatalf("%+v", d)
	}
	x.Pending = nil
	x.State = "BLOCKED"
	x.Problems = []string{"no eligible nodes"}
	if d := x.diagnosis(); d == nil || d.Reason != x.Problems[0] || d.Step != "" {
		t.Fatalf("%+v", d)
	}
	x.State = "PASS"
	if x.diagnosis() != nil {
		t.Fatal("stale failure")
	}
}

func TestDevDiagnosisParametersAndPaths(t *testing.T) {
	p := compareDevParameters(buildCheck{Requested: map[string]string{"a": "", "b": "false", "c": "0", "d": "1", "e": "2", "f": "[REDACTED]"}}, map[string]string{"a": "", "b": "false", "c": "0", "d": "2", "f": "[REDACTED]"}, map[string]string{"a": "", "b": "true", "d": "2", "f": "[REDACTED]"})
	want := []string{"一致", "实测与生成值不同", "未确认", "生成值与请求不符", "生成配置缺失", "已脱敏"}
	if len(p) != len(want) || p[0].Observed == nil || *p[0].Observed != "" || p[2].Observed != nil {
		t.Fatalf("%+v", p)
	}
	for i, v := range want {
		if p[i].Status != v {
			t.Errorf("%s: %s", p[i].Key, p[i].Status)
		}
	}
	paths := cachePaths(report.CaseResult{JointPhases: []cachepath.JointPhaseEvidence{{StepID: "read", ReadDelta: cachepath.Counters{RemoteBytes: 128}}}})
	if len(paths) != 1 || paths[0].Step != "read" || paths[0].Read.RemoteBytes != 128 {
		t.Fatalf("%+v", paths)
	}
}

func TestDevDiagnosisRedaction(t *testing.T) {
	const secret = "password=private-value"
	s := steptrace.Record{Detail: secret, Results: []steptrace.Check{{Actual: secret}}, HelperEvents: []steptrace.HelperEvent{{Error: secret, Calls: []steptrace.FileCall{{Value: secret}}}}}
	data, err := json.Marshal(safeStep(s))
	if err != nil || strings.Contains(string(data), "private-value") || s.Results[0].Actual != secret || s.HelperEvents[0].Calls[0].Value != secret {
		t.Fatal("unsafe redaction or modified source")
	}
}
