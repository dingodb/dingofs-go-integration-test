package config

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"fmt"
	"net"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type cacheNodeDocument struct {
	Startup           configfile.Startup `yaml:"startup,omitempty" json:"startup,omitzero"`
	Paths             configfile.Paths   `json:",omitzero" yaml:"paths,omitempty"`
	portField         string
	rootField         string               // Original v3 field for a generated work root.
	HostName          string               `yaml:"-"`
	Overrides         configfile.Overrides `yaml:"base_config_overrides"`
	Host              string               `yaml:"host"`
	RemoteHelper      string               `yaml:"remote_helper"`
	Binary            string               `yaml:"binary"`
	BaseConfig        string               `yaml:"base_config"`
	WorkRoot          string               `yaml:"work_root"`
	ListenIP          *string              `yaml:"listen_ip"`
	ListenPort        *int                 `yaml:"listen_port"`
	SSHPort           *int                 `yaml:"ssh_port"`
	SSHConnectTimeout string               `yaml:"ssh_connect_timeout"`
	SSHPasswordFile   string               `yaml:"ssh_password_file"`
	SSHPassword       string               `yaml:"ssh_password"`
}
type cachePoolDocument struct {
	Nodes       []string `yaml:"nodes"`
	GroupPrefix string   `yaml:"group_prefix"`
	ClusterID   string   `yaml:"cluster_id"`
	DingoBinary string   `yaml:"dingo_binary"`
}
type isolatedPoolDocument struct {
	Order       []string                     `yaml:"node_order,omitempty"`
	Nodes       map[string]cacheNodeDocument `yaml:"nodes"`
	GroupPrefix string                       `yaml:"group_prefix"`
	ClusterID   string                       `yaml:"cluster_id"`
	DingoBinary string                       `yaml:"dingo_binary"`
}
type cacheRequestDocument struct {
	Mode          string                  `yaml:"mode"`
	Binding       string                  `yaml:"binding"`
	Pool          string                  `yaml:"pool"`
	Scope         string                  `yaml:"scope"`
	Members       []string                `yaml:"members"`
	InitialOnline []string                `yaml:"initial_online"`
	DiskLayout    cacheDiskLayoutDocument `yaml:"disk_layout"`
}
type cacheDiskDirectoryDocument struct {
	CapacityBytes int64 `yaml:"capacity_bytes"`
}
type cacheDiskLayoutDocument struct {
	CacheSizeMiB   int                          `yaml:"cache_size_mib"`
	Directories    []cacheDiskDirectoryDocument `yaml:"directories"`
	FreeSpaceRatio float64                      `yaml:"free_space_ratio"`
	Fixture        bool                         `yaml:"fixture"`
}
type resourceDocument struct {
	Cache map[string]cacheRequestDocument `yaml:"cache"`
}

