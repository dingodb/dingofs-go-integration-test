package runner

import (
	"context"
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/dingofs"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/filesystem"
	"dingofs-test/internal/preparation"
	"dingofs-test/internal/report"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

type PlanItem struct {
	ConditionGap                   bool                        `json:"condition_gap,omitempty"`
	Startup                        configfile.StartupSelection `json:"startup,omitzero"`
	Isolation                      Isolation                   `json:"isolation"`
	ScenarioID                     string                      `json:"scenario_id,omitempty"`
	Observation                    bool                        `json:"observation,omitempty"`
	RequiresIsolation              bool                        `json:"-"`
	SelectionSources               []environment.GroupSource   `json:"selection_sources,omitempty"`
	ClientProfiles                 map[string]string           `json:"client_profiles,omitempty"`
	CaseConcurrency                *casePolicy                 `json:"case_concurrency,omitempty"`
	Suite                          string                      `json:"suite,omitempty"`
	EnvironmentProfile             string                      `json:"environment_profile,omitempty"`
	SlotID                         string                      `json:",omitempty"`
	GroupID, CaseID, Applicability string
	Missing                        []string
	Name                           string                 `json:",omitempty"`
	Description                    string                 `json:",omitempty"`
	DefinitionVersion              int                    `json:"definition_version,omitempty"`
	Parameters                     map[string]string      `json:"parameters,omitempty"`
	Steps                          []cases.StepDefinition `json:"steps,omitempty"`
}
type GroupResourcePlan struct {
	ClientProfiles   map[string]string         `json:"client_profiles,omitempty"`
	ResourcePolicies []report.ResourcePolicy   `json:"resource_policies,omitempty"`
	GroupID          string                    `json:"group_id"`
	SlotID           string                    `json:"slot_id,omitempty"`
	Scheduling       report.SchedulingEvidence `json:"scheduling"`
}

func checkFixtureLocation(cfg environment.Config) error {
	for _, g := range cfg.Groups {
		for _, r := range g.CacheResources {
			if !r.Request.DiskLayout.Fixture {
				continue
			}
			for _, n := range r.Pool.Nodes {
				if n.Host != "" {
					return fmt.Errorf("disk fixture requires a node-local worker route via --run-file")
				}
			}
		}
	}
	return nil
}

func groupUsesDiskFixture(g environment.GroupSpec) bool {
	for _, resource := range g.CacheResources {
		if resource.Request.DiskLayout.Fixture {
			return true
		}
	}
	return false
}

// Check every eligible slot before acquiring a lease or allocating resources.
func usesDiskFixture(cfg environment.Config) bool {
	cfg.Groups, _ = runnableGroups(cfg.Groups)
	for _, task := range makeGroupTasks(cfg) {
		for _, candidate := range task.Candidates {
			if groupUsesDiskFixture(candidate.Spec) {
				return true
			}
		}
	}
	return false
}

type PlanReport struct {
	RequireDirectCTO   bool                         `json:"require_direct_cto,omitempty"`
	CTOMode            string                       `json:"cto_mode,omitempty"`
	MountPair          *report.MountPair            `json:"mount_pair,omitempty"`
	DevelopmentTargets []DevelopmentTarget          `json:"development_targets,omitempty"`
	ResourcePreview    *ResourcePreview             `json:"resource_preview,omitempty"`
	ScenarioIDs        map[string]map[string]string `json:"-"`
	Seed               uint64                       `json:"-"`
	UsesDiskFixture    bool                         `json:"uses_disk_fixture,omitempty"`
	RequiresWorker     bool                         `json:"requires_node_local_worker,omitempty"`
	EffectiveTimeout   time.Duration                `json:"-"`
	SelectionDigest    string                       `json:"-"`
	Sources            []report.ProfileSource       `json:"-"`
	StrictCoverage     bool                         `json:"strict_coverage,omitempty"`
	ProcessFaultCases  []string                     `json:"process_fault_cases,omitempty"`

	SuiteFilters               *report.SuiteFilters               `json:"suite_filters,omitempty"`
	DryRun                     *DryRunSummary                     `json:"dry_run,omitempty"`
	BatchPlans                 []BatchPlan                        `json:"batch_plans,omitempty"`
	GroupSources               map[string]environment.GroupSource `json:"group_sources,omitempty"`
	FilesystemControlRequested bool                               `json:"filesystem_control_requested"`
	GroupResources             []GroupResourcePlan                `json:"group_resources,omitempty"`
	EnvironmentLock            *envlock.State                     `json:"environment_lock,omitempty"`
	AttachedMounts             []report.AttachedMount             `json:"attached_mounts,omitempty"`
	CrossHostAccess            []report.CrossHostAccessEvidence   `json:"cross_host_access,omitempty"`
	Filesystems                []filesystem.Evidence              `json:"filesystems,omitempty"`
	CacheResources             []CacheResourcePlan                `json:"cache_resources,omitempty"`
	AttachedCacheMetrics       map[string][]attachedCacheMetrics  `json:"attached_cache_metrics,omitempty"`
	ClientConfigs              []report.ClientConfigEvidence      `json:"client_configs,omitempty"`
	Jobs                       int                                `json:"jobs"`
	GroupJobs                  int                                `json:"group_jobs"`
	Preparation                *preparation.Evidence              `json:"preparation,omitempty"`
	UpgradeRequested           bool                               `json:"upgrade_requested,omitempty"`
	Items                      []PlanItem
	SuiteName                  string                `json:"suite_name,omitempty"`
	SuiteDescription           string                `json:"suite_description,omitempty"`
	SelectionScope             string                `json:"selection_scope,omitempty"`
	SelectedGroup              string                `json:"selected_group,omitempty"`
	CacheGroups                []cachegroup.Evidence `json:"cache_groups,omitempty"`
	Errors                     []string
}

func validateAttachedPair(writer, reader executor.Identity) error {
	return validateAttachedPairHosts(writer, reader)
}

func validateAttachedPairHosts(writer, reader executor.Identity) error {
	if writer.HostID == "" || reader.HostID == "" {
		return fmt.Errorf("writer and reader host identity required")
	}
	if writer.FSType != "fuse.dingofs" || reader.FSType != "fuse.dingofs" || writer.Source == "" || writer.Source != reader.Source || writer.Root != reader.Root {
		return fmt.Errorf("writer and reader must mount the same DingoFS filesystem and root")
	}
	if writer.MountID == 0 || reader.MountID == 0 || writer.Device == "" || reader.Device == "" || writer.HostID == reader.HostID && (writer.MountID == reader.MountID || writer.Device == reader.Device) {
		return fmt.Errorf("writer and reader must use separate client mounts")
	}
	return nil
}

func validatePreparedAttached(g environment.GroupSpec, probed map[string]executor.Identity, resources []environment.Resource) error {
	if len(resources) != len(g.Clients) {
		return fmt.Errorf("prepared attached client count changed")
	}
	prepared := make(map[string]executor.Identity, len(resources))
	for _, resource := range resources {
		initial, ok := probed[resource.Role]
		if !ok || resource.Identity != initial || resource.HostID != resource.Identity.HostID || resource.MountID != resource.Identity.MountID {
			return fmt.Errorf("%s prepared mount identity changed since probe", resource.Role)
		}
		if _, duplicate := prepared[resource.Role]; duplicate {
			return fmt.Errorf("duplicate prepared client role: %s", resource.Role)
		}
		prepared[resource.Role] = resource.Identity
	}
	if len(g.Clients) >= 2 {
		if err := validateMountSet(prepared, g.CrossHostPermissionsExplicit); err != nil {
			return err
		}
	}
	return nil
}

func validateMountSet(identities map[string]executor.Identity, requireCrossHost bool) error {
	var all []executor.Identity
	hosts := map[string]bool{}
	for _, identity := range identities {
		all = append(all, identity)
		hosts[identity.HostID] = true
	}
	for i := range all {
		for j := 0; j < i; j++ {
			if err := validateAttachedPairHosts(all[i], all[j]); err != nil {
				return err
			}
		}
	}
	if requireCrossHost && len(hosts) < 2 {
		return fmt.Errorf("cross-host tests require distinct actual hosts")
	}
	return nil
}

func validatePreparedManagedPair(resources []environment.Resource, requireCrossHost ...bool) error {
	if len(resources) < 2 {
		return fmt.Errorf("managed pair requires at least two prepared clients")
	}
	identities := map[string]executor.Identity{}
	paths := map[string]bool{}
	for _, resource := range resources {
		if !resource.Owned || resource.Path == "" || resource.MountID == 0 || resource.MountID != resource.Identity.MountID || resource.HostID == "" || resource.HostID != resource.Identity.HostID {
			return fmt.Errorf("managed %s mount identity incomplete", resource.Role)
		}
		if _, ok := identities[resource.Role]; ok {
			return fmt.Errorf("duplicate managed role %s", resource.Role)
		}
		key := resource.HostID + "\x00" + resource.Path
		if paths[key] {
			return fmt.Errorf("managed clients require separate mounts")
		}
		paths[key] = true
		identities[resource.Role] = resource.Identity
	}
	if _, ok := identities["client1"]; !ok {
		return fmt.Errorf("managed clients require client1")
	}
	if _, ok := identities["client2"]; !ok {
		return fmt.Errorf("managed clients require client2")
	}
	for i := 3; i <= len(resources); i++ {
		if _, ok := identities[fmt.Sprintf("client%d", i)]; !ok {
			return fmt.Errorf("managed clients require contiguous client identities")
		}
	}
	return validateMountSet(identities, len(requireCrossHost) > 0 && requireCrossHost[0])
}

// A borrowed mount can block in FUSE even on a tiny preflight operation.
// Do not use a multi-hour integration suite budget for one access probe.
func (o Options) mountProbeTimeout() time.Duration {
	if o.DevTarget != nil && o.DevTarget.Attached() {
		return min(o.Timeout, time.Minute)
	}
	return o.Timeout
}

func probeAttachedGroup(ctx context.Context, o Options, g environment.GroupSpec, output string) (map[string]executor.Identity, map[string]executor.ProcessIdentity, error) {
	identities := make(map[string]executor.Identity, len(g.Clients))
	processes := make(map[string]executor.ProcessIdentity, len(g.Clients))
	devMounts := o.DevTarget != nil && o.DevTarget.Attached()
	bothWrite := devMounts && len(g.Clients) > 1 && groupCrossHostAccessRequirement(g) == AccessWrite
	for _, client := range g.Clients {
		host := client.Host
		if host == "" {
			host = "local"
		}
		s, err := executor.StartOnEndpoint(ctx, o.HelperPath, remoteEndpoint(g, client), executor.StartSpec{
			RunID: ID(), SessionID: ID(), InstanceID: "probe-" + client.Role, ActorID: client.Role,
			Mount: client.Mount, OutputDir: output, TestSubdir: g.TestSubdir, RequestTimeout: o.mountProbeTimeout(), ProbeOnly: true,
			RequireWritable: devMounts && (client.Role == "client1" || bothWrite),
		})
		if err != nil {
			return nil, nil, fmt.Errorf("%s mount on %s: %w", client.Role, host, err)
		}
		identities[client.Role] = s.Identity()
		processes[client.Role] = s.ProcessIdentity()
		clean, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = s.Close(clean)
		cancel()
		if err != nil {
			return nil, nil, &probeCleanupError{fmt.Errorf("%s probe cleanup: %w", client.Role, err)}
		}
		if err = g.ValidateAttachedMount(identities[client.Role]); err != nil {
			return nil, nil, fmt.Errorf("%s mount on %s: %w", client.Role, host, err)
		}
	}
	if len(g.Clients) >= 2 {
		pair := o.DevTarget.MountPair()
		requireCrossHost := g.CrossHostPermissionsExplicit || pair != nil && !pair.SameHost && pair.Writer.Host != pair.Reader.Host
		if err := validateMountSet(identities, requireCrossHost); err != nil {
			return nil, nil, err
		}
	}
	return identities, processes, nil
}

func remoteEndpoint(g environment.GroupSpec, c environment.ClientSpec) executor.RemoteEndpoint {
	helper := c.RemoteHelper
	if helper == "" {
		helper = g.RemoteHelper
	}
	return executor.RemoteEndpoint{Host: c.Host, Helper: helper, Port: c.SSHPort, ConnectTimeout: c.SSHConnectTimeout, PasswordFile: c.SSHPasswordFile, Password: c.SSHPassword}
}

func Plan(ctx context.Context, options Options) (PlanReport, error) {
	return (Engine{}).Plan(ctx, options)
}

func (engine Engine) Plan(ctx context.Context, options Options) (result PlanReport, planErr error) {
	result.MountPair = options.DevTarget.MountPair()
	result.StrictCoverage = options.StrictCoverage
	result.FilesystemControlRequested = options.AllowFilesystemControl
	o, err := defaults(options)
	if err != nil {
		result.Errors = []string{err.Error()}
		return result, err
	}
	cfg, err := configuration(o)
	if err == nil {
		err = resolveSelection(&cfg, o)
	}
	if err == nil {
		locationErr := checkFixtureLocation(cfg)
		result.RequiresWorker = locationErr != nil
		if !o.DryRun {
			err = locationErr
		}
	}
	result.RequireDirectCTO = o.RequireDirectCTO
	result.ScenarioIDs = plannedScenarioIDs(cfg)
	result.Seed = cfg.Seed
	result.GroupSources = cfg.GroupSources
	result.EffectiveTimeout = effectiveTimeout(o.Timeout, cfg.Timeout)
	if options.CTOMode == ctoAuto {
		result.CTOMode = options.CTOMode
	}
	result.SelectionDigest = cfg.SelectionDigest
	result.Sources = append([]report.ProfileSource{cfg.SuiteSource, cfg.EnvironmentSource}, cfg.ProfileSources...)
	if err != nil {
		result.Errors = []string{err.Error()}
		return result, err
	}
	result.Jobs, result.GroupJobs = cfg.Jobs, cfg.GroupJobs
	activeCfg := cfg
	var skipped []environment.GroupSpec
	activeCfg.Groups, skipped = runnableGroups(cfg.Groups)
	for _, task := range makeGroupTasks(activeCfg) {
		for _, candidate := range task.Candidates {
			if o.Development != nil {
				result.addDevelopmentTargets(candidate.Spec)
			}
			result.UsesDiskFixture = result.UsesDiskFixture || groupUsesDiskFixture(candidate.Spec)
			profiles := make(map[string]string, len(candidate.Spec.Clients))
			for _, client := range candidate.Spec.Clients {
				if client.Profile != "" {
					profiles[client.Role] = client.Profile
				}
			}
			result.GroupResources = append(result.GroupResources, GroupResourcePlan{ClientProfiles: profiles, GroupID: candidate.Spec.ID, SlotID: candidate.Spec.SlotID, Scheduling: candidate.scheduling(nil), ResourcePolicies: resourcePolicies(candidate.Spec)})
		}
	}
	if result.Jobs == 0 {
		result.Jobs = 1
	}
	if result.GroupJobs == 0 {
		result.GroupJobs = 1
	}
	result.SuiteName = cfg.SuiteName
	result.SuiteDescription = cfg.SuiteDescription
	result.SelectionScope, result.SelectedGroup = resolvedSelectionScope(o, cfg)
	result.SuiteFilters = o.selectedSuiteFilters()
	result.UpgradeRequested = o.Upgrade
	if cfg.Preparation != nil && cfg.Preparation.Server != nil {
		policy := "verify-exact"
		if o.Upgrade {
			policy = "upgrade"
		}
		result.Preparation = &preparation.Evidence{Spec: *cfg.Preparation, Status: "NOT_PROBED", Policy: policy}
	}
	result.ProcessFaultCases = processFaultCases(cfg)
	gaps := missingSuiteCoverage(cfg, o.StrictCoverage)
	if o.DryRun || len(gaps) > 0 {
		err := fillDryRun(ctx, cfg, o.Describe, &result)
		if result.ResourcePreview != nil {
			result.ResourcePreview.Access = "exclusive"
			if sharedSelfTest(cfg, o) {
				result.ResourcePreview.Access = "shared"
			}
		}
		if len(gaps) > 0 {
			result.DryRun.UnmetRequiredSelections += len(gaps)
			result.Errors = append(result.Errors, gaps...)
			err = errors.Join(err, errors.New(strings.Join(gaps, "\n")))
		}
		return result, err
	}
	for _, g := range cfg.Groups {
		for _, e := range cfg.ProfileExclusions[g.ID] {
			result.Items = append(result.Items, exclusionPlanItem(cfg, g, e, o.Describe))
		}
	}
	for _, g := range skipped {
		for _, id := range g.Cases {
			c, _ := g.LookupCase(id)
			item := setupPlanItem(cfg, g, id, "SKIP")
			item.Missing = applicability.Missing(c, g)
			if o.Describe {
				item.describe(g)
			}
			result.Items = append(result.Items, item)
		}
		for _, id := range missingRequired(cfg, g) {
			item := setupPlanItem(cfg, g, id, "MISSING")
			item.Missing = []string{"required case not selected"}
			if o.Describe {
				item.describe(g)
			}
			result.Items = append(result.Items, item)
			result.Errors = append(result.Errors, fmt.Sprintf("group %s required case %s not selected", g.ID, id))
		}
	}
	cfg = activeCfg
	if len(cfg.Groups) == 0 {
		if len(result.Errors) > 0 {
			return result, errors.New(strings.Join(result.Errors, ", "))
		}
		return result, nil
	}
	o.Timeout = effectiveTimeout(o.Timeout, cfg.Timeout)
	lease, err := acquireEnvironment(ctx, cfg, o, ID(), "plan", "", nil)
	if err != nil {
		result.Errors = append(result.Errors, err.Error())
		return result, err
	}
	ctx, stopGuard := lease.Guard(ctx)
	defer stopGuard()
	result.EnvironmentLock = &lease.State
	defer func() {
		panicked := recover()
		e := lease.Close(panicked == nil && !unsafeProbeError(planErr), "plan interrupted or residual process requires verification")
		defer func() {
			if panicked != nil {
				panic(panicked)
			}
		}()
		result.EnvironmentLock = &lease.State
		if e != nil {
			result.Errors = append(result.Errors, e.Error())
			planErr = errors.Join(planErr, e)
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()
	var preparationErr error
	if cfg.Preparation != nil {
		e, err := preparation.Preview(ctx, *cfg.Preparation, o.Upgrade)
		result.Preparation = &e
		preparationErr = err
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
		}
	}
	// An upgrade may replace binaries and mounts. Do not probe stale resources
	// as though they were the post-upgrade environment.
	if o.Upgrade || preparationErr != nil {
		for _, g := range planCandidates(cfg) {
			for _, id := range g.Cases {
				item := setupPlanItem(cfg, g, id, "PENDING_UPGRADE")
				item.Missing = []string{"post-upgrade client preparation has not been checked"}
				if preparationErr != nil {
					item.Applicability = "BLOCKED"
					item.Missing = []string{preparationErr.Error()}
				}
				if o.Describe {
					item.describe(g)
				}
				result.Items = append(result.Items, item)
			}
		}
		return result, preparationErr
	}
	var all []error
	for _, problem := range result.Errors {
		all = append(all, errors.New(problem))
	}
	// Only binary submissions need the managed worker and object storage probes.
	if d := o.DevTarget; d != nil && !d.Attached() && len(cfg.Groups) > 0 {
		g := cfg.Groups[0]
		if err := dingofs.ProbeDevWorker(ctx, d.Endpoint, d.WorkRoot, g.MDS[0], g.FilesystemLifecycle.S3.Endpoint); err != nil {
			return result, fmt.Errorf("devtest worker %s: %w", d.Worker, err)
		}
	}
	parallel := parallelJointBatch(cfg)
	for _, g := range planCandidates(cfg) {
		var problem error
		var mounts map[string]environment.Resource
		if applicability.GroupRunnable(g) {
			for _, slot := range jointCandidates(g, parallel) {
				problem = errors.Join(problem, engine.planCacheResources(ctx, slot, o.Timeout, &result))
			}
			for _, spec := range selectedCacheGroups(cfg, g) {
				mds := g.MDS[0]
				evidence := cachegroup.Observe(ctx, spec, mds)
				result.CacheGroups = append(result.CacheGroups, evidence)
				if evidence.Status != cachegroup.Ready {
					problem = errors.Join(problem, fmt.Errorf("cache group %s: %s", spec.Name, evidence.Reason))
				}
			}
			if g.Mode == "managed" {
				if g.FilesystemLifecycle == nil && len(g.Clients) > 0 {
					result.Filesystems = append(result.Filesystems, filesystem.Evidence{Name: g.Filesystem, Mode: "existing", Status: "legacy-unverified"})
				}
				if g.FilesystemLifecycle != nil && len(g.Clients) > 0 {
					fsErr := filesystem.Plan(ctx, *g.FilesystemLifecycle, g.Filesystem, g.MDS[0])
					problem = errors.Join(problem, fsErr)
					evidenceName := g.Filesystem
					if g.FilesystemLifecycle.Mode == "create" {
						evidenceName = g.FilesystemLifecycle.NamePrefix
					}
					evidence := filesystem.Evidence{Name: evidenceName, MDS: g.MDS[0], Mode: g.FilesystemLifecycle.Mode, Status: "existing-verified"}
					if evidence.Mode == "create" {
						evidence.Status = "planned-create"
					}
					if fsErr != nil {
						evidence.Status = "blocked"
						evidence.Error = fsErr.Error()
					}
					result.Filesystems = append(result.Filesystems, evidence)
				}
				for _, c := range g.Clients {
					target := g
					if target.Filesystem == "" && target.FilesystemLifecycle != nil && target.FilesystemLifecycle.Mode == "create" {
						// Plan does not create the final session-suffixed name. The
						// renderer still needs a syntactically valid filesystem identity.
						target.Filesystem = target.FilesystemLifecycle.NamePrefix
					}
					if c.ClientBinary != "" {
						target.ClientBinary = c.ClientBinary
					}
					if c.WorkRoot != "" {
						target.WorkRoot = c.WorkRoot
					}
					evidence, binaryErr := dingofs.ProbeBinaryOnEndpoint(ctx, o.HelperPath, remoteEndpoint(g, c), target.ClientBinary)
					problem = errors.Join(problem, binaryErr)
					if binaryErr != nil {
						continue
					}
					relative := "PLAN-ONLY-" + c.Role
					if len(c.PortRange) == 2 {
						relative = filepath.Join("runs", "PLAN-ONLY", "sessions", configfile.ScenarioName(g.ID), c.Role, "start-01")
					}
					base := filepath.Join(target.WorkRoot, relative)
					rendered, e := dingofs.RenderWithBase(ctx, o.HelperPath, remoteEndpoint(g, c), target, c, dingofs.RuntimePaths{Mount: filepath.Join(c.Paths.Root(target.WorkRoot, "mount"), relative, "mount"), CacheDir: filepath.Join(c.Paths.Root(target.WorkRoot, "cache"), relative, "cache"), LogDir: filepath.Join(c.Paths.Root(target.WorkRoot, "log"), relative, "log"), ConfigPath: filepath.Join(base, "client.conf")}, evidence.Version)
					if e == nil {
						e = dingofs.ValidateTemplate(evidence.Template, rendered)
					}
					problem = errors.Join(problem, e)
					if e == nil && (rendered.BaseConfig != nil || len(c.OverrideFlags) > 0) {
						planned, _ := json.Marshal(rendered)
						result.ClientConfigs = append(result.ClientConfigs, report.ClientConfigEvidence{GroupID: g.ID, SlotID: g.SlotID, Role: c.Role, Host: c.Host, Status: "planned", Planned: planned})
					}
				}
			} else if len(g.Clients) > 0 {
				output, _ := filepath.Abs(cfg.OutputDir)
				result.ClientConfigs = append(result.ClientConfigs, collectAttachedClientConfigs(ctx, o.HelperPath, g)...)
				identities, processes, probeErr := probeAttachedGroup(ctx, o, g, output)
				if probeErr == nil {
					result.AttachedMounts = append(result.AttachedMounts, attachedMountEvidence(g, identities, processes)...)
					metrics, metricsErr := probeAttachedCacheMetrics(ctx, g, identities)
					if len(metrics) > 0 {
						if result.AttachedCacheMetrics == nil {
							result.AttachedCacheMetrics = map[string][]attachedCacheMetrics{}
						}
						result.AttachedCacheMetrics[g.ID] = metrics
					}
					problem = errors.Join(problem, metricsErr)
					paths := make(map[string]string, len(g.Clients))
					mounts = make(map[string]environment.Resource, len(g.Clients))
					for _, client := range g.Clients {
						paths[client.Role] = client.Mount
						mounts[client.Role] = environment.Resource{Path: client.Mount, Identity: identities[client.Role]}
					}
					access, accessErr := preflightCrossHostGroup(ctx, o.HelperPath, g, identities, paths, output, o.mountProbeTimeout())
					if access.Status != "" {
						result.CrossHostAccess = append(result.CrossHostAccess, access)
					}
					problem = errors.Join(problem, accessErr)
				}
				problem = errors.Join(problem, probeErr)
			}
		}
		for _, id := range g.Cases {
			item := setupPlanItem(cfg, g, id, "READY")
			if o.Describe {
				item.describe(g)
			}
			if problem != nil {
				item.Applicability = "BLOCKED"
				item.Missing = []string{problem.Error()}
			}
			c, _ := g.LookupCase(id)
			if missing := applicability.Missing(c, g); len(missing) > 0 {
				item.Applicability = "SKIP"
				item.Missing = missing
			} else if problem == nil && mounts != nil && o.DevTarget != nil {
				if err := checkConsistencyConditions(ctx, o, c, g, mounts); err != nil {
					item.Missing = []string{err.Error()}
					if o.canSkipCondition() && ctx.Err() == nil {
						item.Applicability = "SKIP"
						item.ConditionGap = true
					} else {
						item.Applicability = "BLOCKED"
						cause := fmt.Errorf("%s/%s: %w", g.ID, id, err)
						result.Errors = append(result.Errors, cause.Error())
						all = append(all, cause)
					}
				}
			}
			result.Items = append(result.Items, item)
		}
		for _, id := range missingRequired(cfg, g) {
			item := setupPlanItem(cfg, g, id, "MISSING")
			item.Missing = []string{"required case not selected"}
			if o.Describe {
				item.describe(g)
			}
			result.Items = append(result.Items, item)
			missing := fmt.Errorf("group %s required case %s not selected", g.ID, id)
			result.Errors = append(result.Errors, missing.Error())
			all = append(all, missing)
		}
		if problem != nil {
			problem = fmt.Errorf("group %s slot %q: %w", g.ID, g.SlotID, problem)
			result.Errors = append(result.Errors, problem.Error())
			all = append(all, problem)
		}
	}
	return result, errors.Join(all...)
}

func runnableGroups(groups []environment.GroupSpec) (active, skipped []environment.GroupSpec) {
	for _, g := range groups {
		if applicability.GroupRunnable(g) {
			active = append(active, g)
		} else {
			skipped = append(skipped, g)
		}
	}
	return active, skipped
}

func exclusionPlanItem(cfg environment.Config, g environment.GroupSpec, e environment.ProfileExclusion, describe bool) PlanItem {
	item := setupPlanItem(cfg, g, e.CaseID, "SKIP")
	item.Missing = []string{e.Reason}
	if len(e.Sources) > 0 {
		item.SelectionSources = e.Sources
		item.Suite, item.EnvironmentProfile = e.Sources[0].Suite, e.Sources[0].EnvironmentProfile
	}
	if describe {
		item.describe(g)
	}
	return item
}

func setupPlanItem(cfg environment.Config, g environment.GroupSpec, id, status string) PlanItem {
	sources := cfg.CaseSources(g.ID, id)
	var source environment.GroupSource
	if len(sources) > 0 {
		source = sources[0]
	}
	item := PlanItem{
		ScenarioID: scenarioID(cfg, g, id), Observation: cases.CrashDiagnosticBoundary(id) != "",
		SelectionSources: sources, Suite: source.Suite, EnvironmentProfile: source.EnvironmentProfile,
		SlotID: g.SlotID, GroupID: g.ID, CaseID: id, Applicability: status,
	}
	if len(g.Clients) > 0 && g.Mode == "managed" {
		item.Startup.Client = g.Clients[0].Startup
	}
	for _, res := range g.CacheResources {
		if len(res.Pool.Nodes) > 0 {
			item.Startup.Cache = res.Pool.Nodes[0].Startup
			for i, name := range res.Request.Members {
				if i < len(res.Pool.Nodes) && res.Pool.Nodes[i].Startup != item.Startup.Cache {
					if item.Startup.Members == nil {
						item.Startup.Members = map[string]configfile.Startup{}
					}
					item.Startup.Members[name] = res.Pool.Nodes[i].Startup
				}
			}
		}
	}
	if source.EnvironmentProfile != "" {
		item.ClientProfiles = make(map[string]string, len(g.Clients))
		for _, client := range g.Clients {
			if client.Profile != "" {
				item.ClientProfiles[client.Role] = client.Profile
			}
		}
	}
	if c, ok := g.LookupCase(id); ok {
		policy := policyFor(c)
		item.CaseConcurrency = &policy
		item.Isolation = scenarioIsolation(g, c, parallelJointBatch(cfg))
		if cfg.Schedule == "dedicated" {
			item.Isolation.Cache = "dedicated"
			item.Isolation.Preconditions += ",serial-lease"
		}
		item.RequiresIsolation = requiresIsolation(g, c)
	}
	return item
}

func (p *PlanItem) describe(g environment.GroupSpec) {
	if testCase, ok := g.LookupCase(p.CaseID); ok {
		d := testCase.Definition
		p.Name = d.Name
		p.Description = strings.Join(strings.Fields(d.Description), " ")
		p.DefinitionVersion = d.Version
		p.Parameters = d.Parameters
		p.Steps = d.Steps
	}
}

func missingRequired(cfg environment.Config, g environment.GroupSpec) []string {
	selected := make(map[string]bool, len(g.Cases))
	for _, id := range g.Cases {
		selected[id] = true
	}
	var missing []string
	for _, id := range cfg.Required[g.ID] {
		if !selected[id] {
			missing = append(missing, id)
		}
	}
	return missing
}

// Preserve selected group order, then configured candidate order. Legacy groups
// have one row per case and no slot label.
func planCandidates(cfg environment.Config) []environment.GroupSpec {
	var groups []environment.GroupSpec
	for _, g := range cfg.Groups {
		candidates := cfg.GroupCandidates[g.ID]
		if len(candidates) == 0 {
			groups = append(groups, g)
		} else {
			groups = append(groups, candidates...)
		}
	}
	return groups
}
