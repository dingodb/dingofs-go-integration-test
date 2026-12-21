package config

import (
	"fmt"
	"maps"
	"net"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"dingofs-test/internal/environment"
)

// Compare declared addresses, not login names. No DNS or SSH in dry-run.
// The host-local helper still checks the actual filesystem and port leases.
func inventoryHost(address string) string {
	address = strings.TrimSuffix(strings.ToLower(address[strings.LastIndexByte(address, '@')+1:]), ".")
	if ip := net.ParseIP(strings.Trim(address, "[]")); ip != nil {
		return ip.String()
	}
	return address
}

func (f *environmentFileDocument) checkIsolation() error {
	e := f.Environment
	c := e.Clients
	if c == nil {
		return nil
	}
	mounts := make(map[string]attachedMount)
	for role, a := range c.Attached {
		mounts["environment."+f.field("attached.clients."+role)] = a
	}
	for i, m := range f.devPair {
		mounts["devtest.attached."+[]string{"writer", "reader"}[i]] = attachedMount{Host: m.Worker, Mount: m.Path}
	}
	for _, prefix := range slices.Sorted(maps.Keys(mounts)) {
		a := mounts[prefix]
		host := inventoryHost(e.Hosts[a.Host].Address)
		check := func(h, root, field string) error {
			if inventoryHost(e.Hosts[h].Address) == host && pathContains(a.Mount, root) {
				return f.problem(field, "work root on %s must be outside %s.mount (borrowed mount)", h, prefix)
			}
			return nil
		}
		for _, h := range c.ManagedHosts {
			root, key := c.Settings.WorkRoot, "managed.work_root"
			if specific := e.Hosts[h].WorkRoot; specific != "" {
				root, key = specific, "hosts."+h+".work_root"
			}
			for _, extra := range []string{e.Hosts[h].Paths.CacheRoot, e.Hosts[h].Paths.LogRoot, e.Hosts[h].Paths.MountRoot} {
				if extra != "" {
					if err := check(h, extra, "paths"); err != nil {
						return err
					}
				}
			}
			if err := check(h, root, key); err != nil {
				return err
			}
		}
		for h, w := range e.Workers {
			if err := check(h, w.WorkRoot, "workers."+h+".work_root"); err != nil {
				return err
			}
		}
		if cache := e.RemoteCache; cache != nil {
			for pool, p := range cache.IsolatedPools {
				for id, n := range p.Nodes {
					base := "remote_cache.isolated_pools." + pool + ".nodes." + id
					rootKey, portKey := base+".work_root", base+".listen_port"
					if n.rootField != "" {
						rootKey = n.rootField
						portKey = "remote_cache.isolated_pools." + pool + ".ports"
						if n.portField != "" {
							portKey = n.portField
						}
					}
					for _, extra := range []string{n.Paths.CacheRoot, n.Paths.LogRoot, n.Paths.MountRoot} {
						if extra != "" {
							if err := check(n.Host, extra, "paths"); err != nil {
								return err
							}
						}
					}
					if err := check(n.Host, n.WorkRoot, rootKey); err != nil {
						return err
					}
					if a.CacheMetricsPort > 0 && (inventoryHost(e.Hosts[n.Host].Address) == host || inventoryHost(inventoryCacheIP(n)) == host) {
						if port := inventoryCachePort(n); port == a.CacheMetricsPort {
							return f.problem(portKey, "port %d conflicts with %s.cache_metrics_port", port, prefix)
						}
					}
				}
			}
		}
	}
	return nil
}

func inventoryCacheIP(n cacheNodeDocument) string {
	if v, ok := n.Overrides["listen_ip"]; ok && v.FromEnv == "" {
		return v.Literal
	}
	if n.ListenIP != nil {
		return *n.ListenIP
	}
	return ""
}

func inventoryCachePort(n cacheNodeDocument) int {
	if v, ok := n.Overrides["listen_port"]; ok && v.FromEnv == "" {
		port, _ := strconv.Atoi(v.Literal)
		return port
	}
	if n.ListenPort != nil {
		return *n.ListenPort
	}
	return 0
}

