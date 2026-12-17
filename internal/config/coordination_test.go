package config

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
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
