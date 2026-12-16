//go:build profilemigration

package config

import (
	"go.yaml.in/yaml/v3"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"dingofs-test/internal/environment"
)

const topologySnapshot = "2026-12-14-topology-names"
const coverageRulesSnapshot = "2026-12-14-coverage-rules"

func (m topologyRenames) current(path, suite, old string) string {
	file := filepath.Base(path)
	if name := m[file+"#"+suite][old]; name != "" {
		return name
	}
	if name := m[file][old]; name != "" {
		return name
	}
	return old
}

func TestTopologyMigration(t *testing.T) { checkTopologyMigration(t) }

func checkTopologyMigration(t *testing.T) {
	checkSuiteMigration(t, suiteSnapshotRoot(t, topologySnapshot), suiteSnapshotRoot(t, coverageRulesSnapshot), loadTopologyRenames(t))
}

func TestCoverageRulesMigration(t *testing.T) {
	old, converted := coverageRulePair(t)
	checkSuiteMigration(t, old, converted, nil)
	t.Run("runs", func(t *testing.T) { checkRunMigration(t, old, converted, nil) })
}

// Keep the 2026-12-14 inventory on both sides of this syntax migration.
// Only the converted suite sections are stored separately. Production
// additions, budget changes and new runs belong to the live plan checks.
func coverageRulePair(t *testing.T) (string, string) {
	t.Helper()
	old := snapshotWithRuns(t, coverageRulesSnapshot)
	converted := snapshotWithRuns(t, coverageRulesSnapshot)
	raw, err := os.ReadFile("testdata/coverage-rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var sections map[string]yaml.Node
	if err := yaml.Unmarshal(raw, &sections); err != nil {
		t.Fatal(err)
	}
	files, err := FormalSuiteFiles(converted)
	if err != nil || len(sections) != len(files) {
		t.Fatalf("coverage rule fixture inventory: %v", err)
	}
	for _, file := range files {
		name, err := filepath.Rel(filepath.Join(converted, "configs/suites"), file)
		if err != nil {
			t.Fatal(err)
		}
		section, ok := sections[filepath.ToSlash(name)]
		if !ok {
			t.Fatalf("missing converted suites for %s", name)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		suites := mappingValue(doc.Content[0], "suites")
		if suites == nil {
			t.Fatalf("missing suites in %s", file)
		}
		*suites = section
		data, err = yaml.Marshal(&doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return old, converted
}

// Compare the ordered batches, including any isolated or fresh-client sessions.
// Only the environment profile portion of an old session ID may change.
func checkSuiteMigration(t *testing.T, old, converted string, names topologyRenames) {
	t.Helper()
	files, err := FormalSuiteFiles(old)
	if err != nil || len(files) == 0 {
		t.Fatalf("snapshot inventory: %v", err)
	}
	current, err := FormalSuiteFiles(converted)
	if err != nil || len(current) != len(files) {
		t.Fatalf("suite files changed: %v", err)
	}
	for _, file := range files {
		rel, err := filepath.Rel(old, file)
		if err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(converted, rel)
		prev, err := ListFile(file)
		if err != nil {
			t.Fatal(err)
		}
		now, err := ListFile(target)
		if err != nil || len(now.Suites) != len(prev.Suites) {
			t.Fatalf("suite inventory changed in %s: %v", rel, err)
		}
		for suite := range prev.Suites {
			t.Run(rel+"/"+suite, func(t *testing.T) {
				load := func(path string) environment.Config {
					t.Helper()
					cfg, err := LoadSelectionEnvironmentFile(path, "", suite, filepath.Join("../..", FormalSuiteEnvironment(path)))
					if err != nil {
						t.Fatal(err)
					}
					return cfg
				}
				a, b := load(file), load(target)
				if a.EnvironmentSource.SHA256 != b.EnvironmentSource.SHA256 || a.Timeout != b.Timeout ||
					a.Jobs != b.Jobs || a.GroupJobs != b.GroupJobs || a.Seed != b.Seed ||
					a.KeepReport != b.KeepReport || a.RunType != b.RunType || a.OutputDir != b.OutputDir {
					t.Fatal("environment or run settings changed")
				}
				want, got := domainBatches(a), domainBatches(b)
				if len(got) != len(want) {
					t.Fatalf("got %d batches, want %d", len(got), len(want))
				}
				for i, batch := range want {
					profile := names.current(file, suite, batch.Profile)
					batch.ID = profile + strings.TrimPrefix(batch.ID, batch.Profile)
					batch.Profile = profile
					if !reflect.DeepEqual(batch, got[i]) {
						t.Errorf("batch %d (%s → %s) changed order, cases, exclusions, parameters or resources", i+1, batch.ID, got[i].ID)
					}
				}
			})
		}
	}
}
