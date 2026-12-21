package config

import (
	"dingofs-test/internal/configfile"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCluster40ManagedBaseConfig(t *testing.T) {
	dir := filepath.Join("..", "..", "configs", "environments")
	doc, _, err := readEnvironment(filepath.Join(dir, "40-dingostore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.Environment.ClientBaseConfig; got != "templates/client.conf" {
		t.Errorf("base_config = %q", got)
	}
	data, err := os.ReadFile(filepath.Join(dir, "templates", "client.conf"))
	if err != nil {
		t.Fatal(err)
	}
	flags, err := configfile.Parse(data)
	if err != nil {
		t.Fatalf("invalid client-base.conf: %v", err)
	}
	if flags["log_level"] != "INFO" || flags["log_v"] != "1" {
		t.Error("missing cluster logging defaults")
	}
}

func TestManagedBaseConfigBinding(t *testing.T) {
	s := strings.Replace(valid, "      work_root:", "      base_config: /etc/base.conf\n      work_root:", 1)
	c, e := Load(strings.NewReader(s))
	if e != nil {
		t.Fatal(e)
	}
	if c.Groups[0].ClientBaseConfig != "/etc/base.conf" {
		t.Fatal("missing environment base")
	}
	s = strings.Replace(s, `client1: {}`, `client1: {base_config: /etc/personal.conf}`, 1)
	c, e = Load(strings.NewReader(s))
	if e != nil || c.Groups[0].Clients[0].BaseConfig != "/etc/personal.conf" {
		t.Fatal(c, e)
	}
	for _, bad := range []string{strings.Replace(s, "/etc/personal.conf", "../relative", 1), strings.Replace(s, "base_config: /etc/personal.conf", "config_file: /etc/running.conf", 1)} {
		if _, e := Load(strings.NewReader(bad)); e == nil {
			t.Fatal("invalid managed config accepted")
		}
	}
}

func TestAttachedConfigFileAndCacheMemberConfig(t *testing.T) {
	attached := `version: 3
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/fs, config_file: /etc/client.conf}}}}
groups:
  dev:
    clients: {client1: {}}
    cases: [fs.smoke]
`
	c, e := Load(strings.NewReader(attached))
	if e != nil || c.Groups[0].Clients[0].ConfigFile != "/etc/client.conf" {
		t.Fatal(c, e)
	}
	if _, e := Load(strings.NewReader(strings.Replace(attached, "config_file:", "base_config:", 1))); e == nil {
		t.Fatal("Attached base config accepted")
	}
	s := refConfig()
	s = strings.Replace(s, "        expected_members:", "        member_configs:\n          '127.0.0.1:50020': {config_file: /etc/cache.conf}\n        expected_members:", 1)
	c, e = Load(strings.NewReader(s))
	if e != nil {
		t.Fatal(e)
	}
	if c.CacheGroups["actual-cache"].MemberConfigs["127.0.0.1:50020"].ConfigFile != "/etc/cache.conf" {
		t.Fatal("member config lost")
	}
	for _, bad := range []string{strings.Replace(s, "'127.0.0.1:50020':", "'127.0.0.1:50021':", 1), strings.Replace(s, "/etc/cache.conf", "relative", 1), strings.Replace(s, "config_file: /etc/cache.conf", "host: 'remote;id', config_file: /etc/cache.conf", 1)} {
		if _, e := Load(strings.NewReader(bad)); e == nil {
			t.Fatal("invalid member config accepted")
		}
	}
}

func TestEnvironmentConfigFilesResolveOnNamedHost(t *testing.T) {
	d := t.TempDir()
	suite := writeEnvFile(t, d, "suite.yaml", strings.Replace(valid, `client1: {profile: "test:local-read-on"}`, `client1: {profile: "test:local-read-on", base_config: /old/base.conf}`, 1))
	env := writeEnvFile(t, d, "env.yaml", `version: 1
environment:
  mode: managed
  driver: dingofs
  filesystem:
    mode: existing
    name: fs
  dingo_binary: /opt/dingo
  mds:
  - 127.0.0.1:6700
  hosts:
    node:
      address: tester@example
      remote_helper: /opt/helper
      base_config: /etc/host-base.conf
  clients:
    instances:
      client1:
        host: node
    settings:
      binary: /opt/client
      work_root: /tmp/work
  remote_cache:
    borrowed_groups:
      cache:
        ownership: borrowed
        dingo_binary: /opt/dingo
        expected_members:
        - 127.0.0.1:50020
        member_configs:
          127.0.0.1:50020:
            host: node
            config_file: /etc/cache.conf
`)
	c, e := LoadSelectionEnvironmentFile(suite, "local", "", env)
	if e != nil {
		t.Fatal(e)
	}
	if c.Groups[0].Clients[0].BaseConfig != "/etc/host-base.conf" {
		t.Fatal("binding didn't replace original config")
	}
	m := c.CacheGroups["cache"].MemberConfigs["127.0.0.1:50020"]
	if m.Endpoint.Host != "tester@example" || m.Endpoint.Helper != "/opt/helper" {
		t.Fatal("cache host not resolved", m)
	}
}

func TestCacheConfigNamedHostWithClientInstances(t *testing.T) {
	dir := t.TempDir()
	s := valid
	p := writeEnvFile(t, dir, "suite.yaml", s)
	e := writeEnvFile(t, dir, "env.yaml", `version: 1
environment:
  mode: managed
  driver: dingofs
  filesystem:
    mode: existing
    name: fs
  dingo_binary: /opt/dingo
  mds:
  - 127.0.0.1:6700
  hosts:
    node:
      address: tester@example
      remote_helper: /opt/helper
      base_config: /etc/base.conf
  clients:
    instances:
      client1:
        host: node
    settings:
      binary: /opt/client
      work_root: /tmp/work
  remote_cache:
    borrowed_groups:
      cache:
        ownership: borrowed
        dingo_binary: /opt/dingo
        expected_members:
        - 127.0.0.1:50020
        member_configs:
          127.0.0.1:50020:
            host: node
            config_file: /etc/cache.conf
`)
	cfg, err := LoadSelectionEnvironmentFile(p, "local", "", e)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.GroupCandidates["local"]) != 1 || cfg.CacheGroups["cache"].MemberConfigs["127.0.0.1:50020"].Endpoint.Host != "tester@example" {
		t.Fatal("client cache source resolution lost")
	}
	for _, g := range cfg.GroupCandidates["local"] {
		if g.Clients[0].BaseConfig != "/etc/base.conf" {
			t.Fatal("client base default lost")
		}
	}
}

func TestClientBaseOverrides(t *testing.T) {
	s := strings.Replace(valid, "      work_root:", "      base_config_overrides: {log_v: 1, log_level: INFO}\n      work_root:", 1)
	s = strings.Replace(s, "client1: {}", "client1: {base_config_overrides: {log_v: {from_env: CLIENT_V}}}", 1)
	s = strings.Replace(s, "  clients:", "  hosts: {node1: {address: tester@host, base_config_overrides: {log_v: 2, log_level: DEBUG}}}\n  clients:", 1)
	s = strings.Replace(s, "client1: {base_config_overrides:", "client1: {host: node1, base_config_overrides:", 1)
	c, err := Load(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLIENT_V", "3")
	flags, err := c.Groups[0].Clients[0].Overrides.Resolve("client1")
	if err != nil || flags["log_v"] != "3" || flags["log_level"] != "DEBUG" {
		t.Fatal(flags, err)
	}
	for _, bad := range []string{"{log_dir: /tmp}", "{log_v: null}", "{log_v: [1]}", "{log_v: {from_env: bad-name}}", "{flagfile: nested}"} {
		if _, err := Load(strings.NewReader(strings.Replace(s, "{log_v: 1, log_level: INFO}", bad, 1))); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestCacheEndpointOverridesValidation(t *testing.T) {
	nodes := map[string]cacheNodeDocument{"slot": {Binary: "/opt/cache", WorkRoot: "/tmp/cache", Overrides: configfile.Overrides{"listen_ip": {Literal: "127.0.0.1"}, "listen_port": {Literal: "51231"}}}}
	pools := map[string]cachePoolDocument{"test": {ClusterID: "test", GroupPrefix: "test", DingoBinary: "/opt/dingo", Nodes: []string{"slot"}}}
	got, err := validateCachePools(nodes, pools)
	if err != nil {
		t.Fatal(err)
	}
	n := got["test"].Nodes[0]
	if n.ListenIP != "127.0.0.1" || n.ListenPort != 51231 {
		t.Fatal(n)
	}
	slot := nodes["slot"]
	port := 51232
	slot.ListenPort = &port
	nodes["slot"] = slot
	if _, err = validateCachePools(nodes, pools); err == nil {
		t.Fatal("accepted conflicting port")
	}
	port = 51231
	slot.Overrides["group_name"] = configfile.Override{Literal: "existing-group"}
	nodes["slot"] = slot
	if _, err = validateCachePools(nodes, pools); err == nil {
		t.Fatal("accepted group identity override")
	}
}

func TestBuiltinInventoryLayers(t *testing.T) {
	data, err := os.ReadFile("../../configs/environments/40-dingostore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	raw := strings.Replace(string(data), "        conf: {}\n", "        base_config_overrides: {log_v: 2}\n", 1)
	doc, _, err := decodeEnvironment(strings.NewReader(raw), shared40)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.CacheNodes) == 0 {
		t.Fatal("missing nodes")
	}
	for id, n := range doc.CacheNodes {
		if n.BaseConfig != "templates/remote-cache.conf" || n.Overrides["log_v"].Literal != "2" {
			t.Fatalf("missing settings for %s", id)
		}
	}
	for _, bad := range []string{"builtin:missing", "builtin:../main", "builtin:"} {
		if validBase("client", bad) || validBase("cache", bad) {
			t.Fatal(bad)
		}
	}
}

func TestTemplateReferences(t *testing.T) {
	for _, component := range []string{"client", "cache"} {
		path := "templates/" + component + ".conf"
		if component == "cache" {
			path = "templates/remote-cache.conf"
		}
		current, err := configfile.BuiltinBase(component, path)
		if err != nil {
			t.Fatal(err)
		}
		if component == "cache" {
			old, err := configfile.BuiltinBase(component, "templates/cache.conf")
			if err != nil || string(old) != string(current) {
				t.Fatal("legacy cache.conf mismatch", err)
			}
		}
		legacy, err := configfile.BuiltinBase(component, "builtin:main")
		if err != nil || string(current) != string(legacy) {
			t.Fatalf("%s legacy template mismatch: %v", component, err)
		}
		for _, bad := range []string{"templates/../client.conf", "templates/" + component + "-missing.conf", "templates/templates.go", "./" + path} {
			if validBase(component, bad) {
				t.Fatalf("accepted %s", bad)
			}
		}
	}
	if validBase("client", "templates/remote-cache.conf") || validBase("cache", "templates/client.conf") {
		t.Fatal("accepted wrong component template")
	}
}

func TestComponentPathsAndOverrides(t *testing.T) {
	path := modifiedInventory(t, shared40, map[string]any{
		"managed.conf":                map[string]any{"cache_size_mb": 1024, "free_space_ratio": 0.2},
		"managed.paths.log_root":      "/logs/client",
		"managed.overrides":           map[string]any{"node40": map[string]any{"paths": map[string]string{"cache_root": "/data/client"}, "conf": map[string]int{"cache_size_mb": 512}}},
		"remote_cache.isolated.paths": map[string]string{"cache_root": "/data/remote"},
		"remote_cache.isolated.conf":  map[string]int{"log_v": 3},
	})
	for _, tc := range []struct{ host, value string }{{"node40", "512"}, {"node41", "1024"}} {
		p, err := PreviewConfig(path, PreviewOptions{Component: "client", Host: tc.host})
		if err != nil {
			t.Fatal(err)
		}
		if p["cache_size_mb"].Value != tc.value || p["free_space_ratio"].Value != "0.2" || !strings.HasPrefix(p["log_dir"].Value, "/logs/client/") || strings.HasPrefix(p["cache_dir"].Value, "/data/client/") != (tc.host == "node40") {
			t.Fatal(p)
		}
	}
	cfg, err := LoadSelectionEnvironmentFile("../../configs/suites/managed/filesystem/management.yaml", "", "integration", path)
	if err != nil {
		t.Fatal(err)
	}
	if c := cfg.Groups[0].Clients[0]; c.Paths.CacheRoot != "/data/client" || c.Overrides["cache_size_mb"].Literal != "512" {
		t.Fatal("lost managed overrides")
	}
	data, _, _, err := ProjectWorker(path, "node40", WorkerResources{Clients: []string{"client1"}, Pools: []string{"capacity-tests"}})
	if err != nil {
		t.Fatal(err)
	}
	f, _, err := decodeEnvironment(strings.NewReader(string(data)), "worker.yaml")
	if err != nil {
		t.Fatal(err)
	}
	c := f.Clients["client1"]
	n := f.CacheNodes["capacity-tests-slot1"]
	if c.Paths.CacheRoot != "/data/client" || c.Overrides["cache_size_mb"].Literal != "512" || n.Paths.CacheRoot != "/data/remote" || n.Overrides["log_v"].Literal != "3" {
		t.Fatal("worker paths or flags lost")
	}
}
func TestComponentRejectsUnsafeSettings(t *testing.T) {
	for k, v := range map[string]any{
		"managed.base_config_overrides": map[string]int{"log_v": 3},
		"managed.conf":                  map[string]string{"cache_dir": "/tmp"},
		"managed.overrides":             map[string]any{"node40-sunjj": map[string]any{}},
		"managed.paths.mount_root":      "/home/dingofs/mount_dingofs/test",
		"managed.paths.cache_root":      "/home/dingofs/dingofs-test/work/data",
		"managed.paths.log_root":        "../logs",
		"remote_cache.isolated.paths":   map[string]string{"mount_root": "/tmp/mnt"},
		"remote_cache.isolated.conf":    map[string]int{"listen_port": 1234},
	} {
		if err := ValidateInventory(modifiedInventory(t, shared40, map[string]any{k: v})); err == nil {
			t.Errorf("accepted %s", k)
		}
	}
}
func TestComponentPreviewRedaction(t *testing.T) {
	path := modifiedInventory(t, shared40, map[string]any{"managed.conf": map[string]any{"api_token": "fake-private", "log_v": map[string]string{"from_env": "NO_VALUE_NEEDED"}}})
	p, err := PreviewConfig(path, PreviewOptions{Component: "client"})
	if err != nil {
		t.Fatal(err)
	}
	if p["api_token"].Value != "[REDACTED]" || p["log_v"].Value != "[REDACTED]" {
		t.Fatal("unredacted")
	}
	if _, _, _, err := ProjectWorker(path, "node40", WorkerResources{Clients: []string{"client1"}}); err == nil {
		t.Fatal("forwarded confidential flags")
	}
}

func TestComponentProfilePreview(t *testing.T) {
	p, err := PreviewConfig(shared40, PreviewOptions{Component: "client", Profile: "no-cache"})
	if err != nil {
		t.Fatal(err)
	}
	if p["cache_store"].Value != "none" || p["cache_store"].Source != "profile.no-cache" || p["cache_size_mb"].Value != "102400" || p["cache_size_mb"].Source != "templates/client.conf" {
		t.Fatal(p)
	}
	data, err := os.ReadFile(shared40)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = decodeEnvironment(strings.NewReader(strings.Replace(string(data), "version: 4", "version: 5", 1)), shared40); err != nil {
		t.Fatal(err)
	}
}
