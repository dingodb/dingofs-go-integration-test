package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSharedCaseFileIsScopedAndFingerprinted(t *testing.T) {
	dir := t.TempDir()
	profiles := filepath.Join(dir, "profiles")
	if err := os.Mkdir(profiles, 0700); err != nil {
		t.Fatal(err)
	}
	const suite = `version: 4
environment_profiles: {one: {clients: {client1: {}}}}
suites:
  check:
    matrix:
      - profiles: [one]
        cases_file: profiles/list.yaml
`
	path := filepath.Join(dir, "suite.yaml")
	const good = "version: 1\ncases: [fs.smoke, data.overwrite]\n"
	writeEnvFile(t, profiles, "list.yaml", good)
	var doc document
	if _, err := decodeDocumentAt(strings.NewReader(suite), &doc, path); err != nil {
		t.Fatal(err)
	}
	origin := doc.setupNames["check--one"]
	if len(origin.matrix) != 1 || origin.matrix[0].Path != "profiles/list.yaml" || len(origin.matrix[0].SHA256) != 64 || !slices.Equal(doc.Groups["check--one"].Cases, []string{"fs.smoke", "data.overwrite"}) {
		t.Fatalf("missing source or changed order: %+v", origin)
	}
	writeEnvFile(t, dir, "outside.yaml", good)
	for _, input := range []string{suite + "        cases: [fs.smoke]\n", suite + "        tags: [exception]\n", strings.Replace(suite, "profiles/list.yaml", "outside.yaml", 1)} {
		if _, err := decodeDocumentAt(strings.NewReader(input), &document{}, path); err == nil {
			t.Errorf("accepted invalid reference %s", input)
		}
	}
	for _, input := range []string{good + "clients: {}\n", "version: 2\ncases: [fs.smoke]\n", "version: 1\ncases: []\n", "version: 1\ncases: [fs.smoke, fs.smoke]\n"} {
		writeEnvFile(t, profiles, "list.yaml", input)
		if _, err := decodeDocumentAt(strings.NewReader(suite), &document{}, path); err == nil {
			t.Errorf("accepted invalid file %s", input)
		}
	}
}
