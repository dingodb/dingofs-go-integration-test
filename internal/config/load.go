package config

import (
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/filesystem"
	"dingofs-test/internal/preparation"
	"dingofs-test/internal/report"
	"fmt"
	"go.yaml.in/yaml/v3"
	"io"
	"maps"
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
	PrefetchBlocks       *uint32 `yaml:"vfs_prefetch_blocks"`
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
	DirectIO             *bool   `yaml:"fuse_enable_direct_io"`
	KeepCache            *bool   `yaml:"fuse_enable_keep_cache"`
	WarmupSmallFile      *bool   `yaml:"vfs_meta_warmup_small_file_enable"`
	ReaddirCache         *bool   `yaml:"fuse_enable_readdir_cache"`
	WriteBandwidthMB     *uint32 `yaml:"io_bandwidth_write_mb"`
	CacheShards          *uint32 `yaml:"shards"`
	UploadStageInflights *uint32 `yaml:"upload_stage_max_inflights"`
	DentryCacheTTLS      *int    `yaml:"vfs_meta_dentry_cache_ttl_s"`
	InodeAttrTTLS        *int    `yaml:"vfs_meta_inode_attr_ttl_s"`
	ChunkFreshTimeS      *int    `yaml:"vfs_meta_chunk_fresh_time_s"`
}

type clientRuntimeDocument struct {
	Ports struct {
		Range   []int `yaml:"range"`
		Exclude []int `yaml:"exclude,omitempty"`
	} `yaml:"ports"`
}

type lifecycleDocument struct {
	HealthTimeout  string `yaml:"health_timeout"`
	UnmountTimeout string `yaml:"unmount_timeout"`
	StopTimeout    string `yaml:"stop_timeout"`
	CleanupTimeout string `yaml:"cleanup_timeout"`
}

type environmentClientSettingsDocument struct {
	Startup      configfile.Startup     `yaml:"startup,omitempty" json:"startup,omitzero"`
	Paths        configfile.Paths       `json:",omitzero" yaml:"paths,omitempty"`
	Overrides    configfile.Overrides   `yaml:"base_config_overrides"`
	Binary       string                 `yaml:"binary"`
	BaseConfig   string                 `yaml:"base_config"`
	WorkRoot     string                 `yaml:"work_root"`
	RemoteHelper string                 `yaml:"remote_helper"`
	Runtime      *clientRuntimeDocument `yaml:"runtime"`
	Lifecycle    lifecycleDocument      `yaml:"lifecycle"`
}

type mountExpectation struct {
	Source string `yaml:"source"`
	Root   string `yaml:"root"`
}
type attachedMount struct {
	Host             string `yaml:"host"`
	Mount            string `yaml:"mount"`
	ConfigFile       string `yaml:"config_file"`
	CacheMetricsPort int    `yaml:"cache_metrics_port"`
}
type environmentClientsDocument struct {
	ManagedHosts  []string                          `yaml:"managed_hosts"`
	Attached      map[string]attachedMount          `yaml:"attached"`
	ExpectedMount *mountExpectation                 `yaml:"expected_mount"`
	Settings      environmentClientSettingsDocument `yaml:"settings"`
	Instances     map[string]clientDocument         `yaml:"instances"`
}

type environmentDocument struct {
	ClientStartup         configfile.Startup        `yaml:"-"`
	Retention             *configfile.Retention     `yaml:"retention,omitempty"`
	QueryEndpoint         executor.RemoteEndpoint   `json:"-" yaml:"-"`
	Workers               map[string]workerDocument `yaml:"workers"`
	common                bool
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
	policy.QueryEndpoint = e.QueryEndpoint
	return &policy
}

