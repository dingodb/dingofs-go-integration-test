package runner

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/config"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/preparation"
	"dingofs-test/internal/report"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Options struct {
	FsyncExecution                                                 string // data.fsync_visibility only; empty selects operations.
	RunFile                                                        string
	AllowFilesystemControl                                         bool
	TaskID                                                         string
	LockWait                                                       time.Duration
	LockWaitSet                                                    bool
	LockNotify                                                     func(string)
	EnvironmentPath, CaseName                                      string
	Upgrade                                                        bool
	Mount, OutputDir, HelperPath, ConfigPath, GroupName, SuiteName string
	Seed                                                           uint64
	Timeout                                                        time.Duration
	Describe                                                       bool
	// OnRunDirectoryCreated is called before acquiring the environment lock, with the absolute output path.
	OnRunDirectoryCreated func(runID, outputDir string)
}

func ID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func defaults(o Options) (Options, error) {
	if err := cases.ValidateFsyncExecution(o.FsyncExecution); err != nil {
		return o, err
	}
	if o.FsyncExecution == "" {
		o.FsyncExecution = "operations"
	}
	if o.Timeout < 0 {
		return o, fmt.Errorf("timeout must be positive")
	}
	if o.Seed == 0 {
		o.Seed = 1
	}
	if o.OutputDir == "" {
		o.OutputDir = "output"
	}
	if o.RunFile != "" && (o.Mount != "" || o.ConfigPath != "" || o.GroupName != "" || o.SuiteName != "" || o.CaseName != "") {
		return o, fmt.Errorf("run file cannot be combined with mount/config/group/suite/case")
	}
	if o.RunFile == "" && (o.Mount == "") == (o.ConfigPath == "") {
		return o, fmt.Errorf("exactly one of Mount or ConfigPath is required")
	}
	var err error
	if o.Mount != "" {
		o.Mount, err = filepath.Abs(o.Mount)
		if err != nil {
			return o, err
		}
	}
	o.OutputDir, err = filepath.Abs(o.OutputDir)
	if err != nil {
		return o, err
	}
	if o.HelperPath == "" {
		o.HelperPath = "dingofs-test"
	}

	return o, nil
}
func effectiveTimeout(override, configured time.Duration) time.Duration {
	if override > 0 {
		return override
	}
	if configured > 0 {
		return configured
	}
	return 30 * time.Second
}

type Engine struct {
	CachePlanner  func(context.Context, cachegroup.SessionOptions) error
	CacheFactory  func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error)
	DriverFactory func(environment.GroupSpec) environment.Driver
	Kind          string
}

func Run(ctx context.Context, o Options) (report.Report, error) { return (Engine{}).Run(ctx, o) }
func selectionScope(o Options) (string, string) {
	if o.RunFile != "" {
		return "run-file", ""
	}
	if o.GroupName != "" {
		return "group", o.GroupName
	}
	if o.SuiteName != "" {
		return "suite", ""
	}
	if o.Mount != "" {
		return "mount", ""
	}
	return "", ""
}
func configuration(o Options) (environment.Config, error) {
	if o.RunFile != "" {
		cfg, err := config.LoadRunFile(o.RunFile, o.EnvironmentPath)
		if err == nil {
			err = authorizeFilesystemControl(&cfg, o.AllowFilesystemControl)
		}
		if err == nil && o.Upgrade && cfg.Preparation == nil {
			err = fmt.Errorf("--upgrade requires an environment preparation inventory and adapter")
		}
		return cfg, err
	}
	if o.ConfigPath != "" {
		if o.Mount != "" || o.CaseName != "" {
			return environment.Config{}, fmt.Errorf("--config cannot be combined with --mount or --case")
		}
		cfg, err := config.LoadSelectionEnvironmentFile(o.ConfigPath, o.GroupName, o.SuiteName, o.EnvironmentPath)
		if err == nil {
			err = authorizeFilesystemControl(&cfg, o.AllowFilesystemControl)
		}
		if err == nil && o.Upgrade && cfg.Preparation == nil {
			err = fmt.Errorf("--upgrade requires an environment preparation inventory and adapter")
		}
		return cfg, err
	}
	if o.GroupName != "" || o.SuiteName != "" || o.EnvironmentPath != "" || o.Upgrade || o.AllowFilesystemControl {
		return environment.Config{}, fmt.Errorf("group/suite/environment/upgrade/allow-filesystem-control requires --config")
	}
	id := o.CaseName
	if id == "" {
		id = "fs.smoke"
	}
	g := environment.GroupSpec{AllowNonDingoFS: true, ID: "attached", Mode: "attached", Clients: []environment.ClientSpec{{Role: "client1", Mount: o.Mount}}, Cases: []string{id}}
	c, ok := cases.Lookup(id)
	if !ok {
		return environment.Config{}, fmt.Errorf("unknown case %q", id)
	}
	if missing := applicability.Missing(c, g); len(missing) > 0 {
		return environment.Config{}, fmt.Errorf("case %s requires %s; use a configured group", id, strings.Join(missing, ", "))
	}
	return environment.Config{OutputDir: o.OutputDir, Seed: o.Seed, Groups: []environment.GroupSpec{g}, Required: map[string][]string{"attached": {id}}}, nil
}

