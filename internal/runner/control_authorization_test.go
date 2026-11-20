package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func controlOptions(t *testing.T, legacy bool, selected string) Options {
	t.Helper()
	root := t.TempDir()
	suite := filepath.Join(root, "suite.yaml")
	env := filepath.Join(root, "env.yaml")
	if err := os.WriteFile(suite, []byte(`version: 3
profiles:
  base: {cache_store: none, cache_group: '', enable_cache: false, enable_stage: false, vfs_data_writeback: false}
groups:
  ordinary:
    clients: {client1: {profile: base}}
    cases: [fs.smoke]
  admin:
    clients: {client1: {profile: base}}
    cases: [dirstat.basic_delta_matrix]
suites:
  all: {groups: [ordinary, admin]}
`), 0600); err != nil {
		t.Fatal(err)
	}
	text := `environment:
  id: control-test
  mode: managed
  driver: dingofs
  filesystem:
    mode: existing
    name: testfs
  mds:
  - 127.0.0.1:1234
  dingo_binary: /missing/control
  clients:
    instances:
      client1:
        dummy_server_port: 11135
    settings:
      binary: /missing/client
      work_root: /tmp/control-test
`
	tool := filepath.Join(root, "control")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	text = strings.ReplaceAll(text, "/missing/control", tool)
	if legacy {
		text = strings.Replace(text, "  mds:", "  mutable_test_filesystem: true\n  mds:", 1)
	}
	if err := os.WriteFile(env, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	return Options{ConfigPath: suite, EnvironmentPath: env, GroupName: selected}
}

func TestControlRequiresPerRunPermissionEvenWithLegacyYAML(t *testing.T) {
	_, err := configuration(controlOptions(t, true, "admin"))
	if err == nil || !strings.Contains(err.Error(), "--allow-filesystem-control") {
		t.Fatalf("expected explicit authorization error, got %v", err)
	}
}
func TestOrdinaryGroupDoesNotReceiveDingoBinary(t *testing.T) {
	cfg, err := configuration(controlOptions(t, true, "ordinary"))
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range cfg.Groups {
		if g.DingoBinary != "" || g.MutableTestFilesystem {
			t.Fatal("ordinary group received filesystem control")
		}
	}
}

func TestControlAuthorizationUpdatesAllCandidatesAndPreservesOrdinaryGroups(t *testing.T) {
	o := controlOptions(t, false, "admin")
	o.GroupName = ""
	o.SuiteName = "all"
	o.AllowFilesystemControl = true
	cfg, err := configuration(o)
	if err != nil {
		t.Fatal(err)
	}
	check := func(id, tool string, allowed bool) {
		t.Helper()
		if id == "admin" && (!allowed || tool == "") {
			t.Fatal("admin authorization missing")
		}
		if id == "ordinary" && (allowed || tool != "") {
			t.Fatal("ordinary group received control")
		}
	}
	for _, g := range cfg.Groups {
		check(g.ID, g.DingoBinary, g.MutableTestFilesystem)
	}
	for _, list := range cfg.GroupCandidates {
		for _, g := range list {
			check(g.ID, g.DingoBinary, g.MutableTestFilesystem)
		}
	}
}

func TestControlChecksToolBeforeResourcePreparation(t *testing.T) {
	o := controlOptions(t, false, "admin")
	o.AllowFilesystemControl = true
	data, err := os.ReadFile(o.EnvironmentPath)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(data), filepath.Join(filepath.Dir(o.EnvironmentPath), "control"), "/missing/control")
	if err := os.WriteFile(o.EnvironmentPath, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := configuration(o); err == nil || !strings.Contains(err.Error(), "dingo_binary") {
		t.Fatalf("expected tool preflight error, got %v", err)
	}
}

func TestUnsupportedNativeAdminFailsBeforePreparation(t *testing.T) {
	for _, id := range []string{"quota.fs_capacity_boundary", "warmup.directory_filelist_matrix", "trash.delete_restore_integrity"} {
		t.Run(id, func(t *testing.T) {
			o := controlOptions(t, false, "admin")
			o.AllowFilesystemControl = true
			b, err := os.ReadFile(o.ConfigPath)
			if err != nil {
				t.Fatal(err)
			}
			b = []byte(strings.ReplaceAll(string(b), "dirstat.basic_delta_matrix", id))
			if err = os.WriteFile(o.ConfigPath, b, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err = configuration(o); err == nil || !strings.Contains(err.Error(), "dingo") {
				t.Fatalf("expected native capability error, got %v", err)
			}
		})
	}
}
