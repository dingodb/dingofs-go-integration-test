package config

import (
	"dingofs-test/internal/executor"
	"fmt"
	"os"
)

// DevModes exposes only the declared topology. It grants no capability and
// does not replace target validation, mount probes or environment locking.
type DevModes struct {
	Deployment    string
	Workers       int
	QueryHost     string
	QueryEndpoint executor.RemoteEndpoint `json:"-" yaml:"-"`
	CachePorts    map[string]int
	CacheGroups   map[string][]string
	DingoBinary   string `json:"-" yaml:"-"`

	ID                            string
	DevMDS, DevCacheHost          string
	DevHosts                      []string
	IntegrationMDS                []string
	Mounts                        []DevMount
	Managed                       []string
	BorrowedGroups, IsolatedPools int
}

func ReadDevModes(path string) (DevModes, error) { return ReadDevModesForQuery(path, "") }

// ReadDevModesForQuery selects only a declared SSH alias, without changing mounts or locks.
func ReadDevModesForQuery(path, queryHost string) (DevModes, error) {
	// Read declarations before validating the resolved runtime layout. Work
	// roots and binaries may legitimately arrive on the command line.
	in, err := os.Open(path)
	if err != nil {
		return DevModes{}, err
	}
	defer in.Close()
	var f environmentFileDocument
	_, err = decodeWithDefaults(in, &f, path, &Development{Root: "/tmp/dingofs-test"})
	if err != nil {
		return DevModes{}, err
	}
	if f.Environment == nil {
		return DevModes{}, fmt.Errorf("missing environment")
	}
	m := DevModes{QueryEndpoint: f.Environment.QueryEndpoint, ID: f.Environment.ID, Mounts: f.devPair, DingoBinary: f.Environment.DingoBinary, CachePorts: map[string]int{}, CacheGroups: map[string][]string{}}
	m.Workers = len(f.Environment.Workers)
	if f.deployment != nil {
		m.Deployment = f.deployment.ClusterID
	}
	if queryHost == "" {
		queryHost = f.queryHost
	}
	if queryHost != "" {
		h, ok := f.Environment.Hosts[queryHost]
		if !ok || !sshHostPattern.MatchString(h.Address) || !cleanConfigPath(m.DingoBinary) || !remotePathPattern.MatchString(m.DingoBinary) {
			return DevModes{}, fmt.Errorf("--query-host requires a declared host and absolute dingo_binary")
		}
		m.QueryHost = queryHost
		m.QueryEndpoint = endpoint(h)
	}
	m.IntegrationMDS = f.Environment.MDS
	if f.dev != nil {
		m.DevMDS = f.dev.MDS
		m.DevHosts = f.dev.Client.Hosts
		if f.dev.Cache != nil {
			m.DevCacheHost = f.dev.Cache.Host
		}
	}
	if r := f.Environment.RemoteCache; r != nil {
		m.BorrowedGroups = len(r.BorrowedGroups)
		for name, g := range r.BorrowedGroups {
			m.CacheGroups[name] = g.ExpectedMembers
		}
		m.IsolatedPools = len(r.IsolatedPools)
	}
	if c := f.Environment.Clients; c != nil {
		m.Managed = c.ManagedHosts
		if len(m.Mounts) == 0 && len(c.Attached) > 0 {
			for i := 1; i <= len(c.Attached); i++ {
				a, ok := c.Attached[fmt.Sprintf("client%d", i)]
				if !ok {
					break
				}
				m.Mounts = append(m.Mounts, DevMount{Worker: a.Host, Path: a.Mount})
				m.CachePorts[fmt.Sprintf("client%d", i)] = a.CacheMetricsPort
			}
			if len(m.Mounts) != len(c.Attached) {
				m.Mounts = nil
			}
		}
	}
	return m, nil
}
