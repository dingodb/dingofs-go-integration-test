package runner

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

// Version 1 describes the test intent available offline. It deliberately omits
// machine names, mount paths, slot IDs, secrets, suite labels and run controls.
// Do not hash GroupSpec directly: it also contains inventory and session data.
type scenarioV1 struct {
	CTOMode                 string `json:",omitempty"`
	Case, Mode, Consistency string
	WindowNS                int64
	CreateFilesystem        bool
	DirectoryMode, FileMode uint32
	Clients                 []scenarioClient
	Resources               []scenarioCache
}
type scenarioClient struct {
	Startup            string `json:",omitempty"`
	Role, SubdirSource string
	Host, SubdirDepth  int
	Settings           environment.ProfileSpec
	KeepCache          *bool
}
type scenarioCache struct {
	Mode, Scope              string
	Members                  []scenarioMember
	Binding, ExpectedMembers int
	DiskCapacity             []int64
	Fixture                  bool
	FreeSpaceRatio           string
}
type scenarioMember struct {
	Startup string `json:",omitempty"`
	Role    string
	Host    int
	Online  bool
}

// Ordinals encode only the sharing relation. Assignment follows sorted roles,
// so reordering clients or changing SSH accounts cannot change the scenario.
type ordinals map[string]int

func (m ordinals) index(value string) int {
	if m[value] == 0 {
		m[value] = len(m) + 1
	}
	return m[value]
}
func (m ordinals) host(addr string) int {
	if i := strings.LastIndexByte(addr, '@'); i >= 0 {
		addr = addr[i+1:]
	}
	addr = strings.ToLower(strings.TrimSuffix(addr, "."))
	if addr == "localhost" || net.ParseIP(addr).IsLoopback() {
		addr = ""
	}
	return m.index(addr)
}

// Apply only typed, test-relevant defaults. The profile wins over an
// environment override, exactly as it does during client configuration.
// Arbitrary base config flags can contain credentials and never enter the ID.
func scenarioProfile(p environment.ProfileSpec, flags map[string]string) (environment.ProfileSpec, *bool) {
	boolDefault := func(key string, value *bool) *bool {
		if value == nil {
			if v, e := strconv.ParseBool(flags[key]); e == nil {
				return &v
			}
		}
		return value
	}
	intDefault := func(key string, value *int) *int {
		if value == nil {
			if v, e := strconv.Atoi(flags[key]); e == nil {
				return &v
			}
		}
		return value
	}
	uintDefault := func(key string, value *uint32) *uint32 {
		if value == nil {
			if v, e := strconv.ParseUint(flags[key], 10, 32); e == nil {
				n := uint32(v)
				return &n
			}
		}
		return value
	}
	p.FillGroupCache = boolDefault("fill_group_cache", p.FillGroupCache)
	p.PrefetchBlocks = uintDefault("vfs_prefetch_blocks", p.PrefetchBlocks)
	p.ReaddirCache = boolDefault("fuse_enable_readdir_cache", p.ReaddirCache)
	p.AttrCacheTimeoutS = intDefault("fuse_attr_cache_timeout_s", p.AttrCacheTimeoutS)
	p.EntryCacheTimeoutS = intDefault("fuse_entry_cache_timeout_s", p.EntryCacheTimeoutS)
	p.DentryCacheTTLS = intDefault("vfs_meta_dentry_cache_ttl_s", p.DentryCacheTTLS)
	p.ChunkFreshTimeS = intDefault("vfs_meta_chunk_fresh_time_s", p.ChunkFreshTimeS)
	p.InodeAttrTTLS = intDefault("vfs_meta_inode_attr_ttl_s", p.InodeAttrTTLS)
	p.CacheShards = uintDefault("shards", p.CacheShards)
	p.UploadStageInflights = uintDefault("upload_stage_max_inflights", p.UploadStageInflights)
	p.WriteBandwidthMB = uintDefault("io_bandwidth_write_mb", p.WriteBandwidthMB)
	if suffix, ok := flags["vfs_data_writeback_suffix"]; ok && p.WritebackSuffix == nil {
		p.WritebackSuffix = &suffix
	}
	p.DirectIO = boolDefault("fuse_enable_direct_io", p.DirectIO)
	p.WarmupSmallFile = boolDefault("vfs_meta_warmup_small_file_enable", p.WarmupSmallFile)
	// Preserve the v1 location of KeepCache for equivalent overrides.
	keep := boolDefault("fuse_enable_keep_cache", p.KeepCache)
	p.KeepCache = nil
	return p, keep
}

