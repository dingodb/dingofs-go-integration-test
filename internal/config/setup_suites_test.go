package config

import (
	"bytes"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The v3 fixture uses the pre-layout preset library, independent of current presets.
func TestCrossClientSetupMigration(t *testing.T) {
	const path = "../../configs/suites/managed/client/consistency.yaml"
	env := formalTestEnvironment(path)
	raw, err := os.ReadFile("testdata/cross-client-consistency-v3.yaml")
	if err != nil {
		t.Fatal(err)
	}
	raw = bytes.ReplaceAll(raw, []byte("../../../profiles/"), []byte("../../../profiles/.archive/2026-12-14-profile-layout/"))
	old, doc, err := loadResolvedEnvironment(bytes.NewReader(raw), path, env)
	if err != nil {
		t.Fatal(err)
	}
	alignHistoricalClientPresets(t, old, false)
	// Matching every original task individually permits safe session coalescing
	// while still comparing the complete bound configuration and contract.
	for _, before := range old.Groups {
		current := writerReaderGroupName(before.ID)
		now, err := LoadSelectionEnvironmentFile(path, current, "", env)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range before.Cases {
			got := now.Groups[0]
			if !slices.Contains(got.Cases, id) {
				t.Fatalf("%s lost %s", current, id)
			}
			want := before
			got.Cases, want.Cases = []string{id}, []string{id}
			want.ID = current
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("task %s in %s changed effective resources or contract", id, current)
			}
		}
	}
	integration, err := LoadSelectionEnvironmentFile(path, "", "integration", env)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, g := range integration.Groups {
		total += len(g.Cases)
	}
	if len(integration.Groups) != 4 || total != 26 {
		t.Fatalf("integration: %d sessions, %d cases", len(integration.Groups), total)
	}
	for name := range doc.Suites {
		if _, err := LoadSelectionEnvironmentFile(path, "", name, env); err == nil {
			t.Fatalf("obsolete suite accepted: %s", name)
		}
	}

}

func TestSetupSelectionsValidateBeforeExecution(t *testing.T) {
	const src = `version: 4
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/test}}}}
environment_profiles: {existing: {clients: {client1: {}}}}
default_profile: existing
suites: {smoke: {run_on_profiles: default, cases: [fs.smoke]}, integration: {run_on_profiles: all, cases: [fs.smoke]}}
run: {output: /tmp/results}
`
	cfg, err := Load(strings.NewReader(src))
	if err != nil || len(cfg.Groups) != 2 || cfg.Groups[0].ID == cfg.Groups[1].ID {
		t.Fatalf("%v %v", cfg.Groups, err)
	}
	for _, edit := range [][2]string{
		{"default_profile: existing", "default_profile: unknown"},
		{"run_on_profiles: default", "run_on_profiles: [unknown]"},
		{"run_on_profiles: default", "run_on_profiles: []"},
		{"run_on_profiles: default", "run_on_profiles: [existing, existing]"},
		{"run_on_profiles: default", "run_on_profiles: existing"},
		{"run_on_profiles: default", "run_on_profiles: [42]"},
		{"run_on_profiles: default", "run_on_profiles: null"},
		{"run_on_profiles: default", "run_on_profiles: baseline"},
		{"run_on_profiles: default", "run_on_profiles: {specific: [existing]}"},
		{"run_on_profiles: default", "coverage: all, run_on_profiles: default"},
		{"run_on_profiles: default, cases", "existing"},
		{"cases: [fs.smoke]", "cases: [{id: fs.smoke, run_on_profiles: all, coverage: all}]"},
		{"cases: [fs.smoke]", "cases: [{id: fs.smoke, run_on_profiles: all, bad: true}]"},
		{"cases: [fs.smoke]", "cases: [{run_on_profiles: all}]"},
		{"[fs.smoke]", "[]"},
		{"[fs.smoke]", "[unknown.case]"},
		{"[fs.smoke]", "[fs.smoke,fs.smoke]"},
		{"clients: {client1: {}}", "clients: {client1: {}}, misspelled: true"},
	} {
		if _, err := Load(strings.NewReader(strings.Replace(src, edit[0], edit[1], 1))); err == nil {
			t.Fatalf("accepted %v", edit)
		}
	}
}

func TestRunOnProfilesSelectsEachCaseOnceInDeclarationOrder(t *testing.T) {
	const src = `version: 4
default_profile: second
environment_profiles: {first: {}, second: {}, third: {}}
suites:
  integration:
    run_on_profiles: [third, first]
    cases:
      - data.overwrite
      - {id: fs.smoke, run_on_profiles: all}
      - {id: data.fsync_crash_recovery, run_on_profiles: default}
`
	var doc document
	if _, err := decodeDocument(strings.NewReader(src), &doc); err != nil {
		t.Fatal(err)
	}
	wantGroups := []string{"integration--first", "integration--second", "integration--second--data.fsync_crash_recovery", "integration--third"}
	if !reflect.DeepEqual(doc.Suites["integration"].Groups, wantGroups) {
		t.Fatalf("groups: %v", doc.Suites["integration"].Groups)
	}
	wantCases := [][]string{
		{"data.overwrite", "fs.smoke"},
		{"fs.smoke"},
		{"data.fsync_crash_recovery"},
		{"data.overwrite", "fs.smoke"},
	}
	for i, group := range wantGroups {
		if got := doc.Groups[group].Cases; !reflect.DeepEqual(got, wantCases[i]) {
			t.Errorf("%s: cases %v, want %v", group, got, wantCases[i])
		}
	}
}

