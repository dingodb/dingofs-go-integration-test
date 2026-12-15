package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/portlease"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"sort"
	"strconv"
)

type portCleanupError struct{ error }

func hasDynamicClients(g environment.GroupSpec) bool {
	for _, c := range g.Clients {
		if len(c.PortRange) == 2 {
			return true
		}
	}
	return false
}

// Reserve known static endpoints even when their group is not currently running.
// Exclusions are conservative across hosts, as legacy endpoint claims are too.
func staticClientPorts(cfg environment.Config, g environment.GroupSpec) []int {
	set := map[int]bool{}
	for _, p := range cfg.ReservedClientPorts {
		set[p] = true
	}
	add := func(g environment.GroupSpec) {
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

// prepareClientRuntime acquires all endpoint batches before any client starts.
// Local and aliased SSH endpoints arbitrate through host-local lease records.
func prepareClientRuntime(ctx context.Context, g environment.GroupSpec, cfg environment.Config, helper string) (environment.GroupSpec, []*executor.PortLease, error) {
	if !hasDynamicClients(g) {
		return g, nil, nil
	}
	g.Clients = append([]environment.ClientSpec(nil), g.Clients...)
	excluded := staticClientPorts(cfg, g)
	type batch struct {
		endpoint executor.RemoteEndpoint
		requests []portlease.Request
	}
	batches := []batch{}
	indices := map[executor.RemoteEndpoint]int{}
	for i, c := range g.Clients {
		endpoint := remoteEndpoint(g, c)
		idx, ok := indices[endpoint]
		if !ok {
			idx = len(batches)
			indices[endpoint] = idx
			batches = append(batches, batch{endpoint: endpoint})
		}
		req := portlease.Request{Name: c.Role, Fixed: c.DummyServerPort, Exclude: excluded}
		if len(c.PortRange) == 2 {
			req.Min, req.Max = c.PortRange[0], c.PortRange[1]
			root := c.WorkRoot
			if root == "" {
				root = g.WorkRoot
			}
			g.Clients[i].WorkRoot = filepath.Join(root, "runtime-"+g.RunID, g.SessionID+"-"+c.Role)
		}
		// A group with runtime allocation reserves its fixed roles as well.
		if req.Fixed == 0 && len(c.PortRange) != 2 {
			return g, nil, fmt.Errorf("runtime group role %s has neither fixed port nor range", c.Role)
		}
		batches[idx].requests = append(batches[idx].requests, req)
	}
	var leases []*executor.PortLease
	for _, b := range batches {
		lease, err := executor.AcquirePorts(ctx, helper, b.endpoint, g.SessionID, b.requests)
		if err != nil {
			clean, cancel := context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
			defer cancel()
			for _, l := range leases {
				if failed := l.Release(clean); failed != nil {
					err = errors.Join(err, &portCleanupError{failed})
				}
			}
			return g, nil, err
		}
		leases = append(leases, lease)
		for i, c := range g.Clients {
			if remoteEndpoint(g, c) == b.endpoint {
				g.Clients[i].DummyServerPort = lease.Ports[c.Role]
			}
		}
	}
	return g, leases, nil
}
func runtimeLeaseEvidence(leases []*executor.PortLease) string {
	type evidence struct {
		Host      string         `json:"host"`
		Directory string         `json:"directory"`
		Ports     map[string]int `json:"ports"`
	}
	out := []evidence{}
	for _, l := range leases {
		host := l.Host
		if host == "" {
			host = "local"
		}
		out = append(out, evidence{host, l.Directory, l.Ports})
	}
	b, _ := json.Marshal(out)
	return string(b)
}
