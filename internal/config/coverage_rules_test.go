package config

import (
	"slices"
	"strings"
	"testing"
)

func TestCoverageRulesResolveBeforeSplittingSessions(t *testing.T) {
	const src = `version: 4
environment_profiles: {first: {}, second: {}, third: {}}
suites:
  integration:
    coverage_rules:
      - profiles: [second, first]
        cases: [fs.smoke]
      - profiles: [second]
        cases: [data.fsync_crash_recovery]
      - profiles: all
        required_profiles: [first]
        cases: [data.overwrite, data.fsync_visibility]
      - profiles: [third]
        cases: [fs.smoke]
  legacy:
    run_on_profiles: [second, first]
    cases: [fs.smoke]
`
	var doc document
	if _, err := decodeDocument(strings.NewReader(src), &doc); err != nil {
		t.Fatal(err)
	}
	groups := []string{"integration--second", "integration--second--data.fsync_crash_recovery",
		"integration--second--block-2", "integration--first", "integration--third"}
	if got := doc.Suites["integration"].Groups; !slices.Equal(got, groups) {
		t.Fatalf("session order %v, want %v", got, groups)
	}
	want := [][]string{
		{"fs.smoke"}, {"data.fsync_crash_recovery"}, {"data.overwrite", "data.fsync_visibility"},
		{"fs.smoke", "data.overwrite", "data.fsync_visibility"}, {"data.overwrite", "data.fsync_visibility", "fs.smoke"},
	}
	for i, g := range groups {
		if got := doc.Groups[g].Cases; !slices.Equal(got, want[i]) {
			t.Errorf("%s: got %v, want %v", g, got, want[i])
		}
		origin := doc.setupNames[g]
		for _, id := range want[i] {
			required := id == "fs.smoke" || id == "data.fsync_crash_recovery" || origin.name == "first"
			if origin.requires(id) != required {
				t.Errorf("%s/%s: required should be %t", g, id, required)
			}
		}
	}
	if got := doc.Suites["legacy"].Groups; !slices.Equal(got, []string{"legacy--first", "legacy--second"}) {
		t.Errorf("legacy matrix order changed: %v", got)
	}
}

func TestCoverageRulesCatalogAndProfileOrder(t *testing.T) {
	const src = `version: 4
environment_profiles: {a: {}, b: {}}
suites:
  integration:
    profile_order: [b, a]
    coverage_rules:
      - profiles: all
        tags: [read-write]
  legacy: {run_on_profiles: all, tags: [read-write]}
`
	var doc document
	if _, err := decodeDocument(strings.NewReader(src), &doc); err != nil {
		t.Fatal(err)
	}
	if got := doc.Suites["integration"].Groups; !slices.Equal(got, []string{"integration--b", "integration--a"}) {
		t.Fatal(got)
	}
	if got := doc.Groups["integration--b"].Cases; len(got) == 0 || !slices.Equal(got, doc.Groups["legacy--b"].Cases) {
		t.Fatalf("catalog selection changed: %v", got)
	}
}

func TestCoverageRulesRejectAmbiguousOrInvalidCoverage(t *testing.T) {
	const prefix = `version: 4
environment_profiles: {a: {}, b: {}}
default_profile: a
suites:
  integration:
    coverage_rules: `
	const valid = "[{profiles: [a], cases: [fs.smoke]}]"
	type invalidRule struct{ input, reason string }
	tests := []invalidRule{
		{"null", "nonempty list"}, {"[]", "nonempty list"}, {"[a]", "expected a mapping"},
		{"[{cases: [fs.smoke]}]", "profiles must be"},
		{"[{profiles: default, cases: [fs.smoke]}]", "profiles must be"},
		{"[{profiles: [], cases: [fs.smoke]}]", "nonempty profile list"},
		{"[{profiles: [a,a], cases: [fs.smoke]}]", "duplicate environment profile"},
		{"[{profiles: [missing], cases: [fs.smoke]}]", "missing"},
		{"[{profiles: all}]", "cases must be"},
		{"[{profiles: all, cases: []}]", "cases must be"},
		{"[{profiles: all, cases: [null]}]", "nonempty case ID"},
		{"[{profiles: all, cases: [{id: fs.smoke, run_on_profiles: [a]}]}]", "separate coverage rule"},
		{"[{profiles: all, cases: [fs.smoke,fs.smoke]}]", "duplicate case"},
		{"[{profiles: [a], cases: [fs.smoke]}, {profiles: all, cases: [fs.smoke]}]", "duplicate case"},
		{"[{profiles: [a], required_profiles: [a], cases: [fs.smoke]}]", "only valid when selecting all"},
		{"[{profiles: all, required_profiles: [missing], cases: [fs.smoke]}]", "required_profiles"},
		{"[{profiles: all, cases: [fs.smoke], run_on_profiles: all}]", "unknown rule field"},
		{"[{profiles: all, cases: [fs.smoke], categories: [data]}]", "catalog filters"},
		{"[{profiles: all, tags: [missing-tag]}]", "unknown tag"},
		{valid + "\n    profile_order: [b]", "unselected profile"},
	}
	for _, legacy := range []string{"cases: [fs.smoke]", "run_on_profiles: all", "coverage: all", "tags: [read-write]", "categories: [data]"} {
		tests = append(tests, invalidRule{valid + "\n    " + legacy, "cannot be combined"})
	}
	for _, tc := range tests {
		var doc document
		_, err := decodeDocument(strings.NewReader(prefix+tc.input+"\n"), &doc)
		if err == nil || !strings.Contains(err.Error(), tc.reason) || !strings.Contains(err.Error(), "integration") {
			t.Errorf("%s: expected %q, got %v", tc.input, tc.reason, err)
		}
	}
}
