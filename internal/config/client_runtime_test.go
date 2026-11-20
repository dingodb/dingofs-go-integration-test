package config

import (
	"strings"
	"testing"
)

const dynamicClientsYAML = `version: 3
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
    settings:
      binary: /opt/client
      work_root: /tmp/client-runtime
      runtime:
        ports:
          range:
          - 12000
          - 12010
    instances: {client1: {}, client2: {}, client3: {}}
profiles:
  p:
    cache_store: none
    enable_cache: false
    enable_stage: false
    cache_group: ''
    vfs_data_writeback: false
groups:
  pair:
    clients:
      client1:
        profile: p
      client2:
        profile: p
    cases:
    - data.overwrite_visibility
`

func TestClientRuntimeRangeAndFixedOverride(t *testing.T) {
	cfg, e := Load(strings.NewReader(dynamicClientsYAML))
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range cfg.Groups[0].Clients {
		if len(c.PortRange) != 2 || c.DummyServerPort != 0 {
			t.Fatalf("unexpected allocation at load: %+v", c)
		}
	}
	s := strings.Replace(dynamicClientsYAML, "      client1:\n        profile: p", "      client1: {profile: p, dummy_server_port: 15000}", 1)
	cfg, e = Load(strings.NewReader(s))
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range cfg.Groups[0].Clients {
		if c.Role == "client1" && (c.DummyServerPort != 15000 || len(c.PortRange) != 0) {
			t.Fatal("fixed port lost")
		}
	}
	for _, bad := range []string{"[80, 12000]", "[12000, 11999]", "[12000]", "[12000, 65536]", "[12000.5, 12010]"} {
		if _, e = Load(strings.NewReader(strings.Replace(dynamicClientsYAML, "range:\n          - 12000\n          - 12010", "range: "+bad, 1))); e == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
	if _, e = Load(strings.NewReader(strings.Replace(dynamicClientsYAML, "mode: managed", "mode: attached", 1))); e == nil {
		t.Fatal("attached accepted runtime allocation")
	}
}

func TestClientRuntimeInventorySupportsCacheOnlySuite(t *testing.T) {
	input := strings.Replace(isolatedCacheYAML, "environment:\n", "environment:\n  mode: managed\n  clients: {settings: {runtime: {ports: {range: [12000, 12100]}}}, instances: {client1: {}, client2: {}, client3: {}}}\n", 1)
	cfg, e := Load(strings.NewReader(input))
	if e != nil {
		t.Fatal(e)
	}
	if len(cfg.Groups) != 1 || len(cfg.Groups[0].Clients) != 0 {
		t.Fatal("invented clients for cache-only suite")
	}
}
