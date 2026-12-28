package config

import (
	"fmt"
	"net"
	"path/filepath"
	"slices"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/filesystem"
	"dingofs-test/internal/preparation"
)

// Only integration is visible to ordinary suites. A developer target projects
// its own client budget and the volume-creation inputs of the selected MDS.
type inventoryV4File struct {
	Version     int `yaml:"version"`
	Environment *struct {
		ID                string                    `yaml:"id"`
		Driver            string                    `yaml:"driver"`
		CleanupTimeout    string                    `yaml:"cleanup_timeout"`
		SSHCredentialsDir string                    `yaml:"ssh_credentials_dir"`
		Hosts             map[string]hostDocument   `yaml:"hosts"`
		WorkerBindings    map[string]string         `yaml:"worker_bindings"`
		ReportContext     string                    `yaml:"report_context"`
		Workers           map[string]workerDocument `yaml:"workers"`
		Attached          *attachedInventory        `yaml:"attached"`
		Dev               *devInventory             `yaml:"dev"`
		Integration       *struct {
			Concurrency    *concurrencyBudget      `yaml:"concurrency"`
			Deployment     *preparation.Deployment `yaml:"deployment"`
			Retention      *configfile.Retention   `yaml:"retention"`
			MDS            []string                `yaml:"mds"`
			Filesystem     *filesystem.Spec        `yaml:"filesystem"`
			Storage        string                  `yaml:"storage"`
			MinIO          *minioV3                `yaml:"minio"`
			DingoQueryHost string                  `yaml:"dingo_query_host"`
			DingoBinary    string                  `yaml:"dingo_binary"`
			Client         *managedInventory       `yaml:"client"`
			Cache          *cacheLayoutV3          `yaml:"remote_cache"`
			LegacyCache    *cacheLayoutV3          `yaml:"cache"`
		} `yaml:"integration"`
	} `yaml:"environment"`
}

type devCache struct {
	Host     string `yaml:"host"`
	ListenIP string `yaml:"listen_ip"`
	Port     int    `yaml:"port"`
	WorkRoot string `yaml:"work_root"`
}

type devInventory struct {
	Cache       *devCache `yaml:"remote_cache"`
	LegacyCache *devCache `yaml:"cache"`
	MDS         string    `yaml:"mds"`
	Filesystem  struct {
		Mode string `yaml:"mode"`
	} `yaml:"filesystem"`
	Client struct {
		Hosts     []string        `yaml:"hosts"`
		WorkRoot  string          `yaml:"work_root"`
		PortRange []int           `yaml:"port_range"`
		Lifecycle clientLifecycle `yaml:"lifecycle"`
	} `yaml:"client"`
}

