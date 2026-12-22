package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExternalClientConfigsAreValidatedAndFingerprinted(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"profiles", "configs"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0700); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "configs", "suite.yaml")
	const suite = "version: 4\nenvironment_profiles_file: ../profiles/matrix.yaml\nsuites: {smoke: {run_on_profiles: default, cases: [fs.smoke]}}\n"
	if err := os.WriteFile(filepath.Join(dir, "profiles", "matrix.yaml"), []byte("version: 1\ndefault_profile: two\nenvironment_profiles: {two: {clients: {client1: {}}}}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var d document
	if _, err := decodeDocumentAt(strings.NewReader(suite), &d, path); err != nil || len(d.clientConfigSources) != 1 || len(d.clientConfigSources[0].SHA256) != 64 || len(d.Groups) != 1 {
		t.Fatal(err, d.clientConfigSources)
	}
	for _, field := range []string{"default_profile", "baseline"} {
		if _, err := decodeDocumentAt(strings.NewReader(suite+field+": two\n"), &document{}, path); err == nil {
			t.Fatalf("accepted inline %s with external matrix", field)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "configs", "outside.yaml"), []byte("version: 1"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := decodeDocumentAt(strings.NewReader(strings.Replace(suite, "../profiles/matrix.yaml", "outside.yaml", 1)), &document{}, path); err == nil {
		t.Fatal("accepted matrix outside profiles")
	}
}

func TestDefaultProfileSelection(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "profiles"), 0700); err != nil {
		t.Fatal(err)
	}
	const profiles = "environment_profiles: {one: {}, two: {}}\n"
	for _, tc := range []struct {
		name, fields, selection, wantError string
	}{
		{"named second profile", "default_profile: two\n", "run_on_profiles: default", ""},
		{"legacy v4", "baseline: two\n", "coverage: baseline", ""},
		{"missing", "", "run_on_profiles: default", "requires default_profile"},
		{"unknown", "default_profile: absent\n", "run_on_profiles: default", "default_profile must name"},
		{"wrong type", "default_profile: [two]\n", "run_on_profiles: all", "default_profile must name"},
		{"conflicting fields", "default_profile: two\nbaseline: one\n", "run_on_profiles: all", "cannot both be set"},
	} {
		for _, source := range []string{"inline", "external"} {
			t.Run(source+"/"+tc.name, func(t *testing.T) {
				matrix := tc.fields + profiles
				if source == "external" {
					if err := os.WriteFile(filepath.Join(dir, "profiles", "matrix.yaml"), []byte("version: 1\n"+matrix), 0600); err != nil {
						t.Fatal(err)
					}
					matrix = "environment_profiles_file: profiles/matrix.yaml\n"
				}
				src := "version: 4\n" + matrix + "suites: {smoke: {" + tc.selection + ", cases: [fs.smoke]}}\n"
				var doc document
				_, err := decodeDocumentAt(strings.NewReader(src), &doc, filepath.Join(dir, "suite.yaml"))
				if tc.wantError != "" {
					if err == nil || !strings.Contains(err.Error(), tc.wantError) {
						t.Fatalf("expected %q, got %v", tc.wantError, err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if groups := doc.Suites["smoke"].Groups; len(groups) != 1 || groups[0] != "smoke--two" || !doc.setupNames[groups[0]].requires("fs.smoke") {
					t.Fatalf("expected only the required second profile, got %v", groups)
				}
			})
		}
	}
}

func TestCategoryFilterExcludesPrivilegedWorkloads(t *testing.T) {
	const src = "version: 4\nenvironment_profiles: {p: {}}\nsuites: {integration: {run_on_profiles: all, categories: [data-consistency]}}"
	var d document
	if _, err := decodeDocument(strings.NewReader(src), &d); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, g := range d.Groups {
		for _, id := range g.Cases {
			if id == "data.fsync_crash_recovery" {
				t.Fatal("implicit fault case")
			}
			if id == "data.fsync_visibility" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("missing basic data case")
	}
}

func TestTopologyImports(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "profiles"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "profiles", name+".yaml"), []byte("version: 1\n"+body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const first = "environment_profiles: {one: {clients: {client1: {}}}}\n"
	write("a", first+"aliases: {old: one}\ndefault_profile: one\n")
	write("b", "environment_profiles: {two: {clients: {client1: {}}}}\n")
	write("same", first)
	write("conflict", "environment_profiles: {one: {clients: {client2: {}}}}\n")
	write("both", "environment_profiles: {three: {}}\ndefault_profile: three\n")
	write("bad", first+"aliases: {old: missing}\n")
	decode := func(refs, scope string) (document, error) {
		var d document
		src := "version: 4\n" + refs + "\nsuites:\n  smoke:\n" + scope + "    matrix: [{profiles: all, cases: [fs.smoke]}]\n"
		_, err := decodeDocumentAt(strings.NewReader(src), &d, filepath.Join(dir, "suite.yaml"))
		return d, err
	}
	const refs = "environment_profiles_files: [profiles/b.yaml, profiles/a.yaml]"
	for scope, want := range map[string]string{"": "smoke--two,smoke--one", "    profile_scope: [old]\n": "smoke--old"} {
		d, err := decode(refs, scope)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(d.Suites["smoke"].Groups, ","); got != want {
			t.Fatalf("groups = %s, want %s", got, want)
		}
		if len(d.clientConfigSources) != 2 || d.clientConfigSources[0].SHA256 == d.clientConfigSources[1].SHA256 {
			t.Fatalf("sources: %v", d.clientConfigSources)
		}
	}
	for _, bad := range []string{"[]", "[profiles/a.yaml, profiles/./a.yaml]", "[profiles/a.yaml, profiles/same.yaml]", "[profiles/a.yaml, profiles/conflict.yaml]", "[profiles/a.yaml, profiles/both.yaml]", "[profiles/bad.yaml]", "[profiles/a.yaml]\nenvironment_profiles_file: profiles/b.yaml", "[profiles/a.yaml]\nenvironment_profiles: {one: {}}"} {
		if _, err := decode("environment_profiles_files: "+bad, ""); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, err := decode(refs, "    profile_scope: [missing]\n"); err == nil {
		t.Error("accepted unknown scope")
	}
}
