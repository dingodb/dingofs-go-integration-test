package applicability

import (
	"fmt"
	"slices"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

// CacheReadProfileMismatch compares the declared data path with the effective
// client settings. Attached remote reads establish their path using observed
// counters; the managed startup profile is not available for those mounts.
func CacheReadProfileMismatch(req cases.ExecutionRequirements, g environment.GroupSpec) string {
	if req.CacheReadProfile == "" {
		return ""
	}
	if g.Mode == "attached" && req.AttachedMetricsRole == "client1" {
		return ""
	}
	i := slices.IndexFunc(g.Clients, func(c environment.ClientSpec) bool { return c.Role == "client1" })
	if g.Mode != "managed" || i < 0 {
		return "requires managed client1 with cache path " + req.CacheReadProfile
	}
	client := g.Clients[i]
	p, ok := g.Profiles[client.Profile]
	if !ok {
		return fmt.Sprintf("missing client1 profile %q", client.Profile)
	}
	if cacheReadMatches(req.CacheReadProfile, p, client) {
		return ""
	}
	return fmt.Sprintf("client1 profile %q does not provide cache path %q", client.Profile, req.CacheReadProfile)
}

// CacheProfileMismatch evaluates the bound roles, independent of preset names.
// Only a supported attached probe can defer a role requirement until preflight.
func CacheProfileMismatch(req cases.ExecutionRequirements, g environment.GroupSpec) string {
	if reason := CacheReadProfileMismatch(req, g); reason != "" {
		return reason
	}
	var group string
	for _, rule := range req.RoleCaches {
		if g.Mode == "attached" && rule.Role == req.AttachedMetricsRole && rule.Path == "remote-fill" {
			continue
		}
		i := slices.IndexFunc(g.Clients, func(c environment.ClientSpec) bool { return c.Role == rule.Role })
		if g.Mode != "managed" || i < 0 {
			return fmt.Sprintf("requires managed %s with cache path %q", rule.Role, rule.Path)
		}
		client := g.Clients[i]
		p, ok := g.Profiles[client.Profile]
		if !ok || !cacheReadMatches(rule.Path, p, client) {
			return fmt.Sprintf("%s profile %q does not provide cache path %q", rule.Role, client.Profile, rule.Path)
		}
		if req.SharedCacheGroup && (p.CacheGroup == "" || group != "" && p.CacheGroup != group) {
			return "requires managed clients sharing one cache group"
		}
		group = p.CacheGroup
	}
	return ""
}

func cacheReadMatches(path string, p environment.ProfileSpec, c environment.ClientSpec) bool {
	if !p.EnableStage || p.FillGroupCache == nil {
		return false
	}
	fill := *p.FillGroupCache
	allSuffixes := p.WritebackSuffix != nil && *p.WritebackSuffix == ""
	localRead := p.CacheStore == "disk" && p.EnableCache && p.CacheGroup == ""
	localStage := p.CacheStore == "disk" && !p.EnableCache && p.CacheGroup != ""
	remoteOnly := p.CacheStore == "none" && !p.EnableCache && p.CacheGroup != ""
	apiPort := c.DummyServerPort != 0 || len(c.PortRange) != 0
	switch path {
	case "layered-fill-cto":
		return p.CacheStore == "disk" && p.EnableCache && p.CacheGroup != "" && fill && !p.Writeback && apiPort
	case "remote-fill":
		return remoteOnly && fill
	case "remote-fill-cto":
		return remoteOnly && fill && !p.Writeback
	case "remote-no-fill-cto":
		return remoteOnly && !fill && !p.Writeback
	case "no-cache-cto":
		return p.CacheStore == "none" && !p.EnableCache && p.CacheGroup == "" && !fill && !p.Writeback
	case "remote-writeback":
		return remoteOnly && p.Writeback && allSuffixes
	case "local-expiry-cto":
		return localRead && !p.Writeback && p.WritebackSuffix == nil && !fill && apiPort
	case "local-read-cto":
		return localRead && !p.Writeback && p.WritebackSuffix == nil
	case "local-selective-writeback":
		return localRead && !p.Writeback && p.WritebackSuffix != nil && *p.WritebackSuffix == ".txt:.yaml"
	case "local-read-writeback":
		return localRead && p.Writeback && allSuffixes
	case "local-stage-remote-no-fill-cto":
		return localStage && !fill && !p.Writeback
	case "local-stage-remote-fill-cto":
		return localStage && fill && !p.Writeback
	case "local-stage-remote-no-fill-writeback":
		return localStage && !fill && p.Writeback && allSuffixes && apiPort
	case "local-stage-remote-fill-writeback":
		return localStage && fill && p.Writeback && allSuffixes && apiPort
	}
	return false
}