func TestRunOnProfilesCannotLoseExplicitProfiles(t *testing.T) {
	const src = `version: 4
default_profile: a
environment_profiles: {a: {}, b: {}}
suites:
  integration:
    run_on_profiles: default
    cases:
      - fs.smoke
      - {id: data.overwrite, run_on_profiles: all, required_profiles: [b]}
      - {id: data.fsync_visibility, run_on_profiles: [a,b]}
`
	var doc document
	if _, err := decodeDocument(strings.NewReader(src), &doc); err != nil {
		t.Fatal(err)
	}
	a, b := doc.setupNames["integration--a"], doc.setupNames["integration--b"]
	if !a.requires("fs.smoke") || a.requires("data.overwrite") || !b.requires("data.overwrite") || !a.requires("data.fsync_visibility") || !b.requires("data.fsync_visibility") {
		t.Fatalf("explicit coverage lost: %v", doc.setupNames)
	}
	for _, bad := range []string{
		"run_on_profiles: default, required_profiles: [b]",
		"run_on_profiles: [a, b], required_profiles: [b]",
		"run_on_profiles: all, required_profiles: []",
		"run_on_profiles: all, required_profiles: [a,a]",
		"run_on_profiles: all, required_profiles: [c]",
		"run_on_profiles: all, required_profiles: b",
		"run_on_profiles: all, required_profiles: [b], bad: true",
	} {
		var doc document
		if _, err := decodeDocument(strings.NewReader(strings.Replace(src, "run_on_profiles: all, required_profiles: [b]", bad, 1)), &doc); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestRunOnProfilesDefaultsAndInheritance(t *testing.T) {
	const matrix = "version: 4\nenvironment_profiles: {a: {}, b: {}}\n"
	const suites = `suites:
  smoke: {cases: [fs.smoke, {id: data.overwrite}]}
  integration:
    run_on_profiles: all
    cases:
      - {id: fs.smoke, required_profiles: [b]}
      - id: data.overwrite
        run_on_profiles:
          - a
`
	var doc document
	if _, err := decodeDocument(strings.NewReader(matrix+"default_profile: b\n"+suites), &doc); err != nil {
		t.Fatal(err)
	}
	if groups := doc.Suites["smoke"].Groups; !slices.Equal(groups, []string{"smoke--b"}) ||
		!slices.Equal(doc.Groups["smoke--b"].Cases, []string{"fs.smoke", "data.overwrite"}) {
		t.Fatalf("expected both cases on default profile b, got %v", doc.Groups)
	}
	if !slices.Equal(doc.Groups["integration--a"].Cases, []string{"fs.smoke", "data.overwrite"}) ||
		!slices.Equal(doc.Groups["integration--b"].Cases, []string{"fs.smoke"}) ||
		doc.setupNames["integration--a"].requires("fs.smoke") || !doc.setupNames["integration--b"].requires("fs.smoke") {
		t.Fatalf("incorrect inherited selection or required profiles: %v %v", doc.Groups, doc.setupNames)
	}
	var missing document
	if _, err := decodeDocument(strings.NewReader(matrix+suites), &missing); err == nil || !strings.Contains(err.Error(), "requires default_profile") {
		t.Fatalf("implicit default should require default_profile, got %v", err)
	}
}

func TestRunOnProfilesReadsLegacyCoverage(t *testing.T) {
	const base = "version: 4\ndefault_profile: b\nenvironment_profiles: {a: {}, b: {}}\nsuites:\n  smoke:\n"
	parse := func(s string) document {
		t.Helper()
		var doc document
		if _, err := decodeDocument(strings.NewReader(base+s), &doc); err != nil {
			t.Fatal(err)
		}
		return doc
	}
	old := parse(`    coverage: {specific: [a]}
    cases:
      - fs.smoke
      - {id: data.overwrite, coverage: default}
      - {id: data.fsync_visibility, coverage: all, required_profiles: [a]}
`)
	current := parse(`    run_on_profiles: [a]
    cases:
      - fs.smoke
      - {id: data.overwrite, run_on_profiles: default}
      - {id: data.fsync_visibility, run_on_profiles: all, required_profiles: [a]}
`)
	if !reflect.DeepEqual(old.Suites, current.Suites) || !reflect.DeepEqual(old.Groups, current.Groups) || !reflect.DeepEqual(old.setupNames, current.setupNames) {
		t.Fatal("legacy coverage and run_on_profiles should produce the same groups and requirements")
	}
}

func TestProfileOrderOnlyReordersSelectedProfiles(t *testing.T) {
	const src = `version: 4
environment_profiles: {a: {}, b: {}, unused: {}}
suites:
  one:
    run_on_profiles: [a]
    profile_order: [b, a]
    cases: [fs.smoke, {id: data.overwrite, run_on_profiles: [b]}]
  two:
    run_on_profiles: [b, a]
    cases: [fs.smoke]
`
	var doc document
	if _, err := decodeDocument(strings.NewReader(src), &doc); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(doc.Suites["one"].Groups, []string{"one--b", "one--a"}) ||
		!slices.Equal(doc.Suites["two"].Groups, []string{"two--a", "two--b"}) ||
		!slices.Equal(doc.Groups["one--b"].Cases, []string{"data.overwrite"}) {
		t.Fatal("profile order changed selection or affected a sibling suite")
	}
	for _, value := range []string{"all", "[]", "[b]", "[a, a]", "[a, unknown]", "[a, unused]", "[a, b, unused]"} {
		var invalid document
		_, err := decodeDocument(strings.NewReader(strings.Replace(src, "profile_order: [b, a]", "profile_order: "+value, 1)), &invalid)
		if err == nil || !strings.Contains(err.Error(), "profile_order") {
			t.Errorf("profile_order %s: %v", value, err)
		}
	}
}
