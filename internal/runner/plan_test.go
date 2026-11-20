package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPlanRejectsMissingBinaryWithoutCreatingWorkspace(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "config.yaml")
	b, err := os.ReadFile("../../examples/local-managed.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := Plan(context.Background(), Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingostore.yaml", GroupName: "local-read-off", HelperPath: "/missing/helper"})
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
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "config.yaml")
	b, err := os.ReadFile("../../examples/local-managed.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	plain, _ := Plan(context.Background(), Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingostore.yaml", GroupName: "local-read-off", HelperPath: "/missing/helper"})
	described, _ := Plan(context.Background(), Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingostore.yaml", GroupName: "local-read-off", HelperPath: "/missing/helper", Describe: true})
	if len(plain.Items) == 0 || plain.Items[0].Name != "" || plain.Items[0].Description != "" {
		t.Fatalf("plain plan changed: %+v", plain.Items)
	}
	for _, item := range described.Items {
		if item.Name == "" || item.Description == "" || strings.Contains(item.Description, "\n") {
			t.Fatalf("description missing or multiline: %+v", item)
		}
	}
}

func TestConfigurationSelectsOneNamedGroup(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	b, err := os.ReadFile("../../examples/local-managed.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(b), "run:\n", `  extra:
    clients:
      client1: {profile: "test:local-read-off"}
    cases: [fs.smoke]
run:
`, 1)
	text = strings.Replace(text, "  required:\n", "  required:\n    extra: [fs.smoke]\n", 1)
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingostore.yaml", GroupName: "extra"})
	if err != nil || len(cfg.Groups) != 1 || cfg.Groups[0].ID != "extra" {
		t.Fatalf("group filter failed: %+v %v", cfg, err)
	}
	if _, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingostore.yaml", GroupName: "missing"}); err == nil {
		t.Fatal("accepted unknown group")
	}
	if _, err := configuration(Options{Mount: "/tmp/mount", GroupName: "extra"}); err == nil {
		t.Fatal("accepted --group without config")
	}
}

func TestGroupSelectionFiltersStrictRequirements(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	b, err := os.ReadFile("../../examples/local-managed.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingostore.yaml", GroupName: "local-read-off"})
	if err != nil || len(cfg.Required) != 1 || len(cfg.Required["local-read-off"]) != 2 {
		t.Fatalf("wrong selected manifest: %+v %v", cfg.Required, err)
	}
}

func TestDualGroupSelectionFiltersGroupsAndRequirements(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	path := "../../configs/suites/managed/cross-client-consistency.yaml"
	cfg, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingostore.yaml", GroupName: "writer-reader-baseline"})
	if err != nil || cfg.GroupName != "writer-reader-baseline" || cfg.SuiteName != "" || cfg.ConfigVersion != 3 || len(cfg.Groups) != 1 || len(cfg.Required) != 1 {
		t.Fatalf("group selection: %+v %v", cfg, err)
	}
	if _, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingostore.yaml", GroupName: "writer-reader-baseline", SuiteName: "cross-client-all"}); err == nil {
		t.Fatal("accepted group selection for version 2 suite")
	}
	if _, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingostore.yaml", SuiteName: "writer-reader-baseline"}); err == nil {
		t.Fatal("accepted removed singleton suite")
	}
	if _, err := configuration(Options{ConfigPath: path}); err == nil {
		t.Fatal("accepted suite file without suite name")
	}
}

func TestGroupSelectionUsesOwnCasesAndCoverage(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	path := "../../configs/suites/managed/single-client-cache-modes.yaml"
	cfg, err := configuration(Options{ConfigPath: path, EnvironmentPath: "../../configs/environments/40-dingostore.yaml", GroupName: "cache-mode-local-disk-cache-cto"})
	if err != nil || cfg.GroupName != "cache-mode-local-disk-cache-cto" || cfg.SuiteName != "" || cfg.ConfigVersion != 3 || len(cfg.Groups) != 1 || len(cfg.Required["cache-mode-local-disk-cache-cto"]) != 3 {
		t.Fatalf("group selection: %+v %v", cfg, err)
	}
	for _, options := range []Options{
		{ConfigPath: path, GroupName: "cache-mode-local-disk-cache-cto", SuiteName: "cache-mode-all"},
		{Mount: "/tmp/mount", GroupName: "cache-mode-local-disk-cache-cto"},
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
		{Options{GroupName: "local-read-off"}, "group", "local-read-off"},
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
	r, err := Run(context.Background(), Options{ConfigPath: "../../examples/local-managed.yaml", GroupName: "local-read-off", HelperPath: "/missing/helper"})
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
