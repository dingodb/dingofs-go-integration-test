package report

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/preparation"
	"dingofs-test/internal/steptrace"
	"encoding/json"
	"time"
)

type Status string

const (
	Blocked         Status = "BLOCKED"
	Timeout         Status = "TIMEOUT"
	CancelledStatus Status = "CANCELLED"
	Pass            Status = "PASS"
	Fail            Status = "FAIL"
	Skip            Status = "SKIP"
	Error           Status = "ERROR"
	Inconclusive    Status = "INCONCLUSIVE"
	Observed        Status = "OBSERVED"
)

type CheckResult struct {
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual,omitempty"`
	Key      string
	Passed   bool
	Detail   string
}

// NamespaceOperation records controller-side call intervals relative to case start.
// Keep inode as a decimal string so browser views preserve all 64 bits.
type NamespaceOperation struct {
	Role   string        `json:"role"`
	Op     string        `json:"op"`
	Path   string        `json:"path,omitempty"`
	Target string        `json:"target,omitempty"`
	Start  time.Duration `json:"start_ns"`
	End    time.Duration `json:"end_ns"`
	Errno  int           `json:"errno"`
	Inode  string        `json:"inode,omitempty"`
	Nlink  uint64        `json:"nlink,omitempty"`
}

type VisibilityObservation struct {
	ObservedInode        uint64               `json:"observed_inode,omitempty"`
	ExpectedInode        uint64               `json:"expected_inode,omitempty"`
	ExpectedDigest       string               `json:"expected_sha256,omitempty"`
	ExpectedLength       int                  `json:"expected_length,omitempty"`
	HelperPID            int                  `json:"helper_pid,omitempty"`
	ActorID              string               `json:"actor_id,omitempty"`
	BlockSHA256          []string             `json:"block_sha256,omitempty"`
	NamespaceOmitted     int                  `json:"namespace_omitted,omitempty"`
	Namespace            []NamespaceOperation `json:"namespace_operations,omitempty"`
	PhaseStartedUnixNano int64                `json:"phase_started_unix_nano,omitempty"`
	RoundStartedElapsed  time.Duration        `json:"round_started_elapsed,omitempty"`
	DirectoryEntries     map[string][]string  `json:"directory_entries,omitempty"`
	Phase                string               `json:"phase"`
	Attempt              int                  `json:"attempt"`
	Elapsed              time.Duration        `json:"elapsed"`
	Errno                int                  `json:"errno"`
	Length               int                  `json:"length"`
	Digest               string               `json:"sha256,omitempty"`
	Exists               *bool                `json:"exists,omitempty"`
	OldExists            *bool                `json:"old_exists,omitempty"`
	Names                []string             `json:"names,omitempty"`
	MetadataSize         int64                `json:"metadata_size,omitempty"`
	PathMismatches       []string             `json:"path_mismatches,omitempty"`
}

// SelectionSource records the suite and configuration that requested one task.
type SelectionSource struct {
	Suite              string        `json:"suite,omitempty"`
	EnvironmentProfile string        `json:"environment_profile,omitempty"`
	Source             ProfileSource `json:"source"`
	Group              string        `json:"group"`
}

// CTOExpiryControl is diagnostic only. It cannot replace a first-open verdict.
type CTOExpiryControl struct {
	Phase          string        `json:"phase"`
	Mode           string        `json:"mode"`
	Status         Status        `json:"status"`
	WindowS        int           `json:"window_s"`
	Published      int64         `json:"published_unix_nano,omitempty"`
	Started        time.Duration `json:"started_elapsed_ns,omitempty"`
	Version        string        `json:"version,omitempty"`
	Digest         string        `json:"sha256,omitempty"`
	ExpectedDigest string        `json:"expected_sha256"`
	Length         int64         `json:"length"`
	ExpectedSize   int64         `json:"expected_size"`
	MetadataSize   int64         `json:"metadata_size"`
	Mtime          int64         `json:"mtime_ns,omitempty,string"`
	ExpectedMtime  int64         `json:"expected_mtime_ns,omitempty,string"`
	Detail         string        `json:"detail,omitempty"`
}

