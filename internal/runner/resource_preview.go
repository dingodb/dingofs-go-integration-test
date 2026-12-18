package runner

import (
	"fmt"
	"maps"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"

	"dingofs-test/internal/environment"
)

// ResourcePreview is deliberately allowlisted. Never embed a whole ClientSpec,
// endpoint, override or lock state (these can contain private credentials).
type ResourcePreview struct {
	Access      string            `json:"access,omitempty"`
	Environment string            `json:"environment_id,omitempty"`
	LockSource  string            `json:"lock_source"`
	Bindings    []ResourceBinding `json:"bindings"`
}
type ResourceBinding struct {
	label             string
	Groups            []string             `json:"groups"`
	Mode              string               `json:"mode"`
	Clients           []ClientBinding      `json:"clients,omitempty"`
	Borrowed          []string             `json:"borrowed_groups,omitempty"`
	Pools             []string             `json:"isolated_pools,omitempty"`
	CacheAlternatives []CacheMemberBinding `json:"cache_alternatives,omitempty"`
	CacheMembers      []CacheMemberBinding `json:"cache_members,omitempty"`
}
type CacheMemberBinding struct {
	Pool     string `json:"pool"`
	Member   string `json:"member"`
	NodeID   string `json:"node_id"`
	Host     string `json:"host"`
	Endpoint string `json:"endpoint"`
	WorkRoot string `json:"work_root"`
}

type ClientBinding struct {
	Role      string `json:"role"`
	Host      string `json:"host"`
	Mount     string `json:"mount,omitempty"`
	WorkRoot  string `json:"work_root,omitempty"`
	PortRange [2]int `json:"port_range,omitzero"`
	Available int    `json:"available_ports,omitempty"`
	FixedPort int    `json:"fixed_port,omitempty"`
}

func newResourcePreview(cfg environment.Config) *ResourcePreview {
	p := &ResourcePreview{Environment: cfg.EnvironmentLock.ID, LockSource: "environment.lock.directory"}
	if cfg.EnvironmentLock.Remote != nil {
		p.LockSource = "ssh:" + cfg.EnvironmentLock.Remote.Name
	} else if cfg.EnvironmentLock.Directory == "" {
		p.LockSource = "DINGOFS_ENV_LOCK_DIR"
		if os.Getenv(p.LockSource) == "" {
			p.LockSource += " (unset)"
		}
	}
	return p
}

func (p *ResourcePreview) add(cfg environment.Config, g environment.GroupSpec, parallelJoint bool) {
	row := ResourceBinding{Mode: g.Mode, Groups: []string{g.ID}, label: cfg.GroupSources[g.ID].Group}
	if len(g.Clients) == 0 {
		row.Mode = "cache"
	}
	reserved := cfg.StaticClientPorts(g)
	for _, c := range g.Clients {
		h := c.HostName
		if h == "" {
			h = c.Host
		}
		if h == "" {
			h = "local"
		}
		client := ClientBinding{Host: h, Role: c.Role, Mount: c.Mount}
		if g.Mode == "managed" {
			client.WorkRoot = c.WorkRoot
			if client.WorkRoot == "" {
				client.WorkRoot = g.WorkRoot
			}
			if len(c.PortRange) == 2 {
				client.PortRange = [2]int(c.PortRange)
				client.Available = c.PortBudget(reserved)
			}
			client.FixedPort = c.DummyServerPort
		}
		row.Clients = append(row.Clients, client)
	}
	for _, b := range selectedCacheGroups(cfg, g) {
		row.Borrowed = append(row.Borrowed, b.Name)
	}
	for _, key := range slices.Sorted(maps.Keys(g.CacheResources)) {
		r := g.CacheResources[key]
		if r.Request.Mode != "isolated" {
			continue
		}
		row.Pools = append(row.Pools, fmt.Sprintf("%s × %d", r.Request.Pool, len(r.Request.Members)))
		members := r.Request.Members
		if parallelJoint {
			members = []string{members[0], members[0]}
		}
		for i, member := range members {
			n := r.Pool.Nodes[i]
			host := n.HostName
			if host == "" {
				host = inventoryHostLabel(n.Host)
			}
			endpoint := "运行时确定"
			if n.ListenIP != "" && n.ListenPort > 0 {
				endpoint = net.JoinHostPort(n.ListenIP, strconv.Itoa(n.ListenPort))
			}
			dest := &row.CacheMembers
			if parallelJoint && i > 0 {
				dest = &row.CacheAlternatives
			}
			*dest = append(*dest, CacheMemberBinding{Pool: r.Request.Pool, Member: member, NodeID: n.ID, Host: host, Endpoint: endpoint, WorkRoot: n.WorkRoot})
		}
	}
	slices.Sort(row.Borrowed)
	slices.Sort(row.Pools)
	p.mergeBinding(row)
}

