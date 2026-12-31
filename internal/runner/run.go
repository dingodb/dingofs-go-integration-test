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
	"dingofs-test/internal/evidence"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/preparation"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"dingofs-test/internal/testscope"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Options struct {
	// Only implicit development scopes may skip a missing prerequisite.
	AllowConditionSkip bool `json:"-"`
	RequireDirectCTO   bool `json:"require_direct_cto,omitempty"`

	Draft           *cases.Draft        `json:"-"`
	DraftProfile    string              `json:"-"`
	ServerInventory string              `json:"-"`
	Development     *config.Development `json:"-"`
	DevTarget       *config.DevTarget   `json:"-"`
	// WorkerSnapshot is only for offline preflight on the controller.
	WorkerGuardDir string `json:"-"`
	WorkerSnapshot []byte `json:"-"`
	AutoRecover    bool
	// ResumeTasks narrows an already validated managed selection for the regression coordinator.
	ResumeTasks                                                    []TaskRef
	ExpectedDigest                                                 string
	BeforeAcquire                                                  func(runID, output string) error
	RunName, RunType, HistoryRoot                                  string
	KeepReport                                                     bool
	ExecutionID                                                    string
	AttemptKind                                                    string
	Batch, Batches                                                 int
	SequenceSource                                                 report.ProfileSource
	CommandArgs                                                    []string
	ReportContext                                                  *report.Context
	RequireSuite                                                   bool
	BusinessCases                                                  []string
	SequenceProfile                                                string   // Profile declared by the sequence, within its strict scope.
	SequenceCases                                                  []string // Declared by the Run, included in its strict coverage scope.
	Tag, EnvironmentProfile                                        string
	ClientProfiles                                                 map[string]string
	FailedFrom                                                     string
	OnStep                                                         func(steptrace.Record)
	CTOMode                                                        string
	CTOExpiryControl                                               bool
	FsyncExecution                                                 string // data.fsync_visibility only; empty selects operations.
	RunFile                                                        string
	MatrixRun                                                      *config.MatrixRun `json:"-"`
	AllowProcessFault, AllowDiskFixture, StrictCoverage            bool
	AllowFilesystemControl                                         bool
	TaskID                                                         string
	LockWait                                                       time.Duration
	LockWaitSet                                                    bool
	ClientNotify                                                   func(string)
	LockNotify                                                     func(string)
	EnvironmentPath, CaseName                                      string
	Upgrade                                                        bool
	Mount, OutputDir, HelperPath, ConfigPath, GroupName, SuiteName string
	Seed                                                           uint64
	Timeout                                                        time.Duration
	Describe, DryRun                                               bool
	// OnRunDirectoryCreated is called before acquiring the environment lock, with the absolute output path.
	OnRunDirectoryCreated func(runID, outputDir string)
	OnSelection           func([]report.CaseResult)
	OnRunNamed            func(name, executionID string)
}

