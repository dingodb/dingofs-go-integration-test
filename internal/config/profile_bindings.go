package config

import "fmt"

func validateCacheGroupBindings(cfg document) error {
	for ref, name := range cfg.CacheGroupBindings {
		if !cacheGroupPattern.MatchString(ref) || !cacheGroupPattern.MatchString(name) {
			return fmt.Errorf("invalid cache group binding %q: %q", ref, name)
		}
		if _, ok := cfg.CacheGroups[name]; !ok {
			return fmt.Errorf("cache group binding %q references undeclared cache group %q", ref, name)
		}
	}
	return nil
}

// Check every library definition, but resolve environment resources only for
// profiles referenced by configured groups. V4 selections bind the selected suite.
func resolveProfileCacheGroup(name string, p profileDocument, cfg document, used bool) (string, error) {
	if (p.CacheGroup == nil) == (p.CacheGroupRef == nil) {
		return "", fmt.Errorf("profile %q requires exactly one of cache_group or cache_group_ref", name)
	}
	group := ""
	if p.CacheGroup != nil {
		group = *p.CacheGroup
		if group != "" && !cacheGroupPattern.MatchString(group) {
			return "", fmt.Errorf("profile %q has invalid cache_group", name)
		}
	} else {
		if !cacheGroupPattern.MatchString(*p.CacheGroupRef) {
			return "", fmt.Errorf("profile %q has invalid cache_group_ref", name)
		}
		if used && isolatedProfileReference(name, *p.CacheGroupRef, cfg) {
			return "PLAN-ONLY-" + *p.CacheGroupRef, nil
		}
		if used {
			var ok bool
			group, ok = cfg.CacheGroupBindings[*p.CacheGroupRef]
			if !ok {
				return "", ResourceGap{fmt.Errorf("profile %q requires cache_group_bindings[%q] in the environment", name, *p.CacheGroupRef)}
			}
		}
	}
	if used && group != "" {
		if _, ok := cfg.CacheGroups[group]; !ok {
			return "", fmt.Errorf("profile %q references undeclared cache group %q", name, group)
		}
	}
	return group, nil
}

// A profile can reference a dynamic resource only when every Group using that
// profile declares the same isolated resource. Never synthesize a borrowed group.
func isolatedProfileReference(profile, ref string, cfg document) bool {
	found := false
	for _, g := range cfg.Groups {
		for _, c := range g.Clients {
			if c.Profile != profile {
				continue
			}
			r, ok := g.Resources.Cache[ref]
			if !ok || r.Mode != "isolated" {
				return false
			}
			found = true
		}
	}
	return found
}