func inventoryHostLabel(address string) string {
	if address == "" {
		return "local"
	}
	return address[strings.LastIndexByte(address, '@')+1:]
}

func (p *ResourcePreview) mergeBinding(row ResourceBinding) {
	for i, b := range p.Bindings {
		if b.Mode == row.Mode && slices.Equal(b.Clients, row.Clients) && slices.Equal(b.Borrowed, row.Borrowed) && slices.Equal(b.Pools, row.Pools) && slices.Equal(b.CacheMembers, row.CacheMembers) && slices.Equal(b.CacheAlternatives, row.CacheAlternatives) {
			p.Bindings[i].Groups = append(b.Groups, row.Groups...)
			return
		}
	}
	p.Bindings = append(p.Bindings, row)
}

// BatchResourceSummary groups matching resources across suite selections.
// Keep their original 1-based batch numbers, including gaps for blocked batches.
// All changes are made on copies so the underlying JSON plan stays intact.
func BatchResourceSummary(batches []*ResourcePreview) string {
	var merged []*ResourcePreview
	for i, p := range batches {
		if p == nil {
			continue
		}
		index := slices.IndexFunc(merged, func(m *ResourcePreview) bool {
			return m.Environment == p.Environment && m.LockSource == p.LockSource && m.Access == p.Access
		})
		if index < 0 {
			index = len(merged)
			merged = append(merged, &ResourcePreview{Environment: p.Environment, LockSource: p.LockSource, Access: p.Access})
		}
		for _, row := range p.Bindings {
			row.Groups = []string{fmt.Sprintf("%02d", i+1)}
			merged[index].mergeBinding(row)
		}
	}
	var out strings.Builder
	for _, p := range merged {
		out.WriteString(p.summary(true))
	}
	return out.String()
}

func (p *ResourcePreview) Summary() string { return p.summary(false) }

func (p *ResourcePreview) summary(batches bool) string {
	if p == nil || len(p.Bindings) == 0 {
		return ""
	}
	var b strings.Builder
	access := "独占"
	if p.Access == "shared" {
		access = "共享"
	}
	fmt.Fprintf(&b, "资源预览 · %s · %s使用 · 实际端口与挂载身份在线核验\n", p.Environment, access)
	for _, r := range p.Bindings {
		if batches {
			fmt.Fprintf(&b, "  %s · 批次 %s", r.Mode, strings.Join(r.Groups, "、"))
		} else {
			label := r.label
			if label == "" {
				label = r.Groups[0]
			}
			fmt.Fprintf(&b, "  %s · %s", r.Mode, label)
			if len(r.Groups) > 1 {
				fmt.Fprintf(&b, " 等 %d 个组合", len(r.Groups))
			}
		}
		switch r.Mode {
		case "attached":
			b.WriteString(" · 保留已有挂载，仅清理测试数据")
		case "managed":
			b.WriteString(" · 回收本次创建的客户端与挂载")
		case "cache":
			b.WriteString(" · 无客户端")
		}
		b.WriteByte('\n')
		for _, c := range r.Clients {
			fmt.Fprintf(&b, "    %s → %s", c.Role, c.Host)
			if c.Mount != "" {
				fmt.Fprintf(&b, " · 挂载 %s", c.Mount)
			}
			if c.WorkRoot != "" {
				fmt.Fprintf(&b, " · 工作根 %s", c.WorkRoot)
			}
			if c.PortRange[0] > 0 {
				fmt.Fprintf(&b, " · 端口范围 %d–%d，扣除预留后 %d 个", c.PortRange[0], c.PortRange[1], c.Available)
			}
			if c.FixedPort != 0 {
				fmt.Fprintf(&b, " · 固定端口 %d", c.FixedPort)
			}
			b.WriteByte('\n')
		}
		if len(r.Borrowed) > 0 {
			fmt.Fprintf(&b, "    保留借用组 %s\n", strings.Join(r.Borrowed, "，"))
		}
		if len(r.Pools) > 0 {
			fmt.Fprintf(&b, "    回收本次专用实例 %s\n", strings.Join(r.Pools, "，"))
			if len(r.CacheAlternatives) > 0 {
				fmt.Fprintln(&b, "      每组从以下独立槽位中选用一个")
			}
			for _, m := range slices.Concat(r.CacheMembers, r.CacheAlternatives) {
				fmt.Fprintf(&b, "      %s → %s · %s · %s · 工作根 %s\n", m.Member, m.Host, m.Endpoint, m.NodeID, m.WorkRoot)
			}
		}
	}
	return b.String()
}
