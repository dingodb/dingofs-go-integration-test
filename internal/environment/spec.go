package environment

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/filesystem"
	"dingofs-test/internal/preparation"
	"dingofs-test/internal/report"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

type ClientSpec struct {
	Startup                            configfile.Startup   `yaml:"startup,omitempty" json:"startup,omitzero"`
	SSHIdentityFile, SSHKnownHostsFile string               `json:"-" yaml:"-"`
	Workspace                          configfile.Workspace `json:",omitzero"`
	Paths                              configfile.Paths     `json:",omitzero" yaml:"-"`
	RuntimeSHA256                      string               `json:"runtime_sha256,omitempty"`
	BinarySHA256                       string               `json:"binary_sha256,omitempty"`
	Overrides                          configfile.Overrides `json:"-"`
	OverrideFlags                      map[string]string    `json:"-"`
	// SubdirSource is populated only by Session from its ready, owned resources.
	SubdirSource                                              *Resource `json:",omitempty"`
	ReservedPorts                                             []int     `json:"-"`
	PortRange                                                 []int     `json:"port_range,omitempty"`
	BaseConfig                                                string    `json:",omitempty"`
	ConfigFile                                                string    `json:",omitempty"`
	ID, HostName, ClientBinary, WorkRoot                      string
	ComponentID                                               string
	Role, Profile, Mount, Host, RemoteHelper, SSHPasswordFile string
	SSHPassword                                               string `json:"-"`
	SSHPort                                                   int
	SSHConnectTimeout                                         time.Duration
	DummyServerPort                                           int
	CacheMetricsPort                                          int `json:",omitempty"`
	SubdirSourceRole, Subdir                                  string
}
type LifecycleSpec struct {
	HealthTimeout, UnmountTimeout, StopTimeout, CleanupTimeout time.Duration
}

func (l LifecycleSpec) WithDefaults() LifecycleSpec {
	if l.HealthTimeout == 0 {
		l.HealthTimeout = 15 * time.Second
	}
	if l.UnmountTimeout == 0 {
		l.UnmountTimeout = 2 * time.Second
	}
	if l.StopTimeout == 0 {
		l.StopTimeout = 10 * time.Second
	}
	if l.CleanupTimeout == 0 {
		l.CleanupTimeout = 15 * time.Second
	}
	return l
}

type ProfileSpec struct {
	PrefetchBlocks                        *uint32 `json:",omitempty"`
	CacheShards                           *uint32 `json:",omitempty"`
	UploadStageInflights                  *uint32 `json:",omitempty"`
	WriteBandwidthMB                      *uint32 `json:",omitempty"`
	CacheStore, CacheGroup                string
	EnableCache, EnableStage, Writeback   bool
	FillGroupCache                        *bool
	WritebackSuffix                       *string
	AttrCacheTimeoutS, EntryCacheTimeoutS *int
	DirectIO, KeepCache, WarmupSmallFile  *bool `json:",omitempty"`
	ReaddirCache                          *bool
	DentryCacheTTLS, InodeAttrTTLS        *int
	ChunkFreshTimeS                       *int `json:",omitempty"`
}
type ProfileSource = report.ProfileSource

// BorrowedPeer identifies the externally managed service binding in a mixed topology.
// Only the other client may be rebound to the owned session.
func (g GroupSpec) BorrowedPeer(role string) bool {
	return len(g.Cases) == 1 && g.Cases[0] == "cache.remote_group_isolation" && role == "client1"
}

type GroupSpec struct {
	// A filtered sequence retains the source session's isolation requirements.
	PreserveExclusiveGroup bool         `json:",omitempty" yaml:"-"`
	PreserveExclusiveCache bool         `json:",omitempty" yaml:"-"`
	Draft                  *cases.Draft `json:"-" yaml:"-"`
	RunStarted             time.Time    `json:",omitzero"`
	LightweightClients     bool         `json:",omitempty"`
	// AllowNonDingoFS is reserved for the direct --mount POSIX self-test entry point.
	AllowNonDingoFS                                            bool                           `json:",omitempty"`
	FilesystemLifecycle                                        *filesystem.Spec               `json:",omitempty"`
	CacheResources                                             map[string]cachegroup.Resource `json:",omitempty"`
	ClientBaseConfig                                           string                         `json:",omitempty"`
	CacheMetricsServers                                        []string                       `json:",omitempty"`
	SlotID                                                     string
	ID, Mode, Filesystem, ClientBinary, WorkRoot, RemoteHelper string
	RunID, SessionID, OutputDir                                string
	ExpectedMountSource, ExpectedMountRoot, TestSubdir         string
	MDS                                                        []string
	Clients                                                    []ClientSpec
	Cases                                                      []string
	Profiles                                                   map[string]ProfileSpec
	SameClientCTO                                              bool `json:",omitempty"`
	// Legacy report decoding only. Active groups do not define case semantics.
	ConsistencyWindow                         time.Duration `json:",omitempty"`
	ConsistencyContract                       string        `json:",omitempty"`
	CrossHostDirectoryMode, CrossHostFileMode os.FileMode
	CrossHostPermissionsExplicit              bool
	Lifecycle                                 LifecycleSpec
	// RestartCacheDirs is populated only after owned clients have stopped.
	// It lets a restart recover staged writeback blocks from the prior writer.
	RestartCacheDirs      map[string]string
	MutableTestFilesystem bool
	DingoBinary           string
}

