package report

import (
	"bytes"
	"dingofs-test/internal/steptrace"
	"encoding/json"
	"strings"
	"testing"
)

func TestBatchDiagnosis(t *testing.T) {
	context, err := LoadContext("../../configs/ci/cluster40-known-issues.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name         string
		paths, names []string
		want         string
		known        bool
	}{
		{"rename", []string{"original-00:still-present"}, []string{"new-00", "new-01"}, "改名组 1/2，删除组 0/2", true},
		{"delete", []string{"original-31:still-present"}, []string{"new-00", "new-01"}, "改名组 0/2，删除组 1/30", false},
		{"mixed", []string{"original-00:still-present", "original-31:still-present"}, []string{"new-00", "new-01"}, "改名组 1/2，删除组 1/30", false},
		{"directory", nil, []string{"new-00", "new-00"}, "缺少 1，多出或重复 1", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			count := "32"
			if tt.name == "rename" {
				count = "4"
			}
			c := CaseResult{ID: "meta.batch_namespace_visibility", Status: Fail, EnvironmentProfile: "dual.no-cache.stage-on", DefinitionSnapshot: &DefinitionSnapshot{Parameters: map[string]string{"rename_count": "2", "file_count": count}}, StepExecutions: []steptrace.Record{{Info: steptrace.Info{ID: "verify-mutate"}, Status: "FAIL"}, {Info: steptrace.Info{ID: "cleanup"}, Status: "NOT_RUN"}}, Observations: []VisibilityObservation{{Phase: "mutate", Attempt: 1, Names: tt.names, PathMismatches: tt.paths}}}
			r := Report{Context: context, Cases: []CaseResult{c}}
			before, _ := json.Marshal(r)
			d := c.Diagnosis()
			if d.Step != "verify-mutate" || !strings.Contains(d.Actual, tt.want) || d.Gap == "" || (len(r.Matches(c)) > 0) != tt.known {
				t.Fatalf("%+v matches=%v", d, r.Matches(c))
			}
			for _, render := range []func() ([]byte, error){r.DiagnosticsJSON, func() ([]byte, error) { return RenderHTML(r) }} {
				b, e := render()
				if e != nil || !bytes.Contains(b, []byte(tt.want)) {
					t.Fatalf("diagnosis missing %v", e)
				}
			}
			after, _ := json.Marshal(r)
			if !bytes.Equal(before, after) {
				t.Fatal("report mutated")
			}
			c.Status = Pass
			if c.Diagnosis() != nil {
				t.Fatal("pass treated as a failure")
			}
		})
	}
}
