package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

const valid = `version: 3
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: testfs}
  dingo_binary: /opt/dingo
  mds: ["127.0.0.1:6700"]
  clients:
    settings:
      binary: /opt/dingofs/dingo-client
      work_root: /tmp/dingofs-test-work
    instances: {client1: {}, client2: {}, client3: {}}
profiles:
  test:local-read-on:
    cache_store: disk
    enable_cache: true
    enable_stage: false
    cache_group: ""
    vfs_data_writeback: false
groups:
  local:
    clients:
      client1: {profile: "test:local-read-on"}
    cases: [fs.smoke]
run:
  output: /tmp/dingofs-test-results
  timeout: 60s
`

func TestJobsValidation(t *testing.T) {
	for _, tc := range []struct {
		name, setting string
		want          int
		bad           bool
	}{
		{"omitted", "", 1, false},
		{"zero", "  jobs: 0\n", 1, false},
		{"one", "  jobs: 1\n", 1, false},
		{"four", "  jobs: 4\n", 4, false},
		{"negative", "  jobs: -1\n", 0, true},
		{"too many", "  jobs: 5\n", 0, true},
		{"group parallel", "  group_jobs: 2\n", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Replace(valid, "run:\n", "run:\n"+tc.setting, 1)
			cfg, err := Load(strings.NewReader(input))
			if tc.bad {
				if err == nil {
					t.Fatal("accepted invalid jobs")
				}
				return
			}
			if err != nil || cfg.Jobs != tc.want {
				t.Fatalf("jobs=%d err=%v, want %d", cfg.Jobs, err, tc.want)
			}
		})
	}
}

func TestLoadRejectsUnknownField(t *testing.T) {
	if _, err := Load(strings.NewReader(valid)); err != nil {
		t.Fatalf("valid: %v", err)
	}
	bad := strings.Replace(valid, "      binary:", "      typo_binary: /tmp/client\n      binary:", 1)
	if _, err := Load(strings.NewReader(bad)); err == nil || !strings.Contains(err.Error(), "typo_binary") {
		t.Fatalf("expected unknown field: %v", err)
	}
}

func TestAttachedCanSelectManagedRemountForSkipping(t *testing.T) {
	b, err := os.ReadFile("testdata/legacy/writer-reader-attached.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, group := range []string{"data.fsync_crash_recovery", "data.remount_persistence", "data.writeback_restart_recovery", "data.writeback_remote_persistence"} {
		bad := strings.Replace(string(b), "meta.negative_dentry_rename_publish", group, 1)
		if group == "data.fsync_crash_recovery" {
			bad = strings.Replace(bad, "final-consistency", "final-consistency", 1)
		}
		if _, err := Load(strings.NewReader(bad)); err != nil {
			t.Fatalf("attached remount %s rejected: %v", group, err)
		}
	}
}
func TestStrictConfig(t *testing.T) {
	for _, bad := range []string{valid + "---\n" + valid, strings.Replace(valid, "version: 3", "version: 3\nversion: 3", 1), strings.Replace(valid, "test:local-read-on", "builtin:unverified", 1), strings.Replace(valid, "fs.smoke", "data.cross-client", 1), strings.Replace(valid, "  output:", "  jobs: 5\n  output:", 1), strings.Replace(valid, "client1: {profile: \"test:local-read-on\"}", "client1: &p {profile: \"test:local-read-on\"}\n      client2: *p", 1), strings.Replace(valid, "clients:\n      client1: {profile: \"test:local-read-on\"}", "clients: {}", 1)} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid config: %s", bad)
		}
	}
}

