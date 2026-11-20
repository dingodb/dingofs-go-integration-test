package config

import (
	"strings"
	"testing"
)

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
