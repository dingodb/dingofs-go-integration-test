package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const devInventoryFixture = `version: 3
environment:
  id: test
  driver: dingofs
  hosts:
    first: {address: test@first}
    second: {address: test@second, client_binary: /stable-v2, work_root: /data/work2, ssh_port: 2022}
    outsider: {address: test@outsider}
  mds: ["mds:6900"]
  dingo_binary: /bin/dingo
  filesystem:
    mode: create
    name_prefix: devtest
    s3:
      endpoint: http://s3:9000
      bucket: demo
      access_key: fixture-ak
      secret_key: fixture-sk
  managed:
    hosts: [first, second]
    binary: /stable
    work_root: /data/work
    port_range: [21001, 21009]
`

func TestDevTargetBindsAllRolesAndNoOtherHosts(t *testing.T) {
	p := filepath.Join(t.TempDir(), "inventory.yaml")
	if err := os.WriteFile(p, []byte(devInventoryFixture), 0600); err != nil {
		t.Fatal(err)
	}
	d := strings.Repeat("a", 64)
	s, err := NewDevTarget(p, "", d)
	if err != nil || s.Worker != "first" || s.Endpoint.Host != "test@first" {
		t.Fatalf("default worker: %v", err)
	}
	if _, err = NewDevTarget(p, "outsider", d); err == nil {
		t.Fatal("allowed undeclared execution host")
	}
	s, err = NewDevTarget(p, "second", d)
	if err != nil {
		t.Fatal(err)
	}
	if s.Endpoint.Host != "test@second" || s.Endpoint.Port != 2022 || s.Binary != "/data/work2/client-builds/"+d+"/dingo-client" {
		t.Fatal("wrong binary or SSH binding")
	}
	cfg, err := s.Load("../../configs/runs/selftest/quick.yaml", "quick", p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 1 || len(cfg.Groups[0].Clients) != 2 || len(cfg.Groups[0].Cases) != 6 {
		t.Fatal("unexpected plan")
	}
	for _, g := range append(cfg.Groups, cfg.GroupCandidates[cfg.Groups[0].ID]...) {
		if !g.FilesystemLifecycle.WaitForMDS {
			t.Fatal("devtest requires per-MDS filesystem readiness")
		}
		for _, c := range g.Clients {
			if c.HostName != "second" || c.Host != "test@second" || c.ClientBinary != s.Binary || c.BinarySHA256 != d {
				t.Errorf("%s not pinned to submitted binary", c.Role)
			}
		}
	}
	raw, err := json.Marshal(cfg)
	if err != nil || bytes.Contains(raw, []byte("fixture-")) {
		t.Fatal("private configuration exposed")
	}
	after, err := os.ReadFile(p)
	if err != nil || string(after) != devInventoryFixture {
		t.Fatal("rewrote station inventory")
	}
	if err := os.WriteFile(p, []byte(strings.Replace(devInventoryFixture, "mode: create", "mode: existing", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDevTarget(p, "", d); err == nil {
		t.Fatal("accepted existing filesystem")
	}
}

func TestPublicDevTargetProjectsOnlySelectedService(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DINGOFS_CREDENTIALS_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "minio.yaml"), []byte("s3_ak: fixture-ak\ns3_sk: fixture-sk\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct{ execution, service, worker, site, mds string }{
		{shared40, shared16, "node41", "16-tikv", "10.220.32.16:6910"},
		{shared16, shared40, "node17", "40-dingofs", "10.220.32.42:26900"},
		{shared16, shared16, "node16", "16-tikv", "10.220.32.16:6910"},
	} {
		target, err := NewDevTargetWithMDS(q.execution, q.service, q.worker, strings.Repeat("b", 64))
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := target.Load("../../configs/runs/selftest/full.yaml", "full", q.execution, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Groups) != 7 || cfg.EnvironmentLock.ID != target.ID || target.Service.ID != q.site {
			t.Fatal("wrong scopes")
		}
		for _, g := range cfg.Groups {
			wantHealth, wantStop, wantUnmount := 15*time.Second, 10*time.Second, 2*time.Second
			if q.execution == shared40 {
				wantHealth, wantStop, wantUnmount = time.Minute, 30*time.Second, 10*time.Second
			}
			if g.Lifecycle.HealthTimeout != wantHealth || g.Lifecycle.StopTimeout != wantStop || g.Lifecycle.UnmountTimeout != wantUnmount {
				t.Fatalf("Dev lifecycle must come from the execution inventory %s: %+v", q.execution, g.Lifecycle)
			}
			if g.MDS[0] != q.mds || g.FilesystemLifecycle.Mode != "create" || g.FilesystemLifecycle.Name != "" || len(g.CacheResources) > 0 || g.ClientBaseConfig != "" {
				t.Fatal("inherited site settings")
			}
			for _, c := range g.Clients {
				if c.HostName != q.worker || c.ClientBinary != target.Binary {
					t.Fatal("incorrect client binding")
				}
			}
		}
		for _, v := range []string{"dingofs-main-auto", "dingofs-devtest16-minio", "client-gn-auto", "remote_cache", "base_config:"} {
			if bytes.Contains(target.snapshot, []byte(v)) {
				t.Errorf("retained %s", v)
			}
		}
	}
}

func TestServiceCannotUseExecutionCredentials(t *testing.T) {
	path := modifiedInventory(t, shared16, map[string]any{"minio.s3.credentials_file": "does-not-exist"})
	if _, err := NewDevTargetWithMDS(shared40, path, "node41", strings.Repeat("b", 64)); err == nil || !strings.Contains(err.Error(), "MinIO credentials") {
		t.Fatal(err)
	}
}
