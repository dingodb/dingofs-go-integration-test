//go:build profilemigration

package config

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"dingofs-test/internal/environment"
	"go.yaml.in/yaml/v3"
)

// Run for a layout-only migration. Keep this separate from normal tests so
// adding a case or changing a contract later does not require editing history.
func TestProfileSnapshotEquivalence(t *testing.T) {
	const root = "../.."
	const originalSnapshot = "2026-12-14-profile-layout"
	snapshot := os.Getenv("DINGOFS_PROFILE_SNAPSHOT")
	if snapshot == coverageRulesSnapshot {
		old, converted := coverageRulePair(t)
		checkSuiteMigration(t, old, converted, nil)
		return
	}
	if snapshot == topologySnapshot {
		checkTopologyMigration(t)
		return
	}
	if snapshot == suiteLevelsSnapshot {
		checkSuiteLevels(t)
		return
	}
	if snapshot == managedSnapshot {
		checkManagedDomainMigration(t)
		return
	}
	if snapshot == "" {
		snapshot = originalSnapshot
	}
	if !filepath.IsLocal(snapshot) || filepath.Base(snapshot) != snapshot || snapshot == "." {
		t.Fatal("expected a snapshot directory name")
	}
	before := t.TempDir()
	for _, dir := range []string{"configs/profiles", "configs/suites"} {
		// Archived suites resolve references relative to their original layout.
		dest := dir
		if snapshot == originalSnapshot && dir == "configs/profiles" {
			dest = "profiles"
		}
		src := snapshotDir(t, filepath.Base(dir), snapshot)
		if err := os.CopyFS(filepath.Join(before, dest), os.DirFS(src)); err != nil {
			t.Fatal(err)
		}
	}
	restoreSnapshotPlacement(t, before)
	// Translate the renamed environment profile in the temporary copy. The full
	// comparison below still checks the generated group IDs and all resources.
	if snapshot == originalSnapshot {
		path := filepath.Join(before, "profiles", "cross-client-configs.yaml")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		raw = bytes.Replace(raw, []byte("baseline: baseline\n"), []byte("baseline: pair-no-cache\n"), 1)
		raw = bytes.Replace(raw, []byte("\n  baseline:\n"), []byte("\n  pair-no-cache:\n"), 1)
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	// Both versions use the same physical inventory. Compare resolved structures,
	// including client overrides redacted from dry-run JSON, without printing secrets.
	list := func(base string) []string {
		paths, err := FormalSuiteFiles(base)
		if err != nil || len(paths) == 0 {
			t.Fatalf("list formal suites in %s: %v", base, err)
		}
		for i, path := range paths {
			paths[i], err = filepath.Rel(base, path)
			if err != nil {
				t.Fatal(err)
			}
		}
		return paths
	}
	names := func(file string) []string {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var d struct {
			Suites yaml.Node `yaml:"suites"`
		}
		if err := yaml.Unmarshal(data, &d); err != nil {
			t.Fatal(err)
		}
		var result []string
		for i := 0; i < len(d.Suites.Content); i += 2 {
			result = append(result, d.Suites.Content[i].Value)
		}
		if len(result) == 0 {
			t.Fatalf("empty suites in %s", file)
		}
		return result
	}
	files := list(before)
	current := root
	if snapshot == originalSnapshot {
		current = previousManagedRoot(t)
	}
	currentFiles := list(current)
	// These diagnostics were added after the layout migration. Keep checking
	// every archived suite and its execution order, including lifecycle/fault.
	if snapshot == originalSnapshot {
		currentFiles = slices.DeleteFunc(currentFiles, func(path string) bool {
			return filepath.ToSlash(path) == "configs/suites/managed/cache-path-validation.yaml"
		})
	}
	if !slices.Equal(files, currentFiles) {
		t.Fatal("formal suite file list changed")
	}
	for _, rel := range files {
		oldPath, newPath := filepath.Join(before, rel), filepath.Join(current, rel)
		oldNames := names(oldPath)
		currentNames := names(newPath)
		if snapshot == originalSnapshot && filepath.ToSlash(rel) == "configs/suites/managed/cache-client-lifecycle.yaml" {
			currentNames = slices.DeleteFunc(currentNames, func(id string) bool { return id == "node-read" || id == "writeback-recovery" })
		}
		if !slices.Equal(oldNames, currentNames) {
			t.Errorf("%s: suite names or order changed", rel)
			continue
		}
		env := filepath.Join(root, FormalSuiteEnvironment(rel))
		for _, suite := range oldNames {
			t.Run(rel+"/"+suite, func(t *testing.T) {
				load := func(path string) environment.Config {
					t.Helper()
					cfg, err := LoadSelectionEnvironmentFile(path, "", suite, env)
					if err != nil {
						t.Fatal(err)
					}
					// The input files moved. Keep the logical source (suite, profile, group).
					cfg.SuiteSource = environment.ProfileSource{}
					cfg.ProfileSources = nil
					for group, src := range cfg.GroupSources {
						src.Source = environment.ProfileSource{}
						cfg.GroupSources[group] = src
					}
					for _, exclusions := range cfg.ProfileExclusions {
						for _, ex := range exclusions {
							for i := range ex.Sources {
								ex.Sources[i].Source = environment.ProfileSource{}
							}
						}
					}
					return cfg
				}
				old, now := load(oldPath), load(newPath)
				// The shared storage layout replaces per-suite output paths.
				// Pin the new value while comparing every other resolved setting.
				old.OutputDir = "output/runs"
				isolated := filepath.ToSlash(rel) == "configs/suites/managed/16-tikv.yaml"
				alignHistoricalClientPresets(t, old, isolated)
				for i, g := range old.Groups {
					if i >= len(now.Groups) || !reflect.DeepEqual(g, now.Groups[i]) {
						t.Errorf("batch %d (%s) changed, check roles, parameters, case order and resources", i+1, g.ID)
					}
				}
				if !reflect.DeepEqual(old, now) {
					t.Error("effective configuration changed")
				}
			})
		}
	}
}
