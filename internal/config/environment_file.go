package config

import (
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/preparation"
	"dingofs-test/internal/report"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"go.yaml.in/yaml/v3"
)

type hostDocument struct {
	DingoBinary       string               `yaml:"dingo_binary,omitempty" json:"dingo_binary,omitempty"`
	Paths             configfile.Paths     `json:",omitzero" yaml:"-"`
	Overrides         configfile.Overrides `yaml:"base_config_overrides"`
	BaseConfig        string               `yaml:"base_config"`
	Address           string               `yaml:"address"`
	RemoteHelper      string               `yaml:"remote_helper"`
	SSHPort           *int                 `yaml:"ssh_port"`
	SSHConnectTimeout string               `yaml:"ssh_connect_timeout"`
	SSHPasswordFile   string               `yaml:"ssh_password_file"`
	SSHPassword       string               `yaml:"ssh_password"`
	ClientBinary      string               `yaml:"client_binary"`
	WorkRoot          string               `yaml:"work_root"`
}
type cacheLayoutDocument struct {
	isolatedJoint  string
	legacyManaged  bool                            // Retain the input spelling for diagnostics.
	Binary         string                          `yaml:"binary"`
	ClusterID      string                          `yaml:"cluster_id"`
	Bindings       map[string]string               `yaml:"bindings"`
	BorrowedGroups map[string]cacheGroupDocument   `yaml:"borrowed_groups"`
	IsolatedPools  map[string]isolatedPoolDocument `yaml:"isolated_pools"`
}
type environmentFileDocument struct {
	budget         *concurrencyBudget
	workerBindings map[string]string
	reportContext  string
	deployment     *preparation.Deployment
	queryHost      string
	dev            *devInventory
	scenarios      bool
	devPair        []DevMount
	origin         *yaml.Node
	minio          *minioV3
	attached       map[string]clientDocument
	Version        *int                 `yaml:"version"`
	Environment    *environmentDocument `yaml:"environment"`

	CacheNodes         map[string]cacheNodeDocument  `yaml:"-"`
	CachePools         map[string]cachePoolDocument  `yaml:"-"`
	Hosts              map[string]hostDocument       `yaml:"-"`
	CacheGroups        map[string]cacheGroupDocument `yaml:"-"`
	CacheGroupBindings map[string]string             `yaml:"-"`
	Clients            map[string]clientDocument     `yaml:"-"`
	Preparation        *preparation.Spec             `yaml:"-"`
}

func readEnvironment(path string) (*environmentFileDocument, environment.ProfileSource, error) {
	return readWithDefaults(path, nil)
}

func readWithDefaults(path string, dev *Development) (*environmentFileDocument, environment.ProfileSource, error) {
	var source environment.ProfileSource
	real, err := filepath.Abs(path)
	if err != nil {
		return nil, source, err
	}
	real, err = filepath.EvalSymlinks(real)
	if err != nil {
		return nil, source, err
	}
	f, err := os.Open(real)
	if err != nil {
		return nil, source, err
	}
	defer f.Close()
	return decodeWithDevelopment(f, real, dev)
}

func decodeEnvironment(f io.Reader, path string) (*environmentFileDocument, environment.ProfileSource, error) {
	return decodeWithDevelopment(f, path, nil)
}

func decodeWithDevelopment(f io.Reader, path string, dev *Development) (*environmentFileDocument, environment.ProfileSource, error) {
	var doc environmentFileDocument
	var source environment.ProfileSource
	b, err := decodeWithDefaults(f, &doc, path, dev)
	if err != nil {
		return nil, source, fmt.Errorf("%s: %w", path, err)
	}
	if dev != nil {
		if err = dev.apply(&doc); err != nil {
			return nil, source, err
		}
	}
	if err = adaptEnvironmentLayout(&doc); err != nil {
		return nil, source, fmt.Errorf("%s: %w", path, err)
	}
	if doc.Environment == nil {
		return nil, source, fmt.Errorf("environment file requires environment")
	}
	source = report.NewSource(path, b)
	return &doc, source, nil
}

