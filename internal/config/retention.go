package config

import (
	"dingofs-test/internal/executor"
	"fmt"
)

// RetentionTargets excludes borrowed mounts, borrowed groups and dev workspaces.
func RetentionTargets(path, host string, apply bool) (map[executor.RemoteEndpoint]executor.RetentionRequest, error) {
	f, err := checkedInventory(path)
	if err != nil {
		return nil, err
	}
	e := f.Environment
	if e.Retention == nil {
		return nil, fmt.Errorf("integration.retention is not configured")
	}
	targets := map[executor.RemoteEndpoint]executor.RetentionRequest{}
	add := func(name, helper string, roots ...string) {
		if host != "" && host != name {
			return
		}
		h := e.Hosts[name]
		ep := endpoint(h)
		ep.Helper = helper
		q := targets[ep]
		if q.Roots == nil {
			q = executor.RetentionRequest{Policy: *e.Retention, Apply: apply, Roots: map[string][]executor.ClosedArtifact{}}
		}
		for _, root := range roots {
			if root != "" {
				q.Roots[root] = nil
			}
		}
		targets[ep] = q
	}
	if c := e.Clients; c != nil && c.Settings.Runtime != nil {
		for _, name := range c.ManagedHosts {
			h := e.Hosts[name]
			root, helper := h.WorkRoot, h.RemoteHelper
			if root == "" {
				root = c.Settings.WorkRoot
			}
			if helper == "" {
				helper = c.Settings.RemoteHelper
			}
			add(name, helper, root, h.Paths.CacheRoot, h.Paths.LogRoot, h.Paths.MountRoot)
		}
	}
	for _, n := range f.CacheNodes {
		add(n.HostName, n.RemoteHelper, n.WorkRoot, n.Paths.LogRoot)
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("no matching managed nodes")
	}
	return targets, nil
}
