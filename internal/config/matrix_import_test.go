package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatrixSelectionImports(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) string {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	const head = "version: 4\nname: diff\nbaseline: regular.yaml\nrun: {jobs: 1, group_jobs: 1, timeout: 2m}\nselections_from: src/parent.yaml\n"
	const selection = "selections: [{config: suite.yaml, suite: example}]\n"
	path := write("run.yaml", head)
	for _, src := range []string{"version: 1\nrun: {timeout: 5m}\n" + selection, "version: 4\nname: base\nbaseline: none\nrun: {jobs: 2, group_jobs: 2, timeout: 5m}\n" + selection} {
		parent := write("src/parent.yaml", src)
		m, err := ReadMatrixManifest(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Sources) != 1 || m.Sources[0].Config != filepath.Join(root, "src/suite.yaml") || m.Baseline != filepath.Join(root, "regular.yaml") || m.Source.Path != path || len(m.Inputs) != 1 || m.Inputs[0].Path != parent || m.Run.Timeout != "2m" {
			t.Fatalf("wrong paths or imported schedule: %+v", m)
		}
	}
	for _, src := range []string{
		"version: 2\n" + selection,
		"version: 1\nrun: {schedule: global}\n" + selection,
		"version: 1\nselections: [{config: suite.yaml, suite: example, cases: [one]}]\n",
		"version: 4\nbaseline: other.yaml\n" + selection,
		"version: 4\nbaseline: none\nselections_from: ../run.yaml\n",
	} {
		write("src/parent.yaml", src)
		if _, err := ReadMatrixManifest(path); err == nil {
			t.Fatalf("accepted invalid target %s", src)
		}
	}
	write("src/parent.yaml", "version: 1\n"+selection)
	if _, err := ReadMatrixManifest(write("run.yaml", head+selection)); err == nil {
		t.Fatal("accepted two sources")
	}
}
