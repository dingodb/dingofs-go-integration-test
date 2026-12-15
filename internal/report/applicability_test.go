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

func TestCoverageWithSameCasePassingInCompatibleProfile(t *testing.T) {
	source := SelectionSource{Suite: "smoke", EnvironmentProfile: "a"}
	skipped := source
	skipped.EnvironmentProfile = "b"
	r := Report{Cases: []CaseResult{
		{ID: "data.fsync_visibility", Status: Pass, SelectionSources: []SelectionSource{source}},
		{ID: "data.fsync_visibility", Status: Skip, MissingCapabilities: []string{"role.client2"}, SelectionSources: []SelectionSource{skipped}},
	}}
	if !r.CoverageComplete() {
		t.Fatal("applicable task passed and unsupported combination was explained")
	}
	r.Cases[1].SelectionSources[0].Suite = "integration"
	if r.CoverageComplete() {
		t.Fatal("one suite cannot satisfy another suite's coverage")
	}
}

func TestStrictCoverageRequiresEverySelectedTask(t *testing.T) {
	r := Report{StrictCoverage: true, Required: map[string][]string{"a": {"fs.smoke"}, "b": {"fs.smoke"}}, Cases: []CaseResult{{GroupID: "a", ID: "fs.smoke", Status: Pass}}}
	if r.ExitCode() != 3 || r.CoverageComplete() {
		t.Fatal("missing task passed")
	}
	r.Cases = append(r.Cases, CaseResult{GroupID: "b", ID: "fs.smoke", Status: Skip, MissingCapabilities: []string{"role.client2"}})
	if r.ExitCode() != 3 || r.CoverageComplete() {
		t.Fatal("skip passed")
	}
	r.Cases[1] = CaseResult{GroupID: "b", ID: "fs.smoke", Status: Pass}
	r.ProfileExclusions = map[string][]ProfileExclusion{"c": {{CaseID: "fs.smoke"}}}
	if r.ExitCode() != 0 || !r.CoverageComplete() {
		t.Fatal("exploratory profile blocked a complete suite")
	}
	r.ProfileExclusions["c"][0].Required = true
	if r.ExitCode() != 3 || r.CoverageComplete() {
		t.Fatal("excluded required profile passed")
	}
}