func scenarioID(cfg environment.Config, g environment.GroupSpec, id string) string {
	s := scenarioV1{
		Case: id, Mode: g.Mode, Consistency: g.ConsistencyContract, WindowNS: int64(g.ConsistencyWindow),
		CreateFilesystem: g.FilesystemLifecycle != nil && g.FilesystemLifecycle.Mode == "create",
		DirectoryMode:    uint32(g.CrossHostDirectoryMode), FileMode: uint32(g.CrossHostFileMode),
	}
	// A verified direct baseline must not borrow evidence from an unrestricted attached run.
	if cfg.CTOMode == attachedDirect {
		if test, ok := g.LookupCase(id); ok && test.Definition.Publication != nil {
			s.CTOMode = cfg.CTOMode
		}
	}
	// Auto changes the first-open schedule only for warmed cross-mount updates.
	if cfg.CTOMode == ctoAuto && !g.SameClientCTO {
		if test, ok := g.LookupCase(id); ok && test.Definition.Publication != nil && len(test.Definition.Publication.Updates) > 0 {
			s.CTOMode = cfg.CTOMode
		}
	}
	// Keep the v1 scenario key stable for the existing client configuration.
	// The assertion contract is independently versioned by ContractDigest.
	if len(g.Clients) >= 2 && s.Consistency == "" {
		s.Consistency = cases.FinalConsistency
		s.WindowNS = int64(10 * time.Second)
	}
	hosts, bindings := ordinals{}, ordinals{}
	clients := slices.Clone(g.Clients)
	slices.SortFunc(clients, func(a, b environment.ClientSpec) int { return strings.Compare(a.Role, b.Role) })
	for _, c := range clients {
		client := scenarioClient{Role: c.Role, Host: hosts.host(c.Host), SubdirSource: c.SubdirSourceRole}
		client.Startup = c.Startup.ScenarioKey()
		subdir := c.Subdir
		if g.Mode == "attached" {
			subdir = strings.Trim(g.ExpectedMountRoot, "/")
		}
		if subdir != "" {
			client.SubdirDepth = 1 + strings.Count(subdir, "/")
		}
		client.Settings, client.KeepCache = scenarioProfile(g.Profiles[c.Profile], c.OverrideFlags)
		if group := client.Settings.CacheGroup; group != "" {
			client.Settings.CacheGroup = strconv.Itoa(bindings.index(group))
		}
		s.Clients = append(s.Clients, client)
	}
	// Borrowed groups may be referenced directly or by a named cache resource.
	// Preserve member counts and binding relationships, not endpoint addresses.
	for _, borrowed := range selectedCacheGroups(cfg, g) {
		s.Resources = append(s.Resources, scenarioCache{Mode: "borrowed", Binding: bindings[borrowed.Name], ExpectedMembers: len(borrowed.ExpectedMembers)})
	}
	slices.SortFunc(s.Resources, func(a, b scenarioCache) int {
		if a.Binding != b.Binding {
			return a.Binding - b.Binding
		}
		return a.ExpectedMembers - b.ExpectedMembers
	})
	// A validated group owns at most one isolated resource.
	for _, resource := range g.CacheResources {
		r := resource.Request
		if r.Mode != "isolated" {
			continue
		}
		cache := scenarioCache{
			Mode: r.Mode, Scope: r.Scope, Fixture: r.DiskLayout.Fixture,
			FreeSpaceRatio: strconv.FormatFloat(r.DiskLayout.FreeSpaceRatio, 'g', -1, 64),
		}
		for i, role := range r.Members {
			member := scenarioMember{Role: role, Online: slices.Contains(r.InitialOnline, role)}
			if i < len(resource.Pool.Nodes) {
				member.Host = hosts.host(resource.Pool.Nodes[i].Host)
				member.Startup = resource.Pool.Nodes[i].Startup.ScenarioKey()
			}
			cache.Members = append(cache.Members, member)
		}
		for _, disk := range r.DiskLayout.Directories {
			cache.DiskCapacity = append(cache.DiskCapacity, disk.CapacityBytes)
		}
		s.Resources = append(s.Resources, cache)
	}
	// This projection contains only primitive values, slices and typed pointers.
	raw, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("v1-%x", sha256.Sum256(raw))
}

// Control capabilities can fail preflight before Plan emits any items.
func plannedScenarioIDs(cfg environment.Config) map[string]map[string]string {
	ids := make(map[string]map[string]string, len(cfg.Groups))
	for _, g := range cfg.Groups {
		ids[g.ID] = make(map[string]string, len(g.Cases))
		for _, id := range g.Cases {
			ids[g.ID][id] = scenarioID(cfg, g, id)
		}
	}
	return ids
}

// Assess only this case, independent of neighbouring tasks in the suite.
func requiresIsolation(g environment.GroupSpec, c cases.Case) bool {
	if c.Definition.FreshClientSession || c.Execution.ProcessFault() || caseNeedsFilesystemControl(c) || g.FilesystemLifecycle != nil && g.FilesystemLifecycle.Mode == "create" {
		return true
	}
	for _, r := range g.CacheResources {
		if r.Request.Mode == "isolated" {
			return true
		}
	}
	if len(g.Clients) == 0 || g.ConsistencyContract == "close-to-open" || !groupCaseIsolated(c) {
		return true
	}
	switch policyFor(c).Reason {
	case clientLifecycleReason, cacheLifecycleReason, sharedObservationReason, metadataLoadReason:
		return true
	}
	return false
}

// OfflineScenarioIDs resolves test-relevant overrides on a freshly loaded
// inventory. No authorization, environment lock, or host access is involved.
func OfflineScenarioIDs(cfg *environment.Config) (map[string]map[string]string, error) {
	if err := resolveOverrides(cfg); err != nil {
		return nil, err
	}
	return plannedScenarioIDs(*cfg), nil
}
