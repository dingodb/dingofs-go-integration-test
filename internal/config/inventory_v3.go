package config

import (
	"fmt"
	"strings"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/filesystem"
)

// Only a standalone inventory uses this schema. Suite and run versions have
// independent meanings. Decode strictly before converting into the shared model.
type inventoryV3File struct {
	DevTest *struct {
		Attached struct {
			Writer DevMount `yaml:"writer"`
			Reader DevMount `yaml:"reader"`
		} `yaml:"attached"`
	} `yaml:"devtest"`
	Version     int          `yaml:"version"`
	Environment *inventoryV3 `yaml:"environment"`
}
type inventoryV3 struct {
	Retention      *configfile.Retention     `yaml:"-"`
	ID             string                    `yaml:"id"`
	Driver         string                    `yaml:"driver"`
	Lock           *envlock.Spec             `yaml:"lock"`
	CleanupTimeout string                    `yaml:"cleanup_timeout"`
	Hosts          map[string]hostDocument   `yaml:"hosts"`
	MDS            []string                  `yaml:"mds"`
	Filesystem     *filesystem.Spec          `yaml:"filesystem"`
	MinIO          *minioV3                  `yaml:"minio"`
	DingoBinary    string                    `yaml:"dingo_binary"`
	Attached       *attachedInventory        `yaml:"attached"`
	Managed        *managedInventory         `yaml:"managed"`
	RemoteCache    *cacheLayoutV3            `yaml:"remote_cache"`
	Workers        map[string]workerDocument `yaml:"workers"`
}

func (v *inventoryV3File) normalize(f *environmentFileDocument, path string) error {
	e := v.Environment
	if e == nil {
		return fmt.Errorf("environment file requires environment")
	}
	f.Version = &v.Version
	out := &environmentDocument{Retention: e.Retention, ID: e.ID, Driver: e.Driver, Lock: e.Lock, Hosts: e.Hosts, MDS: e.MDS, Filesystem: e.Filesystem, DingoBinary: e.DingoBinary, Workers: e.Workers}
	for name, h := range out.Hosts {
		if path := hostCredential(endpoint(h)); path != "" {
			h.SSHPasswordFile = path
			out.Hosts[name] = h
		}
	}
	if f.queryHost != "" {
		out.QueryEndpoint = endpoint(out.Hosts[f.queryHost])
	}
	bindCoordinator(out)
	f.Environment = out
	if v.DevTest != nil {
		pair := v.DevTest.Attached
		for _, role := range []struct {
			name  string
			mount DevMount
		}{{"writer", pair.Writer}, {"reader", pair.Reader}} {
			if e.Hosts[role.mount.Worker].Address == "" || !cleanConfigPath(role.mount.Path) {
				return fmt.Errorf("devtest.attached.%s requires a registered host and a clean absolute mount path", role.name)
			}
		}
		if pair.Writer == pair.Reader {
			return fmt.Errorf("devtest.attached requires distinct mount roots")
		}
		f.devPair = []DevMount{pair.Writer, pair.Reader}
	}
	if err := f.registerMinIO(e.MinIO, path); err != nil {
		return err
	}
	cache, err := e.RemoteCache.expand(f)
	if err != nil {
		return err
	}
	out.RemoteCache = cache
	c := &environmentClientsDocument{}
	if a := e.Attached; a != nil {
		if len(a.Clients) == 0 {
			return f.problem("attached.clients", "declare at least one borrowed mount")
		}
		c.Attached, c.ExpectedMount = a.Clients, a.ExpectedMount
	}
	if m := e.Managed; m != nil {
		if len(m.Hosts) == 0 {
			return f.problem("managed.hosts", "declare at least one managed host")
		}
		if err := m.normalizeHosts(out.Hosts); err != nil {
			return f.problem("managed", "%v", err)
		}
		c.ManagedHosts = m.Hosts
		c.Settings = environmentClientSettingsDocument{Startup: m.Startup, Binary: m.Binary, BaseConfig: m.BaseConfig, Overrides: m.Overrides, WorkRoot: m.WorkRoot, RemoteHelper: m.RemoteHelper,
			Lifecycle: lifecycleDocument{HealthTimeout: m.Lifecycle.Health, UnmountTimeout: m.Lifecycle.Unmount, StopTimeout: m.Lifecycle.Stop}}
		if m.PortRange != nil {
			c.Settings.Runtime = &clientRuntimeDocument{}
			c.Settings.Runtime.Ports.Range = m.PortRange
		}
	}
	if e.Managed != nil || e.Attached != nil || e.CleanupTimeout != "" {
		c.Settings.Lifecycle.CleanupTimeout = e.CleanupTimeout
		out.Clients = c
	}
	return nil
}

