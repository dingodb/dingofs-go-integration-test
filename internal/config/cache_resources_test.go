package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const isolatedCacheYAML = `version: 3
environment:
  driver: dingofs
  mds:
  - 127.0.0.1:6700
  remote_cache:
    isolated_pools:
      members:
        nodes:
          a:
            binary: /opt/dingo-cache
            work_root: /tmp/cache-a
            listen_ip: 127.0.0.1
            listen_port: 51020
          b:
            binary: /opt/dingo-cache
            work_root: /tmp/cache-b
            listen_ip: 127.0.0.1
            listen_port: 51021
        group_prefix: go-auto-cache
        cluster_id: test-cluster
        dingo_binary: /opt/dingo
groups:
  delete:
    resources:
      cache:
        subject:
          mode: isolated
          pool: members
          members:
          - member1
          - member2
          initial_online: []
          scope: case
    cases:
    - cache_node.member_delete
run:
  output: output/cache
  timeout: 5m
`

func TestIsolatedCacheResourceNoClients(t *testing.T) {
	cfg, err := Load(strings.NewReader(isolatedCacheYAML))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 1 || len(cfg.Groups[0].Clients) != 0 {
		t.Fatalf("unexpected clients: %+v", cfg.Groups)
	}
	r := cfg.Groups[0].CacheResources["subject"]
	if r.Request.Mode != "isolated" || len(r.Pool.Nodes) != 2 || r.Pool.Nodes[0].ListenPort != 51020 {
		t.Fatalf("bad binding: %+v", r)
	}
}

func TestIsolatedCacheRejectInvalidResources(t *testing.T) {
	for _, tc := range []struct{ name, old, new string }{
		{"unknown-pool", "pool: members", "pool: missing"},
		{"duplicate-node", "          b:\n            binary", "          a:\n            binary"},
		{"duplicate-role", "          - member2", "          - member1"},
		{"too-many-roles", "          - member2", "          - member2\n          - member3"},
		{"unknown-initial", "initial_online: []", "initial_online: [missing]"},
		{"nonempty-initial", "initial_online: []", "initial_online: [member1]"},
		{"scope", "scope: case", "scope: group"},
		{"root", "work_root: /tmp/cache-a", "work_root: /"},
		{"port", "listen_port: 51020", "listen_port: 51020.5"},
		{"unsafe-ip", "listen_ip: 127.0.0.1", "listen_ip: ' 127.0.0.1'"},
		{"duplicate-endpoint", "listen_port: 51021", "listen_port: 51020"},
		{"overlap-root", "work_root: /tmp/cache-b", "work_root: /tmp/cache-a/nested"},
		{"filesystem-case", "cache_node.member_delete", "fs.smoke"},
		{"missing-role", "          - member2", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Load(strings.NewReader(strings.Replace(isolatedCacheYAML, tc.old, tc.new, 1))); err == nil {
				t.Fatal("accepted invalid cache resources")
			}
		})
	}
}

func TestCacheResourceDiskLayout(t *testing.T) {
	configured := strings.Replace(isolatedCacheYAML, "scope: case", `scope: case
          disk_layout:
            directories:
              - {capacity_bytes: 10240}
              - {capacity_bytes: 20480}`, 1)
	cfg, err := Load(strings.NewReader(configured))
	if err != nil {
		t.Fatal(err)
	}
	layout := cfg.Groups[0].CacheResources["subject"].Request.DiskLayout
	if len(layout.Directories) != 2 || layout.Directories[0].Index != 0 || layout.Directories[0].CapacityBytes != 10240 || layout.Directories[1].Index != 1 || layout.Directories[1].CapacityBytes != 20480 {
		t.Fatalf("layout=%+v", layout)
	}
}

func TestCacheResourceDiskLayoutRejectsInvalidValues(t *testing.T) {
	base := strings.Replace(isolatedCacheYAML, "scope: case", `scope: case
          disk_layout:
            directories:
              - {capacity_bytes: 10240}
              - {capacity_bytes: 20480}`, 1)
	for _, tc := range []struct{ name, old, replacement string }{
		{"zero-capacity", "capacity_bytes: 10240", "capacity_bytes: 0"},
		{"negative-capacity", "capacity_bytes: 10240", "capacity_bytes: -1"},
		{"too-large-capacity", "capacity_bytes: 10240", "capacity_bytes: 1099511627777"},
		{"too-many-directories", "- {capacity_bytes: 20480}", "- {capacity_bytes: 20480}\n              - {}\n              - {}\n              - {}\n              - {}\n              - {}\n              - {}\n              - {}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Load(strings.NewReader(strings.Replace(base, tc.old, tc.replacement, 1))); err == nil {
				t.Fatal("invalid layout accepted")
			}
		})
	}
}

