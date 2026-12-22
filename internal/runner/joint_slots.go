package runner

import (
	"maps"
	"path/filepath"
	"slices"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
)

// Only these workflows observe their own client and its single owned member.
// Keep faults, shared mounts, global observations and mixed batches exclusive.
var jointSlotCases = map[policyKey]bool{
	{"cache.joint_remote_fill_write_read", 2}:            true,
	{"cache.joint_remote_repeated_hit", 2}:               true,
	{"cache.joint_remote_direct_read", 2}:                true,
	{"cache.joint_remote_remount_persistence", 2}:        true,
	{"cache.joint_remote_overwrite_refresh", 2}:          true,
	{"cache.joint_remote_truncate_refresh", 2}:           true,
	{"cache.joint_remote_rename_visibility", 2}:          true,
	{"cache.joint_remote_delete_recreate", 2}:            true,
	{"cache.joint_remote_lazy_fill_read", 2}:             true,
	{"cache.joint_remote_writeback_flush", 2}:            true,
	{"cache.remote_read", 2}:                             true,
	{"data.remote_cache_overwrite_visibility", 2}:        true,
	{"data.remote_shared_cache_overwrite_visibility", 2}: true,
	{"meta.remote_cache_rename_overwrite_atomicity", 2}:  true,
	{"cache.local_stage_remote_fill_false_cto_read", 2}:  true,
	{"cache.local_stage_remote_fill_true_cto_read", 2}:   true,
	{"cache.remote_read_fill_false", 2}:                  true,
}

func parallelJointBatch(cfg environment.Config) bool {
	if cfg.GroupJobs < 2 || len(cfg.Groups) < 2 || cfg.PriorReport != nil {
		return false
	}
	var nodes []cachegroup.Node
	for _, g := range cfg.Groups {
		if g.Mode != "managed" || len(g.Cases) != 1 || len(g.CacheResources) != 1 ||
			len(cfg.GroupCandidates[g.ID]) > 1 || g.SlotID != "" || g.ConsistencyContract == "close-to-open" ||
			g.MutableTestFilesystem || (g.FilesystemLifecycle != nil && g.FilesystemLifecycle.Mode != "existing") {
			return false
		}
		c, ok := g.LookupCase(g.Cases[0])
		if !ok || !jointSlotCases[policyKey{c.ID, c.Definition.Version}] || c.Execution.ProcessFault() {
			return false
		}
		for _, client := range g.Clients {
			if len(client.PortRange) != 2 || client.SubdirSourceRole != "" {
				return false
			}
		}
		r, ok := jointCacheResource(g)
		if !ok || r.Request.Scope != "group" || len(r.Request.Members) != 1 ||
			!slices.Equal(r.Request.Members, r.Request.InitialOnline) || r.Request.DiskLayout.Fixture || len(r.Pool.Nodes) < 2 {
			return false
		}
		// Same host keeps topology and scenario identity unchanged. Independent
		// roots and ports are also checked by the host-side cache leases.
		a, b := r.Pool.Nodes[0], r.Pool.Nodes[1]
		if a.Host != b.Host || a.ID == b.ID || a.ListenPort == b.ListenPort ||
			filepath.Dir(a.WorkRoot) != filepath.Dir(b.WorkRoot) || filepath.Clean(a.WorkRoot) == filepath.Clean(b.WorkRoot) {
			return false
		}
		if nodes != nil && !slices.Equal(nodes, r.Pool.Nodes[:2]) {
			return false
		}
		nodes = r.Pool.Nodes[:2]
	}
	return true
}

func jointCandidates(g environment.GroupSpec, parallel bool) []environment.GroupSpec {
	if !parallel {
		return []environment.GroupSpec{g}
	}
	candidates := make([]environment.GroupSpec, 2)
	for i := range candidates {
		slot := g
		slot.CacheResources = maps.Clone(g.CacheResources)
		for name, r := range slot.CacheResources {
			node := r.Pool.Nodes[i]
			r.Pool.Nodes = []cachegroup.Node{node}
			slot.CacheResources[name] = r
			slot.SlotID = node.ID
		}
		candidates[i] = slot
	}
	return candidates
}

// Expand only for pinned retries. Fresh plans still describe one task per
// case and let the scheduler choose an available slot after acquiring leases.
func bindJointReplay(cfg *environment.Config) {
	if !parallelJointBatch(*cfg) {
		return
	}
	if cfg.GroupCandidates == nil {
		cfg.GroupCandidates = make(map[string][]environment.GroupSpec)
	}
	for _, g := range cfg.Groups {
		cfg.GroupCandidates[g.ID] = jointCandidates(g, true)
	}
}
