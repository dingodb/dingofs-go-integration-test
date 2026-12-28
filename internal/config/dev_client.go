package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/filesystem"
	"go.yaml.in/yaml/v3"
)

// DevTarget pins a content-addressed build or borrowed mounts. Keep the
// private inventory in memory, including during online preflight and execution.
type DevTarget struct {
	sameHost                             bool
	queryEndpoint                        executor.RemoteEndpoint
	CacheBinary, CacheSHA256             string
	access                               *envlock.Spec
	Service                              *envlock.Spec `json:"-" yaml:"-"`
	MDS, ServiceName                     string
	ID, Worker, WorkRoot, Binary, SHA256 string
	Endpoint                             executor.RemoteEndpoint `json:"-" yaml:"-"`
	snapshot                             []byte
	reserved                             []int
	mounts                               []DevMount
	readerMount                          attachedMount
	expected                             *mountExpectation
}

func NewDevTarget(path, worker, digest string) (*DevTarget, error) {
	return NewDevTargetWithMDS(path, "", worker, digest)
}

// NewDevTargetWithMDS combines only the execution host budget and the selected
// service's volume-creation inputs. Neither site's existing volume is mounted.
func NewDevTargetWithMDS(path, servicePath, worker, digest string) (*DevTarget, error) {
	return NewDevBuildTarget(path, servicePath, worker, digest, "")
}