func TestLoadCaseConsistencyContracts(t *testing.T) {
	for _, tc := range []struct {
		name, setting, selected, wantContract string
		reject                                bool
	}{
		{"default final", "", "meta.single_dir_create_visibility", "final-consistency", false},
		{"explicit final", "    consistency_contract: final-consistency\n", "meta.single_dir_create_visibility", "final-consistency", false},
		{"former CTO", "    consistency_contract: final-consistency\n", "data.overwrite_visibility, data.close_to_open_visibility", "final-consistency", false},
		{"reject strict", "    consistency_contract: close-to-open\n", "meta.single_dir_create_visibility", "close-to-open", true},
		{"reject bounded", "    consistency_contract: bounded-convergence\n", "data.overwrite_visibility", "bounded-convergence", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := `version: 3
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/writer}, client2: {mount: /mnt/reader}}}}
groups:
  contract-check:
` + tc.setting + `    clients:
      client1: {}
      client2: {}
    cases: [` + tc.selected + `]
run: {output: /tmp/results}
`
			cfg, err := Load(strings.NewReader(input))
			if tc.reject {
				if err == nil {
					t.Fatal("accepted a contract unsupported by a selected case")
				}
				for _, detail := range []string{"invalid consistency_contract", tc.wantContract} {
					if !strings.Contains(err.Error(), detail) {
						t.Fatalf("missing %q in contract error: %v", detail, err)
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := cfg.Groups[0].ConsistencyContract; got != tc.wantContract {
				t.Fatalf("contract=%q, want %q", got, tc.wantContract)
			}
		})
	}
}

func TestLoadAttachedTwoClientVisibility(t *testing.T) {
	writerReader := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: /mnt/writer}
      client2: {mount: /mnt/reader}
groups:
  visibility:
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility]
run:
  output: /tmp/results
`
	cfg, err := Load(strings.NewReader(writerReader))
	if err != nil || len(cfg.Groups) != 1 || len(cfg.Groups[0].Clients) != 2 || cfg.Groups[0].Cases[0] != "data.overwrite_visibility" {
		t.Fatalf("two-client configuration rejected: %+v %v", cfg, err)
	}
	for _, bad := range []string{
		strings.Replace(writerReader, "/mnt/reader", "/mnt/writer", 1),
		strings.Replace(writerReader, "      client2: {mount: /mnt/reader}\n", "", 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted unsafe two-client configuration: %s", bad)
		}
	}
}

func TestLoadManagedTwoClientVisibility(t *testing.T) {
	writerReader := strings.Replace(valid,
		"      client1: {profile: \"test:local-read-on\"}\n    cases: [fs.smoke]",
		"      client1: {profile: \"test:local-read-on\", dummy_server_port: 11021}\n      client2: {profile: \"test:local-read-on\", dummy_server_port: 11022}\n    consistency_window: 10s\n    cases: [data.overwrite_visibility]", 1)
	cfg, err := Load(strings.NewReader(writerReader))
	if err != nil || len(cfg.Groups) != 1 || len(cfg.Groups[0].Clients) != 2 || cfg.Groups[0].ConsistencyWindow != 10*time.Second || cfg.Groups[0].Clients[0].DummyServerPort == cfg.Groups[0].Clients[1].DummyServerPort {
		t.Fatalf("managed pair rejected: %+v %v", cfg, err)
	}
	for _, bad := range []string{
		strings.Replace(writerReader, "      client2: {profile: \"test:local-read-on\", dummy_server_port: 11022}\n", "", 1),
		strings.Replace(writerReader, "dummy_server_port: 11022", "dummy_server_port: 11021", 1),
		strings.Replace(writerReader, ", dummy_server_port: 11022", "", 1),
		strings.Replace(writerReader, "dummy_server_port: 11022", "dummy_server_port: 0", 1),
		strings.Replace(writerReader, "instances: {client1: {}, client2: {}", "instances: {client1: {}, client2: {host: 'node40;id'}", 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid managed pair: %s", bad)
		}
	}
}

func TestLoadMetadataCacheProfileOverrides(t *testing.T) {
	configured := strings.Replace(valid, "    vfs_data_writeback: false\n", "    vfs_data_writeback: false\n    fuse_attr_cache_timeout_s: 0\n    fuse_entry_cache_timeout_s: 0\n    fuse_enable_readdir_cache: false\n    vfs_meta_dentry_cache_ttl_s: 0\n    vfs_meta_inode_attr_ttl_s: 0\n", 1)
	cfg, err := Load(strings.NewReader(configured))
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.Groups[0].Profiles["test:local-read-on"]
	if p.AttrCacheTimeoutS == nil || *p.AttrCacheTimeoutS != 0 || p.EntryCacheTimeoutS == nil || *p.EntryCacheTimeoutS != 0 || p.ReaddirCache == nil || *p.ReaddirCache || p.DentryCacheTTLS == nil || *p.DentryCacheTTLS != 0 || p.InodeAttrTTLS == nil || *p.InodeAttrTTLS != 0 {
		t.Fatalf("explicit zero/false metadata flags lost: %+v", p)
	}
	for _, bad := range []string{
		strings.Replace(configured, "fuse_attr_cache_timeout_s: 0", "fuse_attr_cache_timeout_s: -1", 1),
		strings.Replace(configured, "fuse_entry_cache_timeout_s: 0", "fuse_entry_cache_timeout_s: 3601", 1),
		strings.Replace(configured, "vfs_meta_dentry_cache_ttl_s: 0", "vfs_meta_dentry_cache_ttl_s: -1", 1),
		strings.Replace(configured, "vfs_meta_inode_attr_ttl_s: 0", "vfs_meta_inode_attr_ttl_s: 3601", 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("invalid metadata cache timeout accepted: %s", bad)
		}
	}
}

func TestLoadMetadataRenameInDualGroup(t *testing.T) {
	writerReader := strings.Replace(valid,
		"      client1: {profile: \"test:local-read-on\"}\n    cases: [fs.smoke]",
		"      client1: {profile: \"test:local-read-on\", dummy_server_port: 11021}\n      client2: {profile: \"test:local-read-on\", dummy_server_port: 11022}\n    cases: [meta.rename_visibility]", 1)
	cfg, err := Load(strings.NewReader(writerReader))
	if err != nil || cfg.Groups[0].Cases[0] != "meta.rename_visibility" {
		t.Fatalf("writerReader metadata case rejected: %+v %v", cfg, err)
	}
}

func TestLoadRemoteAttachedPair(t *testing.T) {
	writerReader := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    settings:
      remote_helper: /opt/dingofs/bin/dingofs-test-runner
    instances:
      client1:
        host: sunjj@10.220.32.16
        mount: /mnt/shared
      client2:
        host: sunjj@10.220.32.17
        mount: /mnt/shared
groups:
  visibility:
    clients:
      client1: {}
      client2: {}
    cases:
    - data.overwrite_visibility
run:
  output: /tmp/results
`
	cfg, err := Load(strings.NewReader(writerReader))
	if err != nil {
		t.Fatal(err)
	}
	g := cfg.Groups[0]
	if g.RemoteHelper != "/opt/dingofs/bin/dingofs-test-runner" || g.Clients[0].Host == g.Clients[1].Host || g.Clients[0].RemoteHelper != g.RemoteHelper || g.Clients[1].SSHPort != 22 || g.Clients[1].SSHConnectTimeout != 8*time.Second {
		t.Fatalf("remote endpoints were lost: %+v", g)
	}
	for _, bad := range []string{
		strings.Replace(writerReader, "sunjj@10.220.32.17", "-oProxyCommand=evil", 1),
		strings.Replace(writerReader, "sunjj@10.220.32.17", "host;id", 1),
		strings.Replace(writerReader, "/opt/dingofs/bin/dingofs-test-runner", "/opt/bin/evil;id", 1),
		strings.Replace(writerReader, "/opt/dingofs/bin/dingofs-test-runner", "relative/helper", 1),
		strings.Replace(writerReader, "sunjj@10.220.32.17", "sunjj@10.220.32.16", 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid remote configuration: %s", bad)
		}
	}
}