// LookupCase keeps planning, resource checks and dispatch on the same
// immutable catalog view for the lifetime of a group.
func (g GroupSpec) LookupCase(id string) (cases.Case, bool) {
	c, ok := g.Draft.Lookup(id)
	if ok && g.SameClientCTO {
		bound, err := c.BindSameMountCTO()
		return bound, err == nil
	}
	return c, ok
}

type SubdirTopology struct {
	SourceRole     string
	Subdir         string
	DependentRoles []string
}

func (g GroupSpec) SubdirTopology() (SubdirTopology, error) {
	var topology SubdirTopology
	clients := make(map[string]ClientSpec, len(g.Clients))
	for _, client := range g.Clients {
		clients[client.Role] = client
	}
	for _, client := range g.Clients {
		if client.SubdirSourceRole == "" && client.Subdir == "" {
			continue
		}
		if g.Mode != "managed" || client.SubdirSourceRole == "" || !posix.SafeRelativePath(client.Subdir) || client.SubdirSourceRole == client.Role {
			return SubdirTopology{}, fmt.Errorf("role %s: invalid managed subdirectory mount", client.Role)
		}
		source, ok := clients[client.SubdirSourceRole]
		if !ok || source.SubdirSourceRole != "" {
			return SubdirTopology{}, fmt.Errorf("role %s: invalid subdirectory source role", client.Role)
		}
		if topology.SourceRole == "" {
			topology.SourceRole, topology.Subdir = client.SubdirSourceRole, client.Subdir
		} else if topology.SourceRole != client.SubdirSourceRole || topology.Subdir != client.Subdir {
			return SubdirTopology{}, fmt.Errorf("ambiguous managed subdirectory topology")
		}
		topology.DependentRoles = append(topology.DependentRoles, client.Role)
	}
	slices.Sort(topology.DependentRoles)
	return topology, nil
}

func (g GroupSpec) DeferredClient(role string) bool {
	for _, client := range g.Clients {
		if client.Role == role {
			return client.SubdirSourceRole != ""
		}
	}
	return false
}

type ProfileExclusion = report.ProfileExclusion

type Config struct {
	CTOMode             string                        `json:"-"`
	Retention           *configfile.Retention         `json:",omitempty"`
	RunType             string                        `json:"-"`
	KeepReport          bool                          `json:"-"`
	SuiteSources        []ProfileSource               `json:"-"`
	ProfileExclusions   map[string][]ProfileExclusion `json:"profile_exclusions,omitempty"`
	PriorReport         *report.Report                `json:"-"`
	SelectionDigest     string                        `json:"-"`
	ParentRun           string                        `json:"-"`
	TaskSources         map[string]map[string][]GroupSource
	GroupSources        map[string]GroupSource
	ReservedClientPorts []int `json:"reserved_client_ports,omitempty"`
	EnvironmentLock     envlock.Spec
	CachePools          map[string]cachegroup.Pool `json:",omitempty"`
	Deployment          *preparation.Deployment
	Preparation         *preparation.Spec
	Groups              []GroupSpec
	GroupCandidates     map[string][]GroupSpec
	GroupJobs           int
	Schedule            string `json:",omitempty"`
	Jobs                int
	// Inventory ceilings also apply after suite and Run overrides.
	MaxGroups         int  `json:"-"`
	MaxCasesPerGroup  int  `json:"-"`
	CaseLimitExplicit bool `json:"-"`
	SuiteName         string
	SuiteDescription  string `json:"-"`
	GroupName         string
	ConfigVersion     int
	EnvironmentSource ProfileSource
	SuiteSource       ProfileSource
	ProfileSources    []ProfileSource
	CacheGroups       map[string]cachegroup.Spec
	OutputDir         string
	Seed              uint64
	Timeout           time.Duration
	Required          map[string][]string
}

type GroupSource = report.SelectionSource

// CaseSources is case-specific: cases sharing a batch need not share suite membership.
func (cfg Config) CaseSources(groupID, caseID string) []GroupSource {
	if sources := cfg.TaskSources[groupID][caseID]; len(sources) > 0 {
		return sources
	}
	if s, ok := cfg.GroupSources[groupID]; ok {
		return []GroupSource{s}
	}
	return nil
}

func (g GroupSpec) ValidateAttachedMount(id posix.Identity) error {
	if !g.AllowNonDingoFS && (id.FSType != "fuse.dingofs" || !strings.HasPrefix(id.Source, "DingoFS:") || strings.TrimPrefix(id.Source, "DingoFS:") == "" || id.Root == "") {
		return fmt.Errorf("attached requires a DingoFS mount; observed type=%q source=%q root=%q", id.FSType, id.Source, id.Root)
	}

	if g.ExpectedMountSource == "" {
		return nil
	}
	if id.FSType != "fuse.dingofs" || id.Source != g.ExpectedMountSource || id.Root != g.ExpectedMountRoot {
		return fmt.Errorf("unexpected mount: got type=%q source=%q root=%q, want DingoFS source=%q root=%q", id.FSType, id.Source, id.Root, g.ExpectedMountSource, g.ExpectedMountRoot)
	}
	return nil
}
