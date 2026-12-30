package config

import (
	"fmt"
	"slices"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

// These namespace workflows operate exclusively below the case root. They
// may use one mount sequentially, or separate managed mounts concurrently.
var ordinaryContracts = map[string]string{
	"fs.cross_parent_lifecycle":    "cb07d3743a50870cdff3a0adfb89031488232aa0504efebd8b3a314332acc869",
	"fs.rename_nonempty_integrity": "e4298f79ee852c7b85064e78f359e9fac4354e581d8d9085879d146b55f5736c",
	"meta.cross_parent_subtree":    "2319522f743276022fde82d5dbe123b4b00692609e0ff94b70d6626a3698af2e",
}

var dedicatedContracts = map[string]string{
	"cache.remote_read":            "94a6c980cccf74ce3aab220774c79d8114ba8a35768cbc91d9c415f2bab7d458",
	"cache.remote_read_fill_false": "05885781427765130bae31e0acdc2e4bf38387dcb56017d6c9108401edb6e804",
}

func OrdinaryWorkflow(g environment.GroupSpec, c cases.Case) bool {
	if c.ContractDigest == "" || ordinaryContracts[c.ID] != c.ContractDigest || c.Definition.FreshClientSession || len(g.CacheResources) != 0 || (g.ConsistencyContract != "" && g.ConsistencyContract != "final-consistency") || !managedWorkflow(g) {
		return false
	}
	for _, cl := range g.Clients {
		p, ok := g.Profiles[cl.Profile]
		if !ok || p.EnableStage || p.EnableCache || p.Writeback || p.CacheGroup != "" {
			return false
		}
	}
	return true
}

// An isolated, client-free lifecycle group holds the entire pool for the
// duration of its cases. The regular scheduler enforces endpoint, work-root
// and pool leases. Disk fixtures and shared members stay outside this path.
func isolatedLifecycleGroup(g environment.GroupSpec) bool {
	if g.Mode != "managed" || len(g.Clients) != 0 || len(g.CacheResources) != 1 ||
		len(g.Cases) == 0 || g.MutableTestFilesystem || g.FilesystemLifecycle != nil && g.FilesystemLifecycle.Mode != "existing" {
		return false
	}
	r, ok := g.CacheResources["subject"]
	return ok && r.Request.Mode == "isolated" && r.Request.Scope == "case" &&
		r.Borrowed == nil && len(r.Pool.Nodes) > 0 && len(r.Request.InitialOnline) == 0 &&
		!r.Request.DiskLayout.Fixture
}

func managedWorkflow(g environment.GroupSpec) bool {
	if g.Mode != "managed" || len(g.Clients) == 0 || g.MutableTestFilesystem || g.FilesystemLifecycle != nil && g.FilesystemLifecycle.Mode != "existing" {
		return false
	}
	for _, cl := range g.Clients {
		if len(cl.PortRange) != 2 || cl.SubdirSourceRole != "" {
			return false
		}
	}
	return true
}

// Narrow only an explicit pilot. A missing or ambiguous case must not turn
// into a different coverage set or inherit another profile's requirements.
func selectReviewed(cfg *environment.Config, schedule string, ids []string) error {
	if schedule != "ordinary" && schedule != "dedicated" || len(ids) == 0 {
		return fmt.Errorf("schedule requires ordinary or dedicated with explicit cases")
	}
	cfg.Schedule = schedule
	selected := map[string]int{}
	for _, id := range ids {
		if _, ok := selected[id]; ok {
			return fmt.Errorf("duplicate scheduled case %s", id)
		}
		selected[id] = 0
	}
	var groups []environment.GroupSpec
	for _, g := range cfg.Groups {
		var keep []string
		for _, id := range g.Cases {
			if _, ok := selected[id]; !ok {
				continue
			}
			selected[id]++
			c, ok := cases.Lookup(id)
			if !ok || !managedWorkflow(g) || len(cfg.GroupCandidates[g.ID]) > 1 || c.Execution.ProcessFault() ||
				schedule == "ordinary" && !OrdinaryWorkflow(g, c) ||
				schedule == "dedicated" && (c.ContractDigest == "" || dedicatedContracts[id] != c.ContractDigest || len(g.Cases) != 1) {
				return fmt.Errorf("unreviewed %s workflow %s", schedule, id)
			}
			keep = append(keep, id)
		}
		if len(keep) == 0 {
			continue
		}
		g.Cases = keep
		groups = append(groups, g)
		cfg.Required[g.ID] = slices.DeleteFunc(cfg.Required[g.ID], func(id string) bool { return !slices.Contains(keep, id) })
		delete(cfg.ProfileExclusions, g.ID)
	}
	for _, id := range ids {
		if selected[id] != 1 {
			return fmt.Errorf("expected one scenario for %s, got %d", id, selected[id])
		}
	}
	cfg.Groups = groups
	return nil
}
