package config

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
)

// ResourceGap marks an otherwise valid route that cannot run on this inventory.
// Invalid configuration and execution errors must still block the request.
type ResourceGap struct{ error }

// Resolve on the controller before forwarding a launch to a remote host.
func (e *environmentDocument) dingoForHost(host string) string {
	if path := e.Hosts[host].DingoBinary; path != "" {
		return path
	}
	return e.DingoBinary
}

// Cache-only worker projections carry their local CLI on the pool.
func (e *environmentDocument) resolveStartup(host, poolCLI string, base, override configfile.Startup) (configfile.Startup, error) {
	if base.Launcher == "dingo" || override.Launcher == "dingo" {
		if path := e.dingoForHost(host); path != "" {
			base.CLI = path
		} else if poolCLI != "" {
			base.CLI = poolCLI
		}
	}
	return base.Resolve(override)
}

type workerDocument struct {
	WorkRoot    string `yaml:"work_root"`
	DingoBinary string `yaml:"dingo_binary"`
}

func prepareInventory(file *environmentFileDocument) error {
	e := file.Environment
	c, cache := e.Clients, e.RemoteCache
	if file.Version == nil || *file.Version == 1 {
		if e.Workers != nil || c != nil && (c.ManagedHosts != nil || c.Attached != nil || c.ExpectedMount != nil) ||
			cache != nil && (cache.Binary != "" || cache.ClusterID != "") {
			return fmt.Errorf("shared inventory fields require environment version 2 or 3")
		}
		return nil
	}
	if *file.Version != 2 && !file.v3() {
		return fmt.Errorf("unsupported environment version %d", *file.Version)
	}
	if e.Mode != "" || c != nil && c.Instances != nil || e.Preparation != nil || e.MutableTestFilesystem {
		return fmt.Errorf("version 2 uses managed_hosts and attached mounts; mode, instances, preparation and mutable_test_filesystem are not inventory fields")
	}
	if e.ID == "" || e.Driver != "dingofs" {
		return fmt.Errorf("shared inventory requires environment.id and driver dingofs")
	}
	e.common = true
	e.Mode = "managed"
	for name, h := range e.Hosts {
		if !posix.SafeName(name) || !sshHostPattern.MatchString(h.Address) {
			return fmt.Errorf("invalid host %q", name)
		}
		if h.SSHPort != nil && (*h.SSHPort < 1 || *h.SSHPort > 65535) {
			return file.problem("hosts."+name+".ssh_port", "must be in [1,65535]")
		}
		if h.SSHConnectTimeout != "" {
			t, err := time.ParseDuration(h.SSHConnectTimeout)
			if err != nil || t < time.Second || t > 60*time.Second || t%time.Second != 0 {
				return file.problem("hosts."+name+".ssh_connect_timeout", "expected whole seconds from 1s to 60s")
			}
		}
		if h.SSHPassword != "" && h.SSHPasswordFile != "" {
			return fmt.Errorf("hosts.%s: conflicting SSH authentication", name)
		}
		if h.BaseConfig != "" && !validBase("client", h.BaseConfig) {
			return file.problem("hosts."+name+".base_config", "expected templates/client.conf or a clean absolute path")
		}
		for _, path := range []string{h.DingoBinary, h.ClientBinary, h.WorkRoot, h.RemoteHelper} {
			if path != "" && !cleanConfigPath(path) {
				return fmt.Errorf("invalid program or configuration path on %s", name)
			}
		}
		if err := h.Overrides.ValidateOwned("client"); err != nil {
			return fmt.Errorf("hosts.%s: %w", name, err)
		}
	}
	for host, w := range e.Workers {
		if w.DingoBinary == "" {
			w.DingoBinary = e.dingoForHost(host)
			e.Workers[host] = w
		}
		if e.Hosts[host].Address == "" || !cleanConfigPath(w.WorkRoot) || !cleanConfigPath(w.DingoBinary) {
			return fmt.Errorf("workers.%s requires a declared host, work_root and dingo_binary", host)
		}
	}
	if len(e.MDS) > 0 || cache != nil || c != nil && len(c.ManagedHosts) > 0 {
		if err := validateCacheMDS(e.MDS); err != nil {
			return err
		}
	}
	if c != nil {
		for key, path := range map[string]string{"binary": c.Settings.Binary, "work_root": c.Settings.WorkRoot, "base_config": c.Settings.BaseConfig, "remote_helper": c.Settings.RemoteHelper} {
			if key == "base_config" {
				if path != "" && !validBase("client", path) {
					return file.problem("managed.base_config", "expected templates/client.conf or a clean absolute path")
				}
				continue
			}
			if path != "" && !cleanConfigPath(path) {
				return file.problem("managed."+key, "expected a clean absolute path")
			}
		}
		seen := map[string]bool{}
		for _, host := range c.ManagedHosts {
			if e.Hosts[host].Address == "" || seen[host] {
				return file.problem("managed.hosts", "unknown or duplicate host %q", host)
			}
			h := e.Hosts[host]
			if c.Settings.Binary == "" && h.ClientBinary == "" || c.Settings.WorkRoot == "" && h.WorkRoot == "" {
				return file.problem("managed", "host %s requires binary and work_root", host)
			}
			seen[host] = true
		}
		if err := c.Settings.Overrides.ValidateOwned("client"); err != nil {
			return err
		}
		if len(c.Attached) > 0 && (c.ExpectedMount == nil || !mountSourcePattern.MatchString(c.ExpectedMount.Source) || !filepath.IsAbs(c.ExpectedMount.Root) || filepath.Clean(c.ExpectedMount.Root) != c.ExpectedMount.Root) {
			return file.problem("attached.expected_mount", "requires expected_mount.source and an absolute expected_mount.root")
		}
		for name, m := range c.Attached {
			key := "attached.clients." + name
			switch {
			case !numberedClientRole(name, len(c.Attached)):
				return file.problem(key, "use consecutive client1, client2, ... roles")
			case e.Hosts[m.Host].Address == "":
				return file.problem(key+".host", "requires a declared host")
			case !cleanConfigPath(m.Mount):
				return file.problem(key+".mount", "expected a clean absolute mount path")
			case m.ConfigFile != "" && !cleanConfigPath(m.ConfigFile):
				return file.problem(key+".config_file", "expected a clean absolute path")
			case m.CacheMetricsPort < 0 || m.CacheMetricsPort > 65535:
				return file.problem(key+".cache_metrics_port", "expected a port within [1,65535] or 0 to disable")
			}
		}
		if err := file.checkIsolation(); err != nil {
			return err
		}
	}
	if cache == nil {
		return nil
	}
	for name, g := range cache.BorrowedGroups {
		if g.DingoBinary == "" {
			g.DingoBinary = e.DingoBinary
		}
		cache.BorrowedGroups[name] = g
	}
	for name, p := range cache.IsolatedPools {
		if p.ClusterID == "" {
			p.ClusterID = cache.ClusterID
		}
		if p.DingoBinary == "" {
			p.DingoBinary = e.DingoBinary
		}
		for id, n := range p.Nodes {
			if e.Hosts[n.Host].Address == "" {
				return file.problem("remote_cache.isolated_pools."+name+".nodes."+id+".host", "requires a declared host")
			}
			if n.Binary == "" {
				n.Binary = cache.Binary
			}
			p.Nodes[id] = n
		}
		cache.IsolatedPools[name] = p
	}
	return nil
}

