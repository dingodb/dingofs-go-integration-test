package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeEnvFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if e := os.WriteFile(p, []byte(body), 0600); e != nil {
		t.Fatal(e)
	}
	return p
}

func TestEnvironmentClientsNestedSchema(t *testing.T) {
	d := t.TempDir()
	suite := writeEnvFile(t, d, "suite.yaml", `version: 3
groups:
  dev:
    clients: {client1: {}}
    cases: [fs.smoke]
`)
	attached := writeEnvFile(t, d, "attached.yaml", `version: 1
environment:
  mode: attached
  driver: dingofs
  clients:
    settings:
      lifecycle: {cleanup_timeout: 5m}
    instances:
      client1: {mount: /mnt/fs}
`)
	cfg, err := LoadSelectionEnvironmentFile(suite, "dev", "", attached)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Groups[0].Clients[0].Mount; got != "/mnt/fs" {
		t.Fatalf("mount=%q", got)
	}

	managedSuite := writeEnvFile(t, d, "managed-suite.yaml", `version: 3
profiles:
  local: {cache_store: none, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  dev:
    clients: {client1: {profile: local}, client2: {profile: local}}
    cases: [data.overwrite_visibility]
`)
	managed := writeEnvFile(t, d, "managed.yaml", `version: 1
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fs}
  mds: ['127.0.0.1:6700']
  dingo_binary: /opt/dingo
  clients:
    settings:
      binary: /opt/dingo-client
      work_root: /tmp/work
      runtime: {ports: {range: [12000, 12100]}}
      lifecycle: {health_timeout: 60s, unmount_timeout: 10s, stop_timeout: 30s, cleanup_timeout: 5m}
    instances: {client1: {}, client2: {}, client3: {}}
`)
	cfg, err = LoadSelectionEnvironmentFile(managedSuite, "dev", "", managed)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Groups[0].ClientBinary != "/opt/dingo-client" || cfg.Groups[0].WorkRoot != "/tmp/work" || cfg.Groups[0].Lifecycle.HealthTimeout != 60*time.Second {
		t.Fatalf("unexpected managed client settings: %+v", cfg.Groups[0])
	}
}

func TestEnvironmentRejectsLegacyResourceLayouts(t *testing.T) {
	d := t.TempDir()
	inputs := map[string]struct{ body, destination string }{
		"top-level hosts":          {"environment: {mode: attached, driver: dingofs}\nhosts: {}\n", "environment.hosts"},
		"top-level clients":        {"environment: {mode: attached, driver: dingofs}\nclients: {}\n", "environment.clients.instances"},
		"top-level slots":          {"environment: {mode: attached, driver: dingofs}\nclient_slots: {}\n", "client_slots is removed"},
		"top-level cache":          {"environment: {mode: attached, driver: dingofs}\nremote_cache: {}\n", "environment.remote_cache"},
		"top-level preparation":    {"environment: {mode: attached, driver: dingofs}\npreparation: {}\n", "environment.preparation"},
		"client mounts":            {"environment: {mode: attached, driver: dingofs, clients: {mounts: {}}}\n", "environment.clients.instances"},
		"old defaults container":   {"environment: {mode: managed, driver: dingofs, clients: {defaults: {binary: /opt/client}}}\n", "environment.clients.settings"},
		"direct settings":          {"environment: {mode: managed, driver: dingofs, clients: {binary: /opt/client}}\n", "environment.clients.settings.binary"},
		"legacy environment field": {"environment: {mode: managed, driver: dingofs, client_binary: /opt/client}\n", "environment.clients.settings.binary"},
	}
	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			path := writeEnvFile(t, d, name+".yaml", input.body)
			if _, _, err := readEnvironment(path); err == nil {
				t.Fatal("legacy resource layout accepted")
			} else if !strings.Contains(err.Error(), input.destination) {
				t.Fatalf("error %q does not identify destination %q", err, input.destination)
			}
		})
	}
}

