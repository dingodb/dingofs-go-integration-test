package runner

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"sort"
)

func selectedCacheGroups(cfg environment.Config, g environment.GroupSpec) []cachegroup.Spec {
	_, joint := jointCacheResource(g)
	names := map[string]bool{}
	explicit := map[string]cachegroup.Spec{}
	for _, resource := range g.CacheResources {
		if resource.Request.Mode == "borrowed" && resource.Borrowed != nil {
			names[resource.Borrowed.Name] = true
			explicit[resource.Borrowed.Name] = *resource.Borrowed
		}
	}
	for _, client := range g.Clients {
		if g.Mode != "managed" || (joint && !g.BorrowedPeer(client.Role)) {
			continue
		}
		if name := g.Profiles[client.Profile].CacheGroup; name != "" {
			names[name] = true
		}
	}
	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)
	selected := make([]cachegroup.Spec, 0, len(ordered))
	for _, name := range ordered {
		spec, ok := explicit[name]
		if !ok {
			spec = cfg.CacheGroups[name]
		}
		selected = append(selected, spec)
	}
	return selected
}
