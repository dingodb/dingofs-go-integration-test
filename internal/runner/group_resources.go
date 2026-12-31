package runner

import (
	"context"
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/config"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"fmt"
	"net"
	"path/filepath"
	"slices"
	"sort"
)

// Claims deliberately do not assume distinct SSH names denote distinct hosts.
// Reusing a managed port or work-root across machines therefore serializes.
// Separate slots should use distinct ports and roots even on different hosts.
func groupResources(g environment.GroupSpec) groupCandidate {
	return resourceClaims(g, false)
}
func resourceClaims(g environment.GroupSpec, parallelJoint bool) groupCandidate {
	_, joint := jointCacheResource(g)
	candidate := groupCandidate{Spec: g, Exclusive: joint && !parallelJoint}
	if g.PreserveExclusiveGroup {
		candidate.Exclusive = true
		candidate.ExclusiveReasons = append(candidate.ExclusiveReasons, "source-group")
	}
	cacheEvidenceExclusive := groupNeedsExclusiveCacheEvidence(g)
	if joint && !parallelJoint {
		candidate.ExclusiveReasons = append(candidate.ExclusiveReasons, "joint-cache")
	}
	keys := map[string]bool{}
	cacheKey := func(name string) {
		key := "cache-group:" + name
		if cacheEvidenceExclusive {
			keys[key] = true
		} else {
			candidate.SharedKeys = append(candidate.SharedKeys, key)
		}
	}
	if g.SlotID != "" {
		keys["slot:"+g.SlotID] = true
	}
	for _, c := range g.Clients {
		if c.ID != "" && len(c.PortRange) == 0 {
			keys["client:"+c.ID] = true
		}
		if g.Mode == "managed" {
			root := c.WorkRoot
			if root == "" {
				root = g.WorkRoot
			}
			for _, dir := range []string{root, c.Paths.MountRoot, c.Paths.CacheRoot, c.Paths.LogRoot} {
				if dir == "" {
					continue
				}
				rootKey := "work-root:" + filepath.Clean(dir)
				if len(c.PortRange) == 0 {
					keys[rootKey] = true
				} else {
					// Dynamic leases use separate port and session directories during
					// normal execution. A new lease cannot clear an unsafe parent.
					candidate.QuarantineKeys = append(candidate.QuarantineKeys, rootKey)
				}
			}
			port := c.DummyServerPort
			if port == 0 && len(c.PortRange) == 0 {
				candidate.Exclusive = true
				candidate.ExclusiveReasons = append(candidate.ExclusiveReasons, "missing-client-port:"+c.Role)
			}
			if len(c.PortRange) == 0 {
				keys[fmt.Sprintf("port:%d", port)] = true
			}
		} else {
			keys["mount-path:"+filepath.Clean(c.Mount)] = true
		}
		if name := g.Profiles[c.Profile].CacheGroup; name != "" && (!joint || g.BorrowedPeer(c.Role)) {
			cacheKey(name)
		}
	}
	for _, resource := range g.CacheResources {
		if resource.Request.Mode == "borrowed" && resource.Borrowed != nil {
			cacheKey(resource.Borrowed.Name)
		}
		if resource.Request.Mode != "isolated" {
			continue
		}
		for _, node := range resource.Pool.Nodes {
			keys["cache-slot:"+resource.Pool.ClusterID+":"+node.ID] = true
			keys[fmt.Sprintf("port:%d", node.ListenPort)] = true
			for _, dir := range []string{node.WorkRoot, node.Paths.CacheRoot, node.Paths.LogRoot} {
				if dir != "" {
					keys["work-root:"+filepath.Clean(dir)] = true
				}
			}
			keys["cache-member:"+net.JoinHostPort(node.ListenIP, fmt.Sprint(node.ListenPort))] = true
		}
	}
	for _, id := range g.Cases {
		// Client faults need the entire scenario window. Pure cache lifecycle
		// tests may still overlap when their isolated pool claims are disjoint.
		c, ok := g.LookupCase(id)
		if ok && (caseNeedsFilesystemControl(c) || g.MutableTestFilesystem || groupUsesDiskFixture(g)) {
			candidate.Exclusive = true
			candidate.ExclusiveReasons = append(candidate.ExclusiveReasons, "global-state:"+id)
		}
		if ok && c.Execution.ProcessFault() && len(g.Clients) > 0 {
			candidate.Exclusive = true
			candidate.ExclusiveReasons = append(candidate.ExclusiveReasons, "process-fault:"+id)
		}
		// The pagination audit covers owned clients. Borrowed mounts may have
		// undisclosed cache bindings and must retain the old protection.
		if ok && policyFor(c) == metadataLoadPolicy && g.Mode != "managed" {
			candidate.Exclusive = true
			candidate.ExclusiveReasons = append(candidate.ExclusiveReasons, "borrowed-metadata-load:"+id)
		}
		if !ok || (!groupCaseIsolated(c) && !reviewedManagedGroup(g, c) && !config.OrdinaryWorkflow(g, c)) {
			candidate.Exclusive = true
			candidate.ExclusiveReasons = append(candidate.ExclusiveReasons, "unreviewed-case:"+id)
		}
	}
	if g.ConsistencyContract == "close-to-open" {
		candidate.Exclusive = true
		candidate.ExclusiveReasons = append(candidate.ExclusiveReasons, "strict-close-to-open")
	}
	for key := range keys {
		candidate.Keys = append(candidate.Keys, key)
	}
	sort.Strings(candidate.Keys)
	slices.Sort(candidate.SharedKeys)
	candidate.SharedKeys = slices.Compact(candidate.SharedKeys)
	sort.Strings(candidate.ExclusiveReasons)
	return candidate
}

