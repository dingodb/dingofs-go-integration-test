//go:build profilemigration

package config

import (
	"path/filepath"
	"reflect"
	"testing"

	"dingofs-test/internal/environment"
)

// The same task could be selected by both a subset suite and its parent.
// Compare distinct tasks with all bound resources, ignoring only their entry
// names and grouping. Compare the canonical run manifests separately.
func TestSuiteLevelMigration(t *testing.T) { checkSuiteLevels(t) }

func checkSuiteLevels(t *testing.T) {
	type key struct{ file, profile, id string }
	collect := func(root string) map[key][]domainBatch {
		files, err := FormalSuiteFiles(root)
		if err != nil || len(files) == 0 {
			t.Fatalf("inventory: %v", err)
		}
		out := map[key][]domainBatch{}
		for _, file := range files {
			name, err := filepath.Rel(root, file)
			if err != nil {
				t.Fatal(err)
			}
			catalog, err := ListFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for suite := range catalog.Suites {
				cfg, err := LoadSelectionEnvironmentFile(file, "", suite, filepath.Join("../..", FormalSuiteEnvironment(file)))
				if err != nil {
					t.Fatalf("%s/%s: %v", name, suite, err)
				}
				for _, b := range domainBatches(cfg) {
					if b.Profile == "layered" {
						b.Profile = "local-remote-cache"
					}
					// The old standalone member-lifecycle selection has no client
					// inventory. Its merged successor inherits unused client defaults
					// from sibling groups. Keep all cache resources and bindings.
					if b.Profile == "cache-members" && len(b.Clients) == 0 && b.FilesystemLifecycle == nil {
						b.Filesystem, b.ClientBinary, b.WorkRoot = "", "", ""
						b.Lifecycle = environment.LifecycleSpec{}
					}
					ids := b.Cases
					b.ID, b.Cases, b.Required, b.Excluded = "", nil, nil, nil
					for _, id := range ids {
						k := key{name, b.Profile, id}
						out[k] = append(out[k], b)
					}
				}
			}
		}
		return out
	}
	old := collect(suiteSnapshotRoot(t, suiteLevelsSnapshot))
	current := collect(suiteSnapshotRoot(t, topologySnapshot))
	check := func(a, b map[key][]domainBatch, direction string) {
		for k, batches := range a {
			for _, batch := range batches {
				found := false
				for _, candidate := range b[k] {
					if reflect.DeepEqual(batch, candidate) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("%s task or resource configuration: %v", direction, k)
				}
			}
		}
	}
	check(old, current, "missing")
	check(current, old, "unexpected")
	t.Logf("%d distinct source/profile/case combinations", len(current))
}
