package report

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/preparation"
	"encoding/json"
	"time"
)

type Status string

const (
	Pass         Status = "PASS"
	Fail         Status = "FAIL"
	Skip         Status = "SKIP"
	Error        Status = "ERROR"
	Inconclusive Status = "INCONCLUSIVE"
	Observed     Status = "OBSERVED"
)

type CheckResult struct {
	Key    string
	Passed bool
	Detail string
}
type VisibilityObservation struct {
	PhaseStartedUnixNano int64               `json:"phase_started_unix_nano,omitempty"`
	RoundStartedElapsed  time.Duration       `json:"round_started_elapsed,omitempty"`
	DirectoryEntries     map[string][]string `json:"directory_entries,omitempty"`
	Phase                string              `json:"phase"`
	Attempt              int                 `json:"attempt"`
	Elapsed              time.Duration       `json:"elapsed"`
	Errno                int                 `json:"errno"`
	Length               int                 `json:"length"`
	Digest               string              `json:"sha256,omitempty"`
	Exists               *bool               `json:"exists,omitempty"`
	OldExists            *bool               `json:"old_exists,omitempty"`
	Names                []string            `json:"names,omitempty"`
	MetadataSize         int64               `json:"metadata_size,omitempty"`
	PathMismatches       []string            `json:"path_mismatches,omitempty"`
}
type CaseResult struct {
	FsyncExecution                 string                         `json:"fsync_execution,omitempty"`
	PhaseJournal                   string                         `json:"phase_journal,omitempty"`
	StageFiles                     []StageFileEvidence            `json:"stage_files,omitempty"`
	DiskMetrics                    []cachegroup.MetricsEvidence   `json:"disk_metrics,omitempty"`
	JointPhases                    []cachepath.JointPhaseEvidence `json:"joint_phases,omitempty"`
	CacheBindings                  []CacheBindingEvidence         `json:"cache_bindings,omitempty"`
	CacheUsage                     []cachegroup.DiskUsageSnapshot `json:"cache_usage,omitempty"`
	ServerFlush                    *cachegroup.FlushEvidence      `json:"server_flush,omitempty"`
	DefinitionSnapshot             *DefinitionSnapshot            `json:"definition_snapshot,omitempty"`
	CacheSession                   *cachegroup.SessionEvidence    `json:"cache_session,omitempty"`
	MissingCapabilities            []string                       `json:"missing_capabilities,omitempty"`
	SkipReason                     string                         `json:"skip_reason,omitempty"`
	EnvironmentMode                string                         `json:"environment_mode,omitempty"`
	ID                             string
	GroupID, SessionID, InstanceID string
	QueueDuration                  time.Duration `json:"queue_duration"`
	RunDuration                    time.Duration `json:"run_duration"`
	ConcurrencyMode                string        `json:"concurrency_mode,omitempty"`
	IsolationReason                string        `json:"isolation_reason,omitempty"`
	CaseName                       string        `json:"case_name,omitempty"`
	CaseDefinitionVersion          int           `json:"case_definition_version,omitempty"`
	CaseDefinitionSHA256           string        `json:"case_definition_sha256,omitempty"`
	CaseContractSHA256             string        `json:"case_contract_sha256,omitempty"`
	Status                         Status
	Required                       []string
	Checks                         []CheckResult
	VerifiedBytes                  int64
	Errors                         []string
	Optional                       bool
	ConsistencyContract            string                        `json:"consistency_contract,omitempty"`
	Observations                   []VisibilityObservation       `json:"observations,omitempty"`
	CachePath                      *cachepath.Evidence           `json:"cache_path,omitempty"`
	CachePathBaseline              *cachepath.Evidence           `json:"cache_path_baseline,omitempty"`
	LocalCachePath                 *cachepath.LocalEvidence      `json:"local_cache_path,omitempty"`
	LocalCachePathBaseline         *cachepath.LocalEvidence      `json:"local_cache_path_baseline,omitempty"`
	LocalWritePath                 *cachepath.LocalWriteEvidence `json:"local_write_path,omitempty"`
	WritePlacementPath             *cachepath.LocalWriteEvidence `json:"write_placement_path,omitempty"`
	ObjectWritePath                *cachepath.ObjectEvidence     `json:"object_write_path,omitempty"`
	ObjectReadPath                 *cachepath.ObjectEvidence     `json:"object_read_path,omitempty"`
	CacheClear                     *cachepath.CacheClearEvidence `json:"cache_clear,omitempty"`
	Remount                        *RemountEvidence              `json:"remount,omitempty"`
	Diagnostic                     *CrashDiagnostic              `json:"diagnostic,omitempty"`
}
type ClientLifecycleIdentity struct {
	PID        int    `json:"pid"`
	StartToken string `json:"start_token"`
	MountID    uint64 `json:"mount_id"`
	Source     string `json:"source"`
	HostID     string `json:"host_id"`
}
type RemountEvidence struct {
	Crash        *ClientCrashEvidence    `json:"crash,omitempty"`
	BeforeWriter ClientLifecycleIdentity `json:"before_writer"`
	BeforeReader ClientLifecycleIdentity `json:"before_reader"`
	AfterWriter  ClientLifecycleIdentity `json:"after_writer"`
	AfterReader  ClientLifecycleIdentity `json:"after_reader"`
	CacheMode    string                  `json:"cache_mode,omitempty"`
	CacheBefore  string                  `json:"cache_before,omitempty"`
	CacheAfter   string                  `json:"cache_after,omitempty"`
	StageBefore  *uint64                 `json:"stage_before,omitempty"`
	StageAfter   *uint64                 `json:"stage_after,omitempty"`
}

