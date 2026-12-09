package config

import (
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/filesystem"
	"dingofs-test/internal/preparation"
	"fmt"
	"go.yaml.in/yaml/v3"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

type profileDocument struct {
	CacheStore           string  `yaml:"cache_store"`
	EnableCache          *bool   `yaml:"enable_cache"`
	EnableStage          *bool   `yaml:"enable_stage"`
	CacheGroup           *string `yaml:"cache_group"`
	CacheGroupRef        *string `yaml:"cache_group_ref"`
	FillGroupCache       *bool   `yaml:"fill_group_cache"`
	VFSDataWriteback     *bool   `yaml:"vfs_data_writeback"`
	WritebackSuffix      *string `yaml:"vfs_data_writeback_suffix"`
	AttrCacheTimeoutS    *int    `yaml:"fuse_attr_cache_timeout_s"`
	EntryCacheTimeoutS   *int    `yaml:"fuse_entry_cache_timeout_s"`
	ReaddirCache         *bool   `yaml:"fuse_enable_readdir_cache"`
	WriteBandwidthMB     *uint32 `yaml:"io_bandwidth_write_mb"`
	CacheShards          *uint32 `yaml:"shards"`
	UploadStageInflights *uint32 `yaml:"upload_stage_max_inflights"`
	DentryCacheTTLS      *int    `yaml:"vfs_meta_dentry_cache_ttl_s"`
	InodeAttrTTLS        *int    `yaml:"vfs_meta_inode_attr_ttl_s"`
}

type clientRuntimeDocument struct {
	Ports struct {
		Range []int `yaml:"range"`
	} `yaml:"ports"`
}

type lifecycleDocument struct {
	HealthTimeout  string `yaml:"health_timeout"`
	UnmountTimeout string `yaml:"unmount_timeout"`
	StopTimeout    string `yaml:"stop_timeout"`
	CleanupTimeout string `yaml:"cleanup_timeout"`
}

type environmentClientSettingsDocument struct {
	Binary       string                 `yaml:"binary"`
	BaseConfig   string                 `yaml:"base_config"`
	WorkRoot     string                 `yaml:"work_root"`
	RemoteHelper string                 `yaml:"remote_helper"`
	Runtime      *clientRuntimeDocument `yaml:"runtime"`
	Lifecycle    lifecycleDocument      `yaml:"lifecycle"`
}

type environmentClientsDocument struct {
	Settings  environmentClientSettingsDocument `yaml:"settings"`
	Instances map[string]clientDocument         `yaml:"instances"`
}

type environmentDocument struct {
	Clients               *environmentClientsDocument `yaml:"clients"`
	Hosts                 map[string]hostDocument     `yaml:"hosts"`
	RemoteCache           *cacheLayoutDocument        `yaml:"remote_cache"`
	Preparation           *preparation.Spec           `yaml:"preparation"`
	ID                    string                      `yaml:"id"`
	Lock                  *envlock.Spec               `yaml:"lock"`
	Filesystem            *filesystem.Spec            `yaml:"filesystem"`
	Mode                  string                      `yaml:"mode"`
	Driver                string                      `yaml:"driver"`
	MDS                   []string                    `yaml:"mds"`
	MutableTestFilesystem bool                        `yaml:"mutable_test_filesystem"`
	DingoBinary           string                      `yaml:"dingo_binary"`

	ClientRuntime    *clientRuntimeDocument `yaml:"-"`
	ClientBaseConfig string                 `yaml:"-"`
	ClientBinary     string                 `yaml:"-"`
	WorkRoot         string                 `yaml:"-"`
	RemoteHelper     string                 `yaml:"-"`
	Lifecycle        lifecycleDocument      `yaml:"-"`
}

func (e environmentDocument) filesystemName() string {
	if e.Filesystem != nil && e.Filesystem.Mode == "existing" {
		return e.Filesystem.Name
	}
	return ""
}

func (e environmentDocument) filesystemPolicy() *filesystem.Spec {
	if e.Filesystem == nil {
		return nil
	}
	policy := *e.Filesystem
	policy.DingoBinary = e.DingoBinary
	return &policy
}

type clientDocument struct {
	BaseConfig       string `yaml:"base_config"`
	ConfigFile       string `yaml:"config_file"`
	CacheMetricsPort int    `yaml:"cache_metrics_port"`
	ID               string `yaml:"-"`
	HostName         string `yaml:"-"`
	ClientBinary     string `yaml:"client_binary"`
	WorkRoot         string `yaml:"work_root"`
	EnvironmentPort  bool   `yaml:"-"`
	ComponentID      string `yaml:"component_id"`

	Profile           string `yaml:"profile"`
	Mount             string `yaml:"mount"`
	Host              string `yaml:"host"`
	RemoteHelper      string `yaml:"remote_helper"`
	SSHPort           *int   `yaml:"ssh_port"`
	SSHConnectTimeout string `yaml:"ssh_connect_timeout"`
	DummyServerPort   *int   `yaml:"dummy_server_port"`
	SSHPasswordFile   string `yaml:"ssh_password_file"`
	SSHPassword       string `yaml:"ssh_password"`
	SubdirSourceRole  string `yaml:"subdir_source_role"`
	Subdir            string `yaml:"subdir"`
}
type groupDocument struct {
	Resources            resourceDocument `yaml:"resources"`
	CacheMetricsServers  []string         `yaml:"cache_metrics_servers"`
	Mode                 string           `yaml:"mode"`
	Name                 string           `yaml:"-"`
	ClientBinary         *string          `yaml:"client_binary"`
	ConsistencyWindow    string           `yaml:"consistency_window"`
	ConsistencyContract  string           `yaml:"consistency_contract"`
	TestSubdir           string           `yaml:"test_subdir"`
	CrossHostPermissions *struct {
		DirectoryMode string `yaml:"directory_mode"`
		FileMode      string `yaml:"file_mode"`
	} `yaml:"cross_host_permissions"`
	ExpectedMount *struct {
		Source string `yaml:"source"`
		Root   string `yaml:"root"`
	} `yaml:"expected_mount"`
	Clients  map[string]clientDocument `yaml:"clients"`
	Cases    []string                  `yaml:"cases"`
	CaseSets []string                  `yaml:"case_sets"`
}
type cacheGroupDocument struct {
	MemberConfigs   map[string]configFileDocument `yaml:"member_configs"`
	Ownership       string                        `yaml:"ownership"`
	DingoBinary     string                        `yaml:"dingo_binary"`
	ExpectedMembers []string                      `yaml:"expected_members"`
}
type suiteDocument struct {
	Groups []string `yaml:"groups"`
	Output string   `yaml:"output"`
}
type groupDefaultsDocument struct {
	Resources *resourceDocument `yaml:"resources"`
}

type document struct {
	GroupDefaults      *groupDefaultsDocument        `yaml:"group_defaults"`
	CacheNodes         map[string]cacheNodeDocument  `yaml:"-"`
	CachePools         map[string]cachePoolDocument  `yaml:"-"`
	Version            int                           `yaml:"version"`
	Environment        *environmentDocument          `yaml:"environment"`
	EnvironmentFile    string                        `yaml:"environment_file"`
	Profiles           map[string]profileDocument    `yaml:"profiles"`
	ProfileFiles       []string                      `yaml:"profile_files"`
	CacheGroups        map[string]cacheGroupDocument `yaml:"-"`
	CacheGroupBindings map[string]string             `yaml:"-"`
	Groups             map[string]groupDocument      `yaml:"groups"`
	CaseSets           map[string][]string           `yaml:"case_sets"`
	Suites             map[string]suiteDocument      `yaml:"suites"`
	Run                struct {
		Output    string  `yaml:"output"`
		Seed      *uint64 `yaml:"seed"`
		Jobs      int     `yaml:"jobs"`
		GroupJobs int     `yaml:"group_jobs"`
		Timeout   string  `yaml:"timeout"`
	} `yaml:"run"`
}

var sshHostPattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.:@-]*$`)
var remotePathPattern = regexp.MustCompile(`^/[A-Za-z0-9_./-]+$`)
var mountSourcePattern = regexp.MustCompile(`^DingoFS:[A-Za-z0-9_.-]+$`)
var profileNamePattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.:-]*$`)
var cacheGroupPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
var modePattern = regexp.MustCompile(`^0[0-7]{3}$`)

