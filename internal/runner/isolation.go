package runner

import (
	"slices"
	"strings"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

// Isolation describes the effective scenario, including restrictions inherited
// from other cases in its session. No credentials or physical paths belong here.
type Isolation struct {
	Client        string `json:"client"`
	Cache         string `json:"cache"`
	Access        string `json:"cache_access"`
	Preconditions string `json:"preconditions"`
	Observations  string `json:"observations"`
	Effects       string `json:"effects"`
	Group         string `json:"group_access"`
	Reason        string `json:"case_policy"`
}

// A quiet window belongs to the whole session. Ordinary traffic takes shared
// claims on those same keys, including member aliases (see makeGroupTasks).
func exclusiveCache(c cases.Case) bool {
	e := c.Execution
	if e.JointMode != "" || e.CacheMemberFault != "" || len(e.CacheMembers) > 0 || slices.Contains(e.Capabilities, "cache.observe") {
		return true
	}
	switch policyFor(c).Reason {
	case sharedObservationReason, cacheLifecycleReason, metadataLoadReason:
		return true
	}
	return false
}

func BlockedControlIsolation() Isolation {
	return Isolation{Client: "blocked", Cache: "none", Access: "none", Preconditions: "control-capability", Observations: "filesystem", Effects: "filesystem-control", Group: "exclusive", Reason: "unsupported"}
}

func scenarioIsolation(g environment.GroupSpec, c cases.Case, parallelJoint bool) Isolation {
	policy := policyFor(c)
	p := Isolation{Client: "group", Cache: "none", Access: "none", Group: "resource", Reason: string(policy.Reason)}
	if p.Reason == "" {
		p.Reason = string(policy.Mode)
	}
	if resourceClaims(g, parallelJoint).Exclusive {
		p.Group = "exclusive"
	}
	pre, obs, fx := []string{}, []string{}, []string{}
	if len(g.Clients) == 0 {
		p.Client = "none"
	} else {
		pre = append(pre, "private-namespace")
		if g.LightweightClients {
			pre = append(pre, "buffer-pool-64MiB")
		}
		obs = append(obs, "filesystem")
		fx = append(fx, "namespace-io")
		switch {
		case g.Mode == "attached":
			p.Client = "attached"
		case c.Definition.FreshClientSession:
			p.Client = "fresh"
		case policy.Mode == runAloneMode:
			p.Client = "group-exclusive"
		}
	}
	if len(c.Execution.ConsistencyContracts) > 0 {
		pre = append(pre, c.Execution.ConsistencyContracts...)
	}
	if c.Execution.ProcessFault() {
		fx = append(fx, "process-fault")
	}
	if caseNeedsFilesystemControl(c) || g.MutableTestFilesystem {
		fx = append(fx, "filesystem-control")
	}
	if policy.Reason == clientLifecycleReason || usesRemountRunner(caseTask{Case: c}) {
		fx = append(fx, "client-lifecycle")
	}
	if policy.Reason == metadataLoadReason {
		fx = append(fx, "metadata-load")
	}
	if policy.Reason == sharedObservationReason || c.Execution.JointMode != "" || slices.Contains(c.Execution.Capabilities, "cache.observe") {
		obs = append(obs, "client-counters")
		pre = append(pre, "quiet-window")
	}
	for _, cl := range g.Clients {
		profile := g.Profiles[cl.Profile]
		if profile.CacheGroup != "" {
			p.Cache = "borrowed"
		}
		if profile.EnableCache && !slices.Contains(fx, "local-cache") {
			fx = append(fx, "local-cache")
		}
		if (profile.EnableStage || profile.Writeback) && !slices.Contains(fx, "stage") {
			fx = append(fx, "stage")
		}
	}
	for _, r := range g.CacheResources {
		if r.Request.Mode == "borrowed" && p.Cache == "none" {
			p.Cache = "borrowed"
		}
		if r.Request.Mode != "isolated" {
			continue
		}
		p.Cache = "isolated"
		pre = append(pre, "owned-members")
		obs = append(obs, "member")
		fx = append(fx, "cache-lifecycle")
		if len(r.Request.DiskLayout.Directories) > 0 {
			obs = append(obs, "directory-usage")
		}
		if r.Request.DiskLayout.Fixture {
			pre = append(pre, "private-device")
			obs = append(obs, "disk-space")
			fx = append(fx, "disk-pressure")
		}
	}
	if c.Execution.JointMode == cachepath.JointFillCTO {
		obs = append(obs, "member-used-bytes")
	}
	if p.Cache != "none" {
		if len(g.Clients) > 0 {
			fx = append(fx, "cache-traffic")
		}
		p.Access = "shared"
		if p.Cache == "isolated" || groupNeedsExclusiveCacheEvidence(g) {
			p.Access = "exclusive"
		}
	}
	p.Preconditions = strings.Join(pre, ",")
	p.Observations = strings.Join(obs, ",")
	p.Effects = strings.Join(fx, ",")
	return p
}