type StageFileEvidence struct {
	Phase, HostID, StartToken, CacheDir string
	PID                                 int
	At                                  time.Time
	Pending, Uploaded                   []string
	Error                               string `json:",omitempty"`
}

type CacheIdentity struct {
	Device uint64 `json:"device"`
	Inode  uint64 `json:"inode"`
}

// StartedAt brackets the session fault call, including the intent journal;
// ExitedAt is set only after a successful, confirmed SIGKILL exit.
type ClientCrashEvidence struct {
	Signal               string                  `json:"signal"`
	Target               ClientLifecycleIdentity `json:"target"`
	StartedAt            time.Time               `json:"started_at"`
	ExitedAt             *time.Time              `json:"exited_at,omitempty"`
	FaultDuration        time.Duration           `json:"fault_duration"`
	HelpersCloseDuration time.Duration           `json:"helpers_close_duration"`
	HelpersShutdown      string                  `json:"helpers_shutdown,omitempty"`
	HelpersExited        bool                    `json:"helpers_exited"`
	RestartDuration      time.Duration           `json:"restart_duration"`
	StageDrainDuration   time.Duration           `json:"stage_drain_duration"`
	VerifyDuration       time.Duration           `json:"verify_duration"`
	CacheBefore          CacheIdentity           `json:"cache_before"`
	CacheAfter           *CacheIdentity          `json:"cache_after,omitempty"`
}

// SchedulingEvidence explains allocation without granting additional capabilities.
type SchedulingEvidence struct {
	ResourceClaims   []string `json:"resource_claims,omitempty"`
	ExclusiveReasons []string `json:"exclusive_reasons,omitempty"`
	WaitReasons      []string `json:"wait_reasons,omitempty"`
}

// ResourcePolicy describes configured intent, not evidence of acquisition or cleanup.
type ResourcePolicy struct {
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Source  string `json:"source"`
	Target  string `json:"target"`
	Scope   string `json:"scope"`
	Cleanup string `json:"cleanup"`
}

type GroupResult struct {
	ClientPorts                            map[string]int      `json:"client_ports,omitempty"`
	ResourcePolicies                       []ResourcePolicy    `json:"resource_policies,omitempty"`
	ExecutionStartOffset                   time.Duration       `json:"execution_start_offset,omitempty"`
	ExecutionEndOffset                     time.Duration       `json:"execution_end_offset,omitempty"`
	Scheduling                             *SchedulingEvidence `json:"scheduling,omitempty"`
	SlotID                                 string              `json:"slot_id,omitempty"`
	QueueDuration                          time.Duration       `json:"queue_duration"`
	ClientBindings                         map[string]string   `json:"client_bindings,omitempty"`
	ClientHosts                            map[string]string   `json:"client_hosts,omitempty"`
	GroupID, SessionID, State              string
	PrepareCount, CloseCount, RestartCount int
	Jobs, PeakJobs                         int
	WallDuration                           time.Duration `json:"wall_duration"`
	ResourceJournal                        string
	Errors                                 []string
}

