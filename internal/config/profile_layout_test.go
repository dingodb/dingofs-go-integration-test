package config

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// Validate the actual catalog and file headers, including suites with no clients.
func TestProfileLibrariesAndSuiteDescriptions(t *testing.T) {
	paths, err := FormalSuiteFiles("../..")
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	read := func(path string) []byte {
		t.Helper()
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		first, _, _ := bytes.Cut(body, []byte("\n"))
		desc, ok := bytes.CutPrefix(first, []byte("#"))
		if !ok || len(bytes.TrimSpace(desc)) == 0 {
			t.Errorf("%s: missing description", path)
		}
		return body
	}
	for _, file := range paths {
		var doc struct {
			Files    []string `yaml:"profile_files"`
			Matrix   string   `yaml:"environment_profiles_file"`
			Matrices []string `yaml:"environment_profiles_files"`
			Suites   map[string]struct {
				Matrix   string   `yaml:"environment_profiles_file"`
				Matrices []string `yaml:"environment_profiles_files"`
			} `yaml:"suites"`
		}
		if err := yaml.Unmarshal(read(file), &doc); err != nil {
			t.Fatal(err)
		}
		record := func(dir, ref string) {
			path := filepath.Join(filepath.Dir(file), ref)
			if filepath.Dir(path) != filepath.Join("../../configs/profiles", dir) {
				t.Errorf("%s: expected configs/profiles/%s for %s", file, dir, ref)
			}
			used[path] = true
		}
		for _, ref := range doc.Files {
			record("clients", ref)
		}
		for _, suite := range doc.Suites {
			for _, ref := range suite.Matrices {
				record("topologies", ref)
			}
			if suite.Matrix != "" {
				record("topologies", suite.Matrix)
			}
		}
		for _, ref := range doc.Matrices {
			record("topologies", ref)
		}
		if doc.Matrix != "" {
			record("topologies", doc.Matrix)
		}
	}
	for _, dir := range []string{"clients", "topologies"} {
		paths, err := filepath.Glob(filepath.Join("../../configs/profiles", dir, "*.yaml"))
		if err != nil || len(paths) == 0 {
			t.Fatalf("reading %s: %v", dir, err)
		}
		for _, path := range paths {
			read(path)
			if !used[path] {
				t.Errorf("no formal suite uses %s", path)
			}
		}
	}
}

// Keep this convention local to the public libraries. Personal and archived
// suites can still use the full set of names accepted by the v4 loader.
func TestPublicTopologyNames(t *testing.T) {
	files, err := filepath.Glob("../../configs/profiles/topologies/*.yaml")
	if err != nil || len(files) == 0 {
		t.Fatal("missing topology library", err)
	}
	clientName := regexp.MustCompile(`^(single|dual|triple)(\.[a-z0-9]+(-[a-z0-9]+)*){1,2}$`)
	cacheName := regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	// Existing control and isolated layouts keep their published IDs. Pin
	// their arity as well, so new client profiles still require a prefix.
	legacy := map[string]int{"single-client": 1, "dual-client": 2, "cross-client": 2, "subdir-scope": 2, "subdir-nested": 2, "quota-control": 1, "dirstat-control": 1, "warmup-control": 1, "trash-control": 1, "remote-reader": 1, "remote-writer-reader": 2, "local-disk-cache-cto": 1, "local-disk-cache-writeback": 1, "local-stage-remote-fill-false-cto": 1, "local-stage-remote-fill-true-cto": 1, "no-cache": 1, "remote-only-fill-false-cto": 1, "joint-fill": 1, "joint-lazy": 1, "three-clients": 3}
	count := map[string]int{"single": 1, "dual": 2, "triple": 3}
	seen := map[string]string{}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Profiles map[string]groupDocument `yaml:"environment_profiles"`
		}
		if err := yaml.Unmarshal(raw, &doc); err != nil || len(doc.Profiles) == 0 {
			t.Fatalf("%s: invalid topology library: %v", file, err)
		}
		for name, profile := range doc.Profiles {
			prefix, _, _ := strings.Cut(name, ".")
			if len(profile.Clients) == 0 && len(profile.Resources.Cache) > 0 {
				// Cache-only profiles describe the layout, not a client count.
				if !cacheName.MatchString(name) {
					t.Errorf("%s: unexpected cache layout name %q", file, name)
				}
			} else if n, ok := legacy[name]; ok {
				if len(profile.Clients) != n {
					t.Errorf("%s: %s requires %d clients", file, name, n)
				}
			} else if !clientName.MatchString(name) || count[prefix] != len(profile.Clients) {
				t.Errorf("%s: unexpected topology name %q for %d clients", file, name, len(profile.Clients))
			}
			if prior, ok := seen[name]; ok {
				t.Errorf("%s: %q already defined in %s", file, name, prior)
			}
			seen[name] = file
		}
	}
}

// A shared matrix can grow without changing the existing suites' coverage.
func TestSharedTopologySelectionBoundaries(t *testing.T) {
	sharedMatrix := map[string]string{
		"filesystem/file": "dual-client",
		"application/tools":           "dual-client",
		"consistency/close-to-open":   "dual-client",
		"recovery/client-crash":       "dual-client", "recovery/crash-diagnostics": "dual-client",
	}
	for _, s := range []struct {
		file, suite string
		profiles    []string
	}{
		{"application/tools", "tools", []string{"dual.no-cache.stage-off"}},
		{"consistency/close-to-open", "close-to-open", []string{"dual.no-cache.stage-on", "dual.local-read.stage-off", "dual.shared-remote.fill-on-write", "dual.local-writeback.default-suffix", "dual.layered-cache"}},
		// The two diagnostics require separate client sessions for each profile.
		{"recovery/crash-diagnostics", "diagnostics", []string{"dual.no-cache.stage-on", "dual.no-cache.stage-on", "dual.local-read.stage-off", "dual.local-read.stage-off", "dual.shared-remote.fill-on-write", "dual.shared-remote.fill-on-write", "dual.local-writeback.default-suffix", "dual.local-writeback.default-suffix"}},
		{"recovery/client-crash", "fault", []string{"dual.no-cache.stage-off", "dual.no-cache.stage-on", "dual.local-read.stage-off", "dual.shared-remote.fill-on-write", "dual.local-writeback.default-suffix"}},
		{"filesystem/file", "integration", []string{"dual.no-cache.stage-off", "triple.no-cache.stage-off", "single.no-cache.stage-off"}},
	} {
		cfg, err := loadFormalSuite("../../configs/suites/"+s.file+".yaml", s.suite)
		if err != nil {
			t.Fatal(err)
		}
		want := "../../profiles/topologies/" + sharedMatrix[s.file] + ".yaml"
		found := false
		for _, source := range cfg.ProfileSources {
			if source.Path == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s: expected shared matrix %s", s.file, want)
		}
		var profiles []string
		for _, g := range cfg.Groups {
			profiles = append(profiles, cfg.GroupSources[g.ID].EnvironmentProfile)
		}
		if !slices.Equal(profiles, s.profiles) {
			t.Errorf("%s/%s: got %v, want %v", s.file, s.suite, profiles, s.profiles)
		}
	}
}

type topologyRenames map[string]map[string]string

func loadTopologyRenames(t *testing.T) topologyRenames {
	t.Helper()
	raw, err := os.ReadFile("testdata/topology-renames.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var names topologyRenames
	if err := yaml.Unmarshal(raw, &names); err != nil {
		t.Fatal(err)
	}
	return names
}