type CacheBoundary struct {
	Role    string `json:"role"`
	Flag    string `json:"flag"`
	TTLS    int    `json:"ttl_s"`
	WindowS int    `json:"window_s"`
	Source  string `json:"source"`
}

type RenameBoundary struct {
	ReaderDentryTTLS int    `json:"reader_dentry_ttl_s"`
	WindowS          int    `json:"window_s"`
	Source           string `json:"source"`
}

type CTOPolicy struct {
	Mode    string   `json:"mode"`
	Reason  string   `json:"reason"`
	Updates []string `json:"updates,omitempty"`
	WindowS int      `json:"window_s"`
}

type CaseResult struct {
	// String encoding preserves all 64 bits when a report passes through JavaScript.
	WorkloadSeed                   uint64                         `json:"workload_seed,string,omitempty"`
	CTOPolicy                      *CTOPolicy                     `json:"cto_policy,omitempty"`
	PublicationWindow              time.Duration                  `json:"publication_window,omitempty"`
	CTOExpiryControls              []CTOExpiryControl             `json:"cto_expiry_controls,omitempty"`
	CacheBoundaries                []CacheBoundary                `json:"cache_boundaries,omitempty"`
	RenameBoundary                 *RenameBoundary                `json:"rename_boundary,omitempty"`
	ClientWindowStart              time.Time                      `json:"client_window_start,omitzero"`
	ClientWindowEnd                time.Time                      `json:"client_window_end,omitzero"`
	BusinessDomain                 string                         `json:"business_domain,omitempty"`
	BusinessModule                 string                         `json:"business_module,omitempty"`
	ScenarioID                     string                         `json:"scenario_id,omitempty"`
	Observation                    bool                           `json:"observation,omitempty"`
	Members                        []MemberState                  `json:"members_before_cleanup,omitempty"`
	Previous                       *Issue                         `json:"previous_result,omitempty"`
	EventJournals                  []string                       `json:"event_journals,omitempty"`
	SelectionSources               []SelectionSource              `json:"selection_sources,omitempty"`
	Suite                          string                         `json:"suite,omitempty"`
	EnvironmentProfile             string                         `json:"environment_profile,omitempty"`
	StepExecutions                 []steptrace.Record             `json:"step_executions,omitempty"`
	StepJournal                    string                         `json:"step_journal,omitempty"`
	FsyncExecution                 string                         `json:"fsync_execution,omitempty"`
	PhaseJournal                   string                         `json:"phase_journal,omitempty"`
	StageFiles                     []StageFileEvidence            `json:"stage_files,omitempty"`
	DiskMetrics                    []cachegroup.MetricsEvidence   `json:"disk_metrics,omitempty"`
	JointPhases                    []cachepath.JointPhaseEvidence `json:"joint_phases,omitempty"`
	CacheBindings                  []CacheBindingEvidence         `json:"cache_bindings,omitempty"`
	CacheUsage                     []cachegroup.DiskUsageSnapshot `json:"cache_usage,omitempty"`
	NodeReads                      []cachegroup.NodeReadEvidence  `json:"node_reads,omitempty"`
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
	MountPath  string `json:"mount_path,omitempty"`
	PID        int    `json:"pid"`
	StartToken string `json:"start_token"`
	MountID    uint64 `json:"mount_id"`
	Source     string `json:"source"`
	HostID     string `json:"host_id"`
}
type RemountEvidence struct {
	ReaderCacheBefore string                  `json:"reader_cache_before,omitempty"`
	ReaderCacheAfter  string                  `json:"reader_cache_after,omitempty"`
	Crash             *ClientCrashEvidence    `json:"crash,omitempty"`
	BeforeWriter      ClientLifecycleIdentity `json:"before_writer"`
	BeforeReader      ClientLifecycleIdentity `json:"before_reader"`
	AfterWriter       ClientLifecycleIdentity `json:"after_writer"`
	AfterReader       ClientLifecycleIdentity `json:"after_reader"`
	CacheMode         string                  `json:"cache_mode,omitempty"`
	CacheBefore       string                  `json:"cache_before,omitempty"`
	CacheAfter        string                  `json:"cache_after,omitempty"`
	StageBefore       *uint64                 `json:"stage_before,omitempty"`
	StageAfter        *uint64                 `json:"stage_after,omitempty"`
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
	ResourceClaims       []string `json:"resource_claims,omitempty"`
	SharedResourceClaims []string `json:"shared_resource_claims,omitempty"`
	ExclusiveReasons     []string `json:"exclusive_reasons,omitempty"`
	WaitReasons          []string `json:"wait_reasons,omitempty"`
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

// Counts are confirmed lifecycle observations for resources this run owned.
// Released counts successful driver cleanup, including already exited clients.
type ClientLifecycleCounts struct {
	Started        int `json:"started_processes"`
	ReadyMounts    int `json:"ready_mounts"`
	Released       int `json:"released_clients"`
	ReleasedMounts int `json:"released_mounts"`
}

type GroupResult struct {
	Logs            []LogExcerpt           `json:"failure_logs,omitempty"`
	ClientLifecycle *ClientLifecycleCounts `json:"client_lifecycle,omitempty"`
	PrepareDuration time.Duration          `json:"client_prepare_duration_ns,omitempty"`
	CloseDuration   time.Duration          `json:"client_close_duration_ns,omitempty"`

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
	DirectoryMode                  uint32                    `json:"directory_mode,omitempty"`
	FileMode                       uint32                    `json:"file_mode,omitempty"`
	Client1                        *executor.ProcessIdentity `json:"client1,omitempty"`
	Client2                        *executor.ProcessIdentity `json:"client2,omitempty"`
}
type ClientConfigEvidence struct {
	ResourceID      string                `json:"resource_id,omitempty"`
	Profile         string                `json:"profile,omitempty"`
	PID             int                   `json:"pid,omitempty"`
	Mount           string                `json:"mount,omitempty"`
	Generation      int                   `json:"generation,omitempty"`
	StartedAt       time.Time             `json:"started_at,omitzero"`
	StoppedAt       time.Time             `json:"stopped_at,omitzero"`
	ReusedCache     bool                  `json:"reused_cache,omitempty"`
	Launch          *executor.LaunchProof `json:"launch,omitempty"`
	Version         string                `json:"version,omitempty"`
	GroupID         string                `json:"group_id"`
	SessionID       string                `json:"session_id,omitempty"`
	SlotID          string                `json:"slot_id,omitempty"`
	Role            string                `json:"role"`
	Host            string                `json:"host,omitempty"`
	Status          string                `json:"status"`
	Reason          string                `json:"reason,omitempty"`
	BaseConfig      *configfile.Snapshot  `json:"base_config,omitempty"`
	Snapshot        *configfile.Snapshot  `json:"snapshot,omitempty"`
	ConfigOverrides []string              `json:"config_overrides,omitempty"`
	Planned         json.RawMessage       `json:"planned,omitempty"`
}
type ProfileExclusion struct {
	Required bool              `json:"required,omitempty"`
	CaseID   string            `json:"case_id"`
	Reason   string            `json:"reason"`
	Sources  []SelectionSource `json:"selection_sources,omitempty"`
}

type SuiteFilters struct {
	BusinessCases      []string          `json:"business_cases,omitempty"`
	Case               string            `json:"case,omitempty"`
	Tag                string            `json:"tag,omitempty"`
	EnvironmentProfile string            `json:"environment_profile,omitempty"`
	ClientProfiles     map[string]string `json:"client_profiles,omitempty"`
}

type MountEndpoint struct {
	Host  string `json:"host"`
	Mount string `json:"mount"`
}

type MountPair struct {
	SameHost       bool          `json:"same_host,omitempty"`
	Writer         MountEndpoint `json:"writer"`
	Reader         MountEndpoint `json:"reader"`
	ExpectedSource string        `json:"expected_source,omitempty"`
}

func (p MountPair) Summary() string {
	topology := "跨机双客户端"
	if p.SameHost || p.Writer.Host == p.Reader.Host {
		topology = "单机双客户端"
	}
	s := "已有挂载 · " + topology + " · 写端 " + p.Writer.Host + " " + p.Writer.Mount + " → 读端 " + p.Reader.Host + " " + p.Reader.Mount
	if p.ExpectedSource != "" {
		s += " · 预期挂载源 " + p.ExpectedSource
	}
	return s
}

type Report struct {
	MountPair *MountPair `json:"mount_pair,omitempty"`
	RunInfo
	ReplayPlan        []string                      `json:"replay_plan_args,omitempty"`
	ConfigFiles       []ArchivedFile                `json:"config_files,omitempty"`
	Context           *Context                      `json:"report_context,omitempty"`
	StartedAt         time.Time                     `json:"started_at,omitzero"`
	FinishedAt        time.Time                     `json:"finished_at,omitzero"`
	StrictCoverage    bool                          `json:"strict_coverage,omitempty"`
	SuiteFilters      *SuiteFilters                 `json:"suite_filters,omitempty"`
	Efficiency        ExecutionEfficiency           `json:"execution_efficiency"`
	RunnerSHA256      string                        `json:"runner_sha256,omitempty"`
	ProfileExclusions map[string][]ProfileExclusion `json:"profile_exclusions,omitempty"`
	SelectionDigest   string                        `json:"selection_digest,omitempty"`
	ParentRun         string                        `json:"parent_run,omitempty"`
	EnvironmentLock   *envlock.State                `json:"environment_lock,omitempty"`
	AttachedMounts    []AttachedMount               `json:"attached_mounts,omitempty"`
	CrossHostAccess   []CrossHostAccessEvidence     `json:"cross_host_access,omitempty"`
	ClientConfigs     []ClientConfigEvidence        `json:"client_configs,omitempty"`
	MDSVersions       []VersionEvidence             `json:"mds_versions,omitempty"`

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
	archive string // redacted input captured at validation, never serialized
	Path    string `json:"path"`
	SHA256  string `json:"sha256"`
}

func (r Report) ExitCode() int {
	if r.unfinished() {
		return 3
	}
	if r.Cancelled {
		return 130
	}
	if r.quarantined() || len(r.Errors) > 0 || len(r.CleanupErrors) > 0 {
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
		case Error, Blocked, Timeout, CancelledStatus:
			return 2
		case Fail:
			fail = true
		case Inconclusive:
			incomplete = true
		case Observed:
			incomplete = true
		case Skip:
			incomplete = incomplete || r.StrictCoverage || (!c.Optional && len(c.MissingCapabilities) == 0)
		case Pass:
			passed++
		default:
			return 2
		}
	}
	if fail {
		return 1
	}
	if len(r.strictGaps()) > 0 {
		return 3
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
	type goal struct{ source, suite, id string }
	passed := map[goal]bool{}
	for _, c := range r.Cases {
		if c.Status == Pass {
			for _, s := range c.SelectionSources {
				passed[goal{s.Source.Path, s.Suite, c.ID}] = true
			}
		}
	}
	for _, c := range r.Cases {
		if c.Status == Pass {
			continue
		}
		if c.Status != Skip || len(c.MissingCapabilities) == 0 || len(c.SelectionSources) == 0 {
			return false
		}
		for _, s := range c.SelectionSources {
			if !passed[goal{s.Source.Path, s.Suite, c.ID}] {
				return false
			}
		}
	}
	return true
}
