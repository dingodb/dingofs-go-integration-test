package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/sshcredentials"
)

func TestCoordinatorPinnedAcrossSelections(t *testing.T) {
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, q := range []struct{ env, name, addr string }{{shared16, "node16", "sunjj@10.220.32.16"}, {shared40, "node40", "dingofs@10.220.32.40"}} {
		s, err := EnvironmentAccess(q.env)
		if err != nil || s.Remote == nil || s.Remote.Name != q.name || s.Remote.Endpoint.Host != q.addr || s.Directory != "" {
			t.Fatal(q.name, err)
		}
		target, err := NewDevMountTarget(q.env, []DevMount{{Path: "/mnt/example"}})
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := target.Load(devSingle, "smoke", q.env, nil)
		if err != nil || cfg.EnvironmentLock.Location() != s.Location() {
			t.Fatal("projection lost coordinator", err)
		}
		direct := DirectAccess(s.ID, "/other", []DevMount{{Path: "/mnt/other", Worker: "other"}})
		if direct.Location() != s.Location() {
			t.Fatal("direct mount split from inventory")
		}
		inv, err := ReadRoutingInventory(q.env)
		if err != nil || inv.Lock == nil || inv.Lock.Location() != s.Location() {
			t.Fatal("routing lost coordinator", err)
		}
		s.Remote.Endpoint.Password = "password-marker"
		s.Remote.Endpoint.PasswordFile = "/secret-marker"
		data, err := json.Marshal(s)
		if err != nil || strings.Contains(string(data), "marker") {
			t.Fatal("exposed remote credentials")
		}
	}
}

