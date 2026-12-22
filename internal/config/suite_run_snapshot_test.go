//go:build profilemigration

package config

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"dingofs-test/internal/environment"
)

// A set of distinct tasks cannot detect an extra mount, a repeated case, a
// different execution order or a fault that has moved into the daily run.
func TestSuiteLevelRunParity(t *testing.T) {
	checkRunMigration(t, snapshotWithRuns(t, suiteLevelsSnapshot), snapshotWithRuns(t, coverageRulesSnapshot), loadTopologyRenames(t))
}

func snapshotWithRuns(t *testing.T, snapshot string) string {
	t.Helper()
	old := suiteSnapshotRoot(t, snapshot)
	const repo = "../.."
	archive := filepath.Join(snapshotDir(t, "suites", snapshot), "runs")
	if err := os.CopyFS(filepath.Join(old, "configs/runs"), os.DirFS(archive)); err != nil {
		t.Fatal(err)
	}
	// Both historical modes now resolve against the same physical inventory.
	seqPath := filepath.Join(old, "configs/runs/16-tikv-regression.yaml")
	seq, err := os.ReadFile(seqPath)
	if err != nil {
		t.Fatal(err)
	}
	seq = bytes.ReplaceAll(seq, []byte("../environments/16-tikv-managed.yaml"), []byte("../environments/16-TiKV.yaml"))
	seq = bytes.ReplaceAll(seq, []byte("../environments/16-tikv.yaml"), []byte("../environments/16-TiKV.yaml"))
	if err := os.WriteFile(seqPath, seq, 0600); err != nil {
		t.Fatal(err)
	}
	envDir, err := filepath.Abs(filepath.Join(repo, "configs/environments"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(envDir, filepath.Join(old, "configs/environments")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(filepath.Dir(envDir), "deployments"), filepath.Join(old, "configs/deployments")); err != nil {
		t.Fatal(err)
	}
	return old
}

func checkRunMigration(t *testing.T, old, current string, renames topologyRenames) {
	t.Helper()
	const repo = "../.."
	envDir := filepath.Join(repo, "configs/environments")
	load := func(t *testing.T, root, file string) []environment.Config {
		t.Helper()
		path := filepath.Join(root, "configs/runs", file)
		if file == "16-tikv-regression.yaml" {
			seq, _, err := LoadRunSequence(path)
			if err != nil {
				t.Fatal(err)
			}
			var configs []environment.Config
			for _, s := range seq {
				c, err := LoadSelectionEnvironmentFile(s.Config, "", s.Suite, s.Environment)
				if err != nil {
					t.Fatal(err)
				}
				configs = append(configs, c)
			}
			return configs
		}
		env := filepath.Join(envDir, "40-dingofs-DingoStore.yaml")
		if file == "process-fault.yaml" {
			env = filepath.Join(repo, "configs/environments/dedicated/local-fault.yaml")
		}
		c, err := LoadRunFile(path, env)
		if err != nil {
			t.Fatal(err)
		}
		return []environment.Config{c}
	}
	files, err := filepath.Glob(filepath.Join(old, "configs/runs", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatal("missing run snapshot", err)
	}
	for _, path := range files {
		file := filepath.Base(path)
		t.Run(file, func(t *testing.T) {
			before, after := load(t, old, file), load(t, current, file)
			if len(before) != len(after) {
				t.Fatalf("selections changed from %d to %d", len(before), len(after))
			}
			for i, a := range before {
				b := after[i]
				if a.EnvironmentSource.SHA256 != b.EnvironmentSource.SHA256 || a.Timeout != b.Timeout ||
					a.Jobs != b.Jobs || a.GroupJobs != b.GroupJobs || a.Seed != b.Seed ||
					a.KeepReport != b.KeepReport || a.RunType != b.RunType || a.OutputDir != b.OutputDir {
					t.Errorf("selection %d changed environment or run settings", i+1)
				}
				want, got := domainBatches(a), domainBatches(b)
				if len(want) != len(got) {
					t.Fatalf("selection %d has %d batches, want %d", i+1, len(got), len(want))
				}
				for j := range want {
					src := a.GroupSources[a.Groups[j].ID]
					if renames != nil {
						// Earlier migrations renamed sources embedded in generated IDs.
						want[j].Profile = renames.current(src.Source.Path, src.Suite, want[j].Profile)
						want[j].ID, got[j].ID = "", ""
					} else {
						// Run batch IDs include a hash of the suite path, which differs in
						// the temporary copy. Compare the original session and source.
						dst := b.GroupSources[b.Groups[j].ID]
						if src.Group == "" || src.Suite != dst.Suite || filepath.Base(src.Source.Path) != filepath.Base(dst.Source.Path) {
							t.Errorf("selection %d batch %d changed suite source", i+1, j+1)
						}
						want[j].ID, got[j].ID = src.Group, dst.Group
					}
					if !reflect.DeepEqual(want[j], got[j]) {
						t.Errorf("selection %d batch %d changed tasks, order or resources (%s to %s)", i+1, j+1, want[j].Profile, got[j].Profile)
					}
				}
			}
		})
	}
}