func (v inventoryV4File) lower(f *environmentFileDocument, dst *inventoryV3File, path string) error {
	e := v.Environment
	if e == nil {
		return fmt.Errorf("environment file requires environment")
	}
	if err := bindClusterCredentials(e.Hosts, path, e.SSHCredentialsDir); err != nil {
		return err
	}
	for key, host := range e.WorkerBindings {
		if !cacheGroupPattern.MatchString(key) {
			return fmt.Errorf("invalid worker_bindings key %q", key)
		}
		if _, ok := e.Workers[host]; !ok {
			return fmt.Errorf("worker_bindings.%s requires registered worker %q", key, host)
		}
	}
	f.workerBindings = e.WorkerBindings
	if e.ReportContext != "" {
		if filepath.IsAbs(e.ReportContext) || filepath.Clean(e.ReportContext) != e.ReportContext || filepath.Ext(e.ReportContext) != ".yaml" {
			return fmt.Errorf("report_context requires a relative YAML path")
		}
		f.reportContext = filepath.Join(filepath.Dir(path), e.ReportContext)
	}
	out := &inventoryV3{ID: e.ID, Driver: e.Driver, CleanupTimeout: e.CleanupTimeout, Hosts: e.Hosts, Workers: e.Workers, Attached: e.Attached}
	if i := e.Integration; i != nil {
		if limit := i.Concurrency; limit != nil {
			if limit.Groups < 1 || limit.Groups > 4 || limit.Cases < 1 || limit.Cases > 4 {
				return fmt.Errorf("integration.concurrency requires max_groups and max_cases_per_group in [1, 4]")
			}
			f.budget = limit
		}
		if d := i.Deployment; d != nil {
			if err := d.Validate(); err != nil {
				return err
			}
			for _, addr := range d.Endpoints {
				if err := validateCacheMDS([]string{addr}); err != nil {
					return fmt.Errorf("deployment endpoints: %w", err)
				}
			}
			f.deployment = d
		}
		out.Retention = i.Retention
		if i.LegacyCache != nil {
			if i.Cache != nil {
				return fmt.Errorf("integration.cache conflicts with integration.remote_cache")
			}
			i.Cache = i.LegacyCache
		}
		if err := validateCacheMDS(i.MDS); err != nil {
			return fmt.Errorf("integration.mds: %w", err)
		}
		out.MDS, out.Filesystem, out.MinIO = i.MDS, i.Filesystem, i.MinIO
		if i.Storage != "" {
			if i.MinIO != nil {
				return fmt.Errorf("integration.storage conflicts with integration.minio")
			}
			storage, err := readStorage(path, i.Storage)
			if err != nil {
				return err
			}
			out.MinIO = storage
		}
		if i.DingoQueryHost != "" {
			if e.Hosts[i.DingoQueryHost].Address == "" || !cleanConfigPath(i.DingoBinary) || !remotePathPattern.MatchString(i.DingoBinary) {
				return fmt.Errorf("integration.dingo_query_host requires a declared SSH host and absolute dingo_binary")
			}
			f.queryHost = i.DingoQueryHost
		}
		out.DingoBinary, out.Managed, out.RemoteCache = i.DingoBinary, i.Client, i.Cache
	}
	if d := e.Dev; d != nil {
		if d.LegacyCache != nil {
			if d.Cache != nil {
				return fmt.Errorf("dev.cache conflicts with dev.remote_cache")
			}
			d.Cache = d.LegacyCache
		}
		if validateCacheMDS([]string{d.MDS}) != nil {
			return fmt.Errorf("dev.mds requires a host:port address")
		}
		if d.Filesystem.Mode != "create" {
			return fmt.Errorf("dev.filesystem.mode must be create")
		}
		c := d.Client
		for _, value := range []string{c.Lifecycle.Health, c.Lifecycle.Unmount, c.Lifecycle.Stop} {
			if _, err := parseLifecycleTimeout(value, 0); err != nil {
				return fmt.Errorf("dev.client.lifecycle: %w", err)
			}
		}
		if len(c.Hosts) == 0 || !cleanConfigPath(c.WorkRoot) || c.WorkRoot == "/" {
			return fmt.Errorf("dev.client requires hosts and an absolute work_root")
		}
		r := c.PortRange
		if len(r) != 2 || r[0] < 1024 || r[0] > r[1] || r[1] > 65535 {
			return fmt.Errorf("invalid dev.client.port_range")
		}
		if k := d.Cache; k != nil {
			if !slices.Contains(c.Hosts, k.Host) || net.ParseIP(k.ListenIP) == nil || k.Port < 1024 || k.Port > 65535 || !cleanConfigPath(k.WorkRoot) {
				return fmt.Errorf("dev.remote_cache requires a dev client host, listen_ip, port and work_root")
			}
			if k.Port >= r[0] && k.Port <= r[1] || pathContains(k.WorkRoot, c.WorkRoot) || pathContains(c.WorkRoot, k.WorkRoot) {
				return fmt.Errorf("dev.remote_cache overlaps dev.client")
			}
			if e.Attached != nil {
				for _, a := range e.Attached.Clients {
					if inventoryHost(e.Hosts[a.Host].Address) == inventoryHost(e.Hosts[k.Host].Address) && (pathContains(a.Mount, k.WorkRoot) || k.Port == a.CacheMetricsPort) {
						return fmt.Errorf("dev.remote_cache overlaps attached mount or metrics")
					}
				}
			}
		}
		for j, h := range c.Hosts {
			if e.Hosts[h].Address == "" || slices.Contains(c.Hosts[:j], h) {
				return fmt.Errorf("invalid or duplicate dev.client.hosts entry %q", h)
			}
			if e.Attached != nil {
				for _, a := range e.Attached.Clients {
					if inventoryHost(e.Hosts[a.Host].Address) == inventoryHost(e.Hosts[h].Address) && pathContains(a.Mount, c.WorkRoot) {
						return fmt.Errorf("dev.client.work_root must be outside attached mounts")
					}
				}
			}
		}
	}
	f.dev = e.Dev
	dst.Version, dst.Environment = v.Version, out
	return nil
}