func TestLoadPerClientSSHAndHelper(t *testing.T) {
	config := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {host: writer.example, mount: /mnt/shared, remote_helper: /opt/writer/helper, ssh_port: 2222, ssh_connect_timeout: 12s}
      client2: {host: reader.example, mount: /mnt/shared, remote_helper: /opt/reader/helper, ssh_port: 2200, ssh_connect_timeout: 9s}
groups:
  visibility:
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility]
run:
  output: /tmp/results
`
	cfg, err := Load(strings.NewReader(config))
	if err != nil {
		t.Fatal(err)
	}
	writer, reader := cfg.Groups[0].Clients[0], cfg.Groups[0].Clients[1]
	if writer.RemoteHelper != "/opt/writer/helper" || writer.SSHPort != 2222 || writer.SSHConnectTimeout != 12*time.Second || reader.RemoteHelper != "/opt/reader/helper" || reader.SSHPort != 2200 || reader.SSHConnectTimeout != 9*time.Second {
		t.Fatalf("per-client SSH settings lost: %+v %+v", writer, reader)
	}
	for _, bad := range []string{
		strings.Replace(config, "ssh_port: 2222", "ssh_port: 0", 1),
		strings.Replace(config, "ssh_port: 2222", "ssh_port: 65536", 1),
		strings.Replace(config, "ssh_connect_timeout: 12s", "ssh_connect_timeout: 0s", 1),
		strings.Replace(config, "ssh_connect_timeout: 12s", "ssh_connect_timeout: 500ms", 1),
		strings.Replace(config, "/opt/writer/helper", "/opt/writer/helper;id", 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid per-client SSH setting: %s", bad)
		}
	}
}

func TestLoadCrossHostPermissions(t *testing.T) {
	config := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    settings:
      remote_helper: /opt/dingofs/helper
    instances:
      client1:
        host: writer.example
        mount: /mnt/writer
      client2:
        host: reader.example
        mount: /mnt/reader
groups:
  visibility:
    cross_host_permissions:
      directory_mode: '0750'
      file_mode: '0640'
    clients:
      client1: {}
      client2: {}
    cases:
    - data.overwrite_visibility
run:
  output: /tmp/results
`
	cfg, err := Load(strings.NewReader(config))
	if err != nil {
		t.Fatal(err)
	}
	g := cfg.Groups[0]
	if g.CrossHostDirectoryMode != 0750 || g.CrossHostFileMode != 0640 {
		t.Fatalf("cross-host permissions lost: %+v", g)
	}
	for _, bad := range []string{
		strings.Replace(config, `'0750'`, `'0777'`, 1),
		strings.Replace(config, `'0750'`, `'0775'`, 1),
		strings.Replace(config, `'0640'`, `'0666'`, 1),
		strings.Replace(config, `'0750'`, `'755'`, 1),
		strings.Replace(config, `'0640'`, `'0000'`, 1),
		strings.Replace(config, "reader.example", "writer.example", 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid cross-host permission: %s", bad)
		}
	}
}

