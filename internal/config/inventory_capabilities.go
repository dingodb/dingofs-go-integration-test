package config

import (
	"fmt"
	"maps"
	"net"
	"slices"
	"strconv"
	"strings"
)

// Only counts and inventory aliases go into the report. Never include SSH
// addresses, access settings or configuration overrides.
type CacheCapability struct {
	Purpose   string   `json:"purpose"`
	Label     string   `json:"label"`
	Available int      `json:"available"`
	Required  int      `json:"required,omitempty"`
	Pools     []string `json:"pools,omitempty"`
}

type InventoryCheck struct {
	Attached int      `json:"required_attached_clients"`
	Managed  int      `json:"required_managed_hosts"`
	Missing  []string `json:"missing"`
}

func (i *InventorySummary) capabilities(file *environmentFileDocument, selection InventoryInit) error {
	var r templateRequirements
	var err error
	if selection.Config != "" || selection.Suite != "" || len(selection.Scope.Suites) > 0 {
		r, err = selection.requirements(file.workerBindings)
		if err != nil {
			return err
		}
		i.Check = &InventoryCheck{Attached: r.attached, Managed: r.managed, Missing: []string{}}
	}
	missing := func(msg string, args ...any) {
		if i.Check != nil {
			i.Check.Missing = append(i.Check.Missing, fmt.Sprintf(msg, args...))
		}
	}
	shared := CacheCapability{Purpose: "borrowed", Label: "已有缓存服务"}
	for _, g := range file.CacheGroups {
		shared.Available += len(g.ExpectedMembers)
	}
	for binding := range r.borrowed {
		if _, ok := file.CacheGroupBindings[binding]; !ok {
			missing("缺少已部署缓存组的借用绑定 %s", binding)
		}
	}
	i.Cache = append(i.Cache, shared)
	for _, purpose := range cachePurposes {
		c := CacheCapability{Purpose: purpose, Label: cachePurposeLabel(purpose)}
		for pool, size := range i.Pools {
			if purposeOf(pool) == purpose {
				c.Available += size
				c.Pools = append(c.Pools, pool)
			}
		}
		slices.Sort(c.Pools)
		for pool, count := range r.pools {
			if purposeOf(pool) == purpose {
				c.Required += count
			}
		}
		i.Cache = append(i.Cache, c)
	}
	if i.Check == nil {
		return nil
	}
	for _, route := range selection.Scope.Routes {
		if route.Worker != "" && file.workerBindings[route.Worker] == "" {
			missing("缺少 Worker 绑定，请配置 worker_bindings.%s", route.Worker)
		}
	}
	if r.needsLocalWriter {
		missing("client.crash 需要写端在 Worker 本地执行，请使用带本地客户端路由的 Run")
	}
	if len(i.Attached) < r.attached {
		missing("已有挂载需要 %d 个客户端，已配置 %d 个", r.attached, len(i.Attached))
	}
	if len(i.Managed) < r.managed {
		missing("动态客户端需要 %d 台主机，已配置 %d 台", r.managed, len(i.Managed))
	}
	for pool, count := range r.pools {
		physical := file.Environment.RemoteCache.physicalPool(pool)
		purpose := purposeOf(pool)
		nodes := i.Nodes[physical]
		if len(nodes) < count {
			if purpose == "joint" && len(nodes) == 0 && i.Pools[jointPool]+i.Pools[remoteOnlyPool] > 0 {
				missing("当前联合测试资源已绑定其他专用池，所选套件需要 %s", pool)
			} else if purpose == "" {
				missing("专用缓存池 %s 需要 %d 个成员，已配置 %d 个", pool, count, len(nodes))
			} else {
				missing("%s需要 %d 个端口，已配置 %d 个，请检查 %s.ports.%s", cachePurposeLabel(purpose), count, len(nodes), file.field(file.Environment.RemoteCache.isolatedPath()), purpose)
			}
		}
		for _, node := range nodes {
			if owner := r.owners[pool]; owner != "" && node.Host != owner {
				missing("Worker %s 无权使用 %s 上的缓存实例 %s", owner, node.Host, node.ID)
			}
			if r.fixtures[pool] && r.owners[pool] == "" && !slices.Contains(i.Workers, node.Host) {
				missing("磁盘夹具需要在 %s 登记 Worker", node.Host)
			}
		}
		if r.fixtures[pool] && len(nodes) == 0 && r.owners[pool] == "" {
			missing("磁盘夹具需要在容量测试所在主机登记 Worker")
		}
	}
	for name, clients := range r.workers {
		if !slices.Contains(i.Workers, name) {
			missing("缺少 Worker，请配置 workers.%s", name)
		}
		if clients && !slices.Contains(i.Managed, name) {
			missing("Worker %s 需要登记到 %s", name, file.field("managed.hosts"))
		}
	}
	slices.Sort(i.Check.Missing)
	i.Check.Missing = slices.Compact(i.Check.Missing)
	return nil
}

func (i InventorySummary) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "环境 %s · 离线资源清单，未连接主机\n已有挂载 %d 个 · 动态客户端主机 %d 台 · Worker %d 个\n", i.ID, len(i.Attached), len(i.Managed), len(i.Workers))
	if strings.HasPrefix(i.LockSource, "ssh:") {
		fmt.Fprintf(&b, "协调节点 %s\n", strings.TrimPrefix(i.LockSource, "ssh:"))
	}
	if i.MinIO != nil {
		fmt.Fprintf(&b, "动态创建文件系统 · MinIO %s · 桶 %s\n", i.MinIO.Endpoint, i.MinIO.Bucket)
	}
	b.WriteString("远程缓存能力\n")
	showNodes := func(name string) {
		for _, node := range i.Nodes[name] {
			ep := "运行时确定"
			if node.ListenIP != "" && node.ListenPort != 0 {
				ep = net.JoinHostPort(node.ListenIP, strconv.Itoa(node.ListenPort))
			}
			fmt.Fprintf(&b, "    %s · %s · %s\n", node.Host, ep, node.WorkRoot)
		}
	}
	for _, c := range i.Cache {
		fmt.Fprintf(&b, "  %s  ", c.Label)
		if c.Available == 0 {
			b.WriteString("未配置")
		} else if c.Purpose == "borrowed" {
			fmt.Fprintf(&b, "%s，共 %d 个成员", strings.Join(i.Borrowed, "、"), c.Available)
		} else {
			fmt.Fprintf(&b, "已配置 %d 个实例", c.Available)
		}
		if c.Required > 0 {
			fmt.Fprintf(&b, "，需要 %d 个", c.Required)
		}
		b.WriteByte('\n')
		for _, name := range c.Pools {
			showNodes(name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(i.Pools)) {
		if purposeOf(name) == "" {
			fmt.Fprintf(&b, "  自定义缓存池 %s\n", name)
			showNodes(name)
		}
	}
	if i.Check != nil {
		if len(i.Check.Missing) == 0 {
			b.WriteString("所选范围的资源数量与归属检查通过，执行条件以计划和在线预检为准。\n")
		} else {
			b.WriteString("所选范围缺少资源或归属不匹配\n")
			for _, msg := range i.Check.Missing {
				fmt.Fprintf(&b, "  - %s\n", msg)
			}
		}
	}
	return b.String()
}