func groupNeedsExclusiveCacheEvidence(g environment.GroupSpec) bool {
	if g.PreserveExclusiveCache {
		return true
	}
	for _, id := range g.Cases {
		c, ok := g.LookupCase(id)
		if !ok || exclusiveCache(c) || (!groupCaseIsolated(c) && !reviewedManagedGroup(g, c) && !config.OrdinaryWorkflow(g, c)) {
			return true
		}
	}
	return false
}

func (c groupCandidate) scheduling(wait []string) report.SchedulingEvidence {
	return report.SchedulingEvidence{
		ResourceClaims:       slices.Clone(c.Keys),
		SharedResourceClaims: slices.Clone(c.SharedKeys),
		ExclusiveReasons:     slices.Clone(c.ExclusiveReasons),
		WaitReasons:          slices.Clone(wait),
	}
}

func makeGroupTasks(cfg environment.Config) []groupTask {
	parallel := parallelJointBatch(cfg)
	tasks := make([]groupTask, len(cfg.Groups))
	for i, g := range cfg.Groups {
		if cfg.Schedule == "global" {
			source := cfg.GroupSources[g.ID]
			tasks[i].Suite = source.Source.Path + "#" + source.Suite
		}
		candidates := cfg.GroupCandidates[g.ID]
		if len(candidates) == 0 || parallel {
			candidates = jointCandidates(g, parallel)
		}
		for _, candidate := range candidates {
			claims := resourceClaims(candidate, parallel)
			// A plain workload may share a cache with another plain workload.
			// Measurements need a quiet window even across aliases of one member.
			keys := &claims.SharedKeys
			if groupNeedsExclusiveCacheEvidence(candidate) {
				keys = &claims.Keys
			}
			for _, cache := range selectedCacheGroups(cfg, candidate) {
				for _, member := range cache.ExpectedMembers {
					*keys = append(*keys, "cache-member:"+member)
				}
			}
			slices.Sort(*keys)
			*keys = slices.Compact(*keys)
			tasks[i].Candidates = append(tasks[i].Candidates, claims)
		}
	}
	return tasks
}

// Borrowed mounts may be reached through aliases or different paths. Resolve
// their physical identities before scheduling, then recheck under the lease.
func probeGroupClaims(ctx context.Context, tasks []groupTask, o Options, output string) error {
	for i := range tasks {
		for j := range tasks[i].Candidates {
			c := &tasks[i].Candidates[j]
			if c.Spec.Mode != "attached" || !applicability.GroupRunnable(c.Spec) {
				continue
			}
			identities, _, err := probeAttachedGroup(ctx, o, c.Spec, output)
			if err != nil {
				return fmt.Errorf("group %s slot %s: %w", c.Spec.ID, c.Spec.SlotID, err)
			}
			c.Probed = identities
			for _, id := range identities {
				c.Keys = append(c.Keys, fmt.Sprintf("mount:%s:%d", id.HostID, id.MountID))
				if id.Device != "" {
					c.Keys = append(c.Keys, "device:"+id.HostID+":"+id.Device)
				}
			}
		}
	}
	return nil
}

func validateClaimedIdentities(expected, actual map[string]executor.Identity) error {
	if len(expected) != len(actual) {
		return fmt.Errorf("attached resource identities changed after scheduling probe")
	}
	for role, id := range expected {
		if current, ok := actual[role]; !ok || current != id {
			return fmt.Errorf("attached %s identity changed after scheduling probe", role)
		}
	}
	return nil
}
