package config

import (
	"crypto/sha256"
	"dingofs-test/internal/configfile"
	"fmt"
	"maps"
	"net"
	"slices"
	"strconv"

	"dingofs-test/internal/drivers/posix"
)

// Resource names in suites and worker allowlists remain independent of the
// public inventory. A compact joint allocation can serve either suite dialect.
const (
	memberPool     = "member-tests"
	jointPool      = "lifecycle-tests"
	remoteOnlyPool = "remote-only-test"
	capacityPool   = "capacity-tests"
)

var cachePurposes = []string{"members", "joint", "capacity"}

func purposeOf(pool string) string {
	switch pool {
	case memberPool:
		return "members"
	case jointPool, remoteOnlyPool:
		return "joint"
	case capacityPool:
		return "capacity"
	}
	return ""
}

func poolFor(purpose string) string {
	switch purpose {
	case "members":
		return memberPool
	case "joint":
		return jointPool
	case "capacity":
		return capacityPool
	}
	return ""
}

type borrowedCacheV3 struct {
	Group   string   `yaml:"group"`
	Members []string `yaml:"members"`
}

type isolatedCacheV3 struct {
	Startup    configfile.Startup         `yaml:"startup,omitempty" json:"startup,omitzero"`
	Paths      configfile.Paths           `yaml:"paths"`
	Conf       configfile.Overrides       `yaml:"conf"`
	BaseConfig string                     `yaml:"base_config"`
	Overrides  configfile.Overrides       `yaml:"base_config_overrides"`
	Host       string                     `yaml:"host"`
	ListenIP   string                     `yaml:"listen_ip"`
	WorkRoot   string                     `yaml:"work_root"`
	Ports      map[string][]int           `yaml:"ports"`
	Existing   map[string]existingCacheV3 `yaml:"existing"`
}

// Existing deployments can pin their old physical identities without
// changing suite names, lease keys, data directories or recovery evidence.
// The old nodes format always assigned members in lexical order by ID.
type existingCacheV3 struct {
	Pool        string            `yaml:"pool"`
	GroupPrefix string            `yaml:"group_prefix"`
	Nodes       map[string]string `yaml:"nodes"`
	WorkRoot    string            `yaml:"work_root"`
	NodeIDs     []string          `yaml:"node_ids"`
}

func cachePrefix(id, purpose string) string {
	name := "test-" + id + "-" + purpose
	if len(name) > 40 || !cacheGroupPattern.MatchString(name) {
		sum := sha256.Sum256([]byte(id))
		name = fmt.Sprintf("test-%x-%s", sum[:8], purpose)
	}
	return name
}

func (c *cacheLayoutV3) expandBorrowed(f *environmentFileDocument, out *cacheLayoutDocument) error {
	b := c.Borrowed
	if b == nil {
		return nil
	}
	if !cacheGroupPattern.MatchString(b.Group) || !posix.SafeName(b.Group) {
		return f.problem("remote_cache.borrowed.group", "expected a valid deployed group name")
	}
	if len(b.Members) == 0 {
		return f.problem("remote_cache.borrowed.members", "declare at least one deployed endpoint")
	}
	seen := map[string]bool{}
	for index, endpoint := range b.Members {
		host, port, err := net.SplitHostPort(endpoint)
		n, parseErr := strconv.Atoi(port)
		ip := net.ParseIP(host)
		if err != nil || parseErr != nil || ip == nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
			return f.problem("remote_cache.borrowed.members", "invalid IP:port at position %d", index+1)
		}
		canonical := net.JoinHostPort(ip.String(), port)
		if seen[canonical] {
			return f.problem("remote_cache.borrowed.members", "duplicate endpoint at position %d", index+1)
		}
		seen[canonical] = true
	}
	if _, ok := out.Bindings["shared"]; ok {
		return f.problem("remote_cache.borrowed", "already declared in remote_cache.bindings.shared")
	}
	if _, ok := out.BorrowedGroups[b.Group]; ok {
		return f.problem("remote_cache.borrowed.group", "group already declared in remote_cache.borrowed_groups")
	}
	if out.Bindings == nil {
		out.Bindings = map[string]string{}
	}
	if out.BorrowedGroups == nil {
		out.BorrowedGroups = map[string]cacheGroupDocument{}
	}
	out.Bindings["shared"] = b.Group
	out.BorrowedGroups[b.Group] = cacheGroupDocument{ExpectedMembers: b.Members}
	return nil
}

func (c *cacheLayoutDocument) isolatedPath() string {
	if c != nil && c.legacyManaged {
		return "remote_cache.managed"
	}
	return "remote_cache.isolated"
}

