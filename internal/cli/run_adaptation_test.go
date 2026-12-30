package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runadapt"
)

func TestIntegrationRunProjection(t *testing.T) {
	t.Chdir("../..")
	for _, tc := range []struct {
		args                   string
		code, target, selected int
	}{
		{"--run smoke", 0, 16, 10},
		{"--integration --run regular", 0, 104, 64},
		{"--integration --run smoke --strict-coverage", 2, 16, 10},
		{"--run cache/capacity", 2, 2, 0},
		{"--run fault/worker-process-fault", 2, 7, 0},
		{"--run cache/daily", 0, 38, 19},
		{"--run cache/pr", 2, 4, 0},
	} {
		t.Run(tc.args, func(t *testing.T) {
			var out, log bytes.Buffer
			args := strings.Fields("devtest plan --dry-run --target 16-TiKV " + tc.args)
			if code := Main(t.Context(), args, &out, &log); code != tc.code {
				t.Fatalf("code %d: %s", code, log.String())
			}
			var v struct {
				Adaptation runCoverage
				Blocked    bool
			}
			if err := json.Unmarshal(out.Bytes(), &v); err != nil {
				t.Fatalf("%v: %s", err, log.String())
			}
			c := v.Adaptation
			if v.Blocked != (tc.code != 0) || c.Target != tc.target || c.Selected != tc.selected || len(c.Gaps)+c.Selected != c.Target {
				t.Fatalf("invalid projection %d/%d, %d gaps", c.Selected, c.Target, len(c.Gaps))
			}
			for _, g := range c.Gaps {
				if g.ScenarioID == "" || g.Case == "" || g.Reason == "" {
					t.Fatal("unexplained gap")
				}
			}
		})
	}
}

func TestProjectionVerdict(t *testing.T) {
	x := executionRecord{Adaptation: &runCoverage{Target: 2, Selected: 1, Executed: 1, Passed: 1, Gaps: []runadapt.Gap{{Reason: "missing resource"}}}}
	x.Finished = time.Now()
	x.Batches = []executionBatch{{Resources: "RELEASED", Verdict: "PASS", Cases: []taskRecord{{Status: report.Pass}}}}
	x.conclude(0)
	if x.Verdict != "PARTIAL" || x.Adaptation.Ratio() != 50 {
		t.Fatalf("partial coverage inflated: %v", x.Verdict)
	}
	x.conclude(1)
	if x.Verdict != "FAIL" {
		t.Fatalf("failure hidden: %v", x.Verdict)
	}
}
