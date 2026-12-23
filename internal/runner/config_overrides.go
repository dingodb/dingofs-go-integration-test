package runner

import (
	"dingofs-test/internal/environment"
	"fmt"
	"net"
	"slices"
	"strconv"
)

func resolveOverrides(cfg *environment.Config) error {
	endpoints := map[string]string{}
	for name, pool := range cfg.CachePools {
		for i := range pool.Nodes {
			n := &pool.Nodes[i]
			flags, err := pool.Overrides[n.ID].Resolve("cache node " + n.ID)
			if err != nil {
				return err
			}
			for _, key := range []string{"listen_ip", "listen_port"} {
				if value, ok := flags[key]; ok {
					if err := n.ApplyEndpointOverride(key, value); err != nil {
						return err
					}
				}
			}
			endpoint := net.JoinHostPort(net.ParseIP(n.ListenIP).String(), strconv.Itoa(n.ListenPort))
			if other, ok := endpoints[endpoint]; ok && other != n.ID {
				return fmt.Errorf("cache nodes %s and %s share an endpoint", other, n.ID)
			}
			endpoints[endpoint] = n.ID
			if len(flags) > 0 {
				if pool.OverrideFlags == nil {
					pool.OverrideFlags = map[string]map[string]string{}
				}
				pool.OverrideFlags[n.ID] = flags
			}
		}
		cfg.CachePools[name] = pool
	}
	resolveGroups := func(groups []environment.GroupSpec) error {
		for i := range groups {
			g := &groups[i]
			for j := range g.Clients {
				c := &g.Clients[j]
				if c.Startup.Mode == "args" {
					for _, v := range c.Overrides {
						if v.FromEnv != "" {
							return fmt.Errorf("client args rejects from_env")
						}
					}
				}
				var err error
				c.OverrideFlags, err = c.Overrides.Resolve("client " + c.Role)
				if err != nil {
					return err
				}
			}
			if lightweightEligible(*g) {
				for j := range g.Clients {
					c := &g.Clients[j]
					if c.OverrideFlags == nil {
						c.OverrideFlags = map[string]string{}
					}
					c.OverrideFlags["buffer_pool_mb"] = "64"
				}
			} else {
				g.LightweightClients = false
			}
			for name, r := range g.CacheResources {
				if pool, ok := cfg.CachePools[r.Pool.Name]; ok {
					pool.Nodes = slices.Clone(pool.Nodes)
					for k := range pool.Nodes {
						n := &pool.Nodes[k]
						for _, old := range r.Pool.Nodes {
							if old.ID == n.ID {
								n.Startup = old.Startup
								break
							}
						}
						if n.Startup.Mode == "args" {
							for _, v := range pool.Overrides[n.ID] {
								if v.FromEnv != "" {
									return fmt.Errorf("cache args rejects from_env")
								}
							}
						}
					}
					r.Pool = pool
					g.CacheResources[name] = r
				}
			}
		}
		return nil
	}
	if err := resolveGroups(cfg.Groups); err != nil {
		return err
	}
	for _, gs := range cfg.GroupCandidates {
		if err := resolveGroups(gs); err != nil {
			return err
		}
	}
	return nil
}