func (engine Engine) Run(ctx context.Context, options Options) (r report.Report, runErr error) {
	r = report.Report{SchemaVersion: 3, RunID: ID(), Environment: map[string]string{}}
	fatal := func(err error) (report.Report, error) {
		r.Errors = append(r.Errors, err.Error())
		r.Cancelled = errors.Is(ctx.Err(), context.Canceled)
		if output := r.Environment["output"]; output != "" {
			err = errors.Join(err, report.WriteJUnit(output, r), report.WriteArtifacts(output, r))
		}
		return r, err
	}
	o, err := defaults(options)
	if err != nil {
		return fatal(err)
	}
	cfg, err := configuration(o)
	if err != nil {
		return fatal(err)
	}
	o.Timeout = effectiveTimeout(o.Timeout, cfg.Timeout)
	r.Seed = cfg.Seed
	r.SuiteName = cfg.SuiteName
	r.SelectionScope, r.SelectedGroup = selectionScope(o)
	if cfg.EnvironmentSource.Path != "" {
		r.EnvironmentSource = &report.ProfileSource{Path: cfg.EnvironmentSource.Path, SHA256: cfg.EnvironmentSource.SHA256}
	}
	if cfg.SuiteSource.Path != "" {
		r.SuiteSource = &report.ProfileSource{Path: cfg.SuiteSource.Path, SHA256: cfg.SuiteSource.SHA256}
	}
	r.Required = cfg.Required
	if len(cfg.GroupSources) > 0 {
		sources, _ := json.Marshal(cfg.GroupSources)
		r.Environment["group_sources"] = string(sources)
	}
	recordEffectiveProfiles(&r, cfg)
	for _, source := range cfg.ProfileSources {
		r.ProfileSources = append(r.ProfileSources, report.ProfileSource{Path: source.Path, SHA256: source.SHA256})
	}
	base, err := filepath.Abs(cfg.OutputDir)
	if err != nil {
		return fatal(err)
	}
	output := filepath.Join(base, r.RunID)
	// Publish the complete selection before any group is prepared.
	for _, g := range cfg.Groups {
		for _, id := range g.Cases {
			c := pendingCaseResult(id, g.ID, "not executed")
			c.EnvironmentMode = g.Mode
			testCase, _ := cases.Lookup(id)
			if missing := applicability.Missing(testCase, g); len(missing) > 0 {
				c.Status = report.Skip
				c.Errors = nil
				c.MissingCapabilities = missing
				c.SkipReason = "environment does not provide: " + strings.Join(missing, ", ")
			}
			r.Cases = append(r.Cases, c)
		}
	}
	for _, g := range cfg.Groups {
		for _, id := range missingRequired(cfg, g) {
			r.Cases = append(r.Cases, pendingCaseResult(id, g.ID, "required case not selected"))
		}
	}
	if err = os.MkdirAll(base, 0700); err == nil {
		err = os.Mkdir(output, 0700)
	}
	if err != nil {
		return fatal(err)
	}
	r.Environment["output"] = output
	if o.OnRunDirectoryCreated != nil {
		o.OnRunDirectoryCreated(r.RunID, output)
	}
	r.Environment["timeout"] = o.Timeout.String()
	r.Environment["filesystem_control_requested"] = fmt.Sprint(o.AllowFilesystemControl)
	r.Environment["kind"] = cfg.Groups[0].Mode
	if len(cfg.Groups[0].Clients) == 0 && len(cfg.Groups[0].CacheResources) > 0 {
		r.Environment["kind"] = "cache-only"
	}
	if engine.Kind != "" {
		r.Environment["kind"] = engine.Kind
	}
	if err = report.WriteArtifacts(output, r); err != nil {
		return fatal(err)
	}
	lease, err := acquireEnvironment(ctx, cfg, o, r.RunID, "run", output)
	if err != nil {
		return fatal(err)
	}
	r.EnvironmentLock = &lease.State
	safeRelease := true
	defer func() {
		panicked := recover()
		safeRelease = safeRelease && panicked == nil && !unsafeProbeError(runErr)
		closeErr := lease.Close(safeRelease, "task interrupted or resource state requires verification")
		r.EnvironmentLock = &lease.State
		if closeErr != nil {
			r.Errors = append(r.Errors, closeErr.Error())
			r.SuiteComplete = false
			runErr = errors.Join(runErr, closeErr)
		}
		if e := report.WriteArtifacts(output, r); e != nil {
			r.Errors = append(r.Errors, e.Error())
			r.SuiteComplete = false
			runErr = errors.Join(runErr, e)
		}
		if panicked != nil {
			panic(panicked)
		}
	}()
	if cfg.Preparation != nil {
		if o.Upgrade {
			safeRelease = false
		}
		evidence, e := preparation.Execute(ctx, *cfg.Preparation, o.Upgrade)
		r.Preparation = &evidence
		if e == nil {
			safeRelease = true
		}
		if e != nil {
			return fatal(fmt.Errorf("environment preparation: %w", e))
		}
		if err = report.WriteArtifacts(output, r); err != nil {
			return fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()

	for _, g := range cfg.Groups {
		if len(g.Clients) > 0 && applicability.GroupRunnable(g) {
			if err = executor.CheckLocal(ctx, o.HelperPath, base); err != nil {
				return fatal(err)
			}
			break
		}
	}

	manager := environment.NewManager()
	tasks := makeGroupTasks(cfg)
	if err = probeGroupClaims(ctx, tasks, o, output); err != nil {
		return fatal(err)
	}
	probed := make(map[string]map[string]executor.Identity)
	for _, task := range tasks {
		for _, c := range task.Candidates {
			probed[c.Spec.ID+"/"+c.Spec.SlotID] = c.Probed
		}
	}
	offsets := make(map[string]int)
	offset := 0
	for _, g := range cfg.Groups {
		offsets[g.ID] = offset
		offset += len(g.Cases)
	}
	safeRelease = false
	outcomes, peak := scheduleGroups(ctx, cfg.GroupJobs, tasks, func(groupCtx context.Context, g environment.GroupSpec) report.Report {
		start := offsets[g.ID]
		return engine.executeGroup(groupCtx, cfg, g, o, output, r.RunID, r.Cases[start:start+len(g.Cases)], manager, probed[g.ID+"/"+g.SlotID])
	})
	r.GroupJobs = cfg.GroupJobs
	if r.GroupJobs == 0 {
		r.GroupJobs = 1
	}
	r.PeakGroupJobs = peak
	for i, outcome := range outcomes {
		g := cfg.Groups[i]
		scheduling := outcome.Candidate.scheduling(outcome.WaitReasons)
		start := offsets[g.ID]
		if !outcome.Started {
			r.Groups = append(r.Groups, report.GroupResult{GroupID: g.ID, State: "Blocked", Errors: []string{outcome.BlockReason}, QueueDuration: outcome.QueueDuration, Scheduling: &scheduling})
			for j := start; j < start+len(g.Cases); j++ {
				if r.Cases[j].Status != report.Skip {
					r.Cases[j].Errors = []string{outcome.BlockReason}
				}
			}
			continue
		}
		partial := outcome.Report
		for j := range partial.Groups {
			partial.Groups[j].QueueDuration = outcome.QueueDuration
			partial.Groups[j].Scheduling = &scheduling
			partial.Groups[j].ExecutionStartOffset = outcome.ExecutionStartOffset
			partial.Groups[j].ExecutionEndOffset = outcome.ExecutionEndOffset
		}
		r.Groups = append(r.Groups, partial.Groups...)
		copy(r.Cases[start:start+len(g.Cases)], partial.Cases)
		r.Errors = append(r.Errors, partial.Errors...)
		r.CleanupErrors = append(r.CleanupErrors, partial.CleanupErrors...)
		r.CacheGroups = append(r.CacheGroups, partial.CacheGroups...)
		r.AttachedMounts = append(r.AttachedMounts, partial.AttachedMounts...)
		for k, v := range partial.Environment {
			r.Environment[k] = v
		}
		// Effective group evidence must describe the assigned candidate, not the first option.
		actual := outcome.Candidate.Spec
		groupBytes, _ := json.Marshal(actual)
		if effective, ok := partial.EffectiveGroups[g.ID]; ok {
			groupBytes = effective
		}
		r.EffectiveGroups[g.ID] = groupBytes
		r.EffectiveGroupsSHA256[g.ID] = fmt.Sprintf("%x", sha256.Sum256(groupBytes))
	}

	safeRelease = environmentReusable(r)
	r.Cancelled = errors.Is(ctx.Err(), context.Canceled)
	r.Diagnostics = r.SummarizeDiagnostics()
	r.SuiteComplete = (r.SelectionScope == "suite" || r.SelectionScope == "run-file") && r.CoverageComplete()
	if err = report.WriteJUnit(output, r); err != nil {
		r.Errors = append(r.Errors, err.Error())
		r.SuiteComplete = false
	}
	if err = report.WriteArtifacts(output, r); err != nil {
		return fatal(err)
	}
	return r, nil
}

func recordEffectiveProfiles(r *report.Report, cfg environment.Config) {
	r.EffectiveProfiles = make(map[string]json.RawMessage)
	r.EffectiveProfilesSHA256 = make(map[string]string)
	r.EffectiveGroups = make(map[string]json.RawMessage)
	r.EffectiveGroupsSHA256 = make(map[string]string)
	for _, group := range cfg.Groups {
		groupBytes, _ := json.Marshal(group)
		r.EffectiveGroups[group.ID] = groupBytes
		r.EffectiveGroupsSHA256[group.ID] = fmt.Sprintf("%x", sha256.Sum256(groupBytes))
		if group.Mode != "managed" {
			continue
		}
		b, _ := json.Marshal(group.Profiles)
		r.EffectiveProfiles[group.ID] = b
		r.EffectiveProfilesSHA256[group.ID] = fmt.Sprintf("%x", sha256.Sum256(b))
	}
}
func findCase(id string) (cases.Case, bool) {
	return cases.Lookup(id)
}

func pendingCaseResult(id, groupID, reason string) report.CaseResult {
	result := report.CaseResult{ID: id, GroupID: groupID, Status: report.Inconclusive, Errors: []string{reason}}
	if testCase, ok := findCase(id); ok {
		addCaseMetadata(&result, testCase)
	}
	return result
}
func runCase(ctx context.Context, helper string, endpoint executor.RemoteEndpoint, spec executor.StartSpec, testCase cases.Case, seed uint64) (report.CaseResult, []executor.Event, error) {
	l, _ := check.New(testCase.Spec)
	s, err := executor.StartOnEndpoint(ctx, helper, endpoint, spec)
	if err != nil {
		r := l.Finish()
		addCaseMetadata(&r, testCase)
		r.ID = testCase.ID
		r.InstanceID = spec.InstanceID
		r.SessionID = spec.SessionID
		r.Status = report.Error
		r.Errors = append(r.Errors, err.Error())
		var residual *executor.ResidualError
		if errors.As(err, &residual) {
			return r, nil, residual
		}
		return r, nil, nil
	}
	var pathEvidence cachepath.Evidence
	var baselineEvidence cachepath.Evidence
	var localEvidence, baselineLocalEvidence cachepath.LocalEvidence
	var localWriteEvidence cachepath.LocalWriteEvidence
	var objectWriteEvidence, objectReadEvidence cachepath.ObjectEvidence
	var clearEvidence cachepath.CacheClearEvidence
	err = testCase.Run(ctx, attachControlContext(ctx, &cases.CaseContext{Client: s, Cache: s, Checks: l, Seed: seed, CacheEvidence: &pathEvidence, BaselineCacheEvidence: &baselineEvidence, LocalEvidence: &localEvidence, BaselineLocalEvidence: &baselineLocalEvidence, LocalWriteEvidence: &localWriteEvidence, ObjectWriteEvidence: &objectWriteEvidence, ObjectReadEvidence: &objectReadEvidence, ClearLocalCache: s.ClearLocalCache, ClearEvidence: &clearEvidence}))
	if err != nil {
		s.Retain()
	}
	clean, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	cleanupErr := s.Close(clean)
	cancel()
	r := l.Finish()
	addCaseMetadata(&r, testCase)
	r.ID = testCase.ID
	r.InstanceID = spec.InstanceID
	r.SessionID = spec.SessionID
	if (testCase.ID == "cache.remote_read" || testCase.ID == "cache.remote_read_fill_false" || testCase.ID == "cache.no_cache_read" || testCase.ID == "cache.remote_writeback_read" || testCase.ID == "cache.local_stage_remote_fill_false_cto_read" || testCase.ID == "cache.local_stage_remote_fill_true_cto_read" || testCase.ID == "cache.local_stage_remote_fill_false_writeback_read" || testCase.ID == "cache.local_stage_remote_fill_true_writeback_read") && pathEvidence.Status != "" {
		r.CachePath = &pathEvidence
	}
	if (testCase.ID == "cache.remote_read_fill_false" || testCase.ID == "cache.remote_writeback_read" || testCase.ID == "cache.local_stage_remote_fill_false_cto_read" || testCase.ID == "cache.local_stage_remote_fill_true_cto_read") && baselineEvidence.Status != "" {
		r.CachePathBaseline = &baselineEvidence
	}
	if testCase.ID == "cache.local_disk_read" || testCase.ID == "cache.local_disk_writeback_read" {
		if localEvidence.Status != "" {
			r.LocalCachePath = &localEvidence
		}
		if baselineLocalEvidence.Status != "" {
			r.LocalCachePathBaseline = &baselineLocalEvidence
		}
	}
	if testCase.ID == "cache.local_disk_writeback_read" && localWriteEvidence.Status != "" {
		r.LocalWritePath = &localWriteEvidence
	}
	if (testCase.ID == "cache.no_cache_read" || testCase.ID == "cache.remote_writeback_read" || testCase.ID == "cache.local_stage_remote_fill_false_cto_read" || testCase.ID == "cache.local_stage_remote_fill_true_cto_read") && localWriteEvidence.Status != "" {
		r.WritePlacementPath = &localWriteEvidence
	}
	if testCase.ID == "cache.no_cache_read" || testCase.ID == "cache.remote_writeback_read" {
		if objectWriteEvidence.Status != "" {
			r.ObjectWritePath = &objectWriteEvidence
		}
		if objectReadEvidence.Status != "" {
			r.ObjectReadPath = &objectReadEvidence
		}
	}
	if testCase.ID == "cache.local_stage_remote_fill_false_writeback_read" || testCase.ID == "cache.local_stage_remote_fill_true_writeback_read" {
		if baselineLocalEvidence.Status != "" {
			r.LocalCachePathBaseline = &baselineLocalEvidence
		}
		if testCase.ID == "cache.local_stage_remote_fill_true_writeback_read" && localEvidence.Status != "" {
			r.LocalCachePath = &localEvidence
		}
		if localWriteEvidence.Status != "" {
			r.LocalWritePath = &localWriteEvidence
		}
		if pathEvidence.Status != "" {
			r.CachePath = &pathEvidence
		}
		if clearEvidence.Port != 0 {
			r.CacheClear = &clearEvidence
		}
	}
	r = applyCaseError(r, err)
	return r, s.Events(), cleanupErr
}

func addCaseMetadata(result *report.CaseResult, testCase cases.Case) {
	if boundary := cases.CrashDiagnosticBoundary(testCase.ID); boundary != "" && result.Diagnostic == nil {
		result.Diagnostic = &report.CrashDiagnostic{Boundary: boundary}
	}
	result.CaseName = testCase.Definition.Name
	result.CaseDefinitionVersion = testCase.Definition.Version
	result.CaseDefinitionSHA256 = testCase.DefinitionDigest
	result.CaseContractSHA256 = testCase.ContractDigest
	d := testCase.Definition
	snapshot := &report.DefinitionSnapshot{Description: d.Description, CacheLayers: append([]string(nil), d.CacheLayers...), Parameters: make(map[string]string)}
	clients := testCase.Execution.Clients
	snapshot.Execution = &report.ExecutionSnapshot{Clients: report.ClientRequirementsSnapshot{Mode: string(clients.Mode), MinReaders: clients.MinReaders, IndependentMounts: clients.IndependentMounts, SameFilesystem: clients.SameFilesystem}, Capabilities: append([]string(nil), testCase.Execution.Capabilities...), ConsistencyContracts: append([]string(nil), testCase.Execution.ConsistencyContracts...), CacheMembers: append([]string(nil), testCase.Execution.CacheMembers...)}
	for key, value := range d.Parameters {
		snapshot.Parameters[key] = value
	}
	for _, step := range d.Steps {
		snapshot.Steps = append(snapshot.Steps, report.StepSnapshot{
			ID:           step.ID,
			Description:  step.Description,
			Checks:       append([]string(nil), step.Checks...),
			Expectations: maps.Clone(step.Expectations),
		})
	}
	result.DefinitionSnapshot = snapshot
}

func applyCaseError(r report.CaseResult, err error) report.CaseResult {
	if err == nil {
		return r
	}
	r.Errors = append(r.Errors, err.Error())
	if r.Status == report.Fail {
		return r
	}
	var target *cases.TargetError
	var consistency *cases.ConsistencyError
	if errors.As(err, &target) || errors.As(err, &consistency) {
		r.Status = report.Fail
		return r
	}
	var incomplete *cases.InconclusiveError
	if errors.As(err, &incomplete) {
		r.Status = report.Inconclusive
		return r
	}
	r.Status = report.Error
	return r
}