func TestLoadManagedLifecycle(t *testing.T) {
	config := strings.Replace(valid, "      work_root: /tmp/dingofs-test-work", "      work_root: /tmp/dingofs-test-work\n      lifecycle: {health_timeout: 20s, unmount_timeout: 4s, stop_timeout: 12s, cleanup_timeout: 20s}", 1)
	cfg, err := Load(strings.NewReader(config))
	if err != nil {
		t.Fatal(err)
	}
	l := cfg.Groups[0].Lifecycle
	if l.HealthTimeout != 20*time.Second || l.UnmountTimeout != 4*time.Second || l.StopTimeout != 12*time.Second || l.CleanupTimeout != 20*time.Second {
		t.Fatalf("managed lifecycle lost: %+v", l)
	}
	for _, value := range []string{"0s", "-1s", "bad", "24h"} {
		bad := strings.Replace(config, "health_timeout: 20s", "health_timeout: "+value, 1)
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid health timeout %s", value)
		}
	}
}

func TestLoadAttachedConsistencyWindow(t *testing.T) {
	writerReader := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: /mnt/writer}
      client2: {mount: /mnt/reader}
groups:
  visibility:
    consistency_window: 10s
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility]
run:
  output: /tmp/results
`
	cfg, err := Load(strings.NewReader(writerReader))
	if err != nil || cfg.Groups[0].ConsistencyWindow != 10*time.Second {
		t.Fatalf("ten-second window was lost: %+v %v", cfg, err)
	}
	for _, value := range []string{"0s", "5s", "15s", "60s", "60.000000001s", "bad", "-1s"} {
		bad := strings.Replace(writerReader, "consistency_window: 10s", "consistency_window: "+value, 1)
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid window %s", value)
		}
	}
	without := strings.Replace(writerReader, "    consistency_window: 10s\n", "", 1)
	cfg, err = Load(strings.NewReader(without))
	if err != nil || cfg.Groups[0].ConsistencyWindow != 10*time.Second {
		t.Fatalf("default window not ten seconds: %+v %v", cfg, err)
	}
}

func TestConsistencyContractIsExplicit(t *testing.T) {
	writerReader := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: /mnt/writer}
      client2: {mount: /mnt/reader}
groups:
  visibility:
    consistency_contract: final-consistency
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility]
run:
  output: /tmp/results
`
	cfg, err := Load(strings.NewReader(writerReader))
	if err != nil || cfg.Groups[0].ConsistencyContract != "final-consistency" {
		t.Fatalf("contract lost: %+v %v", cfg, err)
	}
	for _, bad := range []string{
		strings.Replace(writerReader, "final-consistency", "unknown", 1),
		strings.Replace(writerReader, "final-consistency", "final-consistency", 1),
	} {
		_, err := Load(strings.NewReader(bad))
		if strings.Contains(bad, "unknown") && err == nil {
			t.Fatal("unknown contract accepted")
		}
		if strings.Contains(bad, "final-consistency") && err != nil {
			t.Fatalf("bounded contract rejected: %v", err)
		}
	}
}