func adaptEnvironmentLayout(doc *environmentFileDocument) error {
	if doc.Environment == nil {
		return nil
	}
	e := doc.Environment
	if err := prepareInventory(doc); err != nil {
		return err
	}
	doc.Hosts = e.Hosts
	doc.Preparation = e.Preparation
	if e.Clients != nil {
		settings := e.Clients.Settings
		for name, b := range doc.Environment.Clients.Instances {
			b.Paths = settings.Paths
			b.Overrides = configfile.MergeOverrides(settings.Overrides, e.Hosts[b.Host].Overrides, b.Overrides)
			if err := b.Overrides.ValidateOwned("client"); err != nil {
				return fmt.Errorf("client %s: %w", name, err)
			}
			if e.Mode == "attached" && len(b.Overrides) > 0 {
				return fmt.Errorf("attached client %s cannot apply base_config_overrides", name)
			}
			doc.Environment.Clients.Instances[name] = b
		}
		e.ClientBinary = settings.Binary
		e.ClientStartup = settings.Startup
		e.ClientBaseConfig = settings.BaseConfig
		e.WorkRoot = settings.WorkRoot
		e.RemoteHelper = settings.RemoteHelper
		e.ClientRuntime = settings.Runtime
		e.Lifecycle = settings.Lifecycle
		doc.Clients = e.Clients.Instances
	}
	cache := e.RemoteCache
	if cache == nil {
		return nil
	}
	doc.CacheGroupBindings = cache.Bindings
	if cache.BorrowedGroups != nil {
		doc.CacheGroups = make(map[string]cacheGroupDocument, len(cache.BorrowedGroups))
		for name, group := range cache.BorrowedGroups {
			if group.Ownership == "" {
				group.Ownership = "borrowed"
			}
			doc.CacheGroups[name] = group
		}
	}
	if cache.IsolatedPools == nil {
		return nil
	}
	doc.CachePools = make(map[string]cachePoolDocument, len(cache.IsolatedPools))
	doc.CacheNodes = map[string]cacheNodeDocument{}
	poolNames := make([]string, 0, len(cache.IsolatedPools))
	for name := range cache.IsolatedPools {
		poolNames = append(poolNames, name)
	}
	slices.Sort(poolNames)
	for _, name := range poolNames {
		pool := cache.IsolatedPools[name]
		nodeNames := make([]string, 0, len(pool.Nodes))
		for id := range pool.Nodes {
			if _, exists := doc.CacheNodes[id]; exists {
				return fmt.Errorf("isolated pool node %s is declared in multiple pools", id)
			}
			doc.CacheNodes[id] = pool.Nodes[id]
			nodeNames = append(nodeNames, id)
		}
		slices.Sort(nodeNames)
		if pool.Order != nil {
			// Generated v3 IDs are numeric by position. After 99, lexical
			// order would put 100 before 11. Worker snapshots carry this
			// order explicitly when needed, with no extra resource claims.
			if !doc.v3() {
				ordered := slices.Clone(pool.Order)
				slices.Sort(ordered)
				if doc.Version != nil || len(e.Hosts) > 0 || !slices.Equal(nodeNames, ordered) {
					return fmt.Errorf("pool %s: node_order must exactly cover local worker nodes", name)
				}
			}
			nodeNames = pool.Order
		}
		doc.CachePools[name] = cachePoolDocument{Nodes: nodeNames, GroupPrefix: pool.GroupPrefix, ClusterID: pool.ClusterID, DingoBinary: pool.DingoBinary}
	}
	return nil
}
func bindEnvironment(doc *document, env *environmentFileDocument) error {
	if doc.ClientPlacement != "" && doc.ClientPlacement != "same-host" {
		return fmt.Errorf("invalid client_placement %q", doc.ClientPlacement)
	}
	if env.Environment.common {
		if err := bindInventory(doc, env); err != nil {
			return err
		}
	}
	if err := resolveHosts(env); err != nil {
		return err
	}
	if env.Preparation != nil {
		if err := env.Preparation.Validate(); err != nil {
			return err
		}
	}
	for name, g := range doc.Groups {
		mode := g.Mode
		if mode == "" {
			mode = doc.Environment.Mode
		}
		for role, c := range g.Clients {
			if len(c.Overrides) > 0 {
				return fmt.Errorf("group %s client %s: declare base_config_overrides in environment.clients", name, role)
			}
			key := role
			b, ok := env.Clients[key]
			if mode == "attached" && env.Environment.common {
				b, ok = env.attached[key]
			}
			if !ok {
				return fmt.Errorf("group %s client %s: environment client instance not found", name, role)
			}
			if ok {
				// A client identity is a complete endpoint, not a partial merge of two hosts.
				c.ComponentID = b.ComponentID
				c.Paths = b.Paths
				c.Overrides = b.Overrides
				c.BaseConfig, c.ConfigFile = b.BaseConfig, b.ConfigFile
				c.CacheMetricsPort = b.CacheMetricsPort
				if mode == "managed" && c.BaseConfig == "" && b.HostName != "" {
					c.BaseConfig = env.Hosts[b.HostName].BaseConfig
				}
				c.ID = key
				c.HostName = b.HostName
				c.Host, c.RemoteHelper, c.SSHPort, c.SSHConnectTimeout, c.SSHPasswordFile, c.SSHPassword = b.Host, b.RemoteHelper, b.SSHPort, b.SSHConnectTimeout, b.SSHPasswordFile, b.SSHPassword
				if mode == "attached" {
					c.Mount, c.Host, c.RemoteHelper, c.SSHPort, c.SSHConnectTimeout, c.SSHPasswordFile, c.SSHPassword = b.Mount, b.Host, b.RemoteHelper, b.SSHPort, b.SSHConnectTimeout, b.SSHPasswordFile, b.SSHPassword
				} else {
					c.ClientBinary, c.WorkRoot = b.ClientBinary, b.WorkRoot
					if b.DummyServerPort != nil {
						if c.DummyServerPort != nil && *c.DummyServerPort != *b.DummyServerPort {
							return fmt.Errorf("group %s client %s port conflicts with environment instance", name, role)
						}
						c.DummyServerPort = b.DummyServerPort
						c.EnvironmentPort = true
					}
				}
			}
			if env.Preparation != nil {
				found := false
				for _, component := range env.Preparation.Components {
					if component.ID == c.ComponentID && component.Kind == "client" {
						want := "running"
						if mode == "managed" {
							want = "prepared"
						}
						if component.ClientState != want {
							return fmt.Errorf("group %s role %s requires %s component state", name, role, want)
						}

						if mode == "attached" {
							if component.Mount != c.Mount || component.Host != c.Host {
								return fmt.Errorf("group %s role %s differs from inventoried client mount/host", name, role)
							}
						} else {
							binary := doc.Environment.ClientBinary
							if g.ClientBinary != nil {
								binary = *g.ClientBinary
							}
							if c.ClientBinary != "" {
								binary = c.ClientBinary
							}
							if component.Binary != binary || component.Host != c.Host {
								return fmt.Errorf("group %s role %s differs from inventoried client binary/host", name, role)
							}
						}
						found = true
					}
				}
				if !found {
					return fmt.Errorf("group %s role %s requires an inventoried client component_id", name, role)
				}
			}
			g.Clients[role] = c
		}
		if doc.ClientPlacement == "same-host" && hasDifferentHosts(g.Clients) {
			return fmt.Errorf("group %s requires same-host clients", name)
		}
		doc.Groups[name] = g
	}
	return nil
}

