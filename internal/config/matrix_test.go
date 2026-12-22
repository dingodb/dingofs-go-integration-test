package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestMatrixMatchesLegacyPairsAndSessionOrder(t *testing.T) {
	const header = `version: 4
environment_profiles: {a: {}, b: {}, c: {}}
suites:
  sample:
    profile_order: [b, a, c]
`
	const old = `    coverage_rules:
      - profiles: [a, b]
        cases: [fs.smoke, data.fsync_crash_recovery, data.overwrite]
      - profiles: [c]
        cases: [data.overwrite]
`
	const pilot = `    cases: [fs.smoke, data.fsync_crash_recovery, data.overwrite]
    matrix:
      - cases: all
        profiles: [a, b]
      - cases: [data.overwrite]
        profiles: [c]
`
	read := func(body string) document {
		t.Helper()
		var d document
		if _, err := decodeDocument(strings.NewReader(header+body), &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	want := read(old)
	for _, body := range []string{pilot, strings.Replace(old, "coverage_rules:", "matrix:", 1)} {
		got := read(body)
		if !reflect.DeepEqual(got.Suites, want.Suites) || !reflect.DeepEqual(got.Groups, want.Groups) || !reflect.DeepEqual(got.setupNames, want.setupNames) {
			t.Fatalf("matrix changed the expanded groups, order or requirements: %s", body)
		}
	}
}

func TestMatrixRejectsAmbiguityAndLostCases(t *testing.T) {
	const prefix = `version: 4
environment_profiles: {a: {}, b: {}}
suites:
  sample:
    `
	for _, tc := range []struct{ body, reason string }{
		{"matrix: []", "matrix must be a nonempty list"},
		{"matrix: [{profiles: [a], cases: all}]", "suite-level cases"},
		{"cases: []\n    matrix: [{profiles: [a], cases: all}]", "nonempty list"},
		{"cases: [null]\n    matrix: [{profiles: [a], cases: all}]", "nonempty case ID"},
		{"cases: [fs.smoke, fs.smoke]\n    matrix: [{profiles: [a], cases: all}]", "duplicate suite case"},
		{"cases: [fs.smoke]\n    matrix: [{profiles: [a]}]", "cases must be"},
		{"cases: [fs.smoke]\n    matrix: [{profiles: [a], tags: [read-write]}]", "catalog filters"},
		{"cases: [fs.smoke]\n    matrix: [{profiles: [a], cases: [data.overwrite]}]", "not declared"},
		{"cases: [fs.smoke, data.overwrite]\n    matrix: [{profiles: [a], cases: [fs.smoke]}]", "not selected"},
		{"cases: [fs.smoke]\n    matrix: [{profiles: [a], cases: all}, {profiles: [a], cases: [fs.smoke]}]", "duplicate case"},
		{"matrix: []\n    coverage_rules: []", "cannot be combined"},
		{"matrix: []\n    case_profiles: {}", "cannot be combined"},
		{"matrix: []\n    run_on_profiles: all", "cannot be combined"},
		{"matrix: [{profiles: [unknown], cases: [fs.smoke]}]", "matrix[0]"},
	} {
		var d document
		_, err := decodeDocument(strings.NewReader(prefix+tc.body+"\n"), &d)
		if err == nil || !strings.Contains(err.Error(), tc.reason) || !strings.Contains(err.Error(), "sample") {
			t.Errorf("%s: expected %q in suite diagnostic, got %v", tc.body, tc.reason, err)
		}
	}
}

func TestFlatSingleSuiteUsesExistingMatrix(t *testing.T) {
	const header = "version: 4\nenvironment_profiles: {a: {}, b: {}, c: {}}\n"
	const fields = `profile_order: [b, a, c]
cases: [fs.smoke, data.overwrite]
matrix:
  - profiles: [a,b]
    cases: all
  - profiles: [c]
    cases: [data.overwrite]`
	read := func(raw string) document {
		t.Helper()
		var d document
		if _, err := decodeDocument(strings.NewReader(header+raw), &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	got := read("name: example\n" + fields)
	want := read("suites:\n  example:\n    " + strings.ReplaceAll(fields, "\n", "\n    "))
	if !reflect.DeepEqual(got, want) {
		t.Fatal("flattening changed the expanded config")
	}
	desc := read("name: example\ndescription: Test visibility\n" + fields)
	if desc.setupNames["example--a"].description != "Test visibility" {
		t.Fatal("missing description")
	}
}

func TestSingleSuiteRejectsAmbiguousFields(t *testing.T) {
	const header = "version: 4\nenvironment_profiles: {a: {}}\n"
	const matrix = "matrix: [{profiles: [a], cases: [fs.smoke]}]\n"
	for _, tc := range []struct{ input, reason string }{
		{matrix, "requires a single suite"},
		{"name: ''\n" + matrix, "suite name"},
		{"name: ../bad\n" + matrix, "suite name"},
		{"name: example\nsuites: {}\n" + matrix, "not both"},
		{"name: example\ndescription: 123\n" + matrix, "description"},
		{"name: example\ncases: [fs.smoke]\n", "require matrix"},
		{"name: example\nprofile_order: [b]\n" + matrix, "profile_order"},
		{"name: example\n" + matrix + "matrix: []\n", "duplicate"},
	} {
		var d document
		_, err := decodeDocument(strings.NewReader(header+tc.input), &d)
		if err == nil || !strings.Contains(err.Error(), tc.reason) {
			t.Errorf("%s: got %v want %s", tc.input, err, tc.reason)
		}
	}
}

func TestRunRejectsProfileExpansion(t *testing.T) {
	const run = `version: 4
selections:
  - config: close-to-open.yaml
    additional_profiles: [dual.layered-cache]
`
	var doc MatrixManifest
	if _, err := decodeDocument(strings.NewReader(run), &doc); err == nil || !strings.Contains(err.Error(), "additional_profiles") {
		t.Fatalf("expected an error about additional_profiles, got %v", err)
	}
}