func TestCoordinatorBeforeProjectionAndLocalDefault(t *testing.T) {
	t.Setenv("DINGOFS_ENV_LOCK_DIR", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	local := DirectAccess("sandbox", "", []DevMount{{Path: "/mnt/local"}})
	if local.Directory != filepath.Join(home, ".local/state/dingofs-test/locks") {
		t.Fatal(local)
	}
	e := &environmentDocument{ID: "new-site", Hosts: map[string]hostDocument{"b": {Address: "user@host2"}, "a": {Address: "user@host1"}}}
	bindCoordinator(e)
	if e.Lock.Remote.Name != "a" || e.Lock.Remote.Endpoint.Host != "user@host1" {
		t.Fatal("wrong coordinator")
	}
}

func isolateCredentialDirectory(t *testing.T) {
	t.Helper()
	// The catalog has priority over both inventory and directory credentials.
	// Pin an empty one so neither the shell nor a local checkout affects these fixtures.
	path := filepath.Join(t.TempDir(), "ssh.yaml")
	if err := os.WriteFile(path, []byte("version: 1\nhosts: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(sshcredentials.FileEnv, path)
	t.Setenv("DINGOFS_CREDENTIALS_DIR", "")
}

func TestClusterCredentialDirectory(t *testing.T) {
	isolateCredentialDirectory(t)
	dir := t.TempDir()
	raw := expandedFixture(t, shared40)
	inv := writeEnvFile(t, dir, "test.yaml", string(raw))
	catalog, err := os.ReadFile(filepath.Join(filepath.Dir(shared40), StorageFilename))
	if err != nil {
		t.Fatal(err)
	}
	writeEnvFile(t, dir, StorageFilename, string(catalog))
	private := filepath.Join(dir, "credentials", "40-dingofs")
	if err := os.MkdirAll(private, 0700); err != nil {
		t.Fatal(err)
	}
	name := "dingofs@10.220.32.40-22.password"
	path := writeEnvFile(t, private, name, "private-marker\n")
	check := func(want string) {
		t.Helper()
		r, err := ReadRoutingInventory(inv)
		if err != nil {
			t.Fatal(err)
		}
		if r.Hosts["node40"].PasswordFile != want || r.Lock.Remote.Endpoint.PasswordFile != want || r.Hosts["node41"].PasswordFile != "" {
			t.Fatal("wrong host or coordinator authentication")
		}
	}
	check(path)
	snapshot, _, _, err := ProjectWorker(inv, "node40", WorkerResources{Clients: []string{"client1"}})
	if err != nil || strings.Contains(string(snapshot), "private-marker") || strings.Contains(string(snapshot), ".password") || strings.Contains(string(snapshot), "credentials/") {
		t.Fatal("worker credential isolation", err)
	}
	hosts := map[string]hostDocument{"node40": {Address: "dingofs@10.220.32.40", SSHPort: new(int)}}
	*hosts["node40"].SSHPort = 2222
	if err := bindClusterCredentials(hosts, inv, "credentials/40-dingofs"); err != nil || hosts["node40"].SSHPasswordFile != "" {
		t.Fatal("port mismatch")
	}
	if err := bindClusterCredentials(hosts, inv, "../outside"); err == nil {
		t.Fatal("accepted traversal")
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadRoutingInventory(inv); err == nil {
		t.Fatal("accepted public password")
	}
	override := t.TempDir()
	t.Setenv("DINGOFS_CREDENTIALS_DIR", override)
	check(writeEnvFile(t, override, name, "override-marker\n"))
}

func TestSameIPLoginRoles(t *testing.T) {
	isolateCredentialDirectory(t)
	dir := t.TempDir()
	raw := expandedFixture(t, shared40)
	catalog, err := os.ReadFile(filepath.Join(filepath.Dir(shared40), StorageFilename))
	if err != nil {
		t.Fatal(err)
	}
	writeEnvFile(t, dir, StorageFilename, string(catalog))
	private := filepath.Join(dir, "credentials", "40-dingofs")
	if err := os.MkdirAll(private, 0700); err != nil {
		t.Fatal(err)
	}
	main := writeEnvFile(t, private, "dingofs@10.220.32.40-22.password", "default-marker")
	other := writeEnvFile(t, private, "sunjj@10.220.32.40-22.password", "second-marker")
	inv := writeEnvFile(t, dir, "test.yaml", string(raw))
	m, err := ReadDevModesForQuery(inv, "node40-sunjj")
	if err != nil || m.QueryEndpoint.PasswordFile != other || m.Mounts[0].Worker != "node40" {
		t.Fatalf("query override: %v", err)
	}
	if _, err := ReadDevModesForQuery(inv, "root@10.220.32.40"); err == nil {
		t.Fatal("unregistered login")
	}
	selected := strings.Replace(string(raw), "    dingo_binary:", "    dingo_query_host: node40-sunjj\n    dingo_binary:", 1)
	writeEnvFile(t, dir, "test.yaml", selected)
	cfg, err := LoadSelectionEnvironmentFile("../../configs/suites/consistency/namespace.yaml", "", "smoke", inv)
	if err != nil {
		t.Fatal(err)
	}
	g := cfg.Groups[0]
	if g.Clients[0].SSHPasswordFile != main || g.FilesystemLifecycle == nil || g.FilesystemLifecycle.QueryEndpoint.PasswordFile != other || cfg.EnvironmentLock.Remote.Endpoint.PasswordFile != main {
		t.Fatal("mixed management, client or lock logins")
	}
	for _, group := range cfg.CacheGroups {
		if group.QueryEndpoint.PasswordFile != other {
			t.Fatal("borrowed group query login")
		}
	}
	target, err := NewDevMountTarget(inv, []DevMount{{"node40", "/mnt/a"}, {"node40-sunjj", "/mnt/b"}})
	if err != nil {
		t.Fatal(err)
	}
	mounts, err := target.Load(devDual, "quick", inv, nil)
	if err != nil {
		t.Fatal(err)
	}
	clients := mounts.Groups[0].Clients
	if clients[0].SSHPasswordFile != main || clients[1].SSHPasswordFile != other || !target.MountPair().SameHost || !strings.Contains(target.MountPair().Summary(), "单机双客户端") {
		t.Fatal("mount login routing")
	}
	if _, err := NewDevMountTarget(inv, []DevMount{{"node40", "/mnt/a"}, {"node40-sunjj", "/mnt/a"}}); err == nil {
		t.Fatal("duplicate mount allowed")
	}
	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	m, err = ReadDevModes(inv)
	if err != nil || m.QueryEndpoint.Host != "sunjj@10.220.32.40" || m.QueryEndpoint.PasswordFile != "" {
		t.Fatal("another login's password reused")
	}
}
