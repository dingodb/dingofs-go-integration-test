package config

import (
	"fmt"
	"maps"
	"net"
	"path/filepath"
	"slices"
	"strconv"

	"dingofs-test/internal/drivers/posix"
)

// Only public v3 inventories accept the short form. Normalize once before
// binding groups, reserving endpoints or projecting the existing worker format.
type cacheLayoutV3 struct {
	Borrowed       *borrowedCacheV3              `yaml:"borrowed"`
	Isolated       *isolatedCacheV3              `yaml:"isolated"`
	LegacyManaged  *isolatedCacheV3              `yaml:"managed"` // Input alias for earlier v3 inventories.
	Binary         string                        `yaml:"binary"`
	ClusterID      string                        `yaml:"cluster_id"`
	Bindings       map[string]string             `yaml:"bindings"`
	BorrowedGroups map[string]cacheGroupDocument `yaml:"borrowed_groups"`
	Defaults       *poolDefaults                 `yaml:"isolated_defaults"`
	Pools          map[string]isolatedPoolV3     `yaml:"isolated_pools"`
}

type poolDefaults struct {
	Host     string `yaml:"host"`
	ListenIP string `yaml:"listen_ip"`
	WorkRoot string `yaml:"work_root"`
}

type isolatedPoolV3 struct {
	GroupPrefix string                       `yaml:"group_prefix"`
	ClusterID   string                       `yaml:"cluster_id"`
	DingoBinary string                       `yaml:"dingo_binary"`
	Nodes       map[string]cacheNodeDocument `yaml:"nodes"`
	Host        string                       `yaml:"host"`
	ListenIP    string                       `yaml:"listen_ip"`
	WorkRoot    string                       `yaml:"work_root"`
	Ports       []int                        `yaml:"ports"`
	NodeIDs     []string                     `yaml:"node_ids"`
	Overrides   map[string]poolDefaults      `yaml:"overrides"`
}

func (f *environmentFileDocument) validatePoolFields(key string, values poolDefaults) error {
	if values.Host != "" && f.Environment.Hosts[values.Host].Address == "" {
		return f.problem(key+".host", "requires a declared host")
	}
	if values.ListenIP != "" && net.ParseIP(values.ListenIP) == nil {
		return f.problem(key+".listen_ip", "expected an IP address")
	}
	if values.WorkRoot != "" && !cleanConfigPath(values.WorkRoot) {
		return f.problem(key+".work_root", "expected a clean absolute path other than /")
	}
	return nil
}

// A management address need not be the storage network address. Changing the
// target machine cannot silently carry the previous machine's listener along.
func (f *environmentFileDocument) cacheLocation(key string, inherited, local poolDefaults) (poolDefaults, error) {
	if err := f.validatePoolFields(key, local); err != nil {
		return poolDefaults{}, err
	}
	if local.Host != "" {
		if inherited.Host != "" && inherited.Host != local.Host && inherited.ListenIP != "" && local.ListenIP == "" {
			return poolDefaults{}, f.problem(key+".listen_ip", "specify the listener when switching hosts")
		}
		inherited.Host = local.Host
	}
	if local.ListenIP != "" {
		inherited.ListenIP = local.ListenIP
	}
	if local.WorkRoot != "" {
		inherited.WorkRoot = local.WorkRoot
	}
	return inherited, nil
}

