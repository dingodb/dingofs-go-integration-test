package config

import (
	"fmt"
	"slices"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/report"
	"go.yaml.in/yaml/v3"
)

// WorkerResources is an allowlist in a regression route, not an inventory.
type WorkerResources struct {
	Clients  []string `yaml:"clients"`
	Bindings []string `yaml:"borrowed_bindings"`
	Pools    []string `yaml:"isolated_pools"`
}

// The worker consumes a v1 local snapshot. Build it from a positive list of
// fields rather than serializing or scrubbing the controller inventory.
func ProjectWorker(path, host string, selection WorkerResources) (data []byte, root, sourceHash string, err error) {
	file, source, err := readEnvironment(path)
	if err != nil {
		return nil, "", "", err
	}
	if err := validateInventory(file); err != nil {
		return nil, "", "", err
	}
	data, err = projectWorker(file.Environment, host, selection)
	if err != nil {
		return nil, "", "", err
	}
	return data, file.Environment.Workers[host].WorkRoot, source.SHA256, nil
}

func projectWorker(e *environmentDocument, host string, selection WorkerResources) ([]byte, error) {
	w, ok := e.Workers[host]
	if !e.common || !ok {
		return nil, fmt.Errorf("worker %q is not registered in the shared inventory", host)
	}
	if len(selection.Clients)+len(selection.Pools) == 0 {
		return nil, fmt.Errorf("worker %s requires clients or isolated_pools", host)
	}
	out := map[string]any{"id": e.ID, "driver": e.Driver, "mode": "managed", "mds": e.MDS}
	if e.Retention != nil {
		out["retention"] = e.Retention
	}
	if len(selection.Clients) > 0 {
		c := e.Clients
		if c == nil || !slices.Contains(c.ManagedHosts, host) || e.Filesystem == nil || e.Filesystem.Mode != "existing" || e.Filesystem.S3 != nil {
			return nil, fmt.Errorf("worker %s requires a managed host and existing filesystem", host)
		}
		roles := map[string]struct{}{}
		for _, role := range selection.Clients {
			if _, duplicate := roles[role]; duplicate || !numberedClientRole(role, len(selection.Clients)) {
				return nil, fmt.Errorf("invalid worker client %q", role)
			}
			roles[role] = struct{}{}
		}
		h := e.Hosts[host]
		settings := c.Settings
		flags, safe := workerFlags(configfile.MergeOverrides(settings.Overrides, h.Overrides))
		if !safe {
			return nil, fmt.Errorf("cannot forward confidential client overrides to worker %s", host)
		}
		if h.ClientBinary != "" {
			settings.Binary = h.ClientBinary
		}
		if h.WorkRoot != "" {
			settings.WorkRoot = h.WorkRoot
		}
		if h.BaseConfig != "" {
			settings.BaseConfig = h.BaseConfig
		}
		out["filesystem"] = map[string]any{"mode": "existing", "name": e.Filesystem.Name, "timeout": e.Filesystem.Timeout}
		out["dingo_binary"] = w.DingoBinary
		local := map[string]any{"startup": settings.Startup, "binary": settings.Binary, "work_root": settings.WorkRoot, "base_config": settings.BaseConfig, "lifecycle": settings.Lifecycle}
		if len(flags) > 0 {
			local["base_config_overrides"] = flags
		}
		if h.Paths != (configfile.Paths{}) {
			local["paths"] = h.Paths
		}
		if settings.Runtime != nil {
			runtime := *settings.Runtime
			runtime.Ports.Exclude = reservedInventoryPorts(e, host)
			local["runtime"] = runtime
		}
		out["clients"] = map[string]any{"settings": local, "instances": roles}
	} else if e.Lifecycle.CleanupTimeout != "" {
		// Carry only the shared cleanup budget into a cache-only snapshot.
		out["clients"] = map[string]any{"settings": map[string]any{"lifecycle": map[string]string{"cleanup_timeout": e.Lifecycle.CleanupTimeout}}}
	}
	cache := e.RemoteCache
	if len(selection.Bindings)+len(selection.Pools) > 0 {
		if cache == nil {
			err := fmt.Errorf("worker %s requires remote_cache", host)
			for _, k := range selection.Bindings {
				if k != "shared" {
					return nil, err
				}
			}
			for _, k := range selection.Pools {
				if purposeOf(k) == "" {
					return nil, err
				}
			}
			return nil, ResourceGap{err}
		}
		resources := map[string]any{}
		bindings := map[string]string{}
		groups := map[string]any{}
		for _, key := range selection.Bindings {
			name, present := cache.Bindings[key]
			if !present && key == "shared" {
				return nil, ResourceGap{fmt.Errorf("worker %s requires shared cache binding", host)}
			}
			g, ok := cache.BorrowedGroups[name]
			if !ok || name == "" || bindings[key] != "" || g.Ownership != "" && g.Ownership != "borrowed" || len(g.MemberConfigs) > 0 {
				return nil, fmt.Errorf("invalid or non-portable worker binding %q", key)
			}
			bindings[key] = name
			groups[name] = map[string]any{"dingo_binary": w.DingoBinary, "expected_members": g.ExpectedMembers}
		}
		if len(bindings) > 0 {
			resources["bindings"] = bindings
			resources["borrowed_groups"] = groups
		}
		pools := map[string]any{}
		seenPools := map[string]bool{}
		for _, key := range selection.Pools {
			physical := cache.physicalPool(key)
			p, ok := cache.IsolatedPools[physical]
			if !ok && physical == key && purposeOf(key) != "" {
				return nil, ResourceGap{fmt.Errorf("worker %s requires isolated pool %q", host, key)}
			}
			if !ok || seenPools[physical] {
				return nil, fmt.Errorf("invalid worker pool %q", key)
			}
			seenPools[physical] = true
			nodes := map[string]any{}
			for id, n := range p.Nodes {
				if n.Host != host {
					return nil, fmt.Errorf("worker %s does not own pool %s node %s", host, key, id)
				}
				flags, safe := workerFlags(n.Overrides)
				if !safe {
					return nil, fmt.Errorf("cannot forward confidential cache overrides for %s", id)
				}
				node := map[string]any{"startup": n.Startup, "binary": n.Binary, "base_config": n.BaseConfig, "work_root": n.WorkRoot, "listen_ip": n.ListenIP, "listen_port": n.ListenPort}
				if len(flags) > 0 {
					node["base_config_overrides"] = flags
				}
				if n.Paths != (configfile.Paths{}) {
					node["paths"] = n.Paths
				}
				nodes[id] = node
			}
			localPool := map[string]any{"cluster_id": p.ClusterID, "group_prefix": p.GroupPrefix, "dingo_binary": w.DingoBinary, "nodes": nodes}
			if !slices.IsSorted(p.Order) {
				localPool["node_order"] = p.Order
			}
			pools[key] = localPool
		}
		if len(pools) > 0 {
			resources["isolated_pools"] = pools
		}
		out["remote_cache"] = resources
	}
	raw, err := yaml.Marshal(map[string]any{"environment": out})
	if err != nil {
		return nil, err
	}
	return report.NewSource("worker.yaml", raw).PortableYAML()
}

func workerFlags(o configfile.Overrides) (map[string]string, bool) {
	flags := map[string]string{}
	for k, v := range o {
		if v.FromEnv != "" || !configfile.PublicTuning(k, v.Literal) {
			return nil, false
		}
		flags[k] = v.Literal
	}
	return flags, true
}
