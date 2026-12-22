package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDescribeIncludesExpandedStepsEvenForBlockedMount(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "steps-test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	o := Options{CaseName: "fs.smoke", Mount: t.TempDir(), OutputDir: t.TempDir(), HelperPath: "/missing/helper", Describe: true}
	p, _ := Plan(context.Background(), o)
	data, err := json.Marshal(p.Items)
	if err != nil {
		t.Fatal(err)
	}
	var items []struct {
		Parameters map[string]string
		Steps      []struct {
			ID, Actor, Operation string
			Generation           int
			Checks               []string
		}
	}
	if err := json.Unmarshal(data, &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || len(items[0].Steps) != 3 || items[0].Parameters["filename"] != "payload" {
		t.Fatalf("missing planned steps or inputs in %s", data)
	}
	read := items[0].Steps[1]
	if read.ID != "read-v1" || read.Actor != "client1" || read.Generation != 1 || read.Operation != "读回校验" || strings.Join(read.Checks, ",") != "length/v1,content/v1" {
		t.Fatalf("unexpected planned read %+v", read)
	}
}

// Exercise the probe path without using a shared inventory or installed tools.
func missingBinaryPlan(t *testing.T) Options {
	t.Helper()
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	root := t.TempDir()
	path := filepath.Join(root, "config.yaml")
	b, err := os.ReadFile("../config/testdata/legacy/local-managed.yaml")
	if err != nil {
		t.Fatal(err)
	}
	local := strings.NewReplacer("/opt/dingofs", filepath.Join(root, "missing"), "/var/tmp/dingofs-test-work", filepath.Join(root, "work")).Replace(string(b))
	if err = os.WriteFile(path, []byte(local), 0600); err != nil {
		t.Fatal(err)
	}
	return Options{ConfigPath: path, SuiteName: "smoke", HelperPath: filepath.Join(root, "missing", "helper")}
}

func TestPlanRejectsMissingBinaryWithoutCreatingWorkspace(t *testing.T) {
	o := missingBinaryPlan(t)
	plan, err := Plan(t.Context(), o)
	if _, statErr := os.Stat(filepath.Join(filepath.Dir(o.ConfigPath), "work")); !os.IsNotExist(statErr) {
		t.Fatal("plan created client workspace")
	}
	if err == nil || len(plan.Items) != 2 {
		t.Fatal(plan, err)
	}
	for _, item := range plan.Items {
		if item.Applicability != "BLOCKED" {
			t.Fatal(item)
		}
	}
}

func TestPlanDescribeAddsCaseMetadataOnlyWhenRequested(t *testing.T) {
	o := missingBinaryPlan(t)
	plain, _ := Plan(t.Context(), o)
	o.Describe = true
	described, _ := Plan(t.Context(), o)
	if len(described.Items) != 2 {
		t.Fatal("missing described cases")
	}
	if len(plain.Items) == 0 || plain.Items[0].Name != "" || plain.Items[0].Description != "" || len(plain.Items[0].Steps) != 0 || plain.Items[0].Parameters != nil {
		t.Fatalf("plain plan changed: %+v", plain.Items)
	}
	for _, item := range described.Items {
		if item.Name == "" || item.Description == "" || strings.Contains(item.Description, "\n") {
			t.Fatalf("description missing or multiline: %+v", item)
		}
	}
}

func TestConfigurationSelectsNamedExampleSuite(t *testing.T) {
	path := "../config/testdata/legacy/local-managed.yaml"
	cfg, err := configuration(Options{ConfigPath: path, SuiteName: "integration"})
	if err != nil || len(cfg.Groups) != 2 || len(cfg.Required) != 2 {
		t.Fatalf("suite selection: %d batches, %v", len(cfg.Groups), err)
	}
	if _, err := configuration(Options{ConfigPath: path, SuiteName: "missing"}); err == nil {
		t.Fatal("accepted unknown suite")
	}
}

func TestGroupSelectionFiltersStrictRequirements(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	b, err := os.ReadFile("../config/testdata/legacy/local-managed.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingofs-DingoStore.yaml", SuiteName: "smoke"})
	if err != nil || len(cfg.Required) != 1 || len(cfg.Required["smoke--local-read-off"]) != 2 {
		t.Fatalf("wrong selected manifest: %+v %v", cfg.Required, err)
	}
}