func TestLoadEnvironmentBoundSettings(t *testing.T) {
	cfg, err := Load(strings.NewReader(valid))
	if err != nil || cfg.Timeout != 60*time.Second || !cfg.Groups[0].Profiles["test:local-read-on"].EnableCache {
		t.Fatalf("managed settings lost: %+v %v", cfg, err)
	}
	for _, bad := range []string{
		strings.Replace(valid, "  timeout: 60s", "  timeout: 0s", 1),
		strings.Replace(valid, "  timeout: 60s", "  timeout: nonsense", 1),
		strings.Replace(valid, "    cache_store: disk", "    cache_store: unknown", 1),
		strings.Replace(valid, "    enable_cache: true\n", "", 1),
		strings.Replace(valid, "profiles:\n", "other_profiles:\n", 1),
		strings.Replace(valid, "  test:local-read-on:", "  other-profile:", 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid managed settings: %s", bad)
		}
	}
}

func TestManagedGroupCanOverrideDefaultClientBinary(t *testing.T) {
	config := strings.Replace(valid, "  local:\n", "  local:\n    client_binary: /opt/dingofs/main/dingo-client\n", 1)
	cfg, err := Load(strings.NewReader(config))
	if err != nil || cfg.Groups[0].ClientBinary != "/opt/dingofs/main/dingo-client" {
		t.Fatalf("group binary override lost: %+v %v", cfg, err)
	}
	for _, bad := range []string{
		strings.Replace(config, "/opt/dingofs/main/dingo-client", "relative/dingo-client", 1),
		strings.Replace(config, "/opt/dingofs/main/dingo-client", "/opt/dingofs/../client", 1),
		strings.Replace(config, "    client_binary: /opt/dingofs/main/dingo-client", "    client_binary: ''", 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid group binary: %s", bad)
		}
	}
	attached := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: /mnt/dingofs}
groups:
  attached:
    client_binary: /opt/dingofs/dingo-client
    clients:
      client1: {}
      client2: {}
    cases: [fs.smoke]
`
	if _, err := Load(strings.NewReader(attached)); err == nil {
		t.Fatal("accepted client_binary override in Attached mode")
	}
}

func TestRemoteCacheCaseRequiresManagedRemoteOnlyProfile(t *testing.T) {
	remote := strings.NewReplacer(
		"cache_store: disk", "cache_store: none",
		"enable_cache: true", "enable_cache: false",
		"enable_stage: false", "enable_stage: true",
		"cache_group: \"\"", "cache_group: client-gn-auto\n    fill_group_cache: true",
		"cases: [fs.smoke]", "cases: [cache.remote_read]",
	).Replace(valid)
	remote = strings.Replace(remote, "  clients:\n", `  remote_cache:
    borrowed_groups:
      client-gn-auto:
        ownership: borrowed
        dingo_binary: /opt/dingofs/dingo
        expected_members: ["10.220.32.40:50020", "10.220.32.41:50020"]
  clients:
