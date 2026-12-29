package cachegroup

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/executor"
	"fmt"
	"net"
	"strconv"
	"time"
)

// Node is an explicitly reserved test slot, never a discovered service.
type Node struct {
	Startup                                                                         configfile.Startup `yaml:"startup,omitempty" json:"startup,omitzero"`
	Paths                                                                           configfile.Paths   `json:",omitzero" yaml:"-"`
	RuntimeSHA256                                                                   string             `json:"runtime_sha256,omitempty"`
	BinarySHA256                                                                    string             `json:"binary_sha256,omitempty"`
	HostName                                                                        string             `json:"-" yaml:"-"` // Inventory alias used for offline display only.
	ID, Host, RemoteHelper, Binary, BaseConfig, WorkRoot, ListenIP, SSHPasswordFile string
	SSHPassword                                                                     string `json:"-"`
	ListenPort, SSHPort                                                             int
	SSHConnectTimeout                                                               time.Duration
}

// ApplyEndpointOverride uses the same endpoint for inventory validation and online leases.
func (n *Node) ApplyEndpointOverride(key, value string) error {
	switch key {
	case "listen_ip":
		ip := net.ParseIP(value)
		if ip == nil || n.ListenIP != "" && !ip.Equal(net.ParseIP(n.ListenIP)) {
			return fmt.Errorf("cache node %s invalid or conflicting listen_ip", n.ID)
		}
		n.ListenIP = ip.String()
	case "listen_port":
		port, err := strconv.Atoi(value)
		if err != nil || port < 1024 || port > 65535 || n.ListenPort != 0 && n.ListenPort != port {
			return fmt.Errorf("cache node %s invalid or conflicting listen_port", n.ID)
		}
		n.ListenPort = port
	}
	return nil
}

type Pool struct {
	QueryEndpoint                             executor.RemoteEndpoint         `json:"-" yaml:"-"`
	Overrides                                 map[string]configfile.Overrides `json:"-"`
	OverrideFlags                             map[string]map[string]string    `json:"-"`
	Name, ClusterID, DingoBinary, GroupPrefix string
	Nodes                                     []Node
}
type Request struct {
	Mode, Binding, Pool, Scope string
	Members, InitialOnline     []string
	DiskLayout                 DiskLayout
}
type DiskDirectory struct {
	Index         int
	CapacityBytes int64
	Path          string
}
type DiskLayout struct {
	CacheSizeMiB   int `json:",omitempty"`
	Directories    []DiskDirectory
	FreeSpaceRatio float64
	Fixture        bool
}
type Resource struct {
	Request  Request
	Pool     Pool
	Borrowed *Spec
}
type SessionOptions struct {
	RunID, CaseID, OutputDir string
	MDS                      []string
	Pool                     Pool
	Members, InitialOnline   []string
	Timeout, CleanupTimeout  time.Duration
	DiskLayout               DiskLayout
}
type Controller interface {
	Start(context.Context, string) error
	Stop(context.Context, string) error
	Kill(context.Context, string) error
	Leave(context.Context, string) error
	Unlock(context.Context, string) error
	Delete(context.Context, string) error
	SetWeight(context.Context, string, float64) error
	Observe(context.Context, bool) (Snapshot, error)
	Wait(context.Context, Expectation) (Snapshot, error)
	Close(context.Context) error
	Evidence() SessionEvidence
}
type DiskController interface {
	Controller
	CacheVar(context.Context, string, string) (string, error)
	CacheLogContains(context.Context, string, string) (bool, error)
}
type NodeResource struct {
	Launches                                               []executor.LaunchProof        `json:"launches,omitempty"`
	BinaryVersions                                         []string                      `json:",omitempty"`
	OverrideFlags                                          map[string]string             `json:"-"`
	ObservedLogEntries                                     []string                      `json:",omitempty"`
	Expiry                                                 *cachepath.CacheClearEvidence `json:",omitempty"`
	NodeRead                                               *NodeReadSnapshot             `json:",omitempty"`
	Flush                                                  *FlushSnapshot                `json:",omitempty"`
	DiskUsage                                              *DiskUsageSnapshot            `json:",omitempty"`
	Role, MemberID, Endpoint, HostID, SessionID, GroupName string
	Node                                                   Node
	ArtifactDir                                            string `json:",omitempty"`
	Directory, ConfigPath                                  string
	PID                                                    int
	Running                                                bool
	StartToken, Executable                                 string
	BaseConfig, ConfigFile                                 *configfile.Snapshot `json:",omitempty"`
	DiskLayout                                             DiskLayout
	DiskFixture                                            *DiskFixtureEvidence  `json:",omitempty"`
	ObservedVars                                           map[string]string     `json:",omitempty"`
	DiskMetrics                                            []DiskMetricsSnapshot `json:",omitempty"`
	ObservedLogMarkers                                     []string              `json:",omitempty"`
}

type DiskMetricsSnapshot struct {
	Endpoint   string
	GroupName  string
	MemberID   string
	SessionID  string
	StartToken string
	CapturedAt time.Time
	Raw        string
}
type ActionEvidence struct {
	At                  time.Time
	Role, Action, Phase string
	Snapshot            *Snapshot `json:",omitempty"`
	Error               string    `json:",omitempty"`
}
type SessionEvidence struct {
	SessionID, GroupName string
	Resources            []NodeResource
	Actions              []ActionEvidence
	CleanupError         string `json:",omitempty"`
	Quarantined          bool
}