func (c *cacheLayoutV3) expand(f *environmentFileDocument) (*cacheLayoutDocument, error) {
	if c == nil {
		return nil, nil
	}
	if c.Isolated != nil && c.LegacyManaged != nil {
		return nil, f.problem("remote_cache.managed", "cannot combine remote_cache.managed and remote_cache.isolated, use remote_cache.isolated only")
	}
	out := &cacheLayoutDocument{legacyManaged: c.LegacyManaged != nil, Binary: c.Binary, ClusterID: c.ClusterID, Bindings: c.Bindings, BorrowedGroups: c.BorrowedGroups}
	if err := c.expandBorrowed(f, out); err != nil {
		return nil, err
	}
	var defaults poolDefaults
	if c.Defaults != nil {
		defaults = *c.Defaults
		if err := f.validatePoolFields("remote_cache.isolated_defaults", defaults); err != nil {
			return nil, err
		}
	}
	if c.Pools != nil {
		out.IsolatedPools = make(map[string]isolatedPoolDocument, len(c.Pools))
	}
	for _, name := range slices.Sorted(maps.Keys(c.Pools)) {
		spec := c.Pools[name]
		key := "remote_cache.isolated_pools." + name
		if !posix.SafeName(name) {
			return nil, f.problem(key, "invalid pool name")
		}
		p := isolatedPoolDocument{ClusterID: spec.ClusterID, GroupPrefix: spec.GroupPrefix, DingoBinary: spec.DingoBinary}
		if (spec.Nodes == nil) == (spec.Ports == nil) {
			return nil, f.problem(key, "choose exactly one of ports or nodes")
		}
		if spec.Nodes != nil {
			if len(spec.Nodes) == 0 || spec.Overrides != nil || spec.NodeIDs != nil || spec.Host != "" || spec.WorkRoot != "" || spec.ListenIP != "" {
				return nil, f.problem(key+".nodes", "declare non-empty nodes without compact pool fields")
			}
			p.Nodes = spec.Nodes
			for id, n := range p.Nodes {
				// Explicit nodes retain their own work roots and support endpoint
				// overrides. Only inherit the common network when requested.
				if defaults.Host != "" || defaults.ListenIP != "" {
					ip := ""
					if n.ListenIP != nil {
						ip = *n.ListenIP
					}
					loc, err := f.cacheLocation(key+".nodes."+id, defaults, poolDefaults{Host: n.Host, ListenIP: ip})
					if err != nil {
						return nil, err
					}
					n.Host = loc.Host
					if n.ListenIP == nil && loc.ListenIP != "" {
						n.ListenIP = &loc.ListenIP
					}
					p.Nodes[id] = n
				}
			}
		} else {
			if err := spec.expandPorts(f, name, key, defaults, &p); err != nil {
				return nil, err
			}
		}
		out.IsolatedPools[name] = p
	}
	if err := c.expandIsolated(f, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s isolatedPoolV3) expandPorts(f *environmentFileDocument, name, key string, defaults poolDefaults, p *isolatedPoolDocument) error {
	if !cacheGroupPattern.MatchString(name) || len(name) > 100 || !cacheGroupPattern.MatchString(s.GroupPrefix) || !posix.SafeName(s.GroupPrefix) || len(s.GroupPrefix) > 40 {
		return f.problem(key+".group_prefix", "use a safe pool name and group prefix (up to 40 characters)")
	}
	if len(s.Ports) == 0 {
		return f.problem(key+".ports", "declare at least one dedicated port")
	}
	if s.NodeIDs != nil && (len(s.NodeIDs) != len(s.Ports) || !slices.IsSorted(s.NodeIDs)) {
		return f.problem(key+".node_ids", "preserve the original sorted node IDs, one per port")
	}
	if defaults.WorkRoot != "" {
		defaults.WorkRoot = filepath.Join(defaults.WorkRoot, name)
	}
	base, err := f.cacheLocation(key, defaults, poolDefaults{Host: s.Host, ListenIP: s.ListenIP, WorkRoot: s.WorkRoot})
	if err != nil {
		return err
	}
	for index := range s.Overrides {
		i, err := strconv.Atoi(index)
		if err != nil || i < 1 || i > len(s.Ports) || index != fmt.Sprintf("%02d", i) {
			return f.problem(key+".overrides."+index, "expected an existing index from 01 to %02d", len(s.Ports))
		}
	}
	p.Nodes = make(map[string]cacheNodeDocument, len(s.Ports))
	for i, port := range s.Ports {
		index := fmt.Sprintf("%02d", i+1)
		id, leaf := name+"-"+index, index
		if s.NodeIDs != nil {
			id = s.NodeIDs[i]
			leaf = id
		}
		if !posix.SafeName(id) || !cacheGroupPattern.MatchString(id) || len(id) > 100 {
			return f.problem(key+".node_ids", "invalid node ID at position %s", index)
		}
		if _, exists := p.Nodes[id]; exists {
			return f.problem(key+".node_ids", "duplicate node ID %s", id)
		}
		if port < 1024 || port > 65535 {
			return f.problem(key+".ports", "port at position %s must be within [1024,65535]", index)
		}
		loc := base
		rootField := key + ".work_root"
		if s.WorkRoot == "" {
			rootField = "remote_cache.isolated_defaults.work_root"
		}
		if loc.WorkRoot != "" {
			loc.WorkRoot = filepath.Join(loc.WorkRoot, leaf)
		}
		if override, ok := s.Overrides[index]; ok {
			if override.WorkRoot != "" {
				rootField = key + ".overrides." + index + ".work_root"
			}
			loc, err = f.cacheLocation(key+".overrides."+index, loc, override)
			if err != nil {
				return err
			}
		}
		if loc.Host == "" || loc.ListenIP == "" || loc.WorkRoot == "" {
			return f.problem(key, "node %s requires host, listen_ip and work_root in the pool, isolated_defaults or overrides", index)
		}
		p.Nodes[id] = cacheNodeDocument{rootField: rootField, Host: loc.Host, ListenIP: &loc.ListenIP, ListenPort: &port, WorkRoot: loc.WorkRoot}
		p.Order = append(p.Order, id)
	}
	return nil
}