// Existing documents retain their strict validation. Explicit group modes let
// one environment serve both borrowed mounts and dynamically owned clients.
func validateDocument(doc document, path string) (environment.Config, error) {
	sources, err := doc.resolveProfileSources(path)
	if err != nil {
		return environment.Config{}, err
	}
	if doc.Environment != nil && doc.Environment.ClientRuntime != nil {
		bounds := doc.Environment.ClientRuntime.Ports.Range
		if len(bounds) != 2 || bounds[0] < 1024 || bounds[1] > 65535 || bounds[0] > bounds[1] {
			return environment.Config{}, fmt.Errorf("invalid client_runtime ports.range")
		}
		managed := doc.Environment.Mode == "managed"
		for _, g := range doc.Groups {
			mode := g.Mode
			if mode == "" {
				mode = doc.Environment.Mode
			}
			managed = managed || (mode == "managed" && len(g.Clients) > 0)
		}
		if !managed {
			return environment.Config{}, fmt.Errorf("client_runtime requires managed client groups")
		}
	}

	if doc.Environment != nil && doc.Environment.Filesystem != nil && !cacheOnlyDocument(doc) {
		managed := false
		for _, g := range doc.Groups {
			mode := g.Mode
			if mode == "" {
				mode = doc.Environment.Mode
			}
			managed = managed || mode == "managed" && len(g.Clients) > 0
		}
		if !managed {
			return environment.Config{}, fmt.Errorf("filesystem requires managed client groups")
		}
		if err := doc.Environment.filesystemPolicy().Validate(doc.Environment.filesystemName()); err != nil {
			return environment.Config{}, err
		}
	}

	explicit := false
	for _, g := range doc.Groups {
		explicit = explicit || g.Mode != ""
	}
	if !explicit {
		cfg, err := validateSingleModeDocument(doc)
		cfg.ProfileSources = sources
		return cfg, err
	}
	var result environment.Config
	// Validate each mode with all suites/case sets still checked after merging.
	for _, mode := range []string{"attached", "managed", ""} {
		sub := doc
		env := *doc.Environment
		env.Mode = mode
		if mode != "managed" {
			env.Filesystem = nil
			env.ClientRuntime = nil
			env.DingoBinary = ""
		}
		sub.Environment = &env
		sub.Groups = map[string]groupDocument{}
		sub.Suites = nil
		for name, g := range doc.Groups {
			m := g.Mode
			if m == "" {
				m = doc.Environment.Mode
			}
			if m != "attached" && m != "managed" && !(m == "" && len(g.Clients) == 0 && len(g.Resources.Cache) > 0) {
				return result, fmt.Errorf("invalid group mode %q", m)
			}
			if m == mode {
				sub.Groups[name] = g
			}
		}
		if len(sub.Groups) == 0 {
			continue
		}
		if mode == "attached" {
			if env.common {
				env.ClientBinary, env.WorkRoot, env.RemoteHelper = "", "", ""
				env.MDS = nil
				sub.CacheNodes, sub.CachePools = nil, nil
			}
			sub.Profiles = nil
			sub.ProfileFiles = nil
			if !hasExplicitCacheResources(sub) {
				sub.CacheGroups = nil
				sub.CacheGroupBindings = nil
			}
			// Attached sessions do not own client lifecycle, but they still own
			// their test namespace and may need an explicit cleanup budget.
			cleanupTimeout := env.Lifecycle.CleanupTimeout
			env.Lifecycle = environmentDocument{}.Lifecycle
			env.Lifecycle.CleanupTimeout = cleanupTimeout
			env.ClientBaseConfig = ""
		}
		cfg, err := validateSingleModeDocument(sub)
		if err != nil {
			return result, err
		}
		if result.Required == nil {
			result = cfg
		} else {
			result.Groups = append(result.Groups, cfg.Groups...)
			for k, v := range cfg.ProfileExclusions {
				if result.ProfileExclusions == nil {
					result.ProfileExclusions = map[string][]environment.ProfileExclusion{}
				}
				result.ProfileExclusions[k] = v
			}
			for k, v := range cfg.Required {
				result.Required[k] = v
			}
			for k, v := range cfg.CacheGroups {
				result.CacheGroups[k] = v
			}
			for k, v := range cfg.CachePools {
				result.CachePools[k] = v
			}
			if mode == "managed" {
				result.CacheGroups = cfg.CacheGroups
			}
		}
	}
	if err := doc.validateSelectionReferences(); err != nil {
		return result, err
	}
	result.ProfileSources = sources
	sort.Slice(result.Groups, func(i, j int) bool { return result.Groups[i].ID < result.Groups[j].ID })
	return result, nil
}
func ValidateFile(path, external string) (environment.Config, error) {
	real, err := filepath.Abs(path)
	if err != nil {
		return environment.Config{}, err
	}
	real, err = filepath.EvalSymlinks(real)
	if err != nil {
		return environment.Config{}, err
	}
	f, err := os.Open(real)
	if err != nil {
		return environment.Config{}, err
	}
	defer f.Close()
	cfg, _, err := loadResolvedEnvironment(f, real, external)
	return cfg, err
}

