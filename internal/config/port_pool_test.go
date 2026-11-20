package config

import (
	"go.yaml.in/yaml/v3"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFormalSuitesDeclareRolesOrExistingBindings(t *testing.T) {
	files, err := filepath.Glob("../../configs/suites/*/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var doc document
		if err = yaml.Unmarshal(b, &doc); err != nil {
			t.Fatal(err)
		}
		if _, err := ValidateFile(path, formalTestEnvironment(path)); err != nil {
			t.Fatalf("%s: invalid environment bindings: %v", path, err)
		}
		for name, g := range doc.Groups {
			for role, c := range g.Clients {
				if !numberedClientRole(role, len(g.Clients)) {
					t.Errorf("%s/%s/%s: client identity must be contiguous", path, name, role)
				}
				if !reflect.DeepEqual(c, clientDocument{Profile: c.Profile, Subdir: c.Subdir, SubdirSourceRole: c.SubdirSourceRole}) {
					t.Errorf("%s/%s/%s: endpoint must live in environment inventory", path, name, role)
				}
			}
		}
	}
}

func TestBoundPortRejectsConflictingGroupOverride(t *testing.T) {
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
  - 127.0.0.1:6700
  clients:
    instances:
      client1:
        dummy_server_port: 12345
      client2:
        dummy_server_port: 12345
    settings:
      binary: /opt/client
      work_root: /tmp/work
`)
	base := `version: 3
profiles:
  p: {cache_store: disk, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  first:
    clients: {client1: {profile: p, dummy_server_port: 12346}}
    cases: [fs.smoke]
`
	p := writeEnvFile(t, d, "suite.yaml", base)
	if _, err := ValidateFile(p, env); err == nil {
		t.Fatal("conflicting group port silently overridden")
	}
	base = strings.Replace(base, ", dummy_server_port: 12346", "", 1) + `  second:
    clients: {client1: {profile: p}, client2: {profile: p}}
    cases: [fs.smoke]
`
	p = writeEnvFile(t, d, "suite.yaml", base)
	if _, err := ValidateFile(p, env); err == nil {
		t.Fatal("distinct instances share one endpoint port")
	}
	base = strings.Replace(base, ", client2: {profile: p}", "", 1)
	p = writeEnvFile(t, d, "suite.yaml", base)
	if _, err := ValidateFile(p, env); err != nil {
		t.Fatal(err)
	}
}