// ValidateInventory checks every declared shared resource without selecting a suite.
func ValidateInventory(path string) error {
	_, err := checkedInventory(path)
	return err
}

func checkedInventory(path string) (*environmentFileDocument, error) {
	file, _, err := readEnvironment(path)
	if err != nil {
		return nil, err
	}
	if err := validateInventory(file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return file, nil
}

func validateInventory(file *environmentFileDocument) error {
	e := file.Environment
	if !e.common {
		return fmt.Errorf("standalone validation requires environment version 2 or 3; use --config with legacy files")
	}
	if (e.Clients == nil || len(e.Clients.ManagedHosts)+len(e.Clients.Attached) == 0) && file.dev == nil && len(file.devPair) == 0 && len(file.CacheNodes)+len(file.CacheGroups) == 0 {
		return fmt.Errorf("inventory has no clients or cache resources")
	}
	if err := file.validateTimings(true); err != nil {
		return err
	}
	if err := file.bindMinIO(); err != nil {
		return err
	}
	if e.ClientRuntime != nil {
		r := e.ClientRuntime.Ports.Range
		for _, host := range e.Clients.ManagedHosts {
			if len(reservedInventoryPorts(e, host)) == r[1]-r[0]+1 {
				return file.problem("managed.port_range", "host %s has no available port after reservations", host)
			}
		}
	}
	if err := resolveCacheNodeHosts(file); err != nil {
		return err
	}
	if err := resolveMemberConfigHosts(file); err != nil {
		return err
	}
	_, err := validateMode(document{Version: 3, Environment: e, CacheNodes: file.CacheNodes, CachePools: file.CachePools, CacheGroups: file.CacheGroups, CacheGroupBindings: file.CacheGroupBindings}, true)
	return err
}

func bindInventory(doc *document, file *environmentFileDocument) error {
	e := file.Environment
	c := e.Clients
	if c == nil {
		// Cache-only inventories still have to reject an explicitly requested client.
		c = &environmentClientsDocument{}
	}
	file.Clients = map[string]clientDocument{}
	file.attached = map[string]clientDocument{}
	managed := false
	for name, g := range doc.Groups {
		attached := g.Mode == "attached"
		managed = managed || !attached && len(g.Clients) > 0
		if attached && c.ExpectedMount != nil {
			if g.ExpectedMount != nil && *g.ExpectedMount != *c.ExpectedMount {
				return fmt.Errorf("group %s expected_mount conflicts with inventory", name)
			}
			g.ExpectedMount = c.ExpectedMount
			doc.Groups[name] = g
		}
		for role, requested := range g.Clients {
			if requested.Host != "" || requested.Mount != "" || requested.BaseConfig != "" || requested.ConfigFile != "" || requested.WorkRoot != "" || requested.ClientBinary != "" ||
				requested.SSHPort != nil || requested.SSHConnectTimeout != "" || requested.SSHPassword != "" || requested.SSHPasswordFile != "" || requested.RemoteHelper != "" || requested.CacheMetricsPort != 0 || requested.ComponentID != "" {
				return fmt.Errorf("group %s client %s: put endpoint settings in the environment inventory", name, role)
			}
			if attached {
				m, ok := c.Attached[role]
				if !ok {
					return file.problem("attached.clients."+role, "group %s client %s: attached mount not found", name, role)
				}
				file.attached[role] = clientDocument{Host: m.Host, Mount: m.Mount, ConfigFile: m.ConfigFile, CacheMetricsPort: m.CacheMetricsPort}
				continue
			}
			idx, err := strconv.Atoi(strings.TrimPrefix(role, "client"))
			if err != nil || !numberedClientRole(role, len(g.Clients)) {
				return fmt.Errorf("group %s client %s: invalid environment client instance", name, role)
			}
			if doc.ClientPlacement == "same-host" {
				idx = 1
			}
			if idx > len(c.ManagedHosts) {
				return ResourceGap{file.problem("managed.hosts", "group %s client %s: environment client instance requires %d hosts, %d available", name, role, idx, len(c.ManagedHosts))}
			}
			host := c.ManagedHosts[idx-1]
			file.Clients[role] = clientDocument{Host: host, Paths: e.Hosts[host].Paths, Overrides: configfile.MergeOverrides(c.Settings.Overrides, e.Hosts[host].Overrides)}
		}
	}
	if err := file.validateTimings(managed); err != nil {
		return err
	}
	if !managed && cacheOnlyDocument(*doc) {
		// A cache member suite can use the same MDS and lock without needing
		// any client program, port range or shutdown timeout.
		e.Filesystem, e.ClientRuntime = nil, nil
		e.ClientBinary, e.ClientBaseConfig, e.WorkRoot, e.RemoteHelper = "", "", "", ""
		e.Lifecycle = lifecycleDocument{CleanupTimeout: e.Lifecycle.CleanupTimeout}
	} else if !managed {
		// Borrowed mounts must not acquire dynamic client or cache ownership.
		e.Mode = "attached"
		e.Filesystem, e.ClientRuntime, e.MDS = nil, nil, nil
		e.DingoBinary, e.ClientBaseConfig, e.ClientBinary, e.WorkRoot, e.RemoteHelper = "", "", "", "", ""
		e.Lifecycle = lifecycleDocument{CleanupTimeout: e.Lifecycle.CleanupTimeout}
		doc.CacheNodes, doc.CachePools = nil, nil
		if !hasExplicitCacheResources(*doc) {
			doc.CacheGroups, doc.CacheGroupBindings = nil, nil
		}
	}
	if err := file.bindMinIO(); err != nil {
		return err
	}
	return resolveHosts(&environmentFileDocument{Hosts: file.Hosts, Clients: file.attached})
}
