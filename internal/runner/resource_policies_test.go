package runner

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/filesystem"
	"strings"
	"testing"
)

func TestResourcePoliciesRespectOwnership(t *testing.T) {
	g := environment.GroupSpec{Mode: "attached", Clients: []environment.ClientSpec{{Role: "client1", Mount: "/mnt/test"}}}
	p := resourcePolicies(g)
	if len(p) != 2 || p[0].Source != "使用已有" || p[0].Target != "/mnt/test" || !strings.Contains(p[0].Cleanup, "不卸载") {
		t.Fatalf("borrowed ownership: %+v", p)
	}
	g.Mode = "managed"
	g.WorkRoot = "/tmp/work"
	g.Filesystem = ""
	g.FilesystemLifecycle = &filesystem.Spec{Mode: "create", NamePrefix: "test"}
	p = resourcePolicies(g)
	if p[0].Source != "本次创建" || p[0].Scope != "group" || p[0].Target != "/tmp/work" || !strings.Contains(p[1].Cleanup, "失败") {
		t.Fatalf("created ownership: %+v", p)
	}
	if g.Clients[0].Mount != "/mnt/test" || g.Filesystem != "" {
		t.Fatal("projection changed configuration")
	}
	if len(resourcePolicies(environment.GroupSpec{})) != 0 {
		t.Fatal("invented resources for client-free group")
	}
}

func TestResourcePoliciesCacheOnlyAndSharedProfile(t *testing.T) {
	g := environment.GroupSpec{CacheResources: map[string]cachegroup.Resource{
		"subject": {Request: cachegroup.Request{Mode: "isolated", Scope: "case"}, Pool: cachegroup.Pool{Name: "capacity"}},
	}}
	p := resourcePolicies(g)
	if len(p) != 1 || p[0].Kind != "分布式缓存" || p[0].Scope != "case" || p[0].Target != "capacity" {
		t.Fatalf("pure cache: %+v", p)
	}
	g.CacheResources = map[string]cachegroup.Resource{"shared": {Request: cachegroup.Request{Mode: "borrowed"}, Borrowed: &cachegroup.Spec{Name: "shared"}}}
	g.Mode = "managed"
	g.Clients = []environment.ClientSpec{{Role: "client1", Profile: "remote"}, {Role: "client2", Profile: "remote"}}
	g.Profiles = map[string]environment.ProfileSpec{"remote": {CacheGroup: "shared"}}
	p = resourcePolicies(g)
	count := 0
	for _, r := range p {
		if r.Kind == "分布式缓存" {
			count++
			if r.Source != "使用已有" || !strings.Contains(r.Cleanup, "不回收") {
				t.Fatalf("borrowed cache: %+v", r)
			}
		}
	}
	if count != 1 {
		t.Fatalf("duplicate shared cache: %+v", p)
	}
}
