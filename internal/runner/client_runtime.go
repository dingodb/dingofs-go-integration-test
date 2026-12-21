package runner

import (
	"context"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/portlease"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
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

// prepareClientRuntime acquires all endpoint batches before any client starts.
// Local and aliased SSH endpoints arbitrate through host-local lease records.
func prepareClientRuntime(ctx context.Context, g environment.GroupSpec, cfg environment.Config, helper string) (environment.GroupSpec, []*executor.PortLease, error) {
	if !hasDynamicClients(g) {
		return g, nil, nil
	}
	g.Clients = append([]environment.ClientSpec(nil), g.Clients...)
	workspace := configfile.NewWorkspace(g.RunStarted, g.RunID, g.SessionID, g.ID)
	excluded := cfg.StaticClientPorts(g)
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
		req := portlease.Request{Name: c.Role, Fixed: c.DummyServerPort, Exclude: c.ExcludedPorts(excluded)}
		if len(c.PortRange) == 2 {
			req.Min, req.Max = c.PortRange[0], c.PortRange[1]
			root := c.WorkRoot
			if root == "" {
				root = g.WorkRoot
			}
			relative, err := workspace.RoleDir(c.Role)
			if err != nil {
				return g, nil, err
			}
			g.Clients[i].Workspace = workspace
			g.Clients[i].Paths = c.Paths.Scope(relative)
			g.Clients[i].WorkRoot = filepath.Join(root, relative)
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
