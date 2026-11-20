package cachegroup

import (
	"context"
	"dingofs-test/internal/configfile"
	"time"
)

// Node is an explicitly reserved test slot, never a discovered service.
type Node struct {
	ID, Host, RemoteHelper, Binary, BaseConfig, WorkRoot, ListenIP, SSHPasswordFile string
	SSHPassword                                                                     string `json:"-"`
	ListenPort, SSHPort                                                             int
	SSHConnectTimeout                                                               time.Duration
}
type Pool struct {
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
	ObservedLogEntries                                     []string           `json:",omitempty"`
	Flush                                                  *FlushSnapshot     `json:",omitempty"`
	DiskUsage                                              *DiskUsageSnapshot `json:",omitempty"`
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