// NewDevBuildTarget adds a single isolated member only for an explicit cache build.
// An empty service path selects the inventory registered for dev.mds.
func NewDevBuildTarget(path, servicePath, worker, digest, cacheDigest string) (*DevTarget, error) {
	file, _, err := readEnvironment(path)
	if err != nil {
		return nil, err
	}
	e := file.Environment
	if !file.v3() {
		return nil, fmt.Errorf("devtest requires a v3 or v4 inventory")
	}
	if err := validateInventory(file); err != nil {
		return nil, err
	}
	var hosts []string
	var ports []int
	root := e.WorkRoot
	if file.scenarios {
		if file.dev == nil {
			return nil, fmt.Errorf("environment.dev is not configured")
		}
		c := file.dev.Client
		hosts, ports, root = c.Hosts, c.PortRange, c.WorkRoot
	} else {
		if e.Clients == nil || len(e.Clients.ManagedHosts) == 0 || e.ClientRuntime == nil {
			return nil, fmt.Errorf("devtest requires a v3 managed inventory with port_range")
		}
		hosts, ports = e.Clients.ManagedHosts, e.ClientRuntime.Ports.Range
	}
	var cache *devCache
	if cacheDigest != "" {
		if file.dev == nil || file.dev.Cache == nil {
			return nil, fmt.Errorf("dev.remote_cache is required for a cache build")
		}
		cache = file.dev.Cache
		if worker == "" {
			worker = cache.Host
		}
		if worker != cache.Host {
			return nil, fmt.Errorf("dev.remote_cache requires worker %s", cache.Host)
		}
	}
	if worker == "" {
		worker = hosts[0]
	}
	if !slices.Contains(hosts, worker) {
		return nil, fmt.Errorf("worker %q is not in managed.hosts or dev.client.hosts", worker)
	}
	h := e.Hosts[worker]
	ep := endpoint(h)
	ep.Helper = h.RemoteHelper
	if !file.scenarios && h.WorkRoot != "" {
		root = h.WorkRoot
	}
	binary, err := executor.ClientBuildPath(root, digest)
	if err != nil {
		return nil, err
	}
	automatic := servicePath == ""
	if automatic {
		servicePath = path
		if file.dev != nil {
			servicePath, err = serviceForAddress(path, file.dev.MDS)
			if err != nil {
				return nil, err
			}
		}
	}
	service := file
	if servicePath != path {
		service, _, err = readEnvironment(servicePath)
		if err != nil {
			return nil, err
		}
		if err = validateInventory(service); err != nil {
			return nil, err
		}
	}
	backend := service.Environment
	if !service.v3() || len(backend.MDS) != 1 || backend.DingoBinary == "" || backend.Filesystem == nil {
		return nil, fmt.Errorf("developer MDS target requires an inventory with one MDS, dingo_binary and filesystem")
	}
	if automatic && file.dev != nil && backend.MDS[0] != file.dev.MDS {
		return nil, fmt.Errorf("dev.mds changed during selection")
	}
	if e.ID == backend.ID && !slices.Equal(e.MDS, backend.MDS) {
		return nil, fmt.Errorf("conflicting MDS for environment %s", e.ID)
	}
	spec := envlock.Spec{}
	if backend.Lock != nil {
		spec = *backend.Lock
	}
	spec.ID = backend.ID
	spec = ResolveID(spec)
	fs := &filesystem.Spec{Mode: "create", NamePrefix: "devtest"}
	if backend.Filesystem.Mode == "create" {
		policy := *backend.Filesystem
		fs = &policy
	}
	if fs.S3 == nil {
		if service.minio == nil {
			return nil, fmt.Errorf("MDS target %s needs minio.s3 to create a temporary volume", backend.ID)
		}
		backend.Filesystem = fs
		if err = service.bindMinIO(); err != nil {
			return nil, err
		}
	}
	// Strip host-specific base files and flags. Keep the original host's
	// reserved ports out of the candidate port budget.

	host := map[string]any{"address": h.Address, "client_binary": binary}
	for _, key := range []string{"ssh_port", "ssh_connect_timeout", "ssh_password_file", "ssh_password", "remote_helper"} {
		if n := mappingValue(mappingValue(mappingValue(file.origin, "hosts"), worker), key); n != nil {
			host[key] = n
		}
	}
	create := map[string]any{"mode": "create", "name_prefix": fs.NamePrefix, "s3": fs.S3}
	if fs.Timeout != "" {
		create["timeout"] = fs.Timeout
	}
	if fs.EnableUIDGIDMap != nil {
		create["enable_uid_gid_map"] = *fs.EnableUIDGIDMap
	}
	budget := *e
	clients := environmentClientsDocument{}
	if e.Clients != nil {
		clients = *e.Clients
	}
	clients.Settings.Runtime = &clientRuntimeDocument{}
	budget.Clients = &clients
	budget.MDS = append(slices.Clone(e.MDS), backend.MDS...)
	if cache != nil {
		clients.Settings.Runtime.Ports.Range = []int{cache.Port, cache.Port}
		if len(reservedInventoryPorts(&budget, worker)) > 0 {
			return nil, fmt.Errorf("dev.remote_cache.port is already reserved")
		}
	}
	clients.Settings.Runtime.Ports.Range = ports

	reserved := reservedInventoryPorts(&budget, worker)
	managed := map[string]any{"hosts": []string{worker}, "binary": binary, "work_root": root, "port_range": ports}
	if file.scenarios {
		managed["lifecycle"] = file.dev.Client.Lifecycle
	}
	for _, k := range []string{"remote_helper", "lifecycle"} {
		if n := mappingValue(mappingValue(file.origin, "managed"), k); !file.scenarios && n != nil {
			managed[k] = n
		}
	}
	projected := map[string]any{"id": e.ID, "driver": e.Driver, "hosts": map[string]any{worker: host}, "managed": managed,
		"mds": backend.MDS, "filesystem": create, "dingo_binary": backend.DingoBinary}
	var cacheBinary string
	if cache != nil {
		cacheBinary, err = executor.BuildPath(cache.WorkRoot, cacheDigest, "cache")
		if err != nil {
			return nil, err
		}
		projected["remote_cache"] = map[string]any{"binary": cacheBinary, "cluster_id": backend.ID,
			"isolated": map[string]any{"host": worker, "listen_ip": cache.ListenIP, "work_root": cache.WorkRoot, "ports": map[string][]int{"joint": {cache.Port}}}}
	}
	if n := mappingValue(file.origin, "cleanup_timeout"); n != nil {
		projected["cleanup_timeout"] = n
	}
	data, err := yaml.Marshal(map[string]any{"version": 3, "environment": projected})
	if err != nil {
		return nil, fmt.Errorf("cannot project devtest inventory")
	}
	return &DevTarget{queryEndpoint: backend.QueryEndpoint, CacheBinary: cacheBinary, CacheSHA256: cacheDigest, reserved: reserved, access: e.Lock, Service: &spec, MDS: backend.MDS[0], ID: e.ID, Worker: worker, WorkRoot: root, Binary: binary, SHA256: digest, Endpoint: ep, ServiceName: strings.TrimSuffix(filepath.Base(servicePath), ".yaml"), snapshot: data}, nil
}

