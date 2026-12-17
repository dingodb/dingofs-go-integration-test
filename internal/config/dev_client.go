package config

import (
	"fmt"
	"path/filepath"
	"slices"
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
	access                               *envlock.Spec
	Service                              *envlock.Spec `json:"-" yaml:"-"`
	MDS                                  string
	ID, Worker, WorkRoot, Binary, SHA256 string
	Endpoint                             executor.RemoteEndpoint `json:"-" yaml:"-"`
	snapshot                             []byte
	reserved                             []int
	mounts                               []DevMount
	expected                             *mountExpectation
}

func NewDevTarget(path, worker, digest string) (*DevTarget, error) {
	return NewDevTargetWithMDS(path, path, worker, digest)
}

// NewDevTargetWithMDS combines only the execution host budget and the selected
// service's volume-creation inputs. Neither site's existing volume is mounted.
func NewDevTargetWithMDS(path, servicePath, worker, digest string) (*DevTarget, error) {
	file, source, err := readEnvironment(path)
	if err != nil {
		return nil, err
	}
	e := file.Environment
	if !file.v3() || e.Clients == nil || len(e.Clients.ManagedHosts) == 0 || e.ClientRuntime == nil {
		return nil, fmt.Errorf("devtest requires a v3 managed inventory with port_range")
	}
	if err := validateInventory(file); err != nil {
		return nil, err
	}
	if worker == "" {
		worker = e.Clients.ManagedHosts[0]
	}
	if !slices.Contains(e.Clients.ManagedHosts, worker) {
		return nil, fmt.Errorf("worker %q is not in managed.hosts", worker)
	}
	inv, err := ReadRoutingInventory(path)
	if err != nil {
		return nil, err
	}
	if inv.Hash != source.SHA256 {
		return nil, fmt.Errorf("environment changed during devtest selection")
	}
	root := e.Hosts[worker].WorkRoot
	if root == "" {
		root = e.WorkRoot
	}
	binary, err := executor.ClientBuildPath(root, digest)
	if err != nil {
		return nil, err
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
		return nil, fmt.Errorf("developer MDS target requires a v3 inventory with one MDS, dingo_binary and filesystem")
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
	h := e.Hosts[worker]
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
	ports := e.ClientRuntime.Ports.Range
	reserved := reservedInventoryPorts(e, worker)
	managed := map[string]any{"hosts": []string{worker}, "binary": binary, "work_root": root, "port_range": ports}
	for _, k := range []string{"remote_helper", "lifecycle"} {
		if n := mappingValue(mappingValue(file.origin, "managed"), k); n != nil {
			managed[k] = n
		}
	}
	projected := map[string]any{"id": e.ID, "driver": e.Driver, "hosts": map[string]any{worker: host}, "managed": managed,
		"mds": backend.MDS, "filesystem": create, "dingo_binary": backend.DingoBinary}
	if n := mappingValue(file.origin, "cleanup_timeout"); n != nil {
		projected["cleanup_timeout"] = n
	}
	data, err := yaml.Marshal(map[string]any{"version": 3, "environment": projected})
	if err != nil {
		return nil, fmt.Errorf("cannot project devtest inventory")
	}
	return &DevTarget{reserved: reserved, access: e.Lock, Service: &spec, MDS: backend.MDS[0], ID: e.ID, Worker: worker, WorkRoot: root, Binary: binary, SHA256: digest, Endpoint: inv.Hosts[worker], snapshot: data}, nil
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
	cfg, err := loadScoped(suite, "", name, path, match, d.snapshot, nil, d.Attached())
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
	check := func(g *environment.GroupSpec) error {
		if d.Attached() {
			return d.checkMounts(g)
		}
		fs := g.FilesystemLifecycle
		if g.Mode != "managed" || len(g.Clients) == 0 || len(g.MDS) != 1 || g.MDS[0] != d.MDS || fs == nil || fs.Mode != "create" || fs.S3 == nil || len(g.CacheResources) != 0 {
			return fmt.Errorf("devtest requires managed clients with a new filesystem and no external cache")
		}
		fs.WaitForMDS = true
		for i, c := range g.Clients {
			bin := c.ClientBinary
			if bin == "" {
				bin = g.ClientBinary
			}
			if c.HostName != d.Worker || c.Host != d.Endpoint.Host || bin != d.Binary || !filepath.IsAbs(bin) || len(c.PortRange) != 2 {
				return fmt.Errorf("devtest binding mismatch for %s/%s", g.ID, c.Role)
			}
			g.Clients[i].BinarySHA256 = d.SHA256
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