func cacheOnlyDocument(d document) bool {
	if len(d.Groups) == 0 {
		return false
	}
	for _, g := range d.Groups {
		if len(g.Clients) > 0 || len(g.Resources.Cache) == 0 {
			return false
		}
	}
	return true
}
func hasExplicitCacheResources(d document) bool {
	for _, g := range d.Groups {
		if len(g.Resources.Cache) > 0 {
			return true
		}
	}
	return false
}
func validateCacheMDS(mds []string) error {
	if len(mds) != 1 {
		return fmt.Errorf("cache resources require one MDS endpoint")
	}
	host, port, err := net.SplitHostPort(mds[0])
	n, e := strconv.Atoi(port)
	if err != nil || e != nil || host == "" || n < 1 || n > 65535 || strings.ContainsAny(host, " \r\n\x00") {
		return fmt.Errorf("invalid cache MDS endpoint")
	}
	return nil
}
func resolveCacheNodeHosts(env *environmentFileDocument) error {
	for name, n := range env.CacheNodes {
		if n.Host == "" || len(env.Hosts) == 0 {
			continue
		}
		h, ok := env.Hosts[n.Host]
		if !ok {
			return fmt.Errorf("cache node %s references unknown host %s", name, n.Host)
		}
		n.HostName = n.Host
		n.Host = h.Address
		if n.RemoteHelper == "" {
			n.RemoteHelper = h.RemoteHelper
		}
		if n.SSHPort == nil {
			n.SSHPort = h.SSHPort
		}
		if n.SSHConnectTimeout == "" {
			n.SSHConnectTimeout = h.SSHConnectTimeout
		}
		if n.SSHPasswordFile == "" && n.SSHPassword == "" {
			n.SSHPasswordFile = h.SSHPasswordFile
			n.SSHPassword = h.SSHPassword
		}
		env.CacheNodes[name] = n
	}
	return nil
}
func validateCachePools(nodes map[string]cacheNodeDocument, pools map[string]cachePoolDocument) (map[string]cachegroup.Pool, error) {
	parsed := map[string]cachegroup.Node{}
	for id, n := range nodes {
		if !posix.SafeName(id) || !cleanConfigPath(n.Binary) || !cleanConfigPath(n.WorkRoot) || n.BaseConfig != "" && !validBase("cache", n.BaseConfig) {
			return nil, fmt.Errorf("cache node %s requires a safe ID and clean absolute binary/work_root/base_config", id)
		}
		if err := n.Paths.Validate(n.WorkRoot, true); err != nil {
			return nil, err
		}
		if err := n.Overrides.ValidateOwned("cache"); err != nil {
			return nil, err
		}
		endpoint := cachegroup.Node{ID: id}
		if n.ListenIP != nil {
			if net.ParseIP(*n.ListenIP) == nil {
				return nil, fmt.Errorf("cache node %s invalid listen_ip", id)
			}
			endpoint.ListenIP = *n.ListenIP
		}
		if n.ListenPort != nil {
			if *n.ListenPort < 1024 || *n.ListenPort > 65535 {
				return nil, fmt.Errorf("cache node %s requires dedicated port within [1024,65535]", id)
			}
			endpoint.ListenPort = *n.ListenPort
		}
		for _, key := range []string{"listen_ip", "listen_port"} {
			if v, ok := n.Overrides[key]; ok && v.FromEnv == "" {
				if err := endpoint.ApplyEndpointOverride(key, v.Literal); err != nil {
					return nil, err
				}
			}
		}
		if endpoint.ListenIP == "" && n.Overrides["listen_ip"].FromEnv == "" || endpoint.ListenPort == 0 && n.Overrides["listen_port"].FromEnv == "" {
			return nil, fmt.Errorf("cache node %s requires IP and dedicated port within [1024,65535]", id)
		}
		port := 22
		timeout := 8 * time.Second
		if n.SSHPort != nil {
			port = *n.SSHPort
		}
		if n.SSHConnectTimeout != "" {
			var err error
			timeout, err = time.ParseDuration(n.SSHConnectTimeout)
			if err != nil {
				return nil, fmt.Errorf("cache node %s has invalid ssh_connect_timeout", id)
			}
		}
		if n.Host != "" {
			// Reuse transport validation, without starting a command.
			if err := executor.ValidateSSHCommand(executor.RemoteEndpoint{Host: n.Host, Helper: n.RemoteHelper, Port: port, ConnectTimeout: timeout, PasswordFile: n.SSHPasswordFile, Password: n.SSHPassword}, "--internal-config-file"); err != nil {
				return nil, fmt.Errorf("cache node %s: %w", id, err)
			}
		} else if n.RemoteHelper != "" || n.SSHPort != nil || n.SSHConnectTimeout != "" || n.SSHPasswordFile != "" || n.SSHPassword != "" {
			return nil, fmt.Errorf("cache node %s SSH settings require host", id)
		}
		parsed[id] = cachegroup.Node{Startup: n.Startup, Paths: n.Paths, ID: id, HostName: n.HostName, Host: n.Host, RemoteHelper: n.RemoteHelper, Binary: n.Binary, BaseConfig: n.BaseConfig, WorkRoot: n.WorkRoot, ListenIP: endpoint.ListenIP, ListenPort: endpoint.ListenPort, SSHPort: port, SSHConnectTimeout: timeout, SSHPasswordFile: n.SSHPasswordFile, SSHPassword: n.SSHPassword}
	}
	// Endpoint and root overlap within an inventory cannot be safely assigned to
	// two simultaneous members. Host aliases are resolved to physical IDs at run.
	ids := make([]string, 0, len(parsed))
	for id := range parsed {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for i, id := range ids {
		for _, other := range ids[:i] {
			a, b := parsed[id], parsed[other]
			if a.ListenIP != "" && a.ListenPort != 0 && a.ListenIP == b.ListenIP && a.ListenPort == b.ListenPort {
				return nil, fmt.Errorf("cache nodes %s and %s share an endpoint", id, other)
			}
			if inventoryHost(a.Host) == inventoryHost(b.Host) && (pathContains(a.WorkRoot, b.WorkRoot) || pathContains(b.WorkRoot, a.WorkRoot)) {
				return nil, fmt.Errorf("cache nodes %s and %s have overlapping work roots", id, other)
			}
		}
	}
	out := map[string]cachegroup.Pool{}
	for name, p := range pools {
		if !posix.SafeName(name) || !posix.SafeName(p.ClusterID) || !posix.SafeName(p.GroupPrefix) || !cleanConfigPath(p.DingoBinary) || len(p.Nodes) == 0 {
			return nil, fmt.Errorf("invalid cache pool %s", name)
		}
		pool := cachegroup.Pool{Name: name, ClusterID: p.ClusterID, GroupPrefix: p.GroupPrefix, DingoBinary: p.DingoBinary}
		seen := map[string]bool{}
		for _, id := range p.Nodes {
			n, ok := parsed[id]
			if !ok || seen[id] {
				return nil, fmt.Errorf("cache pool %s unknown or duplicate node %s", name, id)
			}
			seen[id] = true
			if o := nodes[id].Overrides; len(o) > 0 {
				if pool.Overrides == nil {
					pool.Overrides = map[string]configfile.Overrides{}
				}
				pool.Overrides[id] = o
			}
			pool.Nodes = append(pool.Nodes, n)
		}
		out[name] = pool
	}
	return out, nil
}
func pathContains(parent, child string) bool {
	return child == parent || strings.HasPrefix(child, parent+string(filepath.Separator))
}
func validateCacheRequests(g groupDocument, d document, pools map[string]cachegroup.Pool, borrowed map[string]cachegroup.Spec) (map[string]cachegroup.Resource, error) {
	split := slices.Contains(g.Cases, "cache.remote_group_isolation")
	if split {
		_, a := g.Clients["client1"]
		_, b := g.Clients["client2"]
		actual := d.CacheGroupBindings["shared"]
		_, known := borrowed[actual]
		if len(g.Cases) != 1 || len(g.Clients) != 2 || !a || !b || len(g.Resources.Cache) != 1 || actual == "" || !known {
			return nil, fmt.Errorf("cache.remote_group_isolation requires a dedicated pair, shared binding and one isolated resource")
		}
	}
	if len(g.Resources.Cache) == 0 {
		return nil, nil
	}
	out := map[string]cachegroup.Resource{}
	isolated := false
	for name, r := range g.Resources.Cache {
		if r.Pool == "joint" {
			_, regular := pools[jointPool]
			_, compact := pools[remoteOnlyPool]
			if regular && compact {
				return nil, fmt.Errorf("ambiguous joint pool, specify pool name")
			}
			r.Pool = jointPool
			if compact {
				r.Pool = remoteOnlyPool
			}
		}
		if !posix.SafeName(name) {
			return nil, fmt.Errorf("invalid cache resource %q", name)
		}
		req := cachegroup.Request{Mode: r.Mode, Binding: r.Binding, Pool: r.Pool, Scope: r.Scope, Members: slices.Clone(r.Members), InitialOnline: slices.Clone(r.InitialOnline)}
		for i, directory := range r.DiskLayout.Directories {
			req.DiskLayout.Directories = append(req.DiskLayout.Directories, cachegroup.DiskDirectory{Index: i, CapacityBytes: directory.CapacityBytes})
		}
		limited := len(g.Cases) == 1 && g.Cases[0] == "cache.joint_remote_capacity_cycle"
		if r.DiskLayout.CacheSizeMiB != 0 || limited {
			if !limited || r.DiskLayout.CacheSizeMiB != 2 || r.Mode != "isolated" || r.Scope != "group" || len(r.Members) != 1 || len(g.Clients) != 1 {
				return nil, fmt.Errorf("capacity cycle requires one owned member, one client and a 2 MiB bounded cache")
			}
			req.DiskLayout.CacheSizeMiB = r.DiskLayout.CacheSizeMiB
		}
		req.DiskLayout.FreeSpaceRatio, req.DiskLayout.Fixture = r.DiskLayout.FreeSpaceRatio, r.DiskLayout.Fixture
		result := cachegroup.Resource{Request: req}
		switch r.Mode {
		case "borrowed":
			if r.Binding == "" || r.Pool != "" || r.Scope != "" || r.Members != nil || r.InitialOnline != nil || len(r.DiskLayout.Directories) > 0 || r.DiskLayout.Fixture || r.DiskLayout.FreeSpaceRatio != 0 {
				return nil, fmt.Errorf("borrowed cache resource %s accepts only binding", name)
			}
			actual, ok := d.CacheGroupBindings[r.Binding]
			if !ok {
				return nil, fmt.Errorf("unknown cache binding %s", r.Binding)
			}
			b, ok := borrowed[actual]
			if !ok {
				return nil, fmt.Errorf("unknown borrowed group %s", actual)
			}
			if original, ok := d.CacheGroupBindings[name]; ok && original != actual {
				return nil, fmt.Errorf("cache resource %s conflicts with environment binding", name)
			}
			result.Borrowed = &b
		case "isolated":
			isolated = true
			scope := "case"
			if len(g.Clients) > 0 {
				scope = "group"
				if d.Environment.Mode != "managed" {
					return nil, fmt.Errorf("joint cache groups require managed clients")
				}
				if len(r.InitialOnline) == 0 {
					return nil, fmt.Errorf("joint cache groups require initial_online members")
				}
				if len(r.DiskLayout.Directories) > 0 || r.DiskLayout.Fixture {
					return nil, fmt.Errorf("joint cache groups do not support disk fixtures")
				}
				for role, c := range g.Clients {
					p := d.Profiles[c.Profile]
					if split && role == "client1" {
						if p.CacheGroupRef == nil || *p.CacheGroupRef != "shared" {
							return nil, fmt.Errorf("cache.remote_group_isolation requires client1 on shared")
						}
						continue
					}
					if p.CacheGroupRef == nil || *p.CacheGroupRef != name {
						return nil, fmt.Errorf("joint client profile must reference isolated cache resource %s", name)
					}
					if p.VFSDataWriteback != nil && *p.VFSDataWriteback {
						allowed := len(g.Cases) == 1
						for _, id := range g.Cases {
							selected, ok := d.draft.Lookup(id)
							allowed = allowed && ok && selected.Execution.JointMode == "remote-writeback"
						}
						if !allowed {
							return nil, fmt.Errorf("joint writeback requires a dedicated normal writeback case")
						}
					}
				}
			}
			if r.Binding != "" || r.Scope != scope || len(r.Members) == 0 {
				return nil, fmt.Errorf("isolated cache resource %s requires members and scope: %s", name, scope)
			}
			if _, exists := d.CacheGroupBindings[name]; exists {
				return nil, fmt.Errorf("isolated resource %s conflicts with environment binding", name)
			}
			physical := r.Pool
			if d.Environment != nil {
				physical = d.Environment.RemoteCache.physicalPool(r.Pool)
			}
			pool, ok := pools[physical]
			hint := ""
			if purpose := purposeOf(r.Pool); purpose != "" && d.Environment != nil && d.Environment.common {
				hint = " (check " + d.Environment.RemoteCache.isolatedPath() + ".ports." + purpose + ")"
			}
			if !ok {
				err := fmt.Errorf("cache resource %s: unknown pool %q, requires %d members%s", name, r.Pool, len(r.Members), hint)
				// Only catalog pools missing from a shared inventory are capability gaps.
				// A misspelled custom pool is a configuration error.
				if hint != "" {
					return nil, ResourceGap{err}
				}
				return nil, err
			}
			if len(r.Members) > len(pool.Nodes) {
				err := fmt.Errorf("cache resource %s: insufficient nodes in pool %q, requires %d members, %d available%s", name, r.Pool, len(r.Members), len(pool.Nodes), hint)
				if hint != "" {
					return nil, ResourceGap{err}
				}
				return nil, err
			}
			if len(req.DiskLayout.Directories) > 8 {
				return nil, fmt.Errorf("cache resource %s disk layout supports at most 8 directories", name)
			}
			withCapacity := false
			for _, directory := range req.DiskLayout.Directories {
				if directory.CapacityBytes < 0 || directory.CapacityBytes > 1<<40 {
					return nil, fmt.Errorf("cache resource %s invalid disk capacity", name)
				}
				withCapacity = withCapacity || directory.CapacityBytes > 0
			}
			if withCapacity {
				for _, directory := range req.DiskLayout.Directories {
					if directory.CapacityBytes == 0 {
						return nil, fmt.Errorf("cache resource %s mixed sized and unsized directories", name)
					}
				}
			}
			if req.DiskLayout.Fixture {
				if len(req.DiskLayout.Directories) != 1 || req.DiskLayout.FreeSpaceRatio != 0.05 && req.DiskLayout.FreeSpaceRatio != 0.10 {
					return nil, fmt.Errorf("cache resource %s invalid disk fixture layout", name)
				}
				for _, node := range pool.Nodes[:len(r.Members)] {
					if node.Host != "" {
						// The unprojected inventory is valid for offline coverage only.
						// Online work requires the node-local regression worker.
						if d.Environment.common {
							owner := d.Environment.RemoteCache.IsolatedPools[pool.Name].Nodes[node.ID].Host
							if _, ok := d.Environment.Workers[owner]; ok {
								continue
							}
						}
						return nil, fmt.Errorf("cache resource %s disk fixture must be local", name)
					}
				}
			} else if req.DiskLayout.FreeSpaceRatio != 0 {
				return nil, fmt.Errorf("cache resource %s free_space_ratio requires fixture", name)
			}
			roles := map[string]bool{}
			for _, role := range r.Members {
				if !posix.SafeName(role) || roles[role] {
					return nil, fmt.Errorf("invalid or duplicate cache member role %s", role)
				}
				roles[role] = true
			}
			online := map[string]bool{}
			for _, role := range r.InitialOnline {
				if !roles[role] || online[role] {
					return nil, fmt.Errorf("unknown or duplicate initial cache role %s", role)
				}
				online[role] = true
			}
			result.Pool = pool
		default:
			return nil, fmt.Errorf("invalid cache resource mode %q", r.Mode)
		}
		out[name] = result
	}
	if isolated && len(out) != 1 {
		return nil, fmt.Errorf("isolated cache tests require exactly one cache resource")
	}
	return out, nil
}
func validateCacheCase(c cases.Case, g environment.GroupSpec) error {
	if c.Execution.JointMode != "" {
		if g.Mode != "managed" || len(g.CacheResources) != 1 {
			return fmt.Errorf("joint normal case requires managed isolated cache resource")
		}
		for _, r := range g.CacheResources {
			if r.Request.Mode != "isolated" || r.Request.Scope != "group" {
				return fmt.Errorf("joint normal case requires group-scoped isolated ownership")
			}
			if c.ID == "cache.joint_remote_expire_refill" || c.ID == "cache.joint_remote_fill_write_read" {
				if r.Borrowed != nil || !slices.Equal(r.Request.Members, []string{"member1"}) || !slices.Equal(r.Request.InitialOnline, r.Request.Members) || len(g.Clients) != 1 {
					return fmt.Errorf("measured remote fill requires a single client and one owned online member1")
				}
			}
		}
		for _, client := range g.Clients {
			if err := validateJointProfile(c.Execution.JointMode, g.Profiles[client.Profile]); err != nil {
				return fmt.Errorf("client %s profile %q: %w", client.Role, client.Profile, err)
			}
		}
	}
	pure := len(g.Clients) == 0
	if !pure && c.Execution.Clients.Mode == cases.NoClients {
		return fmt.Errorf("client group requires a client case")
	}
	if c.Execution.CacheMemberFault != "" && len(g.Clients) != len(c.Execution.RequiredRoles()) {
		return fmt.Errorf("cache member fault requires exactly its declared client roles")
	}
	if pure {
		if len(c.Execution.RequiredRoles()) > 0 {
			return fmt.Errorf("client-free group cannot run a case requiring client roles")
		}
		if !slices.Contains(c.Execution.Capabilities, "cache.member.observe") {
			return fmt.Errorf("client-free group requires a cache member case")
		}
	}
	control := slices.Contains(c.Execution.Capabilities, "cache.member.control")
	if !control {
		return nil
	}
	if len(g.CacheResources) != 1 {
		return fmt.Errorf("cache member control requires exactly one isolated resource")
	}
	for _, r := range g.CacheResources {
		if r.Request.Mode != "isolated" {
			return fmt.Errorf("borrowed cache resources cannot grant member control")
		}
		if !pure {
			for _, role := range c.Execution.CacheMembers {
				if !slices.Contains(r.Request.InitialOnline, role) {
					return fmt.Errorf("joint case requires initially online cache role %s", role)
				}
			}
		}
		if strings.HasPrefix(c.ID, "cache_node.start_") && len(r.Pool.Nodes) > 0 {
			mode := r.Pool.Nodes[0].Startup.Mode
			if mode == "" {
				mode = "conf"
			}
			if c.ID != "cache_node.start_"+mode {
				return fmt.Errorf("%s incompatible with startup mode %s", c.ID, mode)
			}
		}
		if pure && len(r.Request.InitialOnline) > 0 {
			return fmt.Errorf("cache member control cases require initial_online: []")
		}
		for _, role := range c.Execution.CacheMembers {
			if !slices.Contains(r.Request.Members, role) {
				return fmt.Errorf("case requires cache role %s", role)
			}
		}
		if slices.Contains(c.Execution.Capabilities, "cache.disk-fixture") && !r.Request.DiskLayout.Fixture {
			return fmt.Errorf("case requires cache disk fixture")
		}
	}
	return nil
}
