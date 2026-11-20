package runner

import (
	"context"
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"fmt"
	"net"
	"path/filepath"
	"sort"
)

// Claims deliberately do not assume distinct SSH names denote distinct hosts.
// Reusing a managed port or work-root across machines therefore serializes.
// Separate slots should use distinct ports and roots even on different hosts.
func groupResources(g environment.GroupSpec) groupCandidate {
	_, joint := jointCacheResource(g)
	candidate := groupCandidate{Spec: g, Exclusive: joint}
	cacheEvidenceExclusive := groupNeedsExclusiveCacheEvidence(g)
	if joint {
		candidate.ExclusiveReasons = append(candidate.ExclusiveReasons, "joint-cache")
	}
	keys := map[string]bool{}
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
			if len(c.PortRange) == 0 {
				keys["work-root:"+filepath.Clean(root)] = true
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
		if name := g.Profiles[c.Profile].CacheGroup; cacheEvidenceExclusive && name != "" {
			keys["cache-group:"+name] = true
		}
	}
	for _, resource := range g.CacheResources {
		if cacheEvidenceExclusive && resource.Request.Mode == "borrowed" && resource.Borrowed != nil {
			keys["cache-group:"+resource.Borrowed.Name] = true
		}
		if resource.Request.Mode != "isolated" {
			continue
		}
		for _, node := range resource.Pool.Nodes {
			keys["cache-slot:"+resource.Pool.ClusterID+":"+node.ID] = true
			keys[fmt.Sprintf("port:%d", node.ListenPort)] = true
			keys["work-root:"+filepath.Clean(node.WorkRoot)] = true
			keys["cache-member:"+net.JoinHostPort(node.ListenIP, fmt.Sprint(node.ListenPort))] = true
		}
	}
	for _, id := range g.Cases {
		// Process faults are scenario-exclusive even with independent clients.
		// Parallel load belongs inside that scenario, not in another Group.
		switch id {
		case "data.fsync_crash_recovery", "data.fdatasync_open_crash_recovery", "data.open_unsynced_crash_diagnostic", "data.close_only_crash_diagnostic", "cache.member_outage_read", "cache.member_outage_overwrite_visibility":
			candidate.Exclusive = true
			candidate.ExclusiveReasons = append(candidate.ExclusiveReasons, "process-fault:"+id)
		}
		c, ok := findCase(id)
		if !ok || !groupCaseIsolated(c) {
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
	sort.Strings(candidate.ExclusiveReasons)
	return candidate
}

func groupNeedsExclusiveCacheEvidence(g environment.GroupSpec) bool {
	for _, id := range g.Cases {
		c, ok := findCase(id)
		if !ok {
			continue
		}
		switch policyFor(c).Reason {
		case sharedObservationReason, cacheLifecycleReason:
			return true
		}
	}
	return false
}

func (c groupCandidate) scheduling(wait []string) report.SchedulingEvidence {
	return report.SchedulingEvidence{ResourceClaims: append([]string(nil), c.Keys...), ExclusiveReasons: append([]string(nil), c.ExclusiveReasons...), WaitReasons: append([]string(nil), wait...)}
}

func makeGroupTasks(cfg environment.Config) []groupTask {
	tasks := make([]groupTask, len(cfg.Groups))
	for i, g := range cfg.Groups {
		candidates := cfg.GroupCandidates[g.ID]
		if len(candidates) == 0 {
			candidates = []environment.GroupSpec{g}
		}
		for _, candidate := range candidates {
			claims := groupResources(candidate)
			if groupNeedsExclusiveCacheEvidence(candidate) {
				for _, cache := range selectedCacheGroups(cfg, candidate) {
					for _, member := range cache.ExpectedMembers {
						claims.Keys = append(claims.Keys, "cache-member:"+member)
					}
				}
			}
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
			identities, _, err := probeAttachedGroup(ctx, o.HelperPath, c.Spec, output, o.Timeout)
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