// AttachedMount records observed borrowed resources; none are owned by the run.
type AttachedMount struct {
	GroupID         string                    `json:"group_id"`
	SlotID          string                    `json:"slot_id,omitempty"`
	Role            string                    `json:"role"`
	Mount           string                    `json:"mount"`
	Host            string                    `json:"host,omitempty"`
	Filesystem      string                    `json:"filesystem,omitempty"`
	Identity        posix.Identity            `json:"identity"`
	ProcessIdentity *executor.ProcessIdentity `json:"process_identity,omitempty"`
}
type CrossHostAccessEvidence struct {
	GroupID                        string                    `json:"group_id,omitempty"`
	Requirement, Status, Operation string                    `json:",omitempty"`
	Errno                          int                       `json:"errno,omitempty"`
	DirectoryMode, FileMode        uint32                    `json:"directory_mode,omitempty"`
	Client1, Client2               *executor.ProcessIdentity `json:"client1,omitempty"`
}
type ClientConfigEvidence struct {
	GroupID  string               `json:"group_id"`
	SlotID   string               `json:"slot_id,omitempty"`
	Role     string               `json:"role"`
	Host     string               `json:"host,omitempty"`
	Status   string               `json:"status"`
	Reason   string               `json:"reason,omitempty"`
	Snapshot *configfile.Snapshot `json:"snapshot,omitempty"`
	Planned  json.RawMessage      `json:"planned,omitempty"`
}
type Report struct {
	EnvironmentLock *envlock.State            `json:"environment_lock,omitempty"`
	AttachedMounts  []AttachedMount           `json:"attached_mounts,omitempty"`
	CrossHostAccess []CrossHostAccessEvidence `json:"cross_host_access,omitempty"`
	ClientConfigs   []ClientConfigEvidence    `json:"client_configs,omitempty"`

	GroupJobs               int                   `json:"group_jobs"`
	PeakGroupJobs           int                   `json:"peak_group_jobs"`
	Preparation             *preparation.Evidence `json:"preparation,omitempty"`
	Diagnostics             *DiagnosticSummary    `json:"diagnostics,omitempty"`
	SchemaVersion           int
	RunID                   string
	Seed                    uint64
	SuiteName               string                     `json:"suite_name,omitempty"`
	SelectionScope          string                     `json:"selection_scope,omitempty"`
	SelectedGroup           string                     `json:"selected_group,omitempty"`
	SuiteComplete           bool                       `json:"suite_complete"`
	EnvironmentSource       *ProfileSource             `json:"environment_source,omitempty"`
	SuiteSource             *ProfileSource             `json:"suite_source,omitempty"`
	Required                map[string][]string        `json:"required,omitempty"`
	ProfileSources          []ProfileSource            `json:"profile_sources,omitempty"`
	EffectiveProfiles       map[string]json.RawMessage `json:"effective_profiles,omitempty"`
	EffectiveProfilesSHA256 map[string]string          `json:"effective_profiles_sha256,omitempty"`
	EffectiveGroups         map[string]json.RawMessage `json:"effective_groups,omitempty"`
	EffectiveGroupsSHA256   map[string]string          `json:"effective_groups_sha256,omitempty"`
	Cases                   []CaseResult
	Groups                  []GroupResult
	CacheGroups             []cachegroup.Evidence `json:"cache_groups,omitempty"`
	Errors, CleanupErrors   []string
	Cancelled               bool
	Environment             map[string]string
}
type ProfileSource struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

func (r Report) ExitCode() int {
	if r.Cancelled {
		return 130
	}
	if len(r.Errors) > 0 || len(r.CleanupErrors) > 0 {
		return 2
	}
	fail, incomplete, passed := false, len(r.Cases) == 0, 0
	for _, g := range r.Groups {
		if len(g.Errors) > 0 {
			return 2
		}
	}
	for _, c := range r.Cases {
		switch c.Status {
		case Error:
			return 2
		case Fail:
			fail = true
		case Inconclusive:
			incomplete = true
		case Observed:
			incomplete = true
		case Skip:
			incomplete = incomplete || (!c.Optional && len(c.MissingCapabilities) == 0)
		case Pass:
			passed++
		default:
			return 2
		}
	}
	if fail {
		return 1
	}
	if incomplete || passed == 0 {
		return 3
	}
	return 0
}
func (r Report) Passed() bool { return r.ExitCode() == 0 }

// CoverageComplete requires every selected case to have passed, including optional cases.
func (r Report) CoverageComplete() bool {
	if !r.Passed() {
		return false
	}
	for _, c := range r.Cases {
		if c.Status != Pass {
			return false
		}
	}
	return true
}
