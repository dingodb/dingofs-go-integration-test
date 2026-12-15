package config

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const bindingResources = `  remote_cache:
    bindings:
      shared: actual-cache
    borrowed_groups:
      actual-cache:
        ownership: borrowed
        dingo_binary: /opt/dingo
        expected_members: ["127.0.0.1:50020"]
`

func refConfig() string {
	s := strings.Replace(valid, `cache_group: ""`, `cache_group_ref: shared`, 1)
	return strings.Replace(s, "  clients:\n", bindingResources+"  clients:\n", 1)
}

func TestProfileLogicalCacheGroupBinding(t *testing.T) {
	cfg, err := Load(strings.NewReader(refConfig()))
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Groups[0].Profiles["test:local-read-on"].CacheGroup; got != "actual-cache" {
		t.Fatal(got)
	}
	if cfg.CacheGroups["actual-cache"].Name != "actual-cache" {
		t.Fatal(cfg.CacheGroups)
	}
	for _, tc := range []struct{ name, from, to string }{
		{"both", "cache_group_ref: shared", "cache_group_ref: shared\n    cache_group: ''"},
		{"empty ref", "cache_group_ref: shared", "cache_group_ref: ''"},
		{"bad ref", "cache_group_ref: shared", "cache_group_ref: bad/name"},
		{"missing binding", "cache_group_ref: shared", "cache_group_ref: other"},
		{"empty target", "shared: actual-cache", "shared: ''"},
		{"bad binding name", "shared: actual-cache", "bad/name: actual-cache"},
		{"missing target", "shared: actual-cache", "shared: nonexistent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, e := Load(strings.NewReader(strings.Replace(refConfig(), tc.from, tc.to, 1))); e == nil {
				t.Fatal("accepted invalid binding")
			}
		})
	}
}

func TestUnusedProfileDoesNotRequireCacheResource(t *testing.T) {
	extra := `  unused:
    cache_store: disk
    enable_cache: false
    enable_stage: false
    cache_group_ref: absent
    vfs_data_writeback: false
`
	s := strings.Replace(valid, "groups:\n", extra+"groups:\n", 1)
	c, e := Load(strings.NewReader(s))
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := c.Groups[0].Profiles["unused"]; ok {
		t.Fatal("unresolved unused profile leaked to runtime")
	}
	bad := strings.Replace(s, "cache_group_ref: absent", "cache_group_ref: bad/name", 1)
	if _, e := Load(strings.NewReader(bad)); e == nil {
		t.Fatal("malformed unused profile accepted")
	}
	used := strings.Replace(s, `client1: {profile: "test:local-read-on"}`, `client1: {profile: unused}`, 1)
	if _, e := Load(strings.NewReader(used)); e == nil {
		t.Fatal("missing used binding accepted")
	}
}

func TestProfileBindingExternalEnvironmentReplacesInline(t *testing.T) {
	dir := t.TempDir()
	suite := writeEnvFile(t, dir, "suite.yaml", refConfig())
	external := `version: 1
environment:
  mode: managed
  driver: dingofs
  filesystem:
    mode: existing
    name: testfs
  dingo_binary: /opt/dingo
  mds:
  - 127.0.0.1:6700
  clients:
    settings:
      binary: /opt/dingofs/dingo-client
      work_root: /tmp/dingofs-test-work
    instances: {client1: {}, client2: {}, client3: {}}
`
	external = strings.Replace(external, "  clients:\n", strings.ReplaceAll(bindingResources, "actual-cache", "personal-cache")+"  clients:\n", 1)
	env := writeEnvFile(t, dir, "env.yaml", external)
	cfg, e := LoadSelectionEnvironmentFile(suite, "local", "", env)
	if e != nil {
		t.Fatal(e)
	}
	if cfg.Groups[0].Profiles["test:local-read-on"].CacheGroup != "personal-cache" {
		t.Fatal(cfg.Groups)
	}
	missing := writeEnvFile(t, dir, "missing.yaml", strings.Replace(external, "    bindings:\n      shared: personal-cache\n", "", 1))
	if _, e := LoadSelectionEnvironmentFile(suite, "local", "", missing); e == nil {
		t.Fatal("old environment binding leaked")
	}
}

