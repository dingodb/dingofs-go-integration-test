package runner

import (
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"fmt"
	"sort"
)

// resourcePolicies is a read-only projection of the resolved configuration.
// It never selects resources or grants lifecycle capabilities.
func resourcePolicies(g environment.GroupSpec) []report.ResourcePolicy {
	var out []report.ResourcePolicy
	for _, c := range g.Clients {
		p := report.ResourcePolicy{Kind: "客户端", Name: c.Role, Source: "使用已有", Target: c.Mount, Scope: "外部维护", Cleanup: "外部管理；框架不卸载"}
		if g.Mode == "managed" {
			p.Source, p.Scope, p.Cleanup = "本次创建", "group", "框架回收；状态不明时保留并隔离"
			p.Target = c.WorkRoot
			if p.Target == "" {
				p.Target = g.WorkRoot
			}
		}
		if len(c.PortRange) == 2 {
			if c.DummyServerPort > 0 {
				p.Target += fmt.Sprintf("（运行时端口 %d）", c.DummyServerPort)
			} else {
				p.Target += fmt.Sprintf("（独立运行目录；端口范围 %d–%d，运行时分配）", c.PortRange[0], c.PortRange[1])
			}
		}
		if g.Mode == "attached" && c.HostName != "" {
			// Match the offline preview without exposing the SSH login.
			p.Target = c.HostName + ":" + p.Target
		} else if c.Host != "" {
			p.Target = c.Host + ":" + p.Target
		}
		out = append(out, p)
	}
	names := make([]string, 0, len(g.CacheResources))
	for name := range g.CacheResources {
		names = append(names, name)
	}
	sort.Strings(names)
	seen := map[string]bool{}
	for _, name := range names {
		r := g.CacheResources[name]
		p := report.ResourcePolicy{Kind: "分布式缓存", Name: name, Source: "使用已有", Scope: "外部维护", Cleanup: "外部管理；框架不回收"}
		if r.Request.Mode == "isolated" {
			p.Source, p.Scope, p.Target, p.Cleanup = "本次创建", r.Request.Scope, r.Pool.Name, "框架回收；不安全状态下保留，详见资源日志"
		} else if r.Borrowed != nil {
			p.Target = r.Borrowed.Name
			seen[p.Target] = true
		}
		out = append(out, p)
	}
	for _, c := range g.Clients {
		name := g.Profiles[c.Profile].CacheGroup
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, report.ResourcePolicy{Kind: "分布式缓存", Name: name, Source: "使用已有", Target: name, Scope: "外部维护", Cleanup: "外部管理；框架不回收"})
	}
	if len(g.Clients) > 0 {
		p := report.ResourcePolicy{Kind: "文件系统", Name: "filesystem", Source: "使用已有", Target: g.Filesystem, Scope: "外部维护", Cleanup: "外部管理；框架不删除"}
		if g.Mode == "attached" {
			p.Target = "从已有挂载观测；见挂载识别结果"
		} else if g.FilesystemLifecycle != nil && g.FilesystemLifecycle.Mode == "create" {
			p.Source, p.Scope, p.Target, p.Cleanup = "本次创建", "group", g.FilesystemLifecycle.NamePrefix+"（名称前缀）", "用例成功且客户端清理完成后删除；失败或状态不明时保留"
		}
		out = append(out, p)
	}
	return out
}