`, 1)
	cfg, err := Load(strings.NewReader(remote))
	if err != nil || cfg.Groups[0].Cases[0] != "cache.remote_read" || cfg.Groups[0].Profiles["test:local-read-on"].FillGroupCache == nil || !*cfg.Groups[0].Profiles["test:local-read-on"].FillGroupCache || len(cfg.CacheGroups["client-gn-auto"].ExpectedMembers) != 2 {
		t.Fatalf("valid remote cache profile rejected: %v", err)
	}
	for _, bad := range []string{
		strings.Replace(remote, "remote_cache:", "other_cache:", 1),
		strings.Replace(remote, "ownership: borrowed", "ownership: owned", 1),
		strings.Replace(remote, "/opt/dingofs/dingo", "relative/dingo", 1),
		strings.Replace(remote, "10.220.32.41:50020", "10.220.32.40:50020", 1),
		strings.Replace(remote, "10.220.32.41:50020", "bad-endpoint", 1),
		strings.Replace(remote, "client-gn-auto\n    fill_group_cache", "unknown-group\n    fill_group_cache", 1),
		strings.Replace(remote, "cache_group: client-gn-auto", "cache_group: \"\"", 1),
		strings.Replace(remote, "fill_group_cache: true", "fill_group_cache: false", 1),
		strings.Replace(remote, "cache_store: none", "cache_store: disk", 1),
		strings.Replace(remote, "enable_cache: false", "enable_cache: true", 1),
		strings.Replace(remote, "enable_stage: true", "enable_stage: false", 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid cache profile:\n%s", bad)
		}
	}
}

func TestRemoteCacheVisibilityRequiresRemoteReader(t *testing.T) {
	config := `version: 3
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
  remote_cache:
    borrowed_groups:
      shared:
        ownership: borrowed
        dingo_binary: /opt/dingofs/dingo
        expected_members:
        - 127.0.0.1:50020
profiles:
  writer:
    cache_store: disk
    enable_cache: false
    enable_stage: false
    cache_group: ''
    vfs_data_writeback: false
  reader:
    cache_store: none
    enable_cache: false
    enable_stage: true
    cache_group: shared
    fill_group_cache: true
    vfs_data_writeback: false
groups:
  remote-visibility:
    clients:
      client1:
        profile: writer
        dummy_server_port: 11021
      client2:
        profile: reader
        dummy_server_port: 11022
    cases:
    - data.overwrite_visibility
    - data.remote_cache_overwrite_visibility
run:
  output: /tmp/results
`
	if _, err := Load(strings.NewReader(config)); err != nil {
		t.Fatalf("valid remote visibility config rejected: %v", err)
	}
	invalid := strings.Replace(config, "      client2:\n        profile: reader", "      client2:\n        profile: writer", 1)
	if _, err := Load(strings.NewReader(invalid)); err == nil {
		t.Fatal("reader without remote cache accepted")
	}
	shared := strings.Replace(config, "      client1:\n        profile: writer", "      client1:\n        profile: reader", 1)
	shared = strings.Replace(shared, "    cases:\n    - data.overwrite_visibility\n    - data.remote_cache_overwrite_visibility", "    cases: [data.remote_shared_cache_overwrite_visibility]", 1)
	if _, err := Load(strings.NewReader(shared)); err != nil {
		t.Fatalf("two clients sharing a remote cache group rejected: %v", err)
	}
	withoutRemoteWriter := strings.Replace(shared, "      client1:\n        profile: reader", "      client1:\n        profile: writer", 1)
	if _, err := Load(strings.NewReader(withoutRemoteWriter)); err == nil {
		t.Fatal("shared remote cache case accepted a writer without remote cache")
	}
	otherGroup := strings.Replace(shared, "      shared:\n", "      other: {ownership: borrowed, dingo_binary: /opt/dingofs/dingo, expected_members: [\"127.0.0.1:50021\"]}\n      shared:\n", 1)
	otherGroup = strings.Replace(otherGroup, "\ngroups:\n", "\n  reader_other:\n    cache_store: none\n    enable_cache: false\n    enable_stage: true\n    cache_group: other\n    fill_group_cache: true\n    vfs_data_writeback: false\ngroups:\n", 1)
	otherGroup = strings.Replace(otherGroup, "      client2:\n        profile: reader", "      client2:\n        profile: reader_other", 1)
	if _, err := Load(strings.NewReader(strings.Replace(otherGroup, "cache_group: other", "cache_group: shared", 1))); err != nil {
		t.Fatalf("same-group test fixture invalid: %v", err)
	}
	if _, err := Load(strings.NewReader(otherGroup)); err == nil || !strings.Contains(err.Error(), "sharing one cache group") {
		t.Fatalf("different cache groups were not rejected for the right reason: %v", err)
	}
}

func TestLoadAttachedExpectedMountAndSubdir(t *testing.T) {
	base := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: /mnt/writer}
      client2: {mount: /mnt/reader}
groups:
  visibility:
    expected_mount: {source: "DingoFS:fixture", root: /}
    test_subdir: qa/test
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility]
run:
  output: /tmp/results
  timeout: 60s
`
	cfg, err := Load(strings.NewReader(base))
	if err != nil || cfg.Groups[0].ExpectedMountSource != "DingoFS:fixture" || cfg.Groups[0].ExpectedMountRoot != "/" || cfg.Groups[0].TestSubdir != "qa/test" {
		t.Fatalf("attached settings lost: %+v %v", cfg, err)
	}
	for _, bad := range []string{
		strings.Replace(base, "qa/test", "../escape", 1),
		strings.Replace(base, "qa/test", "/absolute", 1),
		strings.Replace(base, "qa/test", "qa//test", 1),
		strings.Replace(base, "source: \"DingoFS:fixture\", ", "", 1),
		strings.Replace(base, "root: /", "root: relative", 1),
		strings.Replace(base, "{source: \"DingoFS:fixture\", root: /}", "{}", 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted invalid attached settings: %s", bad)
		}
	}
}