func parseMode(s string, directory bool) (os.FileMode, error) {
	if !modePattern.MatchString(s) {
		return 0, fmt.Errorf("mode must be four quoted octal digits")
	}
	v, _ := strconv.ParseUint(s, 8, 12)
	m := os.FileMode(v)
	if directory && (m&0700 != 0700 || m&0022 != 0) || !directory && (m&0600 != 0600 || m&0022 != 0) {
		return 0, fmt.Errorf("unsafe cross-host mode %s", s)
	}
	return m, nil
}

func parseLifecycleTimeout(value string, fallback time.Duration) (time.Duration, error) {
	if value == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(value)
	if err != nil || d < time.Second || d > 10*time.Minute {
		return 0, fmt.Errorf("lifecycle timeout must be within [1s, 10m]: %q", value)
	}
	return d, nil
}

func inspect(n *yaml.Node) error {
	if n.Kind == yaml.AliasNode || n.Anchor != "" || n.Tag == "!!merge" {
		return fmt.Errorf("YAML aliases, anchors and merges are unsupported")
	}
	for _, child := range n.Content {
		if err := inspect(child); err != nil {
			return err
		}
	}
	return nil
}

// Load validates all groups without selecting an execution target.
func Load(r io.Reader) (environment.Config, error) { return load(r, "") }
func load(r io.Reader, configPath string) (environment.Config, error) {
	cfg, _, err := loadResolved(r, configPath)
	return cfg, err
}
func validateSingleModeDocument(cfg document, configPath string) (environment.Config, error) {
	var out environment.Config
	var err error
	out.ConfigVersion = 3
	if len(cfg.ProfileFiles) > 0 {
		if configPath == "" {
			return out, fmt.Errorf("profile_files requires a config file path")
		}
		imported, sources, err := loadProfiles(configPath, cfg.ProfileFiles)
		if err != nil {
			return out, err
		}
		if cfg.Profiles == nil {
			cfg.Profiles = make(map[string]profileDocument)
		}
		for name, p := range imported {
			if _, exists := cfg.Profiles[name]; exists {
				return out, fmt.Errorf("duplicate profile %q in environment and %s", name, sources[name].Path)
			}
			cfg.Profiles[name] = p
		}
		out.ProfileSources = make([]environment.ProfileSource, 0, len(sources))
		seenSources := make(map[string]bool)
		for _, source := range sources {
			if !seenSources[source.Path] {
				out.ProfileSources = append(out.ProfileSources, source)
				seenSources[source.Path] = true
			}
		}
		sort.Slice(out.ProfileSources, func(i, j int) bool { return out.ProfileSources[i].Path < out.ProfileSources[j].Path })
	}
	e := cfg.Environment
	out.EnvironmentLock.ID = e.ID
	if e.Lock != nil {
		out.EnvironmentLock = *e.Lock
		out.EnvironmentLock.ID = e.ID
	}
	if e.ID != "" || e.Lock != nil {
		check := out.EnvironmentLock
		if check.ID == "" {
			check.ID = "from-environment"
		}
		if check.Directory == "" {
			check.Directory = "/runtime-lock-directory"
		}
		if err := check.Validate(); err != nil {
			return out, err
		}
	}

	if e.ClientRuntime != nil {
		r := e.ClientRuntime.Ports.Range
		if e.Mode != "managed" || len(r) != 2 || r[0] < 1024 || r[1] > 65535 || r[0] > r[1] {
			return out, fmt.Errorf("client_runtime requires managed mode and ports.range: [start, end] within [1024, 65535]")
		}
	}
	pureCache := cacheOnlyDocument(cfg)
	if cfg.Version != 3 || e.Driver != "dingofs" || (e.Mode != "managed" && e.Mode != "attached" && !(pureCache && e.Mode == "")) {
		return out, fmt.Errorf("version 3 and dingofs attached/managed environment required")
	}
	if e.RemoteHelper != "" && (!filepath.IsAbs(e.RemoteHelper) || filepath.Clean(e.RemoteHelper) != e.RemoteHelper || !remotePathPattern.MatchString(e.RemoteHelper)) {
		return out, fmt.Errorf("remote_helper must be a clean shell-safe absolute path")
	}
	lifecycle := environment.LifecycleSpec{HealthTimeout: 15 * time.Second, UnmountTimeout: 2 * time.Second, StopTimeout: 10 * time.Second, CleanupTimeout: 15 * time.Second}
	for _, field := range []struct {
		value string
		dest  *time.Duration
	}{{e.Lifecycle.HealthTimeout, &lifecycle.HealthTimeout}, {e.Lifecycle.UnmountTimeout, &lifecycle.UnmountTimeout}, {e.Lifecycle.StopTimeout, &lifecycle.StopTimeout}, {e.Lifecycle.CleanupTimeout, &lifecycle.CleanupTimeout}} {
		*field.dest, err = parseLifecycleTimeout(field.value, *field.dest)
		if err != nil {
			return out, err
		}
	}
	if !pureCache && e.Mode != "managed" && (e.Lifecycle.HealthTimeout != "" || e.Lifecycle.UnmountTimeout != "" || e.Lifecycle.StopTimeout != "") {
		return out, fmt.Errorf("health_timeout, unmount_timeout and stop_timeout require managed mode; attached may only override cleanup_timeout")
	}
	if lifecycle.CleanupTimeout < lifecycle.StopTimeout+lifecycle.UnmountTimeout {
		return out, fmt.Errorf("cleanup_timeout must cover stop_timeout and unmount_timeout")
	}
	if cfg.Run.Jobs < 0 || cfg.Run.Jobs > 4 {
		return out, fmt.Errorf("jobs must be within [1, 4] (or omitted)")
	}
	if cfg.Run.GroupJobs < 0 || cfg.Run.GroupJobs > 4 {
		return out, fmt.Errorf("group_jobs must be within [1, 4] (or omitted)")
	}
	out.GroupJobs = cfg.Run.GroupJobs
	if out.GroupJobs == 0 {
		out.GroupJobs = 1
	}
	out.Jobs = cfg.Run.Jobs
	if out.Jobs == 0 {
		out.Jobs = 1
	}
	out.Required = make(map[string][]string, len(cfg.Groups))
	filesystemPolicy := e.filesystemPolicy()
	if filesystemPolicy != nil && !pureCache {
		if e.Mode != "managed" {
			return out, fmt.Errorf("filesystem requires managed client groups")
		}
		if err := filesystemPolicy.Validate(e.filesystemName()); err != nil {
			return out, err
		}
	}
	if e.MutableTestFilesystem || e.DingoBinary != "" {
		hasManaged := e.Mode == "managed" || e.Filesystem != nil
		for _, group := range cfg.Groups {
			hasManaged = hasManaged || group.Mode == "managed"
		}
		if !hasManaged || !filepath.IsAbs(e.DingoBinary) || filepath.Clean(e.DingoBinary) != e.DingoBinary || e.DingoBinary == "/" {
			return out, fmt.Errorf("dingo_binary requires a clean absolute managed path; mutable_test_filesystem requires dingo_binary")
		}
	}
	if e.Mode == "managed" && !pureCache {
		name := e.filesystemName()
		identityValid := posix.SafeName(name) && !strings.ContainsAny(name, " ?#%:")
		if e.Filesystem != nil && e.Filesystem.Mode == "create" {
			identityValid = name == ""
		}
		if !identityValid || len(e.MDS) != 1 {
			return out, fmt.Errorf("managed requires filesystem.name or create-mode filesystem.name_prefix, plus absolute binary/work_root and one MDS")
		}
		if h, p, err := net.SplitHostPort(e.MDS[0]); err != nil || h == "" || p == "" {
			return out, fmt.Errorf("invalid MDS host:port")
		}
		if len(cfg.Profiles) == 0 {
			return out, fmt.Errorf("managed requires explicit profiles")
		}
	} else if !pureCache && e.Mode == "attached" && (cfg.Profiles != nil || (cfg.CacheGroups != nil || cfg.CacheGroupBindings != nil) && !hasExplicitCacheResources(cfg)) {
		return out, fmt.Errorf("profiles and cache_groups are only supported in managed mode")
	}
	if pureCache || hasExplicitCacheResources(cfg) {
		if err := validateCacheMDS(e.MDS); err != nil {
			return out, err
		}
	}
	out.CachePools, err = validateCachePools(cfg.CacheNodes, cfg.CachePools)
	if err != nil {
		return out, err
	}
	out.CacheGroups = make(map[string]cachegroup.Spec, len(cfg.CacheGroups))
	for name, group := range cfg.CacheGroups {
		if !cacheGroupPattern.MatchString(name) || group.Ownership != "borrowed" || !filepath.IsAbs(group.DingoBinary) || filepath.Clean(group.DingoBinary) != group.DingoBinary || !remotePathPattern.MatchString(group.DingoBinary) || len(group.ExpectedMembers) == 0 {
			return out, fmt.Errorf("invalid borrowed cache group %q", name)
		}
		members := make([]string, 0, len(group.ExpectedMembers))
		seenMembers := map[string]bool{}
		for _, endpoint := range group.ExpectedMembers {
			host, port, e := net.SplitHostPort(endpoint)
			n, parseErr := strconv.Atoi(port)
			if e != nil || parseErr != nil || net.ParseIP(host) == nil || n < 1 || n > 65535 || net.JoinHostPort(host, port) != endpoint || seenMembers[endpoint] {
				return out, fmt.Errorf("invalid or duplicate cache member %q in %s", endpoint, name)
			}
			seenMembers[endpoint] = true
			members = append(members, endpoint)
		}
		sort.Strings(members)
		sources, err := validateMemberConfigs(group.MemberConfigs, seenMembers)
		if err != nil {
			return out, fmt.Errorf("cache group %s: %w", name, err)
		}
		out.CacheGroups[name] = cachegroup.Spec{Name: name, Ownership: group.Ownership, DingoBinary: group.DingoBinary, ExpectedMembers: members, MemberConfigs: sources}
	}
	profiles := make(map[string]environment.ProfileSpec, len(cfg.Profiles))
	if err := validateCacheGroupBindings(cfg); err != nil {
		return out, err
	}
	usedProfiles := map[string]bool{}
	for _, g := range cfg.Groups {
		for _, c := range g.Clients {
			usedProfiles[c.Profile] = true
		}
	}
	for name, p := range cfg.Profiles {
		if !profileNamePattern.MatchString(name) || p.CacheStore != "disk" && p.CacheStore != "none" || p.EnableCache == nil || p.EnableStage == nil || p.VFSDataWriteback == nil {
			return out, fmt.Errorf("invalid managed profile %q", name)
		}
		cacheGroup, err := resolveProfileCacheGroup(name, p, cfg, usedProfiles[name])
		if err != nil {
			return out, err
		}
		for _, timeout := range []*int{p.AttrCacheTimeoutS, p.EntryCacheTimeoutS, p.DentryCacheTTLS, p.InodeAttrTTLS} {
			if timeout != nil && (*timeout < 0 || *timeout > 3600) {
				return out, fmt.Errorf("profile %q metadata cache timeout must be within [0, 3600] seconds", name)
			}
		}
		if p.WritebackSuffix != nil && !*p.VFSDataWriteback {
			return out, fmt.Errorf("profile %q writeback suffix requires vfs_data_writeback", name)
		}
		if !usedProfiles[name] {
			continue
		}
		profiles[name] = environment.ProfileSpec{CacheShards: p.CacheShards, UploadStageInflights: p.UploadStageInflights, WriteBandwidthMB: p.WriteBandwidthMB, CacheStore: p.CacheStore, EnableCache: *p.EnableCache, EnableStage: *p.EnableStage, CacheGroup: cacheGroup, Writeback: *p.VFSDataWriteback, FillGroupCache: p.FillGroupCache, WritebackSuffix: p.WritebackSuffix, AttrCacheTimeoutS: p.AttrCacheTimeoutS, EntryCacheTimeoutS: p.EntryCacheTimeoutS, ReaddirCache: p.ReaddirCache, DentryCacheTTLS: p.DentryCacheTTLS, InodeAttrTTLS: p.InodeAttrTTLS}
	}
	out.Timeout = 30 * time.Second
	if cfg.Run.Timeout != "" {
		out.Timeout, err = time.ParseDuration(cfg.Run.Timeout)
		if err != nil || out.Timeout <= 0 {
			return out, fmt.Errorf("run.timeout must be a positive duration: %q", cfg.Run.Timeout)
		}
	}
	if len(cfg.Groups) == 0 {
		return out, fmt.Errorf("groups cannot be empty")
	}
	seen := map[string]bool{}
	names := make([]string, 0, len(cfg.Groups))
	for name := range cfg.Groups {
		names = append(names, name)
	}
	sort.Strings(names)
	portsUsed := map[string]string{}
	portsBound := map[string]string{}
	for _, name := range names {
		g := cfg.Groups[name]
		g.Name = name
		if !posix.SafeName(g.Name) || seen[g.Name] {
			return out, fmt.Errorf("empty, unsafe or duplicate group %q", g.Name)
		}
		seen[g.Name] = true
		clientBinary := e.ClientBinary
		if g.ClientBinary != nil {
			if e.Mode != "managed" || !filepath.IsAbs(*g.ClientBinary) || filepath.Clean(*g.ClientBinary) != *g.ClientBinary || *g.ClientBinary == "/" || strings.ContainsAny(*g.ClientBinary, "\r\n\x00") {
				return out, fmt.Errorf("group %q client_binary requires a clean absolute path in managed mode", g.Name)
			}
			clientBinary = *g.ClientBinary
		}
		var expectedSource, expectedRoot string
		if g.ExpectedMount != nil {
			expectedSource, expectedRoot = g.ExpectedMount.Source, g.ExpectedMount.Root
			if e.Mode != "attached" || !mountSourcePattern.MatchString(expectedSource) || !filepath.IsAbs(expectedRoot) || filepath.Clean(expectedRoot) != expectedRoot {
				return out, fmt.Errorf("expected_mount requires attached mode and a valid source/root")
			}
		}
		if !posix.ValidTestSubdir(g.TestSubdir) || e.Mode != "attached" && g.TestSubdir != "" {
			return out, fmt.Errorf("test_subdir must be a clean relative path in attached mode")
		}
		dirMode, fileMode := os.FileMode(0755), os.FileMode(0644)
		if g.CrossHostPermissions != nil {

			dirMode, err = parseMode(g.CrossHostPermissions.DirectoryMode, true)
			if err != nil {
				return out, err
			}
			fileMode, err = parseMode(g.CrossHostPermissions.FileMode, false)
			if err != nil {
				return out, err
			}
		}
		multiClient := len(g.Clients) >= 2
		if g.CrossHostPermissions != nil && (!multiClient || !hasDifferentHosts(g.Clients)) {
			return out, fmt.Errorf("cross_host_permissions require clients on different hosts")
		}
		if multiClient {
			_, first := g.Clients["client1"]
			_, second := g.Clients["client2"]
			if !first || !second || e.Mode == "attached" && g.Clients["client1"].Mount == g.Clients["client2"].Mount && g.Clients["client1"].Host == g.Clients["client2"].Host {
				return out, fmt.Errorf("two-client group requires distinct client1 and client2 mounts")
			}
		} else if len(g.Clients) != 1 && !(len(g.Clients) == 0 && len(g.Resources.Cache) > 0) {
			return out, fmt.Errorf("exactly one client1 or client1 and client2 required")
		}
		if multiClient {
			for i := 3; i <= len(g.Clients); i++ {
				if _, ok := g.Clients[fmt.Sprintf("client%d", i)]; !ok {
					return out, fmt.Errorf("client identities must be contiguous from client1")
				}
			}
		}
		contract, consistencyWindow, err := g.consistency()
		if err != nil {
			return out, err
		}
		roles := make([]string, 0, len(g.Clients))
		for role := range g.Clients {
			roles = append(roles, role)
		}
		sort.Strings(roles)
		for role, client := range g.Clients {
			if client.SubdirSourceRole == "" && client.Subdir == "" {
				continue
			}
			if e.Mode != "managed" || client.SubdirSourceRole == "" || !posix.SafeName(client.SubdirSourceRole) || !posix.SafeRelativePath(client.Subdir) || client.SubdirSourceRole == role {
				return out, fmt.Errorf("group %s role %s: invalid managed subdirectory mount", name, role)
			}
			source, ok := g.Clients[client.SubdirSourceRole]
			if !ok || source.SubdirSourceRole != "" || source.Host != client.Host {
				return out, fmt.Errorf("group %s role %s: invalid subdirectory source role", name, role)
			}
		}
		sort.SliceStable(roles, func(i, j int) bool {
			return g.Clients[roles[j]].SubdirSourceRole == roles[i]
		})
		group := environment.GroupSpec{FilesystemLifecycle: filesystemPolicy, MutableTestFilesystem: e.MutableTestFilesystem, DingoBinary: e.DingoBinary, CacheMetricsServers: g.CacheMetricsServers, ClientBaseConfig: e.ClientBaseConfig, ID: g.Name, Mode: e.Mode, Filesystem: e.filesystemName(), ClientBinary: clientBinary, WorkRoot: e.WorkRoot, RemoteHelper: e.RemoteHelper, MDS: append([]string{}, e.MDS...), ConsistencyWindow: consistencyWindow, ConsistencyContract: contract, ExpectedMountSource: expectedSource, ExpectedMountRoot: expectedRoot, TestSubdir: g.TestSubdir, Profiles: profiles, CrossHostDirectoryMode: dirMode, CrossHostFileMode: fileMode, CrossHostPermissionsExplicit: g.CrossHostPermissions != nil, Lifecycle: lifecycle}
		if len(g.Clients) == 0 {
			group.FilesystemLifecycle = nil
		}
		group.CacheResources, err = validateCacheRequests(g, cfg, out.CachePools, out.CacheGroups)
		if err != nil {
			return out, fmt.Errorf("group %s: %w", name, err)
		}
		for _, address := range g.CacheMetricsServers {
			host, port, splitErr := net.SplitHostPort(address)
			number, portErr := strconv.Atoi(port)
			if e.Mode != "attached" || splitErr != nil || net.ParseIP(host) == nil || portErr != nil || number < 1 || number > 65535 {
				return out, fmt.Errorf("cache_metrics_servers requires Attached IP:port endpoints")
			}
		}
		usedDummyPorts := map[string]bool{}
		usedClients := map[string]bool{}
		usedMounts := map[string]bool{}
		for _, role := range roles {
			c := g.Clients[role]
			if c.ID != "" && usedClients[c.ID] {
				return out, fmt.Errorf("client identity %q declared more than once", c.ID)
			}
			if c.ID != "" {
				usedClients[c.ID] = true
			}
			if e.Mode == "attached" {
				key := c.Host + ":" + c.Mount
				if usedMounts[key] {
					return out, fmt.Errorf("roles must use independent mounts")
				}
				usedMounts[key] = true
			}
			if c.CacheMetricsPort != 0 && (e.Mode != "attached" || c.CacheMetricsPort < 1 || c.CacheMetricsPort > 65535) {
				return out, fmt.Errorf("cache_metrics_port requires an Attached client and a port within [1, 65535]")
			}
			if err := validateClientConfigPaths(e, c); err != nil {
				return out, fmt.Errorf("group %s role %s: %w", name, role, err)
			}
			for _, path := range []string{c.ClientBinary, c.WorkRoot} {
				if path != "" && (e.Mode != "managed" || !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" || strings.ContainsAny(path, "\r\n\x00")) {
					return out, fmt.Errorf("client paths require clean absolute managed paths")
				}
			}
			if !numberedClientRole(role, len(g.Clients)) {
				return out, fmt.Errorf("unsupported client role %q", role)
			}
			remoteHelper := c.RemoteHelper
			if remoteHelper == "" {
				remoteHelper = e.RemoteHelper
			}
			if c.Host != "" && (!sshHostPattern.MatchString(c.Host) || remoteHelper != "" && (!filepath.IsAbs(remoteHelper) || filepath.Clean(remoteHelper) != remoteHelper || !remotePathPattern.MatchString(remoteHelper))) {
				return out, fmt.Errorf("remote client requires safe host and remote_helper")
			}
			if c.Host == "" && (c.RemoteHelper != "" || c.SSHPort != nil || c.SSHConnectTimeout != "" || c.SSHPasswordFile != "" || c.SSHPassword != "") {
				return out, fmt.Errorf("SSH settings require a remote host")
			}
			port := 22
			if c.SSHPort != nil {
				port = *c.SSHPort
				if port < 1 || port > 65535 {
					return out, fmt.Errorf("ssh_port must be within [1, 65535]")
				}
			}
			connectTimeout := 8 * time.Second
			if c.SSHConnectTimeout != "" {
				connectTimeout, err = time.ParseDuration(c.SSHConnectTimeout)
				if err != nil || connectTimeout < time.Second || connectTimeout > 60*time.Second || connectTimeout%time.Second != 0 {
					return out, fmt.Errorf("ssh_connect_timeout must be whole seconds within [1s, 60s]")
				}
			}
			if e.Mode == "managed" {
				binary, root := clientBinary, e.WorkRoot
				if c.ClientBinary != "" {
					binary = c.ClientBinary
				}
				if c.WorkRoot != "" {
					root = c.WorkRoot
				}
				if !filepath.IsAbs(binary) || filepath.Clean(binary) != binary || binary == "/" || !filepath.IsAbs(root) || filepath.Clean(root) != root || root == "/" {
					return out, fmt.Errorf("managed client requires absolute binary/work_root")
				}
				if c.Mount != "" || c.Profile == "" || !posix.SafeName(c.Profile) || profiles[c.Profile].CacheStore == "" {
					return out, fmt.Errorf("invalid managed profile/mount")
				}
			} else if !filepath.IsAbs(c.Mount) || c.Profile != "" {
				return out, fmt.Errorf("attached requires an absolute mount and cannot change profile")
			}
			dummyPort := 0
			if c.DummyServerPort != nil {
				dummyPort = *c.DummyServerPort
				portKey := fmt.Sprintf("%s:%d:%d", c.Host, port, dummyPort)
				if e.Mode != "managed" || dummyPort < 1024 || dummyPort > 65535 || usedDummyPorts[portKey] {
					return out, fmt.Errorf("dummy_server_port requires a unique managed port within [1024, 65535]")
				}
				usedDummyPorts[portKey] = true
				if prior := portsUsed[portKey]; prior != "" && !(c.EnvironmentPort && c.ID != "" && portsBound[portKey] == c.ID) {
					return out, fmt.Errorf("port %d reused by %s and %s", dummyPort, prior, g.Name)
				}
				portsUsed[portKey] = g.Name
				if c.EnvironmentPort {
					portsBound[portKey] = c.ID
				} else {
					portsBound[portKey] = ""
				}
			} else if e.Mode == "managed" && multiClient && e.ClientRuntime == nil {
				return out, fmt.Errorf("two managed clients require explicit dummy_server_port values")
			}
			var portRange []int
			if dummyPort == 0 && e.ClientRuntime != nil {
				portRange = append([]int(nil), e.ClientRuntime.Ports.Range...)
			}
			group.Clients = append(group.Clients, environment.ClientSpec{PortRange: portRange, BaseConfig: c.BaseConfig, ConfigFile: c.ConfigFile, ID: c.ID, HostName: c.HostName, ClientBinary: c.ClientBinary, WorkRoot: c.WorkRoot, Role: role, ComponentID: c.ComponentID, Profile: c.Profile, Mount: c.Mount, Host: c.Host, RemoteHelper: remoteHelper, SSHPort: port, SSHConnectTimeout: connectTimeout, SSHPasswordFile: c.SSHPasswordFile, SSHPassword: c.SSHPassword, DummyServerPort: dummyPort, CacheMetricsPort: c.CacheMetricsPort, SubdirSourceRole: c.SubdirSourceRole, Subdir: c.Subdir})
		}
		if _, err := group.SubdirTopology(); err != nil {
			return out, fmt.Errorf("group %s: %w", name, err)
		}
		selectedCases, err := cfg.groupCases(name)
		if err != nil {
			return out, err
		}
		for _, resource := range group.CacheResources {
			if len(group.Clients) > 0 && resource.Request.Mode == "isolated" && len(selectedCases) != 1 {
				return out, fmt.Errorf("joint client/cache group requires exactly one case")
			}
		}
		remoteFill := func(profileName string) bool {
			p := profiles[profileName]
			return p.CacheGroup != "" && p.CacheStore == "none" && !p.EnableCache && p.EnableStage && p.FillGroupCache != nil && *p.FillGroupCache
		}
		remoteNoFill := func(profileName string) bool {
			p := profiles[profileName]
			return p.CacheGroup != "" && p.CacheStore == "none" && !p.EnableCache && p.EnableStage && p.FillGroupCache != nil && !*p.FillGroupCache && !p.Writeback
		}
		for _, testCase := range selectedCases {
			c := testCase.ID
			if err := validateCacheCase(testCase, group); err != nil {
				return out, fmt.Errorf("group %s case %s: %w", name, c, err)
			}
			if len(applicability.Missing(testCase, group)) > 0 {
				group.Cases = append(group.Cases, c)
				continue
			}
			if c == "data.fsync_visibility" && (group.DeferredClient("client1") || group.DeferredClient("client2")) {
				return out, fmt.Errorf("group %q case %q requires client1 and client2 to open the same filename at the same namespace root; a deferred subdirectory mount changes that root", name, c)
			}
			if multiClient && !slices.Contains(testCase.Execution.ConsistencyContracts, contract) {
				return out, fmt.Errorf("group %q case %q does not support consistency_contract %q", g.Name, c, contract)
			}
			if c == "cache.remote_read" {
				if e.Mode == "managed" && !remoteFill(group.Clients[0].Profile) {
					return out, fmt.Errorf("cache.remote_read requires remote cache slot or managed remote-only fill profile")
				}
			}
			if c == "cache.remote_read_fill_false" {
				if e.Mode != "managed" || !remoteNoFill(group.Clients[0].Profile) {
					return out, fmt.Errorf("cache.remote_read_fill_false requires managed remote-only fill=false CTO profile")
				}
			}
			if c == "cache.no_cache_read" {
				p := profiles[group.Clients[0].Profile]
				if e.Mode != "managed" || p.CacheStore != "none" || p.EnableCache || !p.EnableStage || p.CacheGroup != "" || p.Writeback || p.FillGroupCache == nil || *p.FillGroupCache {
					return out, fmt.Errorf("cache.no_cache_read requires managed no-cache CTO profile")
				}
			}
			if c == "cache.remote_writeback_read" {
				p := profiles[group.Clients[0].Profile]
				if e.Mode != "managed" || p.CacheStore != "none" || p.EnableCache || !p.EnableStage || p.CacheGroup == "" || !p.Writeback || p.FillGroupCache == nil || p.WritebackSuffix == nil || *p.WritebackSuffix != "" {
					return out, fmt.Errorf("cache.remote_writeback_read requires managed remote-only writeback profile")
				}
			}
			if c == "cache.local_disk_read" {
				p := profiles[group.Clients[0].Profile]
				if e.Mode != "managed" || p.CacheStore != "disk" || !p.EnableCache || !p.EnableStage || p.CacheGroup != "" || p.Writeback || p.FillGroupCache == nil || *p.FillGroupCache {
					return out, fmt.Errorf("cache.local_disk_read requires managed local disk cache CTO profile")
				}
			}
			if c == "cache.local_disk_writeback_read" {
				p := profiles[group.Clients[0].Profile]
				if e.Mode != "managed" || p.CacheStore != "disk" || !p.EnableCache || !p.EnableStage || p.CacheGroup != "" || !p.Writeback || p.FillGroupCache == nil || *p.FillGroupCache || p.WritebackSuffix == nil || *p.WritebackSuffix != "" {
					return out, fmt.Errorf("cache.local_disk_writeback_read requires managed local disk cache writeback profile")
				}
			}
			if c == "cache.local_stage_remote_fill_false_cto_read" {
				p := profiles[group.Clients[0].Profile]
				if e.Mode != "managed" || p.CacheStore != "disk" || p.EnableCache || !p.EnableStage || p.CacheGroup == "" || p.FillGroupCache == nil || *p.FillGroupCache || p.Writeback {
					return out, fmt.Errorf("cache.local_stage_remote_fill_false_cto_read requires managed local-stage remote fill=false CTO profile")
				}
			}
			if c == "cache.local_stage_remote_fill_false_writeback_read" {
				p := profiles[group.Clients[0].Profile]
				if e.Mode != "managed" || p.CacheStore != "disk" || p.EnableCache || !p.EnableStage || p.CacheGroup == "" || p.FillGroupCache == nil || *p.FillGroupCache || !p.Writeback || p.WritebackSuffix == nil || *p.WritebackSuffix != "" || (group.Clients[0].DummyServerPort == 0 && len(group.Clients[0].PortRange) == 0) {
					return out, fmt.Errorf("cache.local_stage_remote_fill_false_writeback_read requires managed local-stage remote fill=false writeback profile and dedicated cache API port")
				}
			}
			if c == "cache.local_stage_remote_fill_true_writeback_read" {
				p := profiles[group.Clients[0].Profile]
				if e.Mode != "managed" || p.CacheStore != "disk" || p.EnableCache || !p.EnableStage || p.CacheGroup == "" || p.FillGroupCache == nil || !*p.FillGroupCache || !p.Writeback || p.WritebackSuffix == nil || *p.WritebackSuffix != "" || (group.Clients[0].DummyServerPort == 0 && len(group.Clients[0].PortRange) == 0) {
					return out, fmt.Errorf("cache.local_stage_remote_fill_true_writeback_read requires managed local-stage remote fill=true writeback profile and dedicated cache API port")
				}
			}
			if c == "data.remote_cache_overwrite_visibility" {
				if e.Mode == "managed" && !remoteFill(g.Clients["client2"].Profile) {
					return out, fmt.Errorf("data.remote_cache_overwrite_visibility requires a managed remote-only reader")
				}
			}
			if c == "data.remote_shared_cache_overwrite_visibility" {
				writer, reader := profiles[g.Clients["client1"].Profile], profiles[g.Clients["client2"].Profile]
				if e.Mode != "managed" || !remoteFill(g.Clients["client1"].Profile) || !remoteFill(g.Clients["client2"].Profile) || writer.CacheGroup != reader.CacheGroup {
					return out, fmt.Errorf("data.remote_shared_cache_overwrite_visibility requires two managed remote-only clients sharing one cache group")
				}
			}
			group.Cases = append(group.Cases, c)
		}
		out.Groups = append(out.Groups, group)
	}
	for _, g := range out.Groups {
		out.Required[g.ID] = append([]string(nil), g.Cases...)
	}
	if err := cfg.validateSelectionReferences(); err != nil {
		return out, err
	}
	out.OutputDir = cfg.Run.Output
	if out.OutputDir == "" {
		out.OutputDir = "output"
	}
	out.Seed = 1
	if cfg.Run.Seed != nil {
		out.Seed = *cfg.Run.Seed
	}
	return out, nil
}