func TestDualGroupSelectionFiltersGroupsAndRequirements(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	path := "../../configs/suites/consistency/namespace.yaml"
	cfg, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingofs-DingoStore.yaml", GroupName: "integration--dual.no-cache.stage-on"})
	if err != nil || cfg.GroupName != "integration--dual.no-cache.stage-on" || cfg.SuiteName != "" || cfg.ConfigVersion != 4 || len(cfg.Groups) != 1 || len(cfg.Required) != 1 {
		t.Fatalf("group selection: %+v %v", cfg, err)
	}
	if _, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingofs-DingoStore.yaml", GroupName: "integration--dual.no-cache.stage-on", SuiteName: "cross-client-all"}); err == nil {
		t.Fatal("accepted group selection for version 2 suite")
	}
	if _, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingofs-DingoStore.yaml", SuiteName: "integration--dual.no-cache.stage-on"}); err == nil {
		t.Fatal("accepted removed singleton suite")
	}
	if _, err := configuration(Options{ConfigPath: path}); err == nil {
		t.Fatal("accepted suite file without suite name")
	}
}

func TestGroupSelectionUsesOwnCasesAndCoverage(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	path := "../../configs/suites/cache/read-path.yaml"
	cfg, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingofs-DingoStore.yaml", GroupName: "cache-read-path--single.local-read.stage-on"})
	if err != nil || cfg.GroupName != "cache-read-path--single.local-read.stage-on" || cfg.SuiteName != "" || cfg.ConfigVersion != 4 || len(cfg.Groups) != 1 || len(cfg.Required["cache-read-path--single.local-read.stage-on"]) != 3 {
		t.Fatalf("group selection: %+v %v", cfg, err)
	}
	for _, options := range []Options{
		{ConfigPath: path, GroupName: "cache-read-path--single.local-read.stage-on", SuiteName: "cache-mode-all"},
		{Mount: "/tmp/mount", GroupName: "cache-read-path--single.local-read.stage-on"},
	} {
		if _, err := configuration(options); err == nil {
			t.Fatalf("accepted conflicting selection: %+v", options)
		}
	}
}

