package config

import (
	"testing"

	"dingofs-test/internal/cachegroup"
)

func TestSplitCacheRequests(t *testing.T) {
	shared, subject := "shared", "subject"
	pools := map[string]cachegroup.Pool{"pool": {Nodes: []cachegroup.Node{{ID: "node"}}}}
	borrowed := map[string]cachegroup.Spec{"existing": {Name: "existing"}}
	for _, tc := range []struct {
		name, a, b string
		invalid    bool
	}{
		{"split", "fill", "lazy", false},
		{"both isolated", "lazy", "lazy", true},
		{"both shared", "fill", "fill", true},
		{"reversed", "lazy", "fill", true},
		{"missing binding", "fill", "lazy", true},
		{"mixed cases", "fill", "lazy", true},
		{"other case", "fill", "lazy", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := groupDocument{Cases: []string{"cache.remote_group_isolation"}, Clients: map[string]clientDocument{"client1": {Profile: tc.a}, "client2": {Profile: tc.b}}, Resources: resourceDocument{Cache: map[string]cacheRequestDocument{"subject": {Mode: "isolated", Pool: "pool", Scope: "group", Members: []string{"member1"}, InitialOnline: []string{"member1"}}}}}
			d := document{Environment: &environmentDocument{Mode: "managed"}, CacheGroupBindings: map[string]string{"shared": "existing"}, Profiles: map[string]profileDocument{"fill": {CacheGroupRef: &shared}, "lazy": {CacheGroupRef: &subject}}}
			switch tc.name {
			case "missing binding":
				d.CacheGroupBindings = nil
			case "mixed cases":
				g.Cases = append(g.Cases, "cache.remote_node_reuse")
			case "other case":
				g.Cases[0] = "cache.remote_node_reuse"
			}
			got, e := validateCacheRequests(g, d, pools, borrowed)
			if (e != nil) != tc.invalid {
				t.Fatalf("unexpected result: %v, %v", got, e)
			}
		})
	}
}
