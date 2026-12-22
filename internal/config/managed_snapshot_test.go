//go:build profilemigration

package config

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"dingofs-test/internal/environment"
)

const managedSnapshot = "2026-12-14-managed-domains"

const suiteLevelsSnapshot = "2026-12-14-suite-levels"

func previousManagedRoot(t *testing.T) string {
	t.Helper()
	return suiteSnapshotRoot(t, managedSnapshot)
}

// Historical Suite and Profile inputs must come from the same revision.
// Only the profilemigration build tag requires local Git history.
func snapshotDir(t *testing.T, kind, snapshot string) string {
	t.Helper()
	const revision = "d137b07c9a26a4fbf9b2949ffee9984ae53f6d1d"
	tree := revision + ":configs/" + kind + "/.archive/" + snapshot
	raw, err := exec.Command("git", "-C", "../..", "archive", "--format=zip", tree).Output()
	if err != nil {
		t.Fatalf("read %s from local Git history (requires commit d137b07c): %v", tree, err)
	}
	files, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, files); err != nil {
		t.Fatal(err)
	}
	return dir
}

func suiteSnapshotRoot(t *testing.T, snapshot string) string {
	t.Helper()
	root := t.TempDir()
	archived := snapshotDir(t, "suites", snapshot)
	for _, dir := range []string{"configs/profiles", "configs/suites/managed", "configs/suites/attached"} {
		src := filepath.Join(archived, filepath.Base(dir))
		if dir == "configs/profiles" {
			src = snapshotDir(t, "profiles", snapshot)
		}
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS(src)); err != nil {
			t.Fatal(err)
		}
	}
	restoreSnapshotPlacement(t, root)
	return root
}

// These historical suites acquired their placement from the retired
// same-host and 16-managed files. Translate only the private test copies.
func restoreSnapshotPlacement(t *testing.T, root string) {
	t.Helper()
	// The shared 16 inventory now uses the dedicated MinIO filesystem.
	for _, rel := range []string{"profiles/16-tikv-attached-configs.yaml", "configs/suites/attached/16-tikv.yaml"} {
		path := filepath.Join(root, rel)
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		data = bytes.ReplaceAll(data, []byte("source: DingoFS:dingofs-main-auto"), []byte("source: DingoFS:"+minio16FS))
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"16-tikv.yaml", "filesystem-features.yaml", "filesystem-management.yaml"} {
		path := filepath.Join(root, "configs/suites/managed", name)
		raw, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "client_placement:") {
			if err := os.WriteFile(path, append(raw, []byte("\nclient_placement: same-host\n")...), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// The old suite name is retained unless the same domain already used it.
func domainTargets(file, suite string) []string {
	renamed := map[string]string{
		"16-tikv":                   "16-tikv",
		"cache-capacity-topology":   "cache-capacity",
		"cache-client-lifecycle":    "cache-integration",
		"cache-member-lifecycle":    "cache-member",
		"cache-path-validation":     "client-cache",
		"crash-boundaries":          "recovery",
		"cross-client-consistency":  "consistency",
		"file-tools":                "filesystem",
		"filesystem-features":       "filesystem-management",
		"inode-metadata-io":         "filesystem",
		"single-client-cache-modes": "client-cache",
		"strict-close-to-open":      "consistency",
	}
	switch file + "/" + suite {
	case "cache-consistency/smoke":
		return []string{"consistency/cache-smoke"}
	case "cache-consistency/integration":
		return []string{"consistency/cache-consistency", "recovery/writeback"}
	case "cache-observation-regression/integration":
		return []string{"recovery/writeback-limited", "cache-integration/remote-metadata"}
	case "cache-isolation/integration":
		return []string{"consistency/metadata-cache"}
	case "cache-isolation/remote":
		return []string{"consistency/metadata-remote"}
	case "cache-isolation/writeback":
		return []string{"consistency/metadata-writeback"}
	case "cache-path-validation/metadata-single":
		return []string{"consistency/metadata-single"}
	case "file-tools/integration":
		return []string{"filesystem/tools"}
	case "multi-reader-visibility/integration":
		return []string{"consistency/multi-reader"}
	case "strict-close-to-open/integration":
		return []string{"consistency/close-to-open"}
	}
	return []string{renamed[file] + "/" + suite}
}

func TestManagedDomainMigration(t *testing.T) { checkManagedDomainMigration(t) }

func checkManagedDomainMigration(t *testing.T) {
	inventory := func(root string) map[string]string {
		files, err := filepath.Glob(filepath.Join(root, "configs/suites/managed/*.yaml"))
		if err != nil || len(files) == 0 {
			t.Fatalf("inventory: %v", err)
		}
		result := map[string]string{}
		for _, path := range files {
			l, err := ListFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for name := range l.Suites {
				result[strings.TrimSuffix(filepath.Base(path), ".yaml")+"/"+name] = path
			}
		}
		return result
	}
	load := func(path, selection string) environment.Config {
		t.Helper()
		_, suite, _ := strings.Cut(selection, "/")
		env := filepath.Join("../..", FormalSuiteEnvironment(path))
		cfg, err := LoadSelectionEnvironmentFile(path, "", suite, env)
		if err != nil {
			t.Fatalf("%s: %v", selection, err)
		}
		return cfg
	}
	current := inventory(suiteSnapshotRoot(t, suiteLevelsSnapshot))
	for key, path := range inventory(previousManagedRoot(t)) {
		file, suite, _ := strings.Cut(key, "/")
		old := load(path, key)
		var got []domainBatch
		for _, selection := range domainTargets(file, suite) {
			if current[selection] == "" {
				t.Fatalf("%s: missing or reused target %s", key, selection)
			}
			cfg := load(current[selection], selection)
			delete(current, selection)
			if cfg.Timeout != old.Timeout || cfg.Jobs != old.Jobs || cfg.GroupJobs != old.GroupJobs || cfg.RunType != old.RunType || cfg.Seed != old.Seed || cfg.KeepReport != old.KeepReport || cfg.OutputDir != old.OutputDir {
				t.Errorf("%s → %s changed run settings", key, selection)
			}
			got = append(got, domainBatches(cfg)...)
		}
		want := domainBatches(old)
		if len(want) != len(got) {
			t.Errorf("%s: %d groups, want %d", key, len(got), len(want))
			continue
		}
		for i, b := range want {
			if !reflect.DeepEqual(b, got[i]) {
				t.Errorf("%s batch %d (%s → %s) changed order, resources, client parameters or coverage", key, i+1, b.ID, got[i].ID)
			}
		}
	}
	if len(current) > 0 {
		t.Errorf("unmapped suites: %v", current)
	}
}

type domainBatch struct {
	environment.GroupSpec
	Profile  string
	Required []string
	Excluded []environment.ProfileExclusion
}

func domainBatches(cfg environment.Config) []domainBatch {
	var out []domainBatch
	for _, g := range cfg.Groups {
		id := g.ID
		g.ID = strings.TrimPrefix(id, cfg.SuiteName+"--")
		// Profiles used only by sibling groups have no effect on this batch.
		bound := map[string]environment.ProfileSpec{}
		for _, c := range g.Clients {
			if c.Profile != "" {
				bound[c.Profile] = g.Profiles[c.Profile]
			}
		}
		g.Profiles = bound
		excluded := cfg.ProfileExclusions[id]
		for i := range excluded {
			excluded[i].Sources = nil
		}
		out = append(out, domainBatch{g, cfg.GroupSources[id].EnvironmentProfile, cfg.Required[id], excluded})
	}
	return out
}