func ID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func defaults(o Options) (Options, error) {
	if o.RunName != "" && !report.ValidLabel(o.RunName) {
		return o, fmt.Errorf("invalid --run-name: use 1-64 letters, digits, dots, underscores or hyphens, starting with a letter or digit (up to 96 bytes)")
	}
	if o.RunType != "" && !report.ValidRunType(o.RunType) {
		return o, fmt.Errorf("invalid --run-type %q (dev, smoke, integration or fault); use --keep-report for indefinite retention", o.RunType)
	}
	for role, preset := range o.ClientProfiles {
		if strings.TrimSpace(role) == "" || strings.TrimSpace(preset) == "" {
			return o, fmt.Errorf("--client-profile requires a nonempty role and preset")
		}
	}
	if o.hasSuiteFilters() && (o.SuiteName == "" || o.ConfigPath == "" || o.RunFile != "" || o.Mount != "") {
		return o, fmt.Errorf("--tag, --environment-profile and --client-profile require one --config and --suite")
	}
	if o.RequireSuite && o.ConfigPath != "" && (o.SuiteName == "" || o.GroupName != "") {
		return o, fmt.Errorf("configuration requires a named suite")
	}
	if o.StrictCoverage && (o.Mount != "" || o.GroupName != "" || o.FailedFrom != "" || o.CaseName != "" || o.hasSuiteFilters()) {
		return o, fmt.Errorf("--strict-coverage requires a complete suite or run file")
	}
	if o.CTOMode == "" {
		o.CTOMode = ctoStrict
	}
	if o.CTOMode != ctoStrict && o.CTOMode != ctoAuto {
		return o, fmt.Errorf("--cto-mode must be auto or strict_cto")
	}
	if o.RequireDirectCTO && o.CTOMode != ctoStrict {
		return o, fmt.Errorf("--cto-require-direct requires strict_cto")
	}
	if o.CTOMode == ctoAuto && o.CTOExpiryControl {
		return o, fmt.Errorf("--cto-expiry-control requires --cto-mode strict_cto")
	}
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
		o.OutputDir = config.DefaultOutputDir
	}
	if o.RunFile != "" && (o.Mount != "" || o.ConfigPath != "" || o.GroupName != "" || o.SuiteName != "" || o.CaseName != "") {
		return o, fmt.Errorf("run file cannot be combined with mount/config/group/suite/case")
	}
	if o.Draft != nil && (o.RunFile != "" || o.Mount != "" || o.ConfigPath != "" || o.CaseName != "" || o.FailedFrom != "" || o.Upgrade || o.AllowProcessFault || o.AllowDiskFixture || o.AllowFilesystemControl) {
		return o, fmt.Errorf("draft requires an independent managed selection")
	}
	if o.Draft == nil && o.RunFile == "" && (o.Mount == "") == (o.ConfigPath == "") {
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
func resolvedSelectionScope(o Options, cfg environment.Config) (string, string) {
	if cfg.Schedule == "ordinary" || cfg.Schedule == "dedicated" {
		return "run-file-filter", ""
	}
	return selectionScope(o)
}

func selectionScope(o Options) (string, string) {
	if o.Draft != nil {
		return "draft", ""
	}
	if o.ResumeTasks != nil {
		return "regression-tasks", ""
	}
	if o.FailedFrom != "" {
		return "failed-tasks", ""
	}
	if o.RunFile != "" {
		return "run-file", ""
	}
	if o.GroupName != "" {
		return "group", o.GroupName
	}
	// The developer shortcut also accepts a plain POSIX directory. It never
	// establishes full Suite coverage, even with the smoke selection.
	if o.Mount != "" {
		return "mount", ""
	}
	if o.SuiteName != "" {
		if o.hasSuiteFilters() {
			return "suite-filter", ""
		}
		if o.CaseName != "" {
			return "suite-case", ""
		}
		return "suite", ""
	}
	return "", ""
}
func configuration(o Options) (environment.Config, error) {
	cfg, err := loadSelection(o)
	if err != nil {
		return cfg, err
	}
	if o.ServerInventory != "" {
		if o.EnvironmentPath == "" || o.DevTarget != nil || o.Development != nil ||
			o.WorkerSnapshot != nil || o.AutoRecover || o.FailedFrom != "" || o.Batches > 0 ||
			cfg.Preparation != nil || cfg.Deployment == nil || len(cfg.Groups) == 0 {
			return cfg, fmt.Errorf("--server-inventory requires one explicit v4 integration environment with deployment and a single execution lease")
		}
		d := cfg.Deployment
		volume := cfg.Groups[0].Filesystem
		for _, g := range planCandidates(cfg) {
			if g.Mode != "managed" || g.Filesystem != volume || g.FilesystemLifecycle == nil || g.FilesystemLifecycle.Mode != "existing" || len(g.MDS) == 0 {
				return cfg, fmt.Errorf("server preparation requires managed clients on one existing filesystem")
			}
			for _, addr := range g.MDS {
				if !slices.Contains(d.Endpoints, addr) {
					return cfg, fmt.Errorf("integration MDS %s outside deployment", addr)
				}
			}
		}
		for _, pool := range cfg.CachePools {
			if pool.ClusterID != d.ClusterID {
				return cfg, fmt.Errorf("cache pool cluster differs from deployment")
			}
		}
		binding := preparation.ServerBinding{
			Deployment: *d, Environment: cfg.EnvironmentLock.ID, Filesystem: volume,
		}
		cfg.Preparation, err = preparation.ServerSpec(o.ServerInventory, binding, o.Upgrade)
		if err != nil {
			return cfg, err
		}
	}
	if o.Upgrade && cfg.Preparation == nil {
		return cfg, fmt.Errorf("--upgrade requires an environment preparation inventory and adapter")
	}
	return cfg, nil
}

func loadSelection(o Options) (environment.Config, error) {
	if o.RunFile != "" {
		var cfg environment.Config
		var err error
		if o.MatrixRun != nil {
			cfg, err = o.MatrixRun.Load(o.RunFile, o.EnvironmentPath)
		} else {
			cfg, err = config.LoadRunFile(o.RunFile, o.EnvironmentPath)
		}
		if err == nil {
			err = authorizeFilesystemControl(&cfg, o.AllowFilesystemControl, o.DryRun)
		}
		return cfg, err
	}
	if o.ConfigPath != "" || o.Draft != nil {
		if o.Mount != "" || (o.CaseName != "" && o.SuiteName == "") {
			return environment.Config{}, fmt.Errorf("--config requires a suite to filter by case and cannot be combined with --mount")
		}
		if o.SequenceProfile != "" {
			o.EnvironmentProfile = o.SequenceProfile
		}
		if len(o.SequenceCases) > 0 {
			o.BusinessCases = o.SequenceCases
		}
		var match config.BatchFilter
		if o.SuiteName != "" && (o.CaseName != "" || o.hasSuiteFilters()) {
			match = o.matchesBatch
		}
		if o.WorkerSnapshot != nil && !o.DryRun {
			return environment.Config{}, fmt.Errorf("worker snapshot requires offline planning")
		}
		var cfg environment.Config
		var err error
		if o.Draft != nil {
			cfg, err = config.LoadDraft(o.Draft, o.DraftProfile, o.EnvironmentPath)
		} else if o.Development != nil {
			cfg, err = o.Development.Load(o.ConfigPath, o.SuiteName, o.EnvironmentPath, match)
		} else if o.DevTarget != nil {
			cfg, err = o.DevTarget.Load(o.ConfigPath, o.SuiteName, o.EnvironmentPath, match)
		} else {
			cfg, err = config.LoadScopedEnvironment(o.ConfigPath, o.GroupName, o.SuiteName, o.EnvironmentPath, match, o.WorkerSnapshot)
		}
		if err == nil && o.RequireSuite && cfg.ConfigVersion != 4 {
			return cfg, fmt.Errorf("suite file requires version 4 with environment profiles and suites")
		}
		if err == nil && (o.CaseName != "" || o.hasSuiteFilters()) {
			err = filterSuiteTasks(&cfg, o)
		}

		if err == nil {
			err = authorizeFilesystemControl(&cfg, o.AllowFilesystemControl, o.DryRun)
		}
		return cfg, err
	}
	if o.GroupName != "" || o.EnvironmentPath != "" || o.Upgrade || o.AllowFilesystemControl || o.AllowProcessFault || o.AllowDiskFixture {
		return environment.Config{}, fmt.Errorf("group/environment/upgrade/control options require a configuration")
	}
	ids := []string{"fs.smoke"}
	switch {
	case o.SuiteName == "smoke" && o.CaseName == "":
		ids = append(ids, "data.overwrite")
	case o.SuiteName != "":
		return environment.Config{}, fmt.Errorf("--mount accepts --case ID or --suite smoke")
	case o.CaseName != "":
		ids[0] = o.CaseName
	}
	g := environment.GroupSpec{AllowNonDingoFS: true, ID: "attached", Mode: "attached", Clients: []environment.ClientSpec{{Role: "client1", Mount: o.Mount}}, Cases: ids}
	for _, id := range ids {
		c, ok := cases.Lookup(id)
		if !ok {
			return environment.Config{}, fmt.Errorf("unknown case %q", id)
		}
		if missing := applicability.Missing(c, g); len(missing) > 0 {
			return environment.Config{}, fmt.Errorf("case %s requires %s; use a configured group", id, strings.Join(missing, ", "))
		}
	}
	return environment.Config{SuiteName: o.SuiteName, OutputDir: o.OutputDir, Seed: o.Seed, Groups: []environment.GroupSpec{g}, Required: map[string][]string{"attached": ids}}, nil
}

func setCaseSources(c *report.CaseResult, cfg environment.Config, g environment.GroupSpec) {
	c.BusinessDomain, c.BusinessModule = testscope.Ownership(c.ID)
	c.ScenarioID = scenarioID(cfg, g, c.ID)
	c.Observation = cases.CrashDiagnosticBoundary(c.ID) != ""
	c.SelectionSources = cfg.CaseSources(c.GroupID, c.ID)
	if len(c.SelectionSources) > 0 {
		c.Suite, c.EnvironmentProfile = c.SelectionSources[0].Suite, c.SelectionSources[0].EnvironmentProfile
	}
}

func (engine Engine) Run(ctx context.Context, options Options) (r report.Report, runErr error) {
	ctx = withStepHook(ctx, options.OnStep)
	r = report.Report{MountPair: options.DevTarget.MountPair(), Context: options.ReportContext, StartedAt: time.Now().UTC(), StrictCoverage: options.StrictCoverage, SchemaVersion: 3, RunID: ID(), Environment: map[string]string{}}
	if options.Draft != nil {
		r.Environment["draft_case"] = options.Draft.ID()
	}
	if t := options.DevTarget; t != nil && t.Service != nil {
		r.Environment["execution_environment"] = t.ID
		r.Environment["mds_environment"] = t.Service.ID
		r.Environment["mds"] = t.MDS
		r.Environment["filesystem_mode"] = "create"
	}
	var previous *report.Report
	var progress *runProgress
	o := options
	// Registered before the lease defer so final artifacts include lock release
	// failures. A panic must leave the initial snapshot visibly unfinished.
	defer func() {
		if p := recover(); p != nil {
			panic(p)
		}
		r.FinishedAt = time.Now().UTC()
		r.AttachPrevious(previous)
		r.Efficiency = r.ObservedEfficiency()
		r.SuiteComplete = (r.SelectionScope == "suite" || r.SelectionScope == "run-file") && r.CoverageComplete()
		if output := r.Environment["output"]; output != "" {
			r.ReplayPlan = replayPlan(o, r)
			if err := writeRunFinal(output, &r, progress); err != nil {
				runErr = errors.Join(runErr, err)
			}
		}
	}()
	selectedCount := 0
	beforeScheduling := true
	fatal := func(err error) (report.Report, error) {
		if beforeScheduling {
			for i := 0; i < selectedCount; i++ {
				c := &r.Cases[i]
				if c.Status == report.Inconclusive && c.InstanceID == "" {
					c.Status = unstartedStatus(err)
					c.Errors = []string{err.Error()}
				}
			}
			finishPendingSteps(ctx, options.Draft, r.RunID, r.Cases[:selectedCount], err.Error())
		}
		r.Errors = append(r.Errors, err.Error())
		r.Cancelled = errors.Is(ctx.Err(), context.Canceled)
		return r, err
	}
	if options.DryRun {
		return fatal(fmt.Errorf("--dry-run requires plan"))
	}
	o, err := defaults(options)
	if err != nil {
		return fatal(err)
	}
	cfg, err := configuration(o)
	if err == nil {
		err = resolveSelection(&cfg, o)
	}
	if err != nil {
		return fatal(err)
	}
	if !o.AllowDiskFixture && usesDiskFixture(cfg) {
		return fatal(fmt.Errorf("dedicated disk fixtures require --allow-disk-fixture on this run"))
	}
	if err := checkFixtureLocation(cfg); err != nil {
		return fatal(err)
	}
	if !o.AllowProcessFault {
		if ids := processFaultCases(cfg); len(ids) > 0 {
			return fatal(fmt.Errorf("process fault cases %s require --allow-process-fault on this run", strings.Join(ids, ", ")))
		}
	}
	o.Timeout = effectiveTimeout(o.Timeout, cfg.Timeout)
	r.RunnerSHA256, err = runnerBinaryDigest()
	if err != nil {
		return fatal(err)
	}
	r.SelectionDigest, r.ParentRun = cfg.SelectionDigest, cfg.ParentRun
	previous = cfg.PriorReport
	r.RunInfo = executionInfo(o, cfg, r.RunID)
	r.ProfileExclusions = cfg.ProfileExclusions
	r.Seed = cfg.Seed
	r.SuiteName = cfg.SuiteName
	r.SelectionScope, r.SelectedGroup = resolvedSelectionScope(o, cfg)
	r.SuiteFilters = o.selectedSuiteFilters()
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
			c := pendingFor(g.Draft, id, g.ID, "not executed")
			setCaseSources(&c, cfg, g)
			c.EnvironmentMode = g.Mode
			testCase, _ := g.LookupCase(id)
			if missing := applicability.Missing(testCase, g); len(missing) > 0 {
				c.Status = report.Skip
				c.Errors = nil
				c.MissingCapabilities = missing
				c.SkipReason = "environment does not provide: " + strings.Join(missing, ", ")
			}
			r.Cases = append(r.Cases, c)
		}
	}
	selectedCount = len(r.Cases)
	if o.OnSelection != nil {
		o.OnSelection(r.Cases)
	}
	for _, g := range cfg.Groups {
		for _, id := range missingRequired(cfg, g) {
			c := pendingFor(g.Draft, id, g.ID, "required case not selected")
			setCaseSources(&c, cfg, g)
			r.Cases = append(r.Cases, c)
		}
	}
	if err = os.MkdirAll(base, 0700); err == nil {
		err = os.Mkdir(output, 0700)
	}
	if err != nil {
		return fatal(err)
	}
	r.Environment["output"] = output
	if err = r.NameRun(base); err != nil {
		return fatal(err)
	}
	if o.BeforeAcquire != nil {
		if err = o.BeforeAcquire(r.RunID, output); err != nil {
			return fatal(err)
		}
	}
	if o.OnRunDirectoryCreated != nil {
		o.OnRunDirectoryCreated(r.RunID, output)
	}
	r.Environment["timeout"] = o.Timeout.String()
	r.Environment["disk_fixture_authorized"] = fmt.Sprint(o.AllowDiskFixture)
	r.Environment["process_fault_authorized"] = fmt.Sprint(o.AllowProcessFault)
	r.Environment["filesystem_control_requested"] = fmt.Sprint(o.AllowFilesystemControl)
	r.Environment["kind"] = cfg.Groups[0].Mode
	if len(cfg.Groups[0].Clients) == 0 && len(cfg.Groups[0].CacheResources) > 0 {
		r.Environment["kind"] = "cache-only"
	}
	if engine.Kind != "" {
		r.Environment["kind"] = engine.Kind
	}
	if err = r.WriteManifest(output); err != nil {
		return fatal(err)
	}
	if err = archiveInputs(output, o, cfg, &r); err != nil {
		return fatal(fmt.Errorf("save execution inputs: %w", err))
	}
	if err = report.WriteJSON(output, r); err != nil {
		return fatal(err)
	}
	if o.OnRunNamed != nil {
		o.OnRunNamed(r.RunName, r.ExecutionID)
	}
	if gaps := missingSuiteCoverage(cfg, o.StrictCoverage); len(gaps) > 0 {
		return fatal(errors.New(strings.Join(gaps, "\n")))
	}
	// Offsets refer to the full selection, including static skips.
	offsets := make(map[string]int, len(cfg.Groups))
	offset := 0
	for _, g := range cfg.Groups {
		offsets[g.ID] = offset
		offset += len(g.Cases)
	}
	active, skipped := runnableGroups(cfg.Groups)
	for _, g := range skipped {
		r.Groups = append(r.Groups, report.GroupResult{GroupID: g.ID, SlotID: g.SlotID, State: "Skipped"})
	}
	cfg.Groups = active
	if len(active) == 0 {
		finishPendingSteps(ctx, options.Draft, r.RunID, r.Cases[:selectedCount], "")
		return r, nil
	}
	tracker, err := engine.newTracker(o, cfg, r.RunID, r.RunnerSHA256)
	if err != nil {
		return fatal(err)
	}
	lease, err := acquireEnvironment(ctx, cfg, o, r.RunID, "run", output, tracker)
	if err != nil {
		return fatal(err)
	}
	ctx, stopGuard := lease.Guard(ctx)
	defer stopGuard()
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
		// A rejected read-only precheck has not started an upgrade. Once the
		// adapter receives upgrade, an error must leave the site pending recovery.
		if e == nil || (cfg.Preparation.Server != nil && len(evidence.Steps) == 1 && evidence.Steps[0].Action == "inspect") {
			safeRelease = true
		}
		if e != nil {
			return fatal(fmt.Errorf("environment preparation: %w", e))
		}
	}
	// Capture the prepared environment once per run, before starting the
	// workload timeout. Rendering and planning never contact the cluster.
	var endpoints []string
	for _, g := range cfg.Groups {
		endpoints = append(endpoints, g.MDS...)
	}
	r.MDSVersions = probeMDSVersions(ctx, endpoints)
	if r.Preparation != nil || len(r.MDSVersions) != 0 {
		if err = report.WriteJSON(output, r); err != nil {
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
	manager.ClientNotify = o.ClientNotify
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
	progress, err = newProgress(output, r, cancel)
	if err != nil {
		return fatal(fmt.Errorf("initialize run progress: %w", err))
	}
	ctx = context.WithValue(ctx, progressKey{}, progress)
	if o.DevTarget != nil && slices.ContainsFunc(r.Cases, func(c report.CaseResult) bool { return c.ID == "cache.local_disk_read" }) {
		ctx = cases.WithLocalFillBackoff(ctx)
		r.Environment["devtest.local_fill_poll_intervals_ms"] = "50,100,200,400,800"
	}
	if tracker != nil {
		tracker.lease, tracker.cancel = lease.Lease, cancel
		if err = lease.SetInventory(tracker.inventory); err != nil {
			return fatal(err)
		}
		ctx = context.WithValue(ctx, recoveryKey{}, tracker)
	}
	safeRelease = false
	beforeScheduling = false
	var dedicated *dedicatedLease
	if cfg.Schedule == "dedicated" {
		dedicated = &dedicatedLease{safe: true}
		ctx = context.WithValue(ctx, dedicatedLeaseKey{}, dedicated)
	}
	if cfg.Schedule != "" {
		r.Environment["schedule"] = cfg.Schedule
	}
	outcomes, peak := scheduleGroups(ctx, cfg.GroupJobs, tasks, func(groupCtx context.Context, g environment.GroupSpec) report.Report {
		g.RunStarted = r.StartedAt
		start := offsets[g.ID]
		partial := engine.executeGroup(groupCtx, cfg, g, o, output, r.RunID, r.Cases[start:start+len(g.Cases)], manager, probed[g.ID+"/"+g.SlotID])
		tracker.finish(g, partial)
		return partial
	})
	dedicated.finish(o, outcomes)
	if tracker != nil && tracker.err != nil {
		r.Errors = append(r.Errors, tracker.err.Error())
	}
	if progress.err != nil {
		r.Errors = append(r.Errors, progress.err.Error())
	}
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
					r.Cases[j].Status = unstartedStatus(ctx.Err())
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
		for j := range partial.Cases {
			setCaseSources(&partial.Cases[j], cfg, outcome.Candidate.Spec)
		}
		copy(r.Cases[start:start+len(g.Cases)], partial.Cases)
		r.Errors = append(r.Errors, partial.Errors...)
		r.CleanupErrors = append(r.CleanupErrors, partial.CleanupErrors...)
		r.CacheGroups = append(r.CacheGroups, partial.CacheGroups...)
		r.AttachedMounts = append(r.AttachedMounts, partial.AttachedMounts...)
		r.ClientConfigs = append(r.ClientConfigs, partial.ClientConfigs...)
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

	finishPendingSteps(ctx, options.Draft, r.RunID, r.Cases[:selectedCount], "")
	for i := range r.Cases {
		c := &r.Cases[i]
		if err := evidence.VerifyExecution(r, *c, options.Draft); err != nil {
			c.Errors = append(c.Errors, fmt.Sprintf("invalid execution evidence for %s: %v", c.Status, err))
			var incomplete *cases.InconclusiveError
			if errors.As(err, &incomplete) {
				c.Status = report.Inconclusive
			} else {
				c.Status = report.Error
			}
		}
	}
	if err := evidence.Resources(r); err != nil && len(r.CleanupErrors) == 0 && !slices.ContainsFunc(r.Groups, func(g report.GroupResult) bool { return g.State == "Quarantined" }) {
		// An inconsistent inventory is not itself a failed cleanup operation.
		r.Errors = append(r.Errors, "resource reconciliation: "+err.Error())
	}
	safeRelease = environmentReusable(r)
	r.Cancelled = errors.Is(ctx.Err(), context.Canceled)
	if safeRelease && cfg.Retention != nil && o.DevTarget == nil && o.Development == nil && engine.DriverFactory == nil && engine.CacheFactory == nil {
		retainRun(ctx, &r, outcomes, *cfg.Retention, o.ClientNotify)
	}
	r.Diagnostics = r.SummarizeDiagnostics()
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
func pendingFor(draft *cases.Draft, id, groupID, reason string) report.CaseResult {
	result := report.CaseResult{ID: id, GroupID: groupID, Status: report.Inconclusive, Errors: []string{reason}}
	if testCase, ok := draft.Lookup(id); ok {
		addCaseMetadata(&result, testCase)
	}
	return result
}
func runCase(ctx context.Context, helper string, endpoint executor.RemoteEndpoint, spec executor.StartSpec, testCase cases.Case, seed uint64) (result report.CaseResult, events []executor.Event, cleanup error) {
	l, _ := check.New(testCase.Spec)
	ctx, journal, err := newStepJournal(ctx, spec, testCase, l)
	dispatched := false
	defer func() { journal.finish(ctx, &result, dispatched) }()
	var s *executor.Supervisor
	if err == nil {
		s, err = executor.StartOnEndpoint(ctx, helper, endpoint, spec)
	}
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
	var phases []cachepath.JointPhaseEvidence
	var localEvidence, baselineLocalEvidence cachepath.LocalEvidence
	var localWriteEvidence cachepath.LocalWriteEvidence
	var objectWriteEvidence, objectReadEvidence cachepath.ObjectEvidence
	var clearEvidence cachepath.CacheClearEvidence
	dispatched = true
	err = testCase.Run(ctx, attachControlContext(ctx, &cases.CaseContext{Client: s, Cache: s, Checks: l, Seed: seed, CacheEvidence: &pathEvidence, BaselineCacheEvidence: &baselineEvidence, LocalEvidence: &localEvidence, BaselineLocalEvidence: &baselineLocalEvidence, LocalWriteEvidence: &localWriteEvidence, ObjectWriteEvidence: &objectWriteEvidence, ObjectReadEvidence: &objectReadEvidence, JointPhases: &phases, ClearLocalCache: s.ClearLocalCache, ClearEvidence: &clearEvidence}))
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
	r.JointPhases = phases
	// Handlers populate only the observations they made, including partial
	// evidence on a failed read. Preserve those independently of the case ID.
	if clearEvidence.Port != 0 {
		r.CacheClear = &clearEvidence
	}
	if pathEvidence.Status != "" {
		r.CachePath = &pathEvidence
	}
	if baselineEvidence.Status != "" {
		r.CachePathBaseline = &baselineEvidence
	}
	if localEvidence.Status != "" {
		r.LocalCachePath = &localEvidence
	}
	if baselineLocalEvidence.Status != "" {
		r.LocalCachePathBaseline = &baselineLocalEvidence
	}
	if objectWriteEvidence.Status != "" {
		r.ObjectWritePath = &objectWriteEvidence
	}
	if objectReadEvidence.Status != "" {
		r.ObjectReadPath = &objectReadEvidence
	}
	if localWriteEvidence.Status != "" {
		switch testCase.Execution.CacheReadProfile {
		case "local-read-writeback", "local-stage-remote-no-fill-writeback", "local-stage-remote-fill-writeback":
			r.LocalWritePath = &localWriteEvidence
		default:
			r.WritePlacementPath = &localWriteEvidence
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
	if clients.Mode == cases.SameMountCTO {
		result.CaseName = "同客户端 · " + strings.ReplaceAll(result.CaseName, "跨客户端", "")
		snapshot.Description = "client1 和 client2 为同一挂载上的写、读进程。" + snapshot.Description
	}
	snapshot.Execution = &report.ExecutionSnapshot{
		AttachedMetricsRole: testCase.Execution.AttachedMetricsRole,
		Clients: report.ClientRequirementsSnapshot{
			Mode: string(clients.Mode), MinReaders: clients.MinReaders,
			IndependentMounts: clients.IndependentMounts, SameFilesystem: clients.SameFilesystem,
			SameNamespaceRoot: clients.SameNamespaceRoot,
		},
		Capabilities:         append([]string(nil), testCase.Execution.Capabilities...),
		ConsistencyContracts: append([]string(nil), testCase.Execution.ConsistencyContracts...),
		CacheMembers:         append([]string(nil), testCase.Execution.CacheMembers...),
	}
	for key, value := range d.Parameters {
		snapshot.Parameters[key] = value
	}
	for _, step := range d.Steps {
		snapshot.Steps = append(snapshot.Steps, report.StepSnapshot{
			ID:           step.ID,
			Description:  step.Description,
			Actor:        step.Actor,
			Operation:    step.Operation,
			Generation:   step.Generation,
			Source:       step.Source,
			Checks:       append([]string(nil), step.Checks...),
			Expectations: maps.Clone(step.Expectations),
		})
	}
	result.DefinitionSnapshot = snapshot
}

func unstartedStatus(cause error) report.Status {
	switch {
	case errors.Is(cause, context.Canceled):
		return report.CancelledStatus
	case errors.Is(cause, context.DeadlineExceeded):
		return report.Timeout
	default:
		return report.Blocked
	}
}

func applyCaseError(r report.CaseResult, err error) report.CaseResult {
	if err == nil {
		return r
	}
	r.Errors = append(r.Errors, err.Error())
	if r.Status == report.Fail {
		return r
	}
	var unsupported *cases.UnsupportedIOError
	if errors.As(err, &unsupported) {
		r.Status = report.Blocked
		return r
	}
	var target *cases.TargetError
	var consistency *cases.ConsistencyError
	if errors.As(err, &target) || errors.As(err, &consistency) {
		r.Status = report.Fail
		return r
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		r.Status = unstartedStatus(err)
		return r
	}
	var incomplete *cases.InconclusiveError
	if errors.As(err, &incomplete) || errors.Is(err, steptrace.ErrMissingEvidence) {
		r.Status = report.Inconclusive
		return r
	}
	r.Status = report.Error
	return r
}