func TestAttachedMountUsesClientRole(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	cfg, err := configuration(Options{Mount: "/tmp/dingofs-test-attached"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 1 || len(cfg.Groups[0].Clients) != 1 || cfg.Groups[0].Clients[0].Role != "client1" {
		t.Fatalf("attached client role = %+v, want client1", cfg.Groups)
	}
}

func TestSelectionScopeDistinguishesPartialSuite(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, tc := range []struct {
		options              Options
		wantScope, wantGroup string
	}{
		{Options{SuiteName: "append-visibility"}, "suite", ""},
		{Options{GroupName: "cache-mode-no-cache"}, "group", "cache-mode-no-cache"},
		{Options{SuiteName: "smoke", CaseName: "fs.smoke"}, "suite-case", ""},
		{Options{Mount: "/mnt/test"}, "mount", ""},
	} {
		scope, group := selectionScope(tc.options)
		if scope != tc.wantScope || group != tc.wantGroup {
			t.Fatalf("options=%+v: got %q/%q, want %q/%q", tc.options, scope, group, tc.wantScope, tc.wantGroup)
		}
	}
}

func TestPlanBlocksUnhealthyDeclaredCacheGroup(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	dir := t.TempDir()
	client := filepath.Join(dir, "client")
	clientScript := `#!/bin/sh
case "$1" in
  --version) echo main-test ;;
  --help) echo 'meta-url mountpoint' ;;
  --tmpl) printf '%s\n' '--cache_dir=' '--cache_group=' '--cache_store=' '--daemonize=' '--enable_cache=' '--enable_stage=' '--fill_group_cache=' '--log_dir=' '--vfs_data_writeback=' ;;
esac
`
	if err := os.WriteFile(client, []byte(clientScript), 0700); err != nil {
		t.Fatal(err)
	}
	dingo := filepath.Join(dir, "dingo")
	memberJSON := `{"error":{"code":0},"result":{"members":[{"member_id":"m1","group_name":"fixture-group","ip":"127.0.0.1","port":50020,"state":0,"weight":100}]}}`
	if err := os.WriteFile(dingo, []byte("#!/bin/sh\nprintf '%s\\n' '"+memberJSON+"'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(dir, "config.yaml")
	content := fmt.Sprintf(`version: 3
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: /opt/dingo
  mds: ["127.0.0.1:6700"]
  clients:
    settings: {binary: %s, work_root: %s}
    instances: {client1: {}, client2: {}}
  remote_cache:
    borrowed_groups:
      fixture-group:
        ownership: borrowed
        dingo_binary: %s
        expected_members: ["127.0.0.1:50020"]
profiles:
  remote:
    cache_store: none
    enable_cache: false
    enable_stage: true
    cache_group: fixture-group
    fill_group_cache: true
    vfs_data_writeback: false
groups:
  remote:
    clients:
      client1: {profile: remote}
    cases: [cache.remote_read]
run:
  output: %s
`, client, filepath.Join(dir, "work"), dingo, filepath.Join(dir, "output"))
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := Plan(context.Background(), Options{ConfigPath: configPath, GroupName: "remote", HelperPath: "/bin/true"})
	if err == nil || len(p.Items) != 1 || p.Items[0].Applicability != "BLOCKED" || len(p.CacheGroups) != 1 || p.CacheGroups[0].Status != "BLOCKED" {
		t.Fatalf("unhealthy cache group accepted: %+v %v", p, err)
	}
	writerReader := strings.Replace(content, "      client1: {profile: remote}", "      client1: {profile: remote, dummy_server_port: 11021}\n      client2: {profile: remote, dummy_server_port: 11022}", 1)
	writerReader = strings.Replace(writerReader, "cases: [cache.remote_read]", "cases: [data.overwrite_visibility]", 1)
	if err := os.WriteFile(configPath, []byte(writerReader), 0600); err != nil {
		t.Fatal(err)
	}
	p, err = Plan(context.Background(), Options{ConfigPath: configPath, GroupName: "remote", HelperPath: "/bin/true"})
	if err == nil || len(p.Items) != 1 || p.Items[0].Applicability != "BLOCKED" || len(p.CacheGroups) != 1 || p.CacheGroups[0].Status != "BLOCKED" {
		t.Fatalf("writer-reader scenario bypassed borrowed cache preflight: %+v %v", p, err)
	}
}

func TestDistinctAttachedClientsMustShareFilesystemButNotMount(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	writer := executor.Identity{MountID: 10, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:10", HostID: "same-boot"}
	reader := executor.Identity{MountID: 11, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:11", HostID: "same-boot"}
	if err := validateAttachedPair(writer, reader); err != nil {
		t.Fatalf("two separate mounts rejected: %v", err)
	}
	for _, invalid := range []executor.Identity{
		writer,
		{MountID: 12, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:10", HostID: "same-boot"},
		{MountID: 12, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:other", Device: "0:12", HostID: "same-boot"},
		{MountID: 12, Root: "/subdir", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:12", HostID: "same-boot"},
		{MountID: 12, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:12"},
	} {
		if err := validateAttachedPair(writer, invalid); err == nil {
			t.Fatalf("accepted mismatched pair: %+v", invalid)
		}
	}
}

func TestPreparedManagedPairRequiresDistinctSameFilesystemMounts(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	writer := executor.Identity{MountID: 10, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:10", HostID: "same-host"}
	reader := executor.Identity{MountID: 11, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:11", HostID: "same-host"}
	resources := []environment.Resource{
		{Role: "client1", Path: "/tmp/writer/mount", MountID: 10, HostID: "same-host", Identity: writer, Owned: true},
		{Role: "client2", Path: "/tmp/reader/mount", MountID: 11, HostID: "same-host", Identity: reader, Owned: true},
	}
	if err := validatePreparedManagedPair(resources); err != nil {
		t.Fatalf("valid managed pair rejected: %v", err)
	}
	for _, invalid := range []executor.Identity{
		writer,
		{MountID: 11, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:other", Device: "0:11", HostID: "same-host"},
		{MountID: 11, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:11"},
	} {
		resources[1].Identity = invalid
		if err := validatePreparedManagedPair(resources); err == nil {
			t.Fatalf("accepted invalid managed pair: %+v", invalid)
		}
	}
}

func TestCrossHostPairDoesNotCompareLocalMountNumbers(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	writer := executor.Identity{MountID: 10, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:10", HostID: "writer-boot"}
	reader := writer
	reader.HostID = "reader-boot"
	if err := validateAttachedPairHosts(writer, reader); err != nil {
		t.Fatalf("matching filesystem on different hosts rejected: %v", err)
	}
	reader.Source = "DingoFS:other"
	if err := validateAttachedPairHosts(writer, reader); err == nil {
		t.Fatal("accepted different filesystems")
	}
}

func TestDifferentSSHAliasesCannotBypassSameHostMountCheck(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	writer := executor.Identity{MountID: 10, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:10", HostID: "same-boot"}
	reader := writer
	if err := validateAttachedPairHosts(writer, reader); err == nil {
		t.Fatal("two aliases for one mount were accepted as different hosts")
	}
}

func TestPreparedAttachedIdentityMustMatchInitialProbe(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	writer := executor.Identity{MountID: 10, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:10", HostID: "writer-boot"}
	reader := executor.Identity{MountID: 11, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:11", HostID: "reader-boot"}
	g := environment.GroupSpec{Mode: "attached", Clients: []environment.ClientSpec{{Role: "client1"}, {Role: "client2"}}}
	probed := map[string]executor.Identity{"client1": writer, "client2": reader}
	resources := []environment.Resource{{Role: "client1", HostID: writer.HostID, MountID: writer.MountID, Identity: writer}, {Role: "client2", HostID: reader.HostID, MountID: reader.MountID, Identity: reader}}
	if err := validatePreparedAttached(g, probed, resources); err != nil {
		t.Fatal(err)
	}
	for _, changed := range []executor.Identity{
		{MountID: 12, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:12", HostID: "reader-boot"},
		{MountID: 11, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: "0:11", HostID: "writer-boot"},
		{MountID: 11, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:other", Device: "0:11", HostID: "reader-boot"},
	} {
		resources[1].Identity = changed
		if err := validatePreparedAttached(g, probed, resources); err == nil {
			t.Fatalf("accepted changed prepared identity: %+v", changed)
		}
	}
}

func TestExpectedMountRejectsWrongClusterAndRoot(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := environment.GroupSpec{ExpectedMountSource: "DingoFS:expected", ExpectedMountRoot: "/"}
	id := executor.Identity{FSType: "fuse.dingofs", Source: "DingoFS:expected", Root: "/"}
	if err := g.ValidateAttachedMount(id); err != nil {
		t.Fatal(err)
	}
	for _, wrong := range []executor.Identity{
		{FSType: "fuse.dingofs", Source: "DingoFS:other", Root: "/"},
		{FSType: "fuse.dingofs", Source: "DingoFS:expected", Root: "/other"},
		{FSType: "fuse.other", Source: "DingoFS:expected", Root: "/"},
	} {
		if err := g.ValidateAttachedMount(wrong); err == nil {
			t.Fatalf("accepted wrong mount: %+v", wrong)
		}
	}
}

func TestTimeoutPrecedence(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	if got := effectiveTimeout(0, 60*time.Second); got != 60*time.Second {
		t.Fatal(got)
	}
	if got := effectiveTimeout(90*time.Second, 60*time.Second); got != 90*time.Second {
		t.Fatal(got)
	}
	if got := effectiveTimeout(0, 0); got != 30*time.Second {
		t.Fatal(got)
	}
}

func TestInlineEnvironmentDoesNotEmitEmptyExternalSource(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, err := Run(context.Background(), Options{ConfigPath: "../config/testdata/legacy/local-managed.yaml", SuiteName: "smoke", HelperPath: "/missing/helper"})
	if err == nil {
		t.Fatal("expected helper startup error")
	}
	if r.EnvironmentSource != nil {
		t.Fatalf("inline environment has an empty external source: %+v", r.EnvironmentSource)
	}
	if r.SuiteSource == nil || r.SuiteSource.Path == "" || len(r.SuiteSource.SHA256) != 64 {
		t.Fatalf("run configuration evidence missing: %+v", r.SuiteSource)
	}
}

func TestCrossClientSuiteCaseSelection(t *testing.T) {
	opts := Options{ConfigPath: "../../configs/suites/consistency/namespace.yaml", EnvironmentPath: "../../configs/environments/40-dingofs-DingoStore.yaml", SuiteName: "integration"}
	for _, test := range []struct {
		id       string
		sessions int
	}{
		{"meta.negative_dentry_rename_publish", 4}, {"data.remount_persistence", 1}, {"fs.smoke", 0},
	} {
		opts.CaseName = test.id
		cfg, err := configuration(opts)
		if test.sessions == 0 {
			if err == nil {
				t.Fatalf("accepted absent case %s", test.id)
			}
			continue
		}
		if err != nil || len(cfg.Groups) != test.sessions || len(cfg.Required) != test.sessions || len(cfg.GroupCandidates) != test.sessions || len(cfg.GroupSources) != test.sessions {
			t.Fatalf("%s: groups=%d err=%v", test.id, len(cfg.Groups), err)
		}
		for _, g := range cfg.Groups {
			if len(g.Cases) != 1 || g.Cases[0] != test.id || len(cfg.Required[g.ID]) != 1 || cfg.Required[g.ID][0] != test.id || cfg.GroupSources[g.ID].EnvironmentProfile == "" {
				t.Fatalf("unexpected selection %s %v", g.ID, g.Cases)
			}
			for _, candidate := range cfg.GroupCandidates[g.ID] {
				if len(candidate.Cases) != 1 || candidate.Cases[0] != test.id {
					t.Fatal(candidate.ID, candidate.Cases)
				}
			}
		}
	}
}