func TestExplicitEnvironmentReplacesMissingReference(t *testing.T) {
	d := t.TempDir()
	p := writeEnvFile(t, d, "suite.yaml", `version: 3
environment_file: ../missing.yaml
groups:
  dev:
    clients: {client1: {}}
    cases: [fs.smoke]
`)
	e := writeEnvFile(t, d, "personal.yaml", `version: 1
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1:
        mount: /mnt/myfs
`)
	c, err := LoadSelectionEnvironmentFile(p, "dev", "", e)
	if err != nil {
		t.Fatal(err)
	}
	if c.Groups[0].Clients[0].Mount != "/mnt/myfs" || c.EnvironmentSource.Path != e || c.EnvironmentSource.SHA256 == "" {
		t.Fatalf("%+v", c)
	}
}
func TestEnvironmentSupportsBothClientModes(t *testing.T) {
	d := t.TempDir()
	p := writeEnvFile(t, d, "suite.yaml", `version: 3
profiles:
  local: {cache_store: disk, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  dev:
    mode: attached
    clients: {client1: {}}
    cases: [fs.smoke]
  qa:
    mode: managed
    clients: {client1: {profile: local}}
    cases: [fs.smoke]
suites:
  all: {groups: [dev, qa]}
`)
	e := writeEnvFile(t, d, "personal.yaml", `version: 1
environment:
  mode: attached
  driver: dingofs
  filesystem:
    mode: existing
    name: fs
  dingo_binary: /opt/dingo
  mds:
  - 127.0.0.1:6700
  clients:
    instances:
      client1:
        mount: /mnt/fs
    settings:
      binary: /opt/dingo-client
      work_root: /tmp/test-work
`)
	c, err := LoadSelectionEnvironmentFile(p, "", "all", e)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Groups) != 2 || c.Groups[0].Mode != "attached" || c.Groups[1].Mode != "managed" {
		t.Fatalf("%+v", c)
	}
	if c.Groups[0].Clients[0].Mount != "/mnt/fs" {
		t.Fatal(c.Groups[0].Clients)
	}
}
func TestAttachedClientMatchesRunningComponent(t *testing.T) {
	d := t.TempDir()
	suite := writeEnvFile(t, d, "suite.yaml", `version: 3
groups:
  dev:
    clients: {client1: {}}
    cases: [fs.smoke]
`)
	env := writeEnvFile(t, d, "env.yaml", `environment:
  mode: attached
  driver: dingofs
  preparation:
    cluster_id: qa
    adapter:
    - /opt/upgrade-adapter
    components:
    - id: mds
      kind: server
      target_version: v2
    - id: cache
      kind: cache
      target_version: v2
    - id: client-existing
      kind: client
      target_version: v2
      client_state: running
      mount: /mnt/fs
    - id: client-package
      kind: client
      target_version: v2
      client_state: prepared
      binary: /opt/dingo-client
  clients:
    instances:
      client1:
        mount: /mnt/fs
        component_id: client-existing
`)
	cfg, err := LoadSelectionEnvironmentFile(suite, "dev", "", env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Preparation == nil || cfg.Groups[0].Clients[0].ComponentID != "client-existing" {
		t.Fatal("running component ownership lost")
	}
}

func TestEnvironmentRejectsUninventoriedClient(t *testing.T) {
	d := t.TempDir()
	p := writeEnvFile(t, d, "suite.yaml", `version: 3
groups:
  dev:
    clients: {client1: {}}
    cases: [fs.smoke]
`)
	e := writeEnvFile(t, d, "env.yaml", `version: 1
environment:
  mode: attached
  driver: dingofs
  preparation:
    cluster_id: qa
    adapter:
    - /opt/adapter
    components:
    - id: mds
      kind: server
      target_version: v2
  clients:
    instances:
      client1:
        mount: /mnt/fs
        component_id: unknown
`)
	if _, err := LoadSelectionEnvironmentFile(p, "dev", "", e); err == nil {
		t.Fatal("unknown client accepted")
	}
}

func TestEnvironmentPortBindingsReusableAcrossSequentialGroups(t *testing.T) {
	d := t.TempDir()
	p := writeEnvFile(t, d, "suite.yaml", `version: 3
profiles:
  local: {cache_store: disk, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  first:
    clients: {client1: {profile: local}, client2: {profile: local}}
    cases: [data.overwrite_visibility]
  second:
    clients: {client1: {profile: local}, client2: {profile: local}}
    cases: [data.overwrite_visibility]
suites:
  all: {groups: [first, second]}
`)
	e := writeEnvFile(t, d, "env.yaml", `version: 1
environment:
  mode: managed
  driver: dingofs
  filesystem:
    mode: existing
    name: fs
  dingo_binary: /opt/dingo
  mds:
  - 127.0.0.1:6700
  clients:
    instances:
      client1:
        dummy_server_port: 12345
      client2:
        dummy_server_port: 12346
    settings:
      binary: /opt/client
      work_root: /tmp/work
`)
	c, err := LoadSelectionEnvironmentFile(p, "", "all", e)
	if err != nil || len(c.Groups) != 2 {
		t.Fatalf("%+v %v", c, err)
	}
}
func TestMixedModeStillRejectsInvalidSuiteName(t *testing.T) {
	d := t.TempDir()
	p := writeEnvFile(t, d, "suite.yaml", `version: 3
environment: {mode: attached, driver: dingofs}
groups:
  dev:
    mode: attached
    clients: {client1: {mount: /mnt/fs}}
    cases: [fs.smoke]
suites:
  '../unsafe': {groups: [dev]}
`)
	if _, err := ValidateFile(p, ""); err == nil {
		t.Fatal("invalid suite accepted")
	}
}

func TestManagedProgramMustMatchPreparedComponent(t *testing.T) {
	d := t.TempDir()
	p := writeEnvFile(t, d, "suite.yaml", `version: 3
profiles:
  local: {cache_store: disk, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  qa:
    client_binary: /opt/old-client
    clients: {client1: {profile: local}}
    cases: [fs.smoke]
`)
	e := writeEnvFile(t, d, "env.yaml", `version: 1
environment:
  mode: managed
  driver: dingofs
  filesystem:
    mode: existing
    name: fs
  dingo_binary: /opt/dingo
  mds:
  - 127.0.0.1:6700
  preparation:
    cluster_id: qa
    adapter:
    - /opt/adapter
    components:
    - id: client
      kind: client
      target_version: new
      client_state: prepared
      binary: /opt/new-client
  clients:
    instances:
      client1:
        component_id: client
    settings:
      binary: /opt/new-client
      work_root: /tmp/work
`)
	if _, err := LoadSelectionEnvironmentFile(p, "qa", "", e); err == nil {
		t.Fatal("different client program accepted")
	}
}

func TestEnvironmentOptionalVersion(t *testing.T) {
	for _, tt := range []struct {
		name, prefix string
		valid        bool
	}{
		{"omitted", "", true},
		{"legacy", "version: 1\n", true},
		{"zero", "version: 0\n", false},
		{"legacy-shape-under-v2", "version: 2\n", false},
		{"legacy-shape-under-v3", "version: 3\n", false},
		{"unsupported", "version: 4\n", false},
		{"negative", "version: -1\n", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := t.TempDir()
			suite := writeEnvFile(t, d, "suite.yaml", "version: 3\ngroups:\n  dev:\n    clients: {client1: {}}\n    cases: [fs.smoke]\n")
			env := writeEnvFile(t, d, "environment.yaml", tt.prefix+"environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/myfs}}}}\n")
			c, err := LoadSelectionEnvironmentFile(suite, "dev", "", env)
			if (err == nil) != tt.valid {
				t.Fatalf("valid=%t, err=%v", tt.valid, err)
			}
			if tt.valid && c.Groups[0].Clients[0].Mount != "/mnt/myfs" {
				t.Fatalf("unexpected mount: %+v", c)
			}

			envDir := filepath.Join(d, "configs", "environments")
			suiteDir := filepath.Join(d, "configs", "suites")
			for _, dir := range []string{envDir, suiteDir} {
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
			}
			writeEnvFile(t, envDir, "env.yaml", tt.prefix+"environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/myfs}}}}\n")
			referenced := writeEnvFile(t, suiteDir, "suite.yaml", "version: 3\nenvironment_file: ../environments/env.yaml\ngroups:\n  dev:\n    clients: {client1: {}}\n    cases: [fs.smoke]\n")
			c, err = LoadGroupFile(referenced, "dev")
			if (err == nil) != tt.valid {
				t.Fatalf("referenced valid=%t, err=%v", tt.valid, err)
			}
			if tt.valid && c.Groups[0].Clients[0].Mount != "/mnt/myfs" {
				t.Fatalf("unexpected referenced mount: %+v", c)
			}
		})
	}
}