func numberedClientRole(role string, count int) bool {
	if !strings.HasPrefix(role, "client") {
		return false
	}
	n, err := strconv.Atoi(strings.TrimPrefix(role, "client"))
	return err == nil && n >= 1 && n <= count && strconv.Itoa(n) == strings.TrimPrefix(role, "client")
}
func hasDifferentHosts(clients map[string]clientDocument) bool {
	first := ""
	set := false
	for _, c := range clients {
		if !set {
			first = c.Host
			set = true
		} else if c.Host != first {
			return true
		}
	}
	return false
}

func (g groupDocument) consistency() (string, time.Duration, error) {
	multiClient := len(g.Clients) >= 2
	var consistencyWindow time.Duration
	if multiClient {
		consistencyWindow = 10 * time.Second
	}
	if g.ConsistencyWindow != "" {
		if !multiClient {
			return "", 0, fmt.Errorf("consistency_window requires a writer and reader group")
		}
		var err error
		consistencyWindow, err = time.ParseDuration(g.ConsistencyWindow)
		if err != nil || consistencyWindow != 10*time.Second {
			return "", 0, fmt.Errorf("cross-client consistency_window must be exactly 10s: %q", g.ConsistencyWindow)
		}
	}
	contract := g.ConsistencyContract
	if multiClient {
		if contract == "" {
			contract = "final-consistency"
		}
		if contract != "final-consistency" {
			return "", 0, fmt.Errorf("invalid consistency_contract %q", contract)
		}
	} else if contract != "" {
		return "", 0, fmt.Errorf("consistency_contract requires writer and reader")
	}
	return contract, consistencyWindow, nil
}

