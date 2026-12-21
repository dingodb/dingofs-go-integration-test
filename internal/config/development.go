package config

import (
	"fmt"
	"path/filepath"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
)

// Development is scoped to one invocation. The source inventory stays intact
// so that archived inputs still refer to the original file and its digest.
type Development struct {
	Root          string
	Client, Cache Component
}

type Component struct {
	// Online pins are scoped to this invocation and are never read from YAML.
	Pins                      map[string]string
	Binary, SHA256, LocalPath string
	Flags                     configfile.Overrides
}

func (c Component) Requested() bool { return c.Binary != "" || len(c.Flags) != 0 }

func (d *Development) Load(path, suite, external string, match BatchFilter) (environment.Config, error) {
	return loadScoped(path, "", suite, external, match, nil, d, false)
}

// Supply omitted fields before compact cache layouts expand their node slots.
func (d *Development) defaultsFor(v *inventoryV3) {
	if v == nil || v.RemoteCache == nil {
		return
	}
	c := v.RemoteCache
	if d.Cache.Binary != "" {
		c.Binary = d.Cache.Binary
	}
	for _, m := range []*isolatedCacheV3{c.Isolated, c.LegacyManaged} {
		if m != nil && m.WorkRoot == "" && m.Paths.WorkRoot == "" {
			m.WorkRoot = filepath.Join(d.Root, "cache")
		}
	}
	for name, p := range c.Pools {
		if p.Ports != nil && p.WorkRoot == "" {
			p.WorkRoot = filepath.Join(d.Root, "cache", name)
			c.Pools[name] = p
		}
	}
}

// Apply before inventory validation, role assignment, endpoint checks and
// suite expansion. Never change attached mounts, borrowed groups or workers.
func (d *Development) apply(doc *environmentFileDocument) error {
	if doc.Version == nil || *doc.Version < 2 || doc.Environment == nil {
		return fmt.Errorf("development selection requires a shared v2/v3 inventory")
	}
	e := doc.Environment
	e.Retention = nil
	if c := e.Clients; c != nil && len(c.ManagedHosts) > 0 {
		c.Settings.WorkRoot = filepath.Join(d.Root, "clients")
		if d.Client.Binary != "" {
			c.Settings.Binary = d.Client.Binary
		}
		c.Settings.Overrides = configfile.MergeOverrides(c.Settings.Overrides, d.Client.Flags)
		for _, name := range c.ManagedHosts {
			h, ok := e.Hosts[name]
			if !ok {
				continue
			}
			h.Paths = configfile.Paths{}
			h.WorkRoot = ""
			if d.Client.Binary != "" {
				h.ClientBinary = ""
			}
			h.Overrides = configfile.MergeOverrides(h.Overrides, d.Client.Flags)
			e.Hosts[name] = h
		}
	}
	if cache := e.RemoteCache; cache != nil {
		for pool, p := range cache.IsolatedPools {
			for id, n := range p.Nodes {
				n.Paths = configfile.Paths{}
				n.WorkRoot = filepath.Join(d.Root, "cache", pool, id)
				if d.Cache.Binary != "" {
					n.Binary = d.Cache.Binary
				}
				n.Overrides = configfile.MergeOverrides(n.Overrides, d.Cache.Flags)
				p.Nodes[id] = n
			}
		}
	}
	return nil
}