type SessionListing struct {
	EnvironmentProfile string   `json:"environment_profile,omitempty"`
	Session            string   `json:"session"`
	Cases              []string `json:"cases"`
}

type SuiteInfo struct {
	Description string
	Subset      bool
}

type Listing struct {
	Info            map[string]SuiteInfo        `json:"-"`
	ConfigVersion   int                         `json:"-"`
	ClientPlacement string                      `json:"-"`
	Selections      map[string][]SessionListing `json:"selections,omitempty"`
	Groups          map[string][]string         `json:"groups"`
	Suites          map[string][]string         `json:"suites"`
}

func ListFile(path string) (Listing, error) {
	out := Listing{Info: map[string]SuiteInfo{}, Selections: map[string][]SessionListing{}, Groups: map[string][]string{}, Suites: map[string][]string{}}
	f, err := os.Open(path)
	if err != nil {
		return out, err
	}
	defer f.Close()
	var doc document
	if _, err = decodeDocumentAt(f, &doc, path); err != nil {
		return out, err
	}
	out.ConfigVersion = doc.Version
	out.ClientPlacement = doc.ClientPlacement
	if doc.setupNames != nil {
		out.ConfigVersion = 4
	}
	if doc.Version != 3 {
		return out, fmt.Errorf("run config requires version 4")
	}
	for name, g := range doc.Groups {
		ids := []string{}
		for _, ref := range g.CaseSets {
			set, ok := doc.CaseSets[ref]
			if !ok {
				return out, fmt.Errorf("unknown case set %s", ref)
			}
			ids = append(ids, set...)
		}
		out.Groups[name] = append(ids, g.Cases...)
	}
	for name, s := range doc.Suites {
		seen := map[string]bool{}
		for _, g := range s.Groups {
			if _, ok := doc.Groups[g]; !ok || seen[g] {
				return out, fmt.Errorf("invalid suite group %s", g)
			}
			seen[g] = true
			origin := doc.setupNames[g]
			out.Info[name] = SuiteInfo{Description: origin.description, Subset: origin.subset}
			out.Selections[name] = append(out.Selections[name], SessionListing{EnvironmentProfile: doc.setupNames[g].name, Session: g, Cases: out.Groups[g]})
		}
		out.Suites[name] = s.Groups
	}
	return out, nil
}