func TestCacheDiskFixtureRequiresSingleLocalDirectory(t *testing.T) {
	fixture := strings.Replace(isolatedCacheYAML, "scope: case", `scope: case
          disk_layout:
            directories: [{}]
            fixture: true
            free_space_ratio: 0.10`, 1)
	if _, err := Load(strings.NewReader(fixture)); err != nil {
		t.Fatal(err)
	}
	remote := strings.Replace(fixture, "binary: /opt/dingo-cache", "host: cache@example\n    remote_helper: /opt/helper\n    binary: /opt/dingo-cache", 1)
	if _, err := Load(strings.NewReader(remote)); err == nil {
		t.Fatal("remote fixture accepted")
	}
	multi := strings.Replace(fixture, "directories: [{}]", "directories: [{}, {}]", 1)
	if _, err := Load(strings.NewReader(multi)); err == nil {
		t.Fatal("multi-directory fixture accepted")
	}
}

func TestCacheResourceExternalHostsAndRepeatedSlotBindings(t *testing.T) {
	d := t.TempDir()
	suite := writeEnvFile(t, d, "suite.yaml", `version: 3
groups:
  cache:
    resources:
      cache:
        subject: {mode: isolated, pool: members, members: [member1], initial_online: [], scope: case}
    cases: [cache_node.start_conf]
`)
	env := writeEnvFile(t, d, "env.yaml", `version: 1
environment:
  driver: dingofs
  mds:
  - 127.0.0.1:6700
  hosts:
    node:
      address: tester@example
      remote_helper: /opt/helper
      ssh_port: 2222
      ssh_connect_timeout: 9s
  remote_cache:
    isolated_pools:
      members:
        nodes:
          a:
            host: node
            binary: /opt/dingo-cache
            base_config: /etc/cache.conf
            work_root: /tmp/cache-a
            listen_ip: 127.0.0.1
            listen_port: 51020
        group_prefix: go-auto-cache
        cluster_id: test-cluster
        dingo_binary: /opt/dingo
`)
	cfg, err := LoadSelectionEnvironmentFile(suite, "cache", "", env)
	if err != nil {
		t.Fatal(err)
	}
	n := cfg.Groups[0].CacheResources["subject"].Pool.Nodes[0]
	if n.Host != "tester@example" || n.RemoteHelper != "/opt/helper" || n.SSHPort != 2222 || n.SSHConnectTimeout.String() != "9s" {
		t.Fatalf("host not inherited: %+v", n)
	}
}

