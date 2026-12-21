package runner

import (
	"testing"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
)

func TestSplitCacheBinding(t *testing.T) {
	cfg := environment.Config{CacheGroups: map[string]cachegroup.Spec{"shared-service": {Name: "shared-service"}}}
	g := environment.GroupSpec{Mode: "managed", Cases: []string{"cache.remote_group_isolation"},
		Clients:        []environment.ClientSpec{{Role: "client2", Profile: "reader"}, {Role: "client1", Profile: "writer"}},
		Profiles:       map[string]environment.ProfileSpec{"writer": {CacheGroup: "shared-service"}, "reader": {CacheGroup: "PLAN-ONLY-subject"}},
		CacheResources: map[string]cachegroup.Resource{"subject": {Request: cachegroup.Request{Mode: "isolated"}}}}
	bound := bindJointCache(g, "owned")
	for _, group := range []environment.GroupSpec{g, bound} {
		selected := selectedCacheGroups(cfg, group)
		if len(selected) != 1 || selected[0].Name != "shared-service" {
			t.Fatalf("expected only shared preflight: %+v", selected)
		}
	}
	if bound.Profiles["reader"].CacheGroup != "owned" || bound.Profiles["writer"].CacheGroup != "shared-service" || g.Profiles["reader"].CacheGroup != "PLAN-ONLY-subject" {
		t.Fatal("incorrect binding or input mutation")
	}
}
