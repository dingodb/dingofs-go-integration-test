// Package applicability matches declared case requirements to configured capabilities.
// Runtime failures never remove capabilities or turn into skips.
package applicability

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"sort"
)

func Missing(c cases.Case, g environment.GroupSpec) []string {
	available := map[string]bool{}
	if g.Mode == "managed" && len(g.Clients) > 0 {
		available["client.remount"] = true
		available["client.role-stop"] = true
		available["client.role-restart"] = true
		available["client.crash"] = true
		available["cache.observe"] = true
	}
	if g.Mode == "managed" && g.MutableTestFilesystem && g.DingoBinary != "" {
		available["control.quota"] = true
		available["control.dirstat"] = true
		available["control.warmup"] = true
		available["control.trash"] = true
	}
	if g.Mode == "attached" {
		role := CacheObservationRole(c.ID)
		for _, client := range g.Clients {
			if client.Role == role && client.CacheMetricsPort > 0 && role != "" {
				available["cache.observe"] = true
			}
		}
	}
	if len(g.Clients) > 2 {
		available["client.remount"] = false
		available["client.role-stop"] = true
		available["client.role-restart"] = true
		available["client.crash"] = false
	}
	for _, client := range g.Clients {
		mixedReader := client.Role == "client2" && (c.ID == "data.fsync_crash_recovery" || c.ID == "data.fdatasync_open_crash_recovery")
		if client.Host != "" && !mixedReader {
			available["client.crash"] = false
		}
		available["role."+client.Role] = true
		if g.Mode == "managed" && client.SubdirSourceRole != "" && client.Subdir != "" {
			available["client.subdir-mount"] = true
		}
	}
	cacheRoles := map[string]bool{}
	for _, resource := range g.CacheResources {
		available["cache.member.observe"] = true
		if resource.Request.Mode == "isolated" {
			available["cache.member.control"] = true
			if resource.Request.DiskLayout.Fixture {
				available["cache.disk-fixture"] = true
			}
			for _, role := range resource.Request.Members {
				cacheRoles[role] = true
			}
		}
	}
	var missing []string
	for _, role := range c.Execution.CacheMembers {
		if !cacheRoles[role] {
			missing = append(missing, "cache.member."+role)
		}
	}
	for _, capability := range c.Execution.Capabilities {
		if !available[capability] {
			missing = append(missing, capability)
		}
	}
	for _, role := range c.Execution.RequiredRoles() {
		if !available["role."+role] {
			missing = append(missing, "role."+role)
		}
	}
	sort.Strings(missing)
	return missing
}

// CacheObservationRole identifies the client whose counters prove an Attached cache read.
func CacheObservationRole(caseID string) string {
	switch caseID {
	case "cache.remote_read":
		return "client1"
	case "data.remote_cache_overwrite_visibility":
		return "client2"
	default:
		return ""
	}
}

func GroupRunnable(g environment.GroupSpec) bool {
	for _, id := range g.Cases {
		c, ok := cases.Lookup(id)
		if ok && len(Missing(c, g)) == 0 {
			return true
		}
	}
	return false
}
