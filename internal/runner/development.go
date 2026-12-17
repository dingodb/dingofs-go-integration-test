package runner

import (
	"fmt"

	"dingofs-test/internal/config"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/dingofs"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
)

// Bind both the representative groups and all eligible scheduling slots.
// resolveOverrides will copy the updated pools into the groups afterwards.
func bindDevelopment(cfg *environment.Config, d *config.Development) error {
	for _, pool := range cfg.CachePools {
		for i := range pool.Nodes {
			n := &pool.Nodes[i]
			if d.Cache.Binary != "" && n.Binary != d.Cache.Binary {
				return fmt.Errorf("cache binary conflict for %s", n.ID)
			}
			n.BinarySHA256 = d.Cache.SHA256
		}
	}
	bind := func(groups []environment.GroupSpec) error {
		for _, g := range groups {
			if g.Mode != "managed" {
				continue
			}
			for i := range g.Clients {
				c := &g.Clients[i]
				if d.Client.Binary != "" && clientPath(g, *c) != d.Client.Binary {
					return fmt.Errorf("%s: client binary conflicts with suite", g.ID)
				}
				c.BinarySHA256 = d.Client.SHA256
				owned := dingofs.ProfileFlags(g.Profiles[c.Profile])
				for key := range d.Client.Flags {
					if _, ok := owned[key]; ok {
						return fmt.Errorf("%s/%s: --client-flag %s is controlled by profile %s", g.ID, c.Role, key, c.Profile)
					}
				}
			}
		}
		return nil
	}
	if err := bind(cfg.Groups); err != nil {
		return err
	}
	for _, groups := range cfg.GroupCandidates {
		if err := bind(groups); err != nil {
			return err
		}
	}
	return nil
}

func clientPath(g environment.GroupSpec, c environment.ClientSpec) string {
	if c.ClientBinary != "" {
		return c.ClientBinary
	}
	return g.ClientBinary
}

type DevelopmentTarget struct {
	Role      string                  `json:"role"`
	Component string                  `json:"component"`
	Host      string                  `json:"host"`
	Binary    string                  `json:"binary"`
	Root      string                  `json:"work_root"`
	SHA256    string                  `json:"sha256,omitempty"`
	Flags     map[string]string       `json:"overrides,omitempty"`
	Endpoint  executor.RemoteEndpoint `json:"-"`
}

func (p *PlanReport) addDevelopmentTargets(g environment.GroupSpec) {
	if g.Mode == "managed" {
		for _, c := range g.Clients {
			root := c.WorkRoot
			if root == "" {
				root = g.WorkRoot
			}
			p.DevelopmentTargets = append(p.DevelopmentTargets, DevelopmentTarget{
				Component: "client", Host: c.HostName, Role: c.Role, Binary: clientPath(g, c), Root: root,
				SHA256: c.BinarySHA256, Flags: configfile.Redact(c.OverrideFlags), Endpoint: remoteEndpoint(g, c),
			})
		}
	}
	for _, r := range g.CacheResources {
		if r.Request.Mode != "isolated" {
			continue
		}
		for i, n := range r.Pool.Nodes {
			if i >= len(r.Request.Members) {
				break
			}
			ep := executor.RemoteEndpoint{Host: n.Host, Helper: n.RemoteHelper, Port: n.SSHPort, ConnectTimeout: n.SSHConnectTimeout, PasswordFile: n.SSHPasswordFile, Password: n.SSHPassword}
			p.DevelopmentTargets = append(p.DevelopmentTargets, DevelopmentTarget{
				Component: "cache", Host: n.HostName, Role: r.Request.Members[i], Binary: n.Binary, Root: n.WorkRoot,
				SHA256: n.BinarySHA256, Flags: configfile.Redact(r.Pool.OverrideFlags[n.ID]), Endpoint: ep,
			})
		}
	}
}

// Runtime hashes become available after publication. Keep the selection
// digest stable so a change to any suite or inventory still blocks the run.
func pinDevProcesses(cfg *environment.Config, d *config.Development) {
	for _, pool := range cfg.CachePools {
		for i := range pool.Nodes {
			n := &pool.Nodes[i]
			n.RuntimeSHA256 = d.Cache.Pins[n.Host+"\x00"+n.Binary]
		}
	}
	bind := func(gs []environment.GroupSpec) {
		for _, g := range gs {
			for i := range g.Clients {
				c := &g.Clients[i]
				c.RuntimeSHA256 = d.Client.Pins[c.Host+"\x00"+clientPath(g, *c)]
			}
			for _, r := range g.CacheResources {
				for i := range r.Pool.Nodes {
					n := &r.Pool.Nodes[i]
					n.RuntimeSHA256 = d.Cache.Pins[n.Host+"\x00"+n.Binary]
				}
			}
		}
	}
	bind(cfg.Groups)
	for _, gs := range cfg.GroupCandidates {
		bind(gs)
	}
}
