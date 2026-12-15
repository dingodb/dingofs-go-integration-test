package config

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"dingofs-test/internal/environment"
	"go.yaml.in/yaml/v3"
)

// Align only the client preset names in historical inputs. Environment profile
// names, group IDs and all effective parameters must still match exactly.
func alignHistoricalClientPresets(t *testing.T, cfg environment.Config, isolated bool) {
	t.Helper()
	renamed := map[string]string{
		"joint-fill":                      "remote-fill-on-write",
		"remote-only":                     "remote-fill-on-write",
		"metadata-reader-writer":          "remote-fill-on-write",
		"joint:remote":                    "remote-fill-on-write",
		"joint-lazy":                      "remote-fill-on-read",
		"joint-writeback":                 "remote-writeback",
		"cache-mode-no-cache":             "no-cache",
		"cache-mode-no-cache-stage-off":   "no-cache-stage-off",
		"cache-mode-local-disk-cache-cto": "local-read-cache",
		"cache-mode-local-disk-cache-on-stage-off-cto":         "local-read-cache-stage-off",
		"cache-mode-local-disk-cache-writeback":                "local-writeback",
		"cache-mode-local-disk-cache-writeback-default-suffix": "local-writeback-default-suffix",
		"limited-writer":                                      "local-writeback-rate-limited",
		"queued-writer":                                       "local-writeback-backlog",
		"cache-mode-layered-local-remote-cto":                 "local-and-remote-cache",
		"cache-mode-remote-only-fill-true-cto":                "shared-remote-fill-on-write",
		"cache-mode-remote-only-fill-false-cto":               "shared-remote-fill-on-read",
		"cache-mode-remote-only-fill-true-writeback":          "shared-remote-writeback-fill-on",
		"cache-mode-remote-only-fill-false-writeback":         "shared-remote-writeback-fill-off",
		"cache-mode-local-stage-remote-fill-true-cto":         "local-stage-shared-remote-fill-on-write",
		"cache-mode-local-stage-remote-fill-false-cto":        "local-stage-shared-remote-fill-on-read",
		"cache-mode-local-stage-remote-fill-true-writeback":   "local-stage-shared-remote-writeback-fill-on",
		"cache-mode-local-stage-remote-fill-false-writeback":  "local-stage-shared-remote-writeback-fill-off",
		"metadata-cache-vfs-dentry-ttl-zero":                  "vfs-dentry-off",
		"metadata-cache-vfs-inode-attr-ttl-zero":              "vfs-inode-attr-off",
		"metadata-cache-fuse-attr-entry-ttl-zero-readdir-off": "fuse-metadata-off",
		"wb-baseline":              "local-writeback-default-suffix",
		"wb-fuse":                  "local-writeback-fuse-off",
		"wb-vfs":                   "local-writeback-vfs-off",
		"wb-both":                  "local-writeback-fuse-vfs-off",
		"split-wb-attr":            "local-writeback-fuse-attr-off",
		"split-wb-entry":           "local-writeback-fuse-entry-off",
		"split-wb-readdir":         "local-writeback-fuse-readdir-off",
		"remote-baseline":          "shared-remote-fill-on-write",
		"remote-fuse":              "shared-remote-fuse-off",
		"remote-vfs":               "shared-remote-vfs-off",
		"remote-both":              "shared-remote-fuse-vfs-off",
		"split-remote-fuse-inode":  "shared-remote-fuse-inode-off",
		"split-remote-fuse-dentry": "shared-remote-fuse-dentry-off",
	}
	// These three names used to exist in both the isolated and shared libraries.
	if isolated {
		renamed["cache-mode-remote-only-fill-false-cto"] = "remote-fill-on-read"
		renamed["cache-mode-local-stage-remote-fill-true-cto"] = "local-stage-remote-fill-on-write"
		renamed["cache-mode-local-stage-remote-fill-false-cto"] = "local-stage-remote-fill-on-read"
	}
	align := func(g environment.GroupSpec) {
		t.Helper()
		for i, c := range g.Clients {
			if name, ok := renamed[c.Profile]; ok {
				g.Clients[i].Profile = name
			}
		}
		for old, name := range renamed {
			preset, ok := g.Profiles[old]
			if !ok {
				continue
			}
			if other, exists := g.Profiles[name]; exists && !reflect.DeepEqual(preset, other) {
				t.Fatalf("cannot merge distinct client parameters for %s and %s", old, name)
			}
			g.Profiles[name] = preset
			delete(g.Profiles, old)
		}
	}
	// Rejections include the client preset in the diagnostic, alongside the
	// required cache path. Preserve the rest of the explanation verbatim.
	for _, exclusions := range cfg.ProfileExclusions {
		for i := range exclusions {
			for old, name := range renamed {
				exclusions[i].Reason = strings.ReplaceAll(exclusions[i].Reason, `profile "`+old+`"`, `profile "`+name+`"`)
			}
		}
	}
	for _, group := range cfg.Groups {
		align(group)
	}
	for _, candidates := range cfg.GroupCandidates {
		for _, group := range candidates {
			align(group)
		}
	}
}

// The CI wrapper copies its suite to a standalone directory without imports.
func TestCIUsesIsolatedCachePresets(t *testing.T) {
	read := func(path string) map[string]profileDocument {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var doc profileFileDocument
		if err := yaml.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		return doc.Profiles
	}
	library := read("../../configs/profiles/clients/remote-isolated.yaml")
	ci := read("../../configs/ci/client-cache-integration.yaml")
	for _, name := range []string{"remote-fill-on-write", "remote-fill-on-read", "remote-writeback"} {
		preset, ok := library[name]
		if !ok || !reflect.DeepEqual(ci[name], preset) {
			t.Errorf("CI preset %q must match the isolated cache library", name)
		}
	}
}