func TestEnvironmentLoadsBorrowedGroupsAndInlineIsolatedPool(t *testing.T) {
	d := t.TempDir()
	suiteText := `version: 3
groups:
  cache:
    resources:
      cache:
        subject: {mode: isolated, pool: members, members: [member1], initial_online: [], scope: case}
    cases: [cache_node.start_conf]
`
	suite := writeEnvFile(t, d, "suite.yaml", suiteText)
	envText := `version: 1
environment:
  driver: dingofs
  mds:
  - 127.0.0.1:6700
  hosts:
    node:
      address: tester@example
      remote_helper: /opt/helper
  remote_cache:
    bindings:
      shared: existing
    borrowed_groups:
      existing:
        dingo_binary: /opt/dingo
        expected_members:
        - 127.0.0.1:50020
    isolated_pools:
      members:
        group_prefix: go-auto-cache
        cluster_id: test-cluster
        dingo_binary: /opt/dingo
        nodes:
          a:
            host: node
            binary: /opt/dingo-cache
            work_root: /tmp/cache-a
            listen_ip: 127.0.0.1
            listen_port: 51020
`
	env := writeEnvFile(t, d, "env.yaml", envText)
	cfg, err := LoadSelectionEnvironmentFile(suite, "cache", "", env)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.CacheGroups) != 1 || cfg.CacheGroups["existing"].Ownership != "borrowed" {
		t.Fatalf("borrowed group missing: %+v", cfg.CacheGroups)
	}
	resolved, _, err := readEnvironment(env)
	if err != nil || resolved.CacheGroupBindings["shared"] != "existing" {
		t.Fatalf("cache binding missing: %v", err)
	}
	pool := cfg.Groups[0].CacheResources["subject"].Pool
	if len(pool.Nodes) != 1 || pool.Nodes[0].ID != "a" || pool.Nodes[0].Host != "tester@example" {
		t.Fatalf("inline pool node not resolved: %+v", pool)
	}
	for _, dir := range []string{"configs/suites", "configs/environments"} {
		if err := os.MkdirAll(filepath.Join(d, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeEnvFile(t, filepath.Join(d, "configs/environments"), "env.yaml", envText)
	referenced := writeEnvFile(t, filepath.Join(d, "configs/suites"), "suite.yaml", strings.Replace(suiteText, "version: 3\n", "version: 3\nenvironment_file: ../environments/env.yaml\n", 1))
	refCfg, err := LoadFile(referenced)
	if err != nil || len(refCfg.CachePools["members"].Nodes) != 1 {
		t.Fatalf("referenced environment did not load: %v", err)
	}
	legacy := writeEnvFile(t, d, "legacy.yaml", `version: 1
environment:
  driver: dingofs
  mds:
  - 127.0.0.1:6700
  remote_cache:
    bindings:
      shared: existing
borrowed_groups:
  existing:
    dingo_binary: /opt/dingo
    expected_members:
    - 127.0.0.1:50020
isolated_pools:
  members:
    group_prefix: go-auto-cache
    cluster_id: test-cluster
    dingo_binary: /opt/dingo
    nodes:
      a:
        binary: /opt/dingo-cache
        work_root: /tmp/cache-a
        listen_ip: 127.0.0.1
        listen_port: 51020
`)
	if _, err := LoadSelectionEnvironmentFile(suite, "cache", "", legacy); err == nil {
		t.Fatal("legacy top-level cache layout accepted")
	}
	for _, bad := range []string{
		envText + "cache_groups: {legacy: {ownership: borrowed}}\n",
		envText + "cache_nodes: {legacy: {}}\n",
		envText + "cache_pools: {legacy: {nodes: [a]}}\n",
		envText + "cache_group_bindings: {legacy: existing}\n",
		envText + "borrowed_groups: {legacy: {}}\n",
		envText + "isolated_pools: {legacy: {}}\n",
		envText + "  unknown_field: true\n",
	} {
		p := writeEnvFile(t, d, "bad.yaml", bad)
		if _, err := LoadSelectionEnvironmentFile(suite, "cache", "", p); err == nil {
			t.Fatal("accepted invalid new cache layout")
		}
	}
	duplicateNode := strings.Replace(envText, "    isolated_pools:\n", `    isolated_pools:
      second:
        group_prefix: another-cache
        cluster_id: test-cluster
        dingo_binary: /opt/dingo
        nodes:
          a: {binary: /opt/dingo-cache, work_root: /tmp/cache-b, listen_ip: 127.0.0.1, listen_port: 51021}
`, 1)
	p := writeEnvFile(t, d, "duplicate.yaml", duplicateNode)
	if _, err := LoadSelectionEnvironmentFile(suite, "cache", "", p); err == nil || !strings.Contains(err.Error(), "declared in multiple pools") {
		t.Fatalf("duplicate node was not identified: %v", err)
	}
}

func TestAttachedExplicitBorrowedCacheResource(t *testing.T) {
	input := `version: 3
environment:
  mode: attached
  driver: dingofs
  clients: {instances: {client1: {mount: /mnt/fs}}}
  mds:
  - 127.0.0.1:6700
  remote_cache:
    borrowed_groups:
      existing:
        ownership: borrowed
        dingo_binary: /opt/dingo
        expected_members:
        - 127.0.0.1:50020
    bindings:
      shared: existing
groups:
  mounted:
    resources:
      cache:
        shared:
          mode: borrowed
          binding: shared
    clients:
      client1: {}
    cases:
    - fs.smoke
`
	cfg, err := Load(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	r := cfg.Groups[0].CacheResources["shared"]
	if r.Borrowed == nil || r.Borrowed.Name != "existing" {
		t.Fatalf("bad borrowed resource: %+v", r)
	}
	if _, err := Load(strings.NewReader(strings.Replace(input, "          binding: shared", "          binding: shared\n          members: []", 1))); err == nil {
		t.Fatal("borrowed members accepted")
	}
	if _, err := Load(strings.NewReader(strings.Replace(input, "fs.smoke", "cache_node.start_conf", 1))); err == nil {
		t.Fatal("borrowed member control accepted")
	}
}

func TestIsolatedCacheRejectsMultipleResourcesAndClients(t *testing.T) {
	double := strings.Replace(isolatedCacheYAML, "        subject:", "        other: {mode: isolated, pool: members, members: [member1], scope: case}\n        subject:", 1)
	if _, err := Load(strings.NewReader(double)); err == nil {
		t.Fatal("multiple isolated resources accepted")
	}
	withClient := strings.Replace(isolatedCacheYAML, "    resources:", "    clients: {client1: {mount: /mnt/fs}}\n    resources:", 1)
	withClient = strings.Replace(withClient, "driver: dingofs", "driver: dingofs\n  mode: attached", 1)
	if _, err := Load(strings.NewReader(withClient)); err == nil {
		t.Fatal("isolated with clients accepted")
	}
}

func TestCacheResourcesCoexistWithClientInstances(t *testing.T) {
	d := t.TempDir()
	envText := strings.Replace(`version: 1
environment:
  mode: managed
  driver: dingofs
  filesystem:
    mode: existing
    name: fs
  dingo_binary: /opt/dingo
  mds:
  - localhost:6700
  clients:
    instances:
      client1:
        dummy_server_port: 12345
      client2:
        dummy_server_port: 12346
    settings:
      binary: /opt/client
      work_root: /tmp/work
`, "  - localhost:6700\n", `  - localhost:6700
  hosts:
    node: {address: tester@example, remote_helper: /opt/helper}
  remote_cache:
    isolated_pools:
      members:
        nodes:
          a: {host: node, binary: /opt/cache, work_root: /tmp/cache-a, listen_ip: 127.0.0.1, listen_port: 51020}
        group_prefix: go-auto-cache
        cluster_id: test-cluster
        dingo_binary: /opt/dingo
`, 1)
	suiteText := strings.Replace(`version: 3
profiles:
  p: {cache_store: disk, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  first:
    clients: {client1: {profile: p}}
    cases: [fs.smoke]
  second:
    clients: {client1: {profile: p}}
    cases: [fs.smoke]
run: {group_jobs: 2}
`, "groups:", `groups:
  cache:
    resources:
      cache:
        subject: {mode: isolated, pool: members, members: [member1], scope: case}
    cases: [cache_node.start_conf]`, 1)
	env := writeEnvFile(t, d, "env.yaml", envText)
	suite := writeEnvFile(t, d, "suite.yaml", suiteText)
	cfg, err := ValidateFile(suite, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 3 || len(cfg.GroupCandidates["first"]) != 1 || cfg.CachePools["members"].Nodes[0].Host != "tester@example" {
		t.Fatalf("lost combined bindings: %+v", cfg)
	}
}

func TestCacheResourcesRejectUnknownNamedHostAndPreparationCluster(t *testing.T) {
	d := t.TempDir()
	suite := writeEnvFile(t, d, "suite.yaml", isolatedCacheYAML)
	envText := `version: 1
environment:
  driver: dingofs
  mds:
  - 127.0.0.1:6700
  hosts:
    node:
      address: tester@example
      remote_helper: /opt/helper
  remote_cache:
    isolated_pools:
      members:
        nodes:
          a:
            host: missing
            binary: /opt/cache
            work_root: /tmp/cache-a
            listen_ip: 127.0.0.1
            listen_port: 51020
        group_prefix: go-auto-cache
        cluster_id: test-cluster
        dingo_binary: /opt/dingo
`
	env := writeEnvFile(t, d, "env.yaml", envText)
	if _, err := ValidateFile(suite, env); err == nil || !strings.Contains(err.Error(), "unknown host") {
		t.Fatalf("unknown host: %v", err)
	}
	envText = strings.Replace(envText, "host: missing", "host: node", 1) + `  preparation:
    cluster_id: another-cluster
    adapter: [/opt/adapter]
    components:
      - {id: server, kind: server, target_version: tag}
`
	env = writeEnvFile(t, d, "env.yaml", envText)
	// Use one-member startup to avoid an unrelated pool capacity rejection.
	suite = writeEnvFile(t, d, "suite.yaml", strings.Replace(strings.Replace(isolatedCacheYAML, "          - member2\n", "", 1), "cache_node.member_delete", "cache_node.start_conf", 1))
	if _, err := ValidateFile(suite, env); err == nil || !strings.Contains(err.Error(), "cluster_id differs") {
		t.Fatalf("cluster identity mismatch: %v", err)
	}
}