// A worker cannot receive borrowed mount paths or a controller inventory.
// Forward only the excluded port numbers that intersect its allocation range.
func reservedInventoryPorts(e *environmentDocument, host string) []int {
	if e.Clients == nil || e.Clients.Settings.Runtime == nil {
		return nil
	}
	r := e.Clients.Settings.Runtime.Ports.Range
	if len(r) != 2 {
		return nil
	}
	set := map[int]bool{}
	add := func(p int) {
		if p >= r[0] && p <= r[1] {
			set[p] = true
		}
	}
	for _, p := range e.Clients.Settings.Runtime.Ports.Exclude {
		add(p)
	}
	for _, m := range e.Clients.Attached {
		if host != "" && inventoryHost(e.Hosts[m.Host].Address) == inventoryHost(e.Hosts[host].Address) {
			add(m.CacheMetricsPort)
		}
	}
	for _, s := range e.MDS {
		_, p, _ := net.SplitHostPort(s)
		port, _ := strconv.Atoi(p)
		add(port)
	}
	for _, h := range e.Hosts {
		if host != "" && inventoryHost(h.Address) == inventoryHost(e.Hosts[host].Address) && h.SSHPort != nil {
			add(*h.SSHPort)
		}
	}
	if rc := e.RemoteCache; rc != nil {
		for _, pool := range rc.IsolatedPools {
			for _, n := range pool.Nodes {
				add(inventoryCachePort(n))
			}
		}
		for _, g := range rc.BorrowedGroups {
			for _, s := range g.ExpectedMembers {
				_, p, _ := net.SplitHostPort(s)
				port, _ := strconv.Atoi(p)
				add(port)
			}
		}
	}
	var result []int
	for port := range set {
		result = append(result, port)
	}
	sort.Ints(result)
	return result
}

// Demand is per concurrently started group on one physical host, not the sum
// across serial sessions. Use the same exclusions as the runtime allocator.
func validatePortBudget(cfg environment.Config) error {
	ports := cfg.StaticClientPorts(environment.GroupSpec{})
	for _, g := range cfg.Groups {
		demand := map[string]int{}
		for _, client := range g.Clients {
			if len(client.PortRange) != 2 {
				continue
			}
			key := inventoryHost(client.Host)
			demand[key]++
			lo, hi := client.PortRange[0], client.PortRange[1]
			available := client.PortBudget(ports)
			if demand[key] > available {
				host := client.HostName
				if host == "" {
					host = "local"
				}
				return fmt.Errorf("group %s host %s: client port range [%d, %d] requires %d ports, %d available after reservations", g.ID, host, lo, hi, demand[key], available)
			}
		}
	}
	return nil
}

func (f *environmentFileDocument) validateTimings(managed bool) error {
	e := f.Environment
	if e.Clients == nil {
		return nil
	}
	c := e.Clients.Settings
	l := c.Lifecycle
	if _, err := parseLifecycleTimeout(l.CleanupTimeout, 15*time.Second); err != nil {
		return f.problem("cleanup_timeout", "expected duration in [1s, 10m]")
	}
	if !managed {
		return nil
	}
	for name, value := range map[string]string{"health_timeout": l.HealthTimeout, "unmount_timeout": l.UnmountTimeout, "stop_timeout": l.StopTimeout} {
		if _, err := parseLifecycleTimeout(value, time.Second); err != nil {
			return f.problem("managed.lifecycle."+name, "expected duration in [1s, 10m]")
		}
	}
	if c.Runtime != nil {
		bounds := c.Runtime.Ports.Range
		if len(bounds) != 2 || bounds[0] < 1024 || bounds[1] > 65535 || bounds[0] > bounds[1] {
			return f.problem("managed.port_range", "expected [start, end] within [1024, 65535]")
		}
	}
	return nil
}
