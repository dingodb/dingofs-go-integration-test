package runner

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"testing"
)

func TestCacheOverrideEndpointForRun(t *testing.T) {
	t.Setenv("TEST_CACHE_PORT", "51231")
	pool := cachegroup.Pool{Name: "p", Nodes: []cachegroup.Node{{ID: "slot", ListenIP: "127.0.0.1"}}, Overrides: map[string]configfile.Overrides{"slot": {"listen_port": {FromEnv: "TEST_CACHE_PORT"}, "log_v": {Literal: "0"}}}}
	cfg := environment.Config{CachePools: map[string]cachegroup.Pool{"p": pool}, Groups: []environment.GroupSpec{{CacheResources: map[string]cachegroup.Resource{"cache": {Pool: pool}}}}}
	if err := resolveOverrides(&cfg); err != nil {
		t.Fatal(err)
	}
	got := cfg.Groups[0].CacheResources["cache"].Pool
	if got.Nodes[0].ListenPort != 51231 || got.OverrideFlags["slot"]["log_v"] != "0" {
		t.Fatal(got)
	}
	t.Setenv("TEST_CACHE_PORT", "51232")
	if err := resolveOverrides(&cfg); err == nil {
		t.Fatal("accepted conflicting port")
	}
}