type clientDocument struct {
	Paths            configfile.Paths     `json:",omitzero" yaml:"-"`
	Overrides        configfile.Overrides `yaml:"base_config_overrides"`
	BaseConfig       string               `yaml:"base_config"`
	ConfigFile       string               `yaml:"config_file"`
	CacheMetricsPort int                  `yaml:"cache_metrics_port"`
	ID               string               `yaml:"-"`
	HostName         string               `yaml:"-"`
	ClientBinary     string               `yaml:"client_binary"`
	WorkRoot         string               `yaml:"work_root"`
	EnvironmentPort  bool                 `yaml:"-"`
	ComponentID      string               `yaml:"component_id"`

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
	SameClientCTO        bool                        `yaml:"same_client_cto,omitempty"`
	Startup              configfile.StartupSelection `yaml:"startup,omitempty"`
	Resources            resourceDocument            `yaml:"resources"`
	CacheMetricsServers  []string                    `yaml:"cache_metrics_servers"`
	Mode                 string                      `yaml:"mode"`
	Name                 string                      `yaml:"-"`
	ClientBinary         *string                     `yaml:"client_binary"`
	ConsistencyWindow    string                      `yaml:"consistency_window"`
	ConsistencyContract  string                      `yaml:"consistency_contract"`
	TestSubdir           string                      `yaml:"test_subdir"`
	CrossHostPermissions *struct {
		DirectoryMode string `yaml:"directory_mode"`
		FileMode      string `yaml:"file_mode"`
	} `yaml:"cross_host_permissions"`
	ExpectedMount *mountExpectation         `yaml:"expected_mount"`
	Clients       map[string]clientDocument `yaml:"clients"`
	Cases         []string                  `yaml:"cases"`
	CaseSets      []string                  `yaml:"case_sets"`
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
	draft                *cases.Draft
	ReferenceEnvironment string `yaml:"reference_environment,omitempty"`
	ClientPlacement      string `yaml:"client_placement"`
	clientConfigSources  []environment.ProfileSource
	referencedPresets    map[string]bool
	setupNames           map[string]setupOrigin
	GroupDefaults        *groupDefaultsDocument        `yaml:"group_defaults"`
	CacheNodes           map[string]cacheNodeDocument  `yaml:"-"`
	CachePools           map[string]cachePoolDocument  `yaml:"-"`
	Version              int                           `yaml:"version"`
	Environment          *environmentDocument          `yaml:"environment"`
	EnvironmentFile      string                        `yaml:"environment_file"`
	Profiles             map[string]profileDocument    `yaml:"profiles"`
	ProfileFiles         []string                      `yaml:"profile_files"`
	CacheGroups          map[string]cacheGroupDocument `yaml:"-"`
	CacheGroupBindings   map[string]string             `yaml:"-"`
	Groups               map[string]groupDocument      `yaml:"groups"`
	CaseSets             map[string][]string           `yaml:"case_sets"`
	Suites               map[string]suiteDocument      `yaml:"suites"`
	Run                  struct {
		Type           string  `yaml:"type"`
		KeepReport     bool    `yaml:"keep_report"`
		Output         string  `yaml:"output"`
		Seed           *uint64 `yaml:"seed"`
		ParallelGroups bool    `yaml:"parallel_groups"`
		SerialCases    bool    `yaml:"serial_cases"`
		Jobs           int     `yaml:"jobs"`
		GroupJobs      int     `yaml:"group_jobs"`
		Timeout        string  `yaml:"timeout"`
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

// Resolve imports and check names once, before splitting a mixed document
// into modes. Attached batches do not carry managed startup profiles.
func (cfg *document) resolveProfileSources(configPath string) ([]environment.ProfileSource, error) {
	var profiles []environment.ProfileSource
	if len(cfg.ProfileFiles) > 0 {
		if configPath == "" {
			return nil, fmt.Errorf("profile_files requires a config file path")
		}
		imported, sources, err := loadProfiles(configPath, cfg.ProfileFiles)
		if err != nil {
			return nil, err
		}
		if cfg.Profiles == nil {
			cfg.Profiles = make(map[string]profileDocument)
		}
		for name, p := range imported {
			if _, exists := cfg.Profiles[name]; exists {
				return nil, fmt.Errorf("duplicate profile %q in environment and %s", name, sources[name].Path)
			}
			cfg.Profiles[name] = p
		}
		profiles = make([]environment.ProfileSource, 0, len(sources))
		seenSources := make(map[string]bool)
		for _, source := range sources {
			if !seenSources[source.Path] {
				profiles = append(profiles, source)
				seenSources[source.Path] = true
			}
		}
		sort.Slice(profiles, func(i, j int) bool { return profiles[i].Path < profiles[j].Path })
	}
	for name := range cfg.referencedPresets {
		if _, ok := cfg.Profiles[name]; !ok {
			return nil, fmt.Errorf("unknown client profile %q", name)
		}
	}
	matrices := map[string]environment.ProfileSource{}
	// Keep all imported matrices in the archive so the source YAML can be
	// parsed again, even when a sibling suite's resources were not bound.
	for _, src := range cfg.clientConfigSources {
		matrices[src.Path] = src
	}
	for _, setup := range cfg.setupNames {
		for _, src := range setup.matrix {
			matrices[src.Path] = src
		}
	}
	for _, key := range slices.Sorted(maps.Keys(matrices)) {
		profiles = append(profiles, matrices[key])
	}
	return profiles, nil
}

func validateSingleModeDocument(cfg document) (environment.Config, error) {
	return validateMode(cfg, false)
}

// Static inventory validation stops after the resource checks shared by all
// modes. It never invents a profile, client group or case selection.
func validateMode(cfg document, inventoryOnly bool) (environment.Config, error) {
	var out environment.Config
	var err error
	out.ConfigVersion = 3
	e := cfg.Environment
	if e.Retention != nil {
		if err := e.Retention.Validate(); err != nil {
			return out, err
		}
		out.Retention = e.Retention
	}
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
	if cfg.Run.Type != "" && !report.ValidRunType(cfg.Run.Type) {
		return out, fmt.Errorf("unknown run.type %q", cfg.Run.Type)
	}
	out.RunType = cfg.Run.Type
	out.KeepReport = cfg.Run.KeepReport
	out.GroupJobs = cfg.Run.GroupJobs
	if out.GroupJobs == 0 {
		out.GroupJobs = 1
	}
	out.Jobs = cfg.Run.Jobs
	out.CaseLimitExplicit = cfg.Run.Jobs != 0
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
	if e.Mode == "managed" && !pureCache && (!inventoryOnly || e.Clients != nil && len(e.Clients.ManagedHosts) > 0) {
		name := e.filesystemName()
		identityValid := posix.SafeName(name) && !strings.ContainsAny(name, " ?#%:")
		if e.Filesystem != nil && e.Filesystem.Mode == "create" {
			identityValid = name == ""
		}
		if !identityValid || len(e.MDS) != 1 {
			return out, fmt.Errorf("managed requires filesystem.name or create-mode filesystem.name_prefix, plus absolute binary/work_root and one MDS")
		}
		if err := validateCacheMDS(e.MDS); err != nil {
			return out, fmt.Errorf("invalid MDS host:port")
		}
		if len(cfg.Profiles) == 0 && !inventoryOnly {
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
	for name, pool := range out.CachePools {
		pool.QueryEndpoint = e.QueryEndpoint
		out.CachePools[name] = pool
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
			for _, pool := range out.CachePools {
				for _, node := range pool.Nodes {
					if net.ParseIP(host).Equal(net.ParseIP(node.ListenIP)) && n == node.ListenPort {
						return out, fmt.Errorf("borrowed group %s and isolated pool %s node %s share endpoint %s", name, pool.Name, node.ID, endpoint)
					}
				}
			}
			seenMembers[endpoint] = true
			members = append(members, endpoint)
		}
		sort.Strings(members)
		sources, err := validateMemberConfigs(group.MemberConfigs, seenMembers)
		if err != nil {
			return out, fmt.Errorf("cache group %s: %w", name, err)
		}
		out.CacheGroups[name] = cachegroup.Spec{QueryEndpoint: e.QueryEndpoint, Name: name, Ownership: group.Ownership, DingoBinary: group.DingoBinary, ExpectedMembers: members, MemberConfigs: sources}
	}
	if err := validateCacheGroupBindings(cfg); err != nil {
		return out, err
	}
	if inventoryOnly {
		return out, nil
	}
	profiles := make(map[string]environment.ProfileSpec, len(cfg.Profiles))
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
		for _, timeout := range []*int{p.AttrCacheTimeoutS, p.EntryCacheTimeoutS, p.DentryCacheTTLS, p.InodeAttrTTLS, p.ChunkFreshTimeS} {
			if timeout != nil && (*timeout < 0 || *timeout > 3600) {
				return out, fmt.Errorf("profile %q metadata cache timeout must be within [0, 3600] seconds", name)
			}
		}
		if p.WritebackSuffix != nil && !*p.VFSDataWriteback {
			// With global writeback off, the client still stages matching suffixes.
			if p.CacheStore != "disk" || !*p.EnableStage || !*p.EnableCache || cacheGroup != "" {
				return out, fmt.Errorf("profile %q selective writeback requires local disk cache and stage", name)
			}
			for _, suffix := range strings.Split(*p.WritebackSuffix, ":") {
				if len(suffix) < 2 || suffix[0] != '.' || strings.ContainsAny(suffix, " /\\\t\r\n") {
					return out, fmt.Errorf("profile %q invalid writeback suffix", name)
				}
			}
		}
		if !usedProfiles[name] {
			continue
		}
		profiles[name] = p.spec(cacheGroup)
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
			if !first || !second || e.Mode == "attached" && g.Clients["client1"].Mount == g.Clients["client2"].Mount && inventoryHost(g.Clients["client1"].Host) == inventoryHost(g.Clients["client2"].Host) {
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
		if err := g.validateLegacyConsistency(); err != nil {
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
		group := environment.GroupSpec{SameClientCTO: g.SameClientCTO, Draft: cfg.draft, FilesystemLifecycle: filesystemPolicy, MutableTestFilesystem: e.MutableTestFilesystem, DingoBinary: e.DingoBinary, CacheMetricsServers: g.CacheMetricsServers, ClientBaseConfig: e.ClientBaseConfig, ID: g.Name, Mode: e.Mode, Filesystem: e.filesystemName(), ClientBinary: clientBinary, WorkRoot: e.WorkRoot, RemoteHelper: e.RemoteHelper, MDS: append([]string{}, e.MDS...), ExpectedMountSource: expectedSource, ExpectedMountRoot: expectedRoot, TestSubdir: g.TestSubdir, Profiles: profiles, CrossHostDirectoryMode: dirMode, CrossHostFileMode: fileMode, CrossHostPermissionsExplicit: g.CrossHostPermissions != nil, Lifecycle: lifecycle}
		if len(g.Clients) == 0 {
			group.FilesystemLifecycle = nil
		}
		group.CacheResources, err = validateCacheRequests(g, cfg, out.CachePools, out.CacheGroups)
		if err != nil {
			return out, fmt.Errorf("group %s: %w", name, err)
		}
		if g.Startup.Client != (configfile.Startup{}) && (e.Mode != "managed" || len(g.Clients) == 0) {
			return out, fmt.Errorf("client startup requires managed clients")
		}
		isolated := false
		for key, res := range group.CacheResources {
			if res.Request.Mode != "isolated" {
				continue
			}
			isolated = true
			for role := range g.Startup.Members {
				if !slices.Contains(res.Request.Members, role) {
					return out, fmt.Errorf("startup override for unknown member %q", role)
				}
			}
			res.Pool.Nodes = slices.Clone(res.Pool.Nodes)
			for j := range res.Pool.Nodes {
				n := &res.Pool.Nodes[j]
				n.Startup, err = e.resolveStartup(n.HostName, res.Pool.DingoBinary, n.Startup, g.Startup.Cache)
				if err == nil && j < len(res.Request.Members) {
					if override, exists := g.Startup.Members[res.Request.Members[j]]; exists {
						n.Startup, err = e.resolveStartup(n.HostName, res.Pool.DingoBinary, n.Startup, override)
					}
				}
				if err != nil {
					return out, err
				}
			}
			group.CacheResources[key] = res
		}
		if !isolated && (g.Startup.Cache != (configfile.Startup{}) || len(g.Startup.Members) > 0) {
			return out, fmt.Errorf("remote_cache startup requires isolated pool")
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
			var clientStartup configfile.Startup
			if e.Mode == "managed" {
				clientStartup, err = e.resolveStartup(c.HostName, "", e.ClientStartup, g.Startup.Client)
				if err != nil {
					return out, err
				}
			}
			if c.ID != "" && usedClients[c.ID] {
				return out, fmt.Errorf("client identity %q declared more than once", c.ID)
			}
			if c.ID != "" {
				usedClients[c.ID] = true
			}
			if e.Mode == "attached" {
				key := inventoryHost(c.Host) + ":" + c.Mount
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
				if err := c.Paths.Validate(root, false); err != nil {
					return out, err
				}
				if !filepath.IsAbs(binary) || filepath.Clean(binary) != binary || binary == "/" || !filepath.IsAbs(root) || filepath.Clean(root) != root || root == "/" {
					return out, fmt.Errorf("managed client requires absolute binary/work_root")
				}
				if c.Mount != "" || c.Profile == "" || !posix.SafeName(c.Profile) || profiles[c.Profile].CacheStore == "" {
					return out, fmt.Errorf("group %q client %q: invalid managed profile/mount (profile %q)", name, role, c.Profile)
				}
			} else if !filepath.IsAbs(c.Mount) || c.Profile != "" {
				return out, fmt.Errorf("attached requires an absolute mount and cannot change profile")
			}
			dummyPort := 0
			if c.DummyServerPort != nil {
				dummyPort = *c.DummyServerPort
				portKey := fmt.Sprintf("%s:%d", inventoryHost(c.Host), dummyPort)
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
			var reserved []int
			if len(portRange) > 0 && e.common {
				reserved = reservedInventoryPorts(e, c.HostName)
			}
			group.Clients = append(group.Clients, environment.ClientSpec{Startup: clientStartup, Paths: c.Paths, Overrides: c.Overrides, ReservedPorts: reserved, PortRange: portRange, BaseConfig: c.BaseConfig, ConfigFile: c.ConfigFile, ID: c.ID, HostName: c.HostName, ClientBinary: c.ClientBinary, WorkRoot: c.WorkRoot, Role: role, ComponentID: c.ComponentID, Profile: c.Profile, Mount: c.Mount, Host: c.Host, RemoteHelper: remoteHelper, SSHPort: port, SSHConnectTimeout: connectTimeout, SSHPasswordFile: c.SSHPasswordFile, SSHPassword: c.SSHPassword, DummyServerPort: dummyPort, CacheMetricsPort: c.CacheMetricsPort, SubdirSourceRole: c.SubdirSourceRole, Subdir: c.Subdir})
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
		if g.SameClientCTO && (len(group.Clients) != 1 || group.Clients[0].Role != "client1" || group.Mode != "managed") {
			return out, fmt.Errorf("group %s: same_client_cto requires one managed client1", name)
		}
		for _, testCase := range selectedCases {
			c := testCase.ID
			if g.SameClientCTO {
				testCase, err = testCase.BindSameMountCTO()
				if err != nil {
					return out, fmt.Errorf("group %s: %w", name, err)
				}
			}
			if err := validateCacheCase(testCase, group); err != nil {
				return out, fmt.Errorf("group %s case %s: %w", name, c, err)
			}
			missing := applicability.Missing(testCase, group)
			if len(missing) > 0 && (cfg.setupNames == nil || len(testCase.Execution.RoleCaches) > 0) {
				group.Cases = append(group.Cases, c)
				continue
			}
			if reason := applicability.CacheProfileMismatch(testCase.Execution, group); reason != "" {
				if cfg.setupNames[name].name == "" {
					return out, fmt.Errorf("group %q case %q: %s", name, c, reason)
				}
				if out.ProfileExclusions == nil {
					out.ProfileExclusions = map[string][]environment.ProfileExclusion{}
				}
				out.ProfileExclusions[name] = append(out.ProfileExclusions[name], environment.ProfileExclusion{CaseID: c, Reason: reason, Required: cfg.setupNames[name].requires(c)})
				continue
			}
			if len(missing) > 0 {
				group.Cases = append(group.Cases, c)
				continue
			}
			sameRoot := testCase.Execution.Clients.SameNamespaceRoot
			if sameRoot && (group.DeferredClient("client1") || group.DeferredClient("client2")) {
				return out, fmt.Errorf("group %q case %q requires client1 and client2 to open the same filename at the same namespace root; a deferred subdirectory mount changes that root", name, c)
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
	out.OutputDir = outputDir(cfg.Run.Output)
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
			first = inventoryHost(c.Host)
			set = true
		} else if inventoryHost(c.Host) != first {
			return true
		}
	}
	return false
}

// Only accept the former defaults for old inventories. Neither field is
// propagated to the execution group. New definitions declare case semantics.
func (g groupDocument) validateLegacyConsistency() error {
	if g.ConsistencyContract != "" && (len(g.Clients) < 2 || g.ConsistencyContract != "final-consistency") {
		return fmt.Errorf("invalid consistency_contract %q: contracts belong to cases", g.ConsistencyContract)
	}
	if g.ConsistencyWindow != "" {
		legacy, err := time.ParseDuration(g.ConsistencyWindow)
		if len(g.Clients) < 2 || err != nil || legacy != 10*time.Second {
			return fmt.Errorf("group consistency_window %q is obsolete; configure the case instead", g.ConsistencyWindow)
		}
	}
	return nil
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
		testCase, ok := cfg.draft.Lookup(id)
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
			if _, ok := cfg.draft.Lookup(id); !ok || seen[id] {
				return fmt.Errorf("case set %q has unknown or duplicate case %q", name, id)
			}
			seen[id] = true
		}
	}
	return nil
}

func (p profileDocument) spec(cacheGroup string) environment.ProfileSpec {
	return environment.ProfileSpec{CacheShards: p.CacheShards, UploadStageInflights: p.UploadStageInflights, WriteBandwidthMB: p.WriteBandwidthMB, CacheStore: p.CacheStore, EnableCache: *p.EnableCache, EnableStage: *p.EnableStage, CacheGroup: cacheGroup, Writeback: *p.VFSDataWriteback, FillGroupCache: p.FillGroupCache, WritebackSuffix: p.WritebackSuffix, AttrCacheTimeoutS: p.AttrCacheTimeoutS, EntryCacheTimeoutS: p.EntryCacheTimeoutS, ReaddirCache: p.ReaddirCache, PrefetchBlocks: p.PrefetchBlocks, DirectIO: p.DirectIO, KeepCache: p.KeepCache, WarmupSmallFile: p.WarmupSmallFile, DentryCacheTTLS: p.DentryCacheTTLS, InodeAttrTTLS: p.InodeAttrTTLS, ChunkFreshTimeS: p.ChunkFreshTimeS}
}