// Host inventory resolves once; client identities remain complete endpoints.
func resolveHosts(env *environmentFileDocument) error {
	for name, h := range env.Hosts {
		if !posix.SafeName(name) || h.Address == "" || !sshHostPattern.MatchString(h.Address) {
			return fmt.Errorf("invalid host %q", name)
		}
	}
	for id, c := range env.Clients {
		if !posix.SafeName(id) {
			return fmt.Errorf("invalid client identity %q", id)
		}
		if len(env.Hosts) > 0 && c.Host != "" {
			h, ok := env.Hosts[c.Host]
			if !ok {
				return fmt.Errorf("client %s references unknown host %s", id, c.Host)
			}
			c.HostName = c.Host
			c.Host = h.Address
			if c.RemoteHelper == "" {
				c.RemoteHelper = h.RemoteHelper
			}
			if c.SSHPort == nil {
				c.SSHPort = h.SSHPort
			}
			if c.SSHConnectTimeout == "" {
				c.SSHConnectTimeout = h.SSHConnectTimeout
			}
			if c.SSHPasswordFile == "" && c.SSHPassword == "" {
				c.SSHPasswordFile = h.SSHPasswordFile
				c.SSHPassword = h.SSHPassword
			}

			if c.ClientBinary == "" {
				c.ClientBinary = h.ClientBinary
			}
			if c.WorkRoot == "" {
				c.WorkRoot = h.WorkRoot
			}
		}
		env.Clients[id] = c
	}
	return nil
}

// EnvironmentAccess reads only the identity and lock policy from a validated
// document. It does not resolve credentials or require a managed client.
func EnvironmentAccess(path string) (envlock.Spec, error) {
	f, _, err := readEnvironment(path)
	if err != nil {
		return envlock.Spec{}, err
	}
	var s envlock.Spec
	if f.Environment.Lock != nil {
		s = *f.Environment.Lock
	}
	s.ID = f.Environment.ID
	return ResolveID(s), nil
}