func TestProfileBindingMixedModes(t *testing.T) {
	s := strings.Replace(refConfig(), "  local:\n", "  developer:\n    mode: attached\n    clients: {client1: {mount: /mnt/dev}}\n    cases: [fs.smoke]\n  local:\n    mode: managed\n", 1)
	s = strings.Replace(s, "instances: {client1: {}", "instances: {client1: {mount: /mnt/dev}", 1)
	cfg, e := Load(strings.NewReader(s))
	if e != nil {
		t.Fatal(e)
	}
	for _, g := range cfg.Groups {
		if g.Mode == "attached" && len(g.Profiles) != 0 {
			t.Fatal("Attached received profiles")
		}
		if g.Mode == "managed" && g.Profiles["test:local-read-on"].CacheGroup != "actual-cache" {
			t.Fatal("Managed binding lost")
		}
	}
	s = strings.Replace(s, "clients: {client1: {mount: /mnt/dev}}", "clients: {client1: {profile: test:local-read-on}}", 1)
	if _, e := Load(strings.NewReader(s)); e == nil {
		t.Fatal("Attached applied profile")
	}
}

func TestProfileBindingReferencedEnvironmentOwnsBindings(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"configs/suites", "configs/environments"} {
		if e := os.MkdirAll(filepath.Join(root, d), 0755); e != nil {
			t.Fatal(e)
		}
	}
	envStart := strings.Index(valid, "environment:\n")
	envEnd := strings.Index(valid, "profiles:\n")
	environmentBody := strings.Replace(valid[envStart:envEnd], "  clients:\n", bindingResources+"  clients:\n", 1)
	writeEnvFile(t, filepath.Join(root, "configs/environments"), "env.yaml", "version: 1\n"+environmentBody)
	suiteBody := "version: 3\nenvironment_file: ../environments/env.yaml\n" + strings.Replace(valid[envEnd:], `cache_group: ""`, "cache_group_ref: shared", 1)
	suite := writeEnvFile(t, filepath.Join(root, "configs/suites"), "suite.yaml", suiteBody)
	c, e := LoadFile(suite)
	if e != nil {
		t.Fatal(e)
	}
	if c.Groups[0].Profiles["test:local-read-on"].CacheGroup != "actual-cache" {
		t.Fatal(c.Groups)
	}
	writeEnvFile(t, filepath.Join(root, "configs/suites"), "suite.yaml", suiteBody+"cache_group_bindings: {shared: other}\n")
	if _, e := LoadFile(suite); e == nil {
		t.Fatal("inline binding shadowed referenced environment")
	}
}

func TestLocalOnlySuiteCanImportGeneralProfileLibrary(t *testing.T) {
	// The shared library includes remote presets, but this document uses only local IO.
	root := t.TempDir()
	for _, d := range []string{"profiles", "configs"} {
		if e := os.MkdirAll(filepath.Join(root, d), 0755); e != nil {
			t.Fatal(e)
		}
	}
	libs := []string{"local.yaml", "remote-shared.yaml"}
	hashes := make(map[string]string)
	for _, name := range libs {
		b, err := os.ReadFile(filepath.Join("../../configs/profiles/clients", name))
		if err != nil {
			t.Fatal(err)
		}
		writeEnvFile(t, filepath.Join(root, "profiles"), name, string(b))
		hashes["../profiles/"+name] = fmt.Sprintf("%x", sha256.Sum256(b))
	}
	begin := strings.Index(valid, "profiles:\n")
	end := strings.Index(valid, "groups:\n")
	s := valid[:begin] + "profile_files: [../profiles/local.yaml, ../profiles/remote-shared.yaml]\n" + strings.ReplaceAll(valid[end:], "test:local-read-on", "local-read-cache")
	p := writeEnvFile(t, filepath.Join(root, "configs"), "suite.yaml", s)
	c, e := LoadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	if len(c.Groups[0].Profiles) != 1 || len(c.CacheGroups) != 0 {
		t.Fatal("unused resources leaked", c)
	}
	for _, source := range c.ProfileSources {
		if want, ok := hashes[source.Path]; !ok || source.SHA256 != want {
			t.Fatalf("unexpected profile source %q or hash", source.Path)
		}
		delete(hashes, source.Path)
	}
	if len(hashes) != 0 {
		t.Fatalf("missing profile source evidence for %v", hashes)
	}
}

func TestProfileSelectionStillValidatesOtherGroups(t *testing.T) {
	extra := `  unused:
    cache_store: disk
    enable_cache: false
    enable_stage: false
    cache_group_ref: absent
    vfs_data_writeback: false
`
	s := strings.Replace(valid, "groups:\n", extra+"groups:\n", 1)
	s = strings.Replace(s, "run:\n", "  remote:\n    clients: {client1: {profile: unused}}\n    cases: [fs.smoke]\nrun:\n", 1)
	p := writeEnvFile(t, t.TempDir(), "suite.yaml", s)
	if _, e := LoadGroupFile(p, "local"); e == nil || !strings.Contains(e.Error(), "cache_group_bindings") {
		t.Fatalf("other group's missing resource hidden: %v", e)
	}
}