// Load uses the same strict decoder and role binding as an ordinary suite.
// Reject any candidate that changes the selected mounts or managed build.
func (d *DevTarget) Load(suite, name, path string, match BatchFilter) (environment.Config, error) {
	if d.Attached() {
		filter := match
		match = func(profile string, presets map[string]string, ids []string) bool {
			return profile == BorrowedProfile(len(d.mounts), name) && (filter == nil || filter(profile, presets, ids))
		}
	}
	var cfg environment.Config
	var err error
	if !d.Attached() && RunFileVersion(suite) == 1 {
		// Case and module filters apply to the merged plan in filterSuiteTasks.
		cfg, err = loadRunFile(suite, path, d.snapshot)
		cfg.SuiteName = name
	} else {
		cfg, err = loadScoped(suite, "", name, path, match, d.snapshot, nil, d.Attached())
	}
	if err == nil && len(d.reserved) > 0 {
		cfg.ReservedClientPorts = append(cfg.ReservedClientPorts, d.reserved...)
		slices.Sort(cfg.ReservedClientPorts)
		cfg.ReservedClientPorts = slices.Compact(cfg.ReservedClientPorts)
		if err = validatePortBudget(cfg); err != nil {
			return cfg, err
		}
	}
	if d.Attached() && err == nil {
		if name == "smoke" || name == "quick" {
			cfg.Timeout = 10 * time.Minute
		} else if len(d.mounts) == 1 {
			cfg.Timeout = 20 * time.Minute
		}
	}
	if d.access != nil {
		cfg.EnvironmentLock = *d.access
		cfg.EnvironmentLock.ID = d.ID
	}
	if err != nil {
		return cfg, err
	}
	expectedCaches := 0
	if d.CacheBinary != "" {
		expectedCaches = 1
		for key, pool := range cfg.CachePools {
			pool.QueryEndpoint = d.queryEndpoint
			cfg.CachePools[key] = pool
			for j := range pool.Nodes {
				n := &pool.Nodes[j]
				if n.Binary != d.CacheBinary || n.HostName != d.Worker {
					return cfg, fmt.Errorf("dev.remote_cache node binding mismatch")
				}
				n.BinarySHA256 = d.CacheSHA256
				n.SSHPasswordFile = d.Endpoint.PasswordFile
			}
		}
	}
	check := func(g *environment.GroupSpec) error {
		if d.Attached() {
			return d.checkMounts(g)
		}
		fs := g.FilesystemLifecycle
		if g.Mode != "managed" || len(g.Clients) == 0 || len(g.MDS) != 1 || g.MDS[0] != d.MDS || fs == nil || fs.Mode != "create" || fs.S3 == nil || len(g.CacheResources) != expectedCaches {
			return fmt.Errorf("devtest requires managed clients with a new filesystem and the selected cache policy")
		}
		for key, r := range g.CacheResources {
			r.Pool.QueryEndpoint = d.queryEndpoint
			g.CacheResources[key] = r
			if r.Borrowed != nil || r.Request.Mode != "isolated" || len(r.Pool.Nodes) != 1 {
				return fmt.Errorf("dev.remote_cache requires a single isolated member")
			}
			r.Pool.Nodes[0].BinarySHA256 = d.CacheSHA256
			r.Pool.Nodes[0].SSHPasswordFile = d.Endpoint.PasswordFile
		}
		fs.WaitForMDS = true
		fs.QueryEndpoint = d.queryEndpoint
		for i, c := range g.Clients {
			bin := c.ClientBinary
			if bin == "" {
				bin = g.ClientBinary
			}
			if c.HostName != d.Worker || c.Host != d.Endpoint.Host || bin != d.Binary || !filepath.IsAbs(bin) || len(c.PortRange) != 2 {
				return fmt.Errorf("devtest binding mismatch for %s/%s", g.ID, c.Role)
			}
			g.Clients[i].BinarySHA256 = d.SHA256
			g.Clients[i].SSHPasswordFile = d.Endpoint.PasswordFile
		}
		return nil
	}
	for i := range cfg.Groups {
		if err := check(&cfg.Groups[i]); err != nil {
			return cfg, err
		}
		for j := range cfg.GroupCandidates[cfg.Groups[i].ID] {
			if err := check(&cfg.GroupCandidates[cfg.Groups[i].ID][j]); err != nil {
				return cfg, err
			}
		}
	}
	return cfg, nil
}

// Resolve only registered public files, never an arbitrary address supplied to
// the volume tool. Ambiguous ownership would also make lock selection unsafe.
func serviceForAddress(path, address string) (string, error) {
	dir := filepath.Dir(path)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var found string
	for _, entry := range entries {
		if entry.Name() == StorageFilename || !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		candidate := filepath.Join(dir, entry.Name())
		m, err := ReadDevModes(candidate)
		if err != nil {
			return "", fmt.Errorf("resolve dev.mds in %s: %w", entry.Name(), err)
		}
		if !slices.Contains(m.IntegrationMDS, address) {
			continue
		}
		if found != "" {
			return "", fmt.Errorf("ambiguous dev.mds %s in %s and %s", address, filepath.Base(found), entry.Name())
		}
		found = candidate
	}
	if found == "" {
		return "", fmt.Errorf("dev.mds %s has no registered integration.mds", address)
	}
	return found, nil
}