func (f *environmentFileDocument) v3() bool {
	return f.Version != nil && (*f.Version == 3 || *f.Version == 4 || *f.Version == 5)
}

// Diagnostics point at the original file even after normalization. Never render
// the YAML value here (in particular auth files, credentials and overrides).
func (f *environmentFileDocument) field(key string) string {
	if f.scenarios {
		prefix, _, _ := strings.Cut(key, ".")
		switch prefix {
		case "managed":
			return "integration.client" + strings.TrimPrefix(key, prefix)
		case "remote_cache":
			return "integration.remote_cache" + strings.TrimPrefix(key, prefix)
		case "mds", "filesystem", "dingo_binary", "minio":
			return "integration." + key
		}
	}
	if f.v3() {
		return key
	}
	if key == "managed" {
		return "clients.settings"
	}
	for _, pair := range [][2]string{
		{"attached.clients", "clients.attached"}, {"attached.expected_mount", "clients.expected_mount"},
		{"managed.hosts", "clients.managed_hosts"}, {"managed.port_range", "clients.settings.runtime.ports.range"},
		{"managed.", "clients.settings."}, {"cleanup_timeout", "clients.settings.lifecycle.cleanup_timeout"},
	} {
		if tail, ok := strings.CutPrefix(key, pair[0]); ok {
			return pair[1] + tail
		}
	}
	return key
}
func (f *environmentFileDocument) problem(key, format string, args ...any) error {
	key = f.field(key)
	node := f.origin
	for _, k := range strings.Split(key, ".") {
		child := mappingValue(node, k)
		if child == nil {
			break
		}
		node = child
	}
	loc := ""
	if node != nil {
		loc = fmt.Sprintf(" (line %d)", node.Line)
	}
	return fmt.Errorf("environment.%s%s: %s", key, loc, fmt.Sprintf(format, args...))
}

// RoutingInventory is the controller's view of the same strictly decoded
// inventory used to bind suites. It must never be serialized to a worker.
type RoutingInventory struct {
	WorkerBindings map[string]string
	ReportContext  string
	ID, Hash       string
	MDS            []string
	Filesystem     struct{ Name, Mode string }
	Hosts          map[string]executor.RemoteEndpoint `json:"-" yaml:"-"`
	Lock           *envlock.Spec
}

func (inv RoutingInventory) WorkerHost(alias string) (string, error) {
	if host := inv.WorkerBindings[alias]; host != "" {
		return host, nil
	}
	return "", ResourceGap{fmt.Errorf("worker_bindings.%s is not configured", alias)}
}

func ReadRoutingInventory(path string) (RoutingInventory, error) {
	var inv RoutingInventory
	file, src, err := readEnvironment(path)
	if err != nil {
		return inv, err
	}
	e := file.Environment
	if e.ID == "" || e.Mode != "managed" || len(e.MDS) == 0 {
		return inv, fmt.Errorf("invalid managed environment %s", path)
	}
	inv.WorkerBindings, inv.ReportContext = file.workerBindings, file.reportContext
	inv.ID, inv.Hash, inv.MDS, inv.Lock = e.ID, src.SHA256, e.MDS, e.Lock
	if e.Filesystem != nil {
		inv.Filesystem.Name, inv.Filesystem.Mode = e.Filesystem.Name, e.Filesystem.Mode
	}
	inv.Hosts = map[string]executor.RemoteEndpoint{}
	for name, h := range e.Hosts {
		ep := endpoint(h)
		ep.Helper = h.RemoteHelper
		inv.Hosts[name] = ep
	}
	return inv, nil
}

type attachedInventory struct {
	ExpectedMount *mountExpectation        `yaml:"expected_mount"`
	Clients       map[string]attachedMount `yaml:"clients"`
}

type managedInventory struct {
	Startup       configfile.Startup      `yaml:"startup,omitempty" json:"startup,omitzero"`
	Paths         configfile.Paths        `yaml:"paths"`
	Conf          configfile.Overrides    `yaml:"conf"`
	NodeOverrides map[string]nodeOverride `yaml:"overrides"`
	Hosts         []string                `yaml:"hosts"`
	Binary        string                  `yaml:"binary"`
	BaseConfig    string                  `yaml:"base_config"`
	Overrides     configfile.Overrides    `yaml:"base_config_overrides"`
	WorkRoot      string                  `yaml:"work_root"`
	RemoteHelper  string                  `yaml:"remote_helper"`
	PortRange     []int                   `yaml:"port_range"`
	Lifecycle     clientLifecycle         `yaml:"lifecycle"`
}

type clientLifecycle struct {
	Health  string `yaml:"health_timeout"`
	Unmount string `yaml:"unmount_timeout"`
	Stop    string `yaml:"stop_timeout"`
}
