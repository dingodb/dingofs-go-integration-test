package environment

import (
	"net"
	"slices"
	"sort"
	"strconv"
)

// Reserve known static endpoints even when their group is not currently running.
// Exclusions are conservative across hosts, as legacy endpoint claims are too.
func (cfg Config) StaticClientPorts(g GroupSpec) []int {
	set := map[int]bool{}
	for _, p := range cfg.ReservedClientPorts {
		set[p] = true
	}
	add := func(g GroupSpec) {
		for _, c := range g.Clients {
			if c.DummyServerPort > 0 && len(c.PortRange) == 0 {
				set[c.DummyServerPort] = true
			}
		}
		for _, r := range g.CacheResources {
			for _, n := range r.Pool.Nodes {
				set[n.ListenPort] = true
			}
		}
	}
	for _, v := range cfg.Groups {
		add(v)
	}
	for _, vs := range cfg.GroupCandidates {
		for _, v := range vs {
			add(v)
		}
	}
	add(g)
	for _, p := range cfg.CachePools {
		for _, n := range p.Nodes {
			set[n.ListenPort] = true
		}
	}
	for _, c := range cfg.CacheGroups {
		for _, s := range c.ExpectedMembers {
			_, p, e := net.SplitHostPort(s)
			if e == nil {
				v, _ := strconv.Atoi(p)
				set[v] = true
			}
		}
	}
	out := make([]int, 0, len(set))
	for p := range set {
		if p > 0 {
			out = append(out, p)
		}
	}
	sort.Ints(out)
	return out
}

// ExcludedPorts combines shared reservations with endpoints on this host.
// A remote mount with the same port number must not consume a local slot.
func (c ClientSpec) ExcludedPorts(shared []int) []int {
	if len(c.ReservedPorts) == 0 {
		return shared
	}
	ports := append(slices.Clone(shared), c.ReservedPorts...)
	slices.Sort(ports)
	return slices.Compact(ports)
}

func (c ClientSpec) PortBudget(shared []int) int {
	if len(c.PortRange) != 2 {
		return 0
	}
	lo, hi := c.PortRange[0], c.PortRange[1]
	available := hi - lo + 1
	for _, p := range c.ExcludedPorts(shared) {
		if p >= lo && p <= hi {
			available--
		}
	}
	return available
}
