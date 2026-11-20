package report

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCapabilitySkipSeparatesSuccessFromCoverage(t *testing.T) {
	r := Report{Cases: []CaseResult{{Status: Pass}, {Status: Skip, MissingCapabilities: []string{"client.remount"}}}}
	if r.ExitCode() != 0 || r.CoverageComplete() {
		t.Fatalf("mixed report: %+v", r)
	}
	r.Cases = r.Cases[1:]
	if r.ExitCode() != 3 || r.CoverageComplete() {
		t.Fatal("all skipped must not pass")
	}
	r.Cases = []CaseResult{{Status: Pass}}
	if !r.CoverageComplete() {
		t.Fatal("complete pass")
	}
}

func TestCapabilitySkipsJUnit(t *testing.T) {
	for _, all := range []bool{false, true} {
		r := Report{Cases: []CaseResult{{ID: "skip", Status: Skip, MissingCapabilities: []string{"client.remount"}, SkipReason: "missing client.remount"}}}
		if !all {
			r.Cases = append(r.Cases, CaseResult{ID: "pass", Status: Pass})
		}
		dir := t.TempDir()
		if err := WriteJUnit(dir, r); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, "junit.xml"))
		if err != nil {
			t.Fatal(err)
		}
		var suite junitSuite
		if err = xml.Unmarshal(b, &suite); err != nil {
			t.Fatal(err)
		}
		if suite.Skipped != 1 || !strings.Contains(string(b), "missing client.remount") {
			t.Fatal(string(b))
		}
		if all && suite.Errors != 1 || !all && suite.Errors != 0 {
			t.Fatal(string(b))
		}
	}
}