func (cfg document) groupCases(name string) ([]cases.Case, error) {
	g := cfg.Groups[name]
	var expanded []string
	for _, ref := range g.CaseSets {
		ids, ok := cfg.CaseSets[ref]
		if !ok || len(ids) == 0 {
			return nil, fmt.Errorf("group %q references unknown or empty case set %q", name, ref)
		}
		expanded = append(expanded, ids...)
	}
	expanded = append(expanded, g.Cases...)
	if len(expanded) == 0 {
		return nil, fmt.Errorf("explicit cases required")
	}
	seen := map[string]bool{}
	selected := make([]cases.Case, 0, len(expanded))
	for _, id := range expanded {
		testCase, ok := cases.Lookup(id)
		if !ok {
			return nil, fmt.Errorf("unsupported case %q", id)
		}
		if seen[id] {
			return nil, fmt.Errorf("duplicate case %q in group %q", id, name)
		}
		seen[id] = true
		selected = append(selected, testCase)
	}
	return selected, nil
}

func (cfg document) validateSelectionReferences() error {
	for name, suite := range cfg.Suites {
		if !posix.SafeName(name) || len(suite.Groups) == 0 {
			return fmt.Errorf("suite %q requires groups", name)
		}
		seen := map[string]bool{}
		for _, group := range suite.Groups {
			if _, ok := cfg.Groups[group]; !ok || seen[group] {
				return fmt.Errorf("suite %q has unknown or duplicate group %q", name, group)
			}
			seen[group] = true
		}
	}
	for name, ids := range cfg.CaseSets {
		if !posix.SafeName(name) || len(ids) == 0 {
			return fmt.Errorf("invalid case set %q", name)
		}
		seen := map[string]bool{}
		for _, id := range ids {
			if _, ok := cases.Lookup(id); !ok || seen[id] {
				return fmt.Errorf("case set %q has unknown or duplicate case %q", name, id)
			}
			seen[id] = true
		}
	}
	return nil
}
