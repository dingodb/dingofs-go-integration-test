package environment

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/filesystem"
	"dingofs-test/internal/preparation"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

type ClientSpec struct {
	// SubdirSource is populated only by Session from its ready, owned resources.
	SubdirSource                                              *Resource `json:",omitempty"`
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
	CacheShards                           *uint32 `json:",omitempty"`
	UploadStageInflights                  *uint32 `json:",omitempty"`
	WriteBandwidthMB                      *uint32 `json:",omitempty"`
	CacheStore, CacheGroup                string
	EnableCache, EnableStage, Writeback   bool
	FillGroupCache                        *bool
	WritebackSuffix                       *string
	AttrCacheTimeoutS, EntryCacheTimeoutS *int
	ReaddirCache                          *bool
	DentryCacheTTLS, InodeAttrTTLS        *int
}
type ProfileSource struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}
type GroupSpec struct {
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
	ConsistencyWindow                                          time.Duration
	ConsistencyContract                                        string
	CrossHostDirectoryMode, CrossHostFileMode                  os.FileMode
	CrossHostPermissionsExplicit                               bool
	Lifecycle                                                  LifecycleSpec
	// RestartCacheDirs is populated only after owned clients have stopped.
	// It lets a restart recover staged writeback blocks from the prior writer.
	RestartCacheDirs      map[string]string
	MutableTestFilesystem bool
	DingoBinary           string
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

type Config struct {
	GroupSources        map[string]GroupSource
	ReservedClientPorts []int `json:"reserved_client_ports,omitempty"`
	EnvironmentLock     envlock.Spec
	CachePools          map[string]cachegroup.Pool `json:",omitempty"`
	Preparation         *preparation.Spec
	Groups              []GroupSpec
	GroupCandidates     map[string][]GroupSpec
	GroupJobs           int
	Jobs                int
	SuiteName           string
	GroupName           string
	ConfigVersion       int
	EnvironmentSource   ProfileSource
	SuiteSource         ProfileSource
	ProfileSources      []ProfileSource
	CacheGroups         map[string]cachegroup.Spec
	OutputDir           string
	Seed                uint64
	Timeout             time.Duration
	Required            map[string][]string
}

type GroupSource struct {
	Source ProfileSource `json:"source"`
	Group  string        `json:"group"`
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
