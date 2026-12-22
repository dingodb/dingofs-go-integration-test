package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFortyManagedRolesResolveToRemoteHosts(t *testing.T) {
	d := t.TempDir()
	suite := writeEnvFile(t, d, "suite.yaml", `version: 3
profiles:
  p: {cache_store: none, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  single:
    clients: {client1: {profile: p}}
    cases: [fs.smoke]
  dual:
    clients: {client1: {profile: p}, client2: {profile: p}}
    cases: [data.overwrite_visibility]
  triple:
    clients: {client1: {profile: p}, client2: {profile: p}, client3: {profile: p}}
    cases: [data.multi_reader_visibility]
suites:
  all: {groups: [single, dual, triple]}
`)
	env := filepath.Join("..", "..", "configs", "environments", "40-dingofs-DingoStore.yaml")
	cfg, err := LoadSelectionEnvironmentFile(suite, "", "all", env)
	if err != nil {
		t.Fatal(err)
	}
	wantHosts := map[string]struct{ name, address string }{
		"client1": {"node40", "dingofs@10.220.32.40"},
		"client2": {"node41", "dingofs@10.220.32.41"},
		"client3": {"node42", "dingofs@10.220.32.42"},
	}
	for _, group := range cfg.Groups {
		if group.ClientBinary != "/home/dingofs/.dingo/components/dingo-client/main/dingo-client" || group.WorkRoot != "/home/dingofs/dingofs-test/work" {
			t.Fatalf("group %s lost shared client settings: binary=%q work_root=%q", group.ID, group.ClientBinary, group.WorkRoot)
		}
		for _, client := range group.Clients {
			want := wantHosts[client.Role]
			if client.HostName != want.name || client.Host != want.address {
				t.Fatalf("group %s role %s resolved to host_name=%q host=%q, want %q %q", group.ID, client.Role, client.HostName, client.Host, want.name, want.address)
			}
		}
	}
	missing := writeEnvFile(t, d, "missing.yaml", `version: 3
profiles:
  p: {cache_store: none, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  single:
    clients: {client9: {profile: p}}
    cases: [fs.smoke]
`)
	if _, err := LoadSelectionEnvironmentFile(missing, "single", "", env); err == nil || !strings.Contains(err.Error(), "environment client instance") {
		t.Fatalf("unknown client identity must be rejected: %v", err)
	}
	legacy := writeEnvFile(t, d, "legacy.yaml", `version: 3
profiles:
  p: {cache_store: none, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  single:
    clients: {client1: {binding: client1, profile: p}}
    cases: [fs.smoke]
`)
	if _, err := LoadSelectionEnvironmentFile(legacy, "single", "", env); err == nil || !strings.Contains(err.Error(), "field binding") {
		t.Fatalf("legacy binding must be rejected: %v", err)
	}
}

func TestHostInventoryUsesDirectClientIdentities(t *testing.T) {
	d := t.TempDir()
	env := writeEnvFile(t, d, "env.yaml", `version: 1
environment:
  mode: attached
  driver: dingofs
  hosts:
    a:
      address: user@node-a
      remote_helper: /opt/dingofs-test
      client_binary: /opt/client
      work_root: /tmp/work
      ssh_password: test-secret
    b:
      address: user@node-b
      remote_helper: /opt/dingofs-test
    c:
      address: user@node-c
      remote_helper: /opt/dingofs-test
  clients:
    instances:
      client1:
        host: a
        mount: /mnt/fs
      client2:
        host: b
        mount: /mnt/fs
      client3:
        host: c
        mount: /mnt/fs
`)
	suite := `version: 3
groups:
  first:
    clients:
      client1: {}
      client2: {}
      client3: {}
    cases: [data.overwrite_visibility]
  second:
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility]
suites:
  all: {groups: [first, second]}
`
	path := writeEnvFile(t, d, "suite.yaml", suite)
	cfg, err := LoadSelectionEnvironmentFile(path, "", "all", env)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range cfg.Groups {
		for _, c := range g.Clients {
			if c.Role == "client1" {
				want := "user@node-a"
				if c.Host != want {
					t.Fatalf("unexpected host: %s", c.Host)
				}
				if g.ID == "first" && c.SSHPassword != "test-secret" {
					t.Fatal("YAML SSH password was not inherited")
				}
			}
		}
	}
}

func TestSSHPasswordFileInheritedFromHostInventory(t *testing.T) {
	env := &environmentFileDocument{
		Hosts:       map[string]hostDocument{"node": {Address: "user@node", SSHPassword: "secret-value"}},
		Clients:     map[string]clientDocument{"client": {Host: "node"}},
		CacheNodes:  map[string]cacheNodeDocument{"cache": {Host: "node"}},
		CacheGroups: map[string]cacheGroupDocument{"group": {MemberConfigs: map[string]configFileDocument{"member": {Host: "node", ConfigFile: "/tmp/config"}}}},
	}
	if err := resolveHosts(env); err != nil {
		t.Fatal(err)
	}
	if err := resolveCacheNodeHosts(env); err != nil {
		t.Fatal(err)
	}
	if err := resolveMemberConfigHosts(env); err != nil {
		t.Fatal(err)
	}
	for _, got := range []string{env.Clients["client"].SSHPassword, env.CacheNodes["cache"].SSHPassword, env.CacheGroups["group"].MemberConfigs["member"].SSHPassword} {
		if got != "secret-value" {
			t.Fatal("SSH password not inherited")
		}
	}
}

func TestRemoteManagedHostPathsAndPortScope(t *testing.T) {
	d := t.TempDir()
	env := writeEnvFile(t, d, "env.yaml", `version: 1
environment:
  mode: managed
  driver: dingofs
  filesystem:
    mode: existing
    name: fs
  dingo_binary: /opt/dingo
  mds:
  - mds:6700
  hosts:
    a:
      address: node-a
      remote_helper: /opt/test
      client_binary: /a/client
      work_root: /a/work
    b:
      address: node-b
      remote_helper: /opt/test
      client_binary: /b/client
      work_root: /b/work
  clients:
    instances:
      client1:
        host: a
        dummy_server_port: 12345
      client2:
        host: b
        dummy_server_port: 12345
`)
	suite := writeEnvFile(t, d, "suite.yaml", `version: 3
profiles:
  local: {cache_store: disk, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  pair:
    clients:
      client1: {profile: local}
      client2: {profile: local}
    cases: [data.overwrite_visibility, data.remount_persistence]
`)
	cfg, err := LoadSelectionEnvironmentFile(suite, "pair", "", env)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cfg.Groups[0].Clients {
		want := "/a"
		if c.ID == "client2" {
			want = "/b"
		}
		if c.ClientBinary != want+"/client" || c.WorkRoot != want+"/work" || c.DummyServerPort != 12345 {
			t.Fatal(c)
		}
	}
}