func (c *cacheLayoutV3) expandIsolated(f *environmentFileDocument, out *cacheLayoutDocument) error {
	m := c.Isolated
	if m == nil {
		m = c.LegacyManaged
	}
	if m == nil {
		return nil
	}
	key := out.isolatedPath()
	if err := normalizeComponent("cache", &m.Paths, &m.WorkRoot, m.Conf, &m.Overrides); err != nil {
		return f.problem(key, "%v", err)
	}
	defaults := poolDefaults{Host: m.Host, ListenIP: m.ListenIP, WorkRoot: m.WorkRoot}
	if err := f.validatePoolFields(key, defaults); err != nil {
		return err
	}
	if m.Host == "" || m.ListenIP == "" {
		return f.problem(key, "specify host and listen_ip for dedicated test instances")
	}
	if len(m.Ports) == 0 {
		return f.problem(key+".ports", "declare ports for members, joint or capacity")
	}
	if !cleanConfigPath(c.Binary) {
		return f.problem("remote_cache.binary", "expected a clean absolute path to the cache binary")
	}
	if out.ClusterID == "" {
		out.ClusterID = f.Environment.ID
	}
	if out.IsolatedPools == nil {
		out.IsolatedPools = map[string]isolatedPoolDocument{}
	}
	for purpose := range m.Existing {
		if _, ok := m.Ports[purpose]; !ok {
			return f.problem(key+".existing."+purpose, "missing corresponding ports")
		}
	}
	used := map[int]string{}
	for _, purpose := range slices.Sorted(maps.Keys(m.Ports)) {
		field := key + ".ports." + purpose
		name := poolFor(purpose)
		if name == "" {
			return f.problem(field, "unknown purpose, choose members, joint or capacity")
		}
		for pool := range c.Pools {
			if purposeOf(pool) == purpose {
				return f.problem(field, "already declared in remote_cache.isolated_pools.%s", pool)
			}
		}
		ports := m.Ports[purpose]
		if len(ports) == 0 {
			return f.problem(field, "declare at least one dedicated port")
		}
		for i, port := range ports {
			if port < 1024 || port > 65535 {
				return f.problem(field, "port at position %d must be within [1024,65535]", i+1)
			}
			if prev := used[port]; prev != "" {
				return f.problem(field, "port %d is already reserved by %s.ports.%s", port, key, prev)
			}
			used[port] = purpose
		}
		spec := isolatedPoolV3{GroupPrefix: cachePrefix(f.Environment.ID, purpose), Ports: ports}
		existing, pinned := m.Existing[purpose]
		oldKey := key + ".existing." + purpose
		if pinned {
			if existing.Pool != "" {
				if purposeOf(existing.Pool) != purpose {
					return f.problem(oldKey+".pool", "pool does not match %s", purpose)
				}
				name = existing.Pool
			}
			if err := existing.apply(f, oldKey, &spec); err != nil {
				return err
			}
		} else if m.WorkRoot == "" {
			return f.problem(key+".work_root", "specify the dedicated parent directory for %s", purpose)
		}
		p := isolatedPoolDocument{GroupPrefix: spec.GroupPrefix}
		if err := spec.expandPorts(f, purpose, key, defaults, &p); err != nil {
			return err
		}
		for id, n := range p.Nodes {
			n.Startup = m.Startup
			n.BaseConfig = m.BaseConfig
			n.Paths = m.Paths
			n.Overrides = configfile.MergeOverrides(m.Overrides, n.Overrides)
			n.portField = field
			n.rootField = key + ".work_root"
			if pinned {
				n.rootField = oldKey + ".work_root"
				if existing.Nodes != nil {
					n.rootField = oldKey + ".nodes." + id
				}
			}
			p.Nodes[id] = n
		}
		if purpose == "joint" && !pinned {
			out.isolatedJoint = name
		}
		out.IsolatedPools[name] = p
	}
	return nil
}

func (e existingCacheV3) apply(f *environmentFileDocument, key string, spec *isolatedPoolV3) error {
	if !cacheGroupPattern.MatchString(e.GroupPrefix) || !posix.SafeName(e.GroupPrefix) || len(e.GroupPrefix) > 40 {
		return f.problem(key+".group_prefix", "expected an existing group prefix of up to 40 characters")
	}
	spec.GroupPrefix = e.GroupPrefix
	if e.Nodes == nil {
		if !cleanConfigPath(e.WorkRoot) || len(e.NodeIDs) != len(spec.Ports) || !slices.IsSorted(e.NodeIDs) {
			return f.problem(key, "specify work_root and one sorted node ID per port, or explicit nodes")
		}
		spec.WorkRoot, spec.NodeIDs = e.WorkRoot, e.NodeIDs
		return nil
	}
	if e.NodeIDs != nil || e.WorkRoot != "" || len(e.Nodes) != len(spec.Ports) {
		return f.problem(key+".nodes", "preserve one node and absolute path per port, without work_root or node_ids")
	}
	spec.NodeIDs = slices.Sorted(maps.Keys(e.Nodes))
	spec.Overrides = map[string]poolDefaults{}
	for i, id := range spec.NodeIDs {
		root := e.Nodes[id]
		if !cleanConfigPath(root) {
			return f.problem(key+".nodes."+id, "expected a clean absolute path")
		}
		spec.Overrides[fmt.Sprintf("%02d", i+1)] = poolDefaults{WorkRoot: root}
	}
	return nil
}

// Only a newly generated joint allocation accepts the historical request
// name. Existing deployments and advanced pools keep their exact boundaries.
func (c *cacheLayoutDocument) physicalPool(pool string) string {
	if c != nil && c.isolatedJoint != "" && pool == remoteOnlyPool {
		return c.isolatedJoint
	}
	return pool
}

func cachePurposeLabel(purpose string) string {
	switch purpose {
	case "members":
		return "缓存成员测试"
	case "joint":
		return "客户端与缓存联合测试"
	case "capacity":
		return "容量和多目录测试"
	}
	return purpose
}