func TestRoleMismatchRetainsSelectedCase(t *testing.T) {
	input := strings.Replace(valid, "cases: [fs.smoke]", "cases: [fs.smoke, data.overwrite_visibility]", 1)
	cfg, err := Load(strings.NewReader(input))
	if err != nil || len(cfg.Groups[0].Cases) != 2 {
		t.Fatalf("%+v %v", cfg, err)
	}
}

func TestEnvironmentLockConfig(t *testing.T) {
	input := strings.Replace(valid, "environment:\n", "environment:\n  id: cluster-test\n  lock: {directory: /shared/test-locks, wait_timeout: 3s}\n", 1)
	cfg, err := Load(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.EnvironmentLock.ID != "cluster-test" || cfg.EnvironmentLock.Directory != "/shared/test-locks" || cfg.EnvironmentLock.WaitTimeout != "3s" {
		t.Fatalf("%+v", cfg.EnvironmentLock)
	}
	for _, value := range []string{"../wrong", "bad id"} {
		if _, err := Load(strings.NewReader(strings.Replace(input, "cluster-test", value, 1))); err == nil {
			t.Fatalf("accepted %q", value)
		}
	}
}

func TestCasesRequiringSameNamespaceRoot(t *testing.T) {
	for _, tc := range []struct {
		name, first, second, selected string
		wantError                     bool
	}{
		{name: "same namespace", selected: "data.fsync_visibility"},
		{name: "reader sees subtree", second: ", subdir_source_role: client1, subdir: scope", selected: "data.fsync_visibility", wantError: true},
		{name: "writer sees subtree", first: ", subdir_source_role: client2, subdir: scope", selected: "data.fsync_visibility", wantError: true},
		{name: "disjoint common root", selected: "data.disjoint_pwrite"},
		{name: "disjoint reader subtree", second: ", subdir_source_role: client1, subdir: scope", selected: "data.disjoint_pwrite", wantError: true},
		{name: "disjoint writer subtree", first: ", subdir_source_role: client2, subdir: scope", selected: "data.disjoint_pwrite", wantError: true},
		{name: "subtree-aware case", second: ", subdir_source_role: client1, subdir: scope", selected: "mount_subdir.bidirectional_visibility"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Replace(valid, `client1: {profile: "test:local-read-on"}`,
				`client1: {profile: "test:local-read-on", dummy_server_port: 11101`+tc.first+"}\n"+
					`      client2: {profile: "test:local-read-on", dummy_server_port: 11102`+tc.second+"}", 1)
			input = strings.Replace(input, "cases: [fs.smoke]", "cases: ["+tc.selected+"]", 1)
			_, err := Load(strings.NewReader(input))
			if tc.wantError {
				if err == nil || !strings.Contains(err.Error(), "same namespace root") || !strings.Contains(err.Error(), tc.selected) {
					t.Fatalf("%s with different namespace roots: %v", tc.selected, err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}
