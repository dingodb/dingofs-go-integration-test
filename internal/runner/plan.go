package runner

import (
	"context"
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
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
	SlotID                         string `json:",omitempty"`
	GroupID, CaseID, Applicability string
	Missing                        []string
	Name                           string `json:",omitempty"`
	Description                    string `json:",omitempty"`
}
type GroupResourcePlan struct {
	ResourcePolicies []report.ResourcePolicy   `json:"resource_policies,omitempty"`
	GroupID          string                    `json:"group_id"`
	SlotID           string                    `json:"slot_id,omitempty"`
	Scheduling       report.SchedulingEvidence `json:"scheduling"`
}

type PlanReport struct {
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
		return fmt.Errorf("cross_host_permissions require distinct actual hosts")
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

func probeAttachedGroup(ctx context.Context, helper string, g environment.GroupSpec, output string, timeout time.Duration) (map[string]executor.Identity, map[string]executor.ProcessIdentity, error) {
	identities := make(map[string]executor.Identity, len(g.Clients))
	processes := make(map[string]executor.ProcessIdentity, len(g.Clients))
	for _, client := range g.Clients {
		s, err := executor.StartOnEndpoint(ctx, helper, remoteEndpoint(g, client), executor.StartSpec{RunID: ID(), SessionID: ID(), InstanceID: "probe-" + client.Role, ActorID: client.Role, Mount: client.Mount, OutputDir: output, TestSubdir: g.TestSubdir, RequestTimeout: timeout, ProbeOnly: true})
		if err != nil {
			return nil, nil, fmt.Errorf("%s mount on %s: %w", client.Role, client.Host, err)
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
			return nil, nil, fmt.Errorf("%s mount on %s: %w", client.Role, client.Host, err)
		}
	}
	if len(g.Clients) >= 2 {
		if err := validateMountSet(identities, g.CrossHostPermissionsExplicit); err != nil {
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
	result.FilesystemControlRequested = options.AllowFilesystemControl
	o, err := defaults(options)
	if err != nil {
		result.Errors = []string{err.Error()}
		return result, err
	}
	cfg, err := configuration(o)
	result.GroupSources = cfg.GroupSources
	if err != nil {
		result.Errors = []string{err.Error()}
		return result, err
	}
	result.Jobs, result.GroupJobs = cfg.Jobs, cfg.GroupJobs
	for _, task := range makeGroupTasks(cfg) {
		for _, candidate := range task.Candidates {
			result.GroupResources = append(result.GroupResources, GroupResourcePlan{GroupID: candidate.Spec.ID, SlotID: candidate.Spec.SlotID, Scheduling: candidate.scheduling(nil), ResourcePolicies: resourcePolicies(candidate.Spec)})
		}
	}
	if result.Jobs == 0 {
		result.Jobs = 1
	}
	if result.GroupJobs == 0 {
		result.GroupJobs = 1
	}
	result.SuiteName = cfg.SuiteName
	result.SelectionScope, result.SelectedGroup = selectionScope(o)
	o.Timeout = effectiveTimeout(o.Timeout, cfg.Timeout)
	lease, err := acquireEnvironment(ctx, cfg, o, ID(), "plan", "")
	if err != nil {
		result.Errors = append(result.Errors, err.Error())
		return result, err
	}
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
	result.UpgradeRequested = o.Upgrade
	if cfg.Preparation != nil {
		e, err := preparation.Execute(ctx, *cfg.Preparation, false)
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
				item := PlanItem{SlotID: g.SlotID, GroupID: g.ID, CaseID: id, Applicability: "PENDING_UPGRADE", Missing: []string{"post-upgrade client preparation has not been checked"}}
				if preparationErr != nil {
					item.Applicability = "BLOCKED"
					item.Missing = []string{preparationErr.Error()}
				}
				if o.Describe {
					item.Name, item.Description = caseSummary(id)
				}
				result.Items = append(result.Items, item)
			}
		}
		return result, preparationErr
	}
	var all []error
	for _, g := range planCandidates(cfg) {
		var problem error
		if applicability.GroupRunnable(g) {
			problem = errors.Join(problem, engine.planCacheResources(ctx, g, o.Timeout, &result))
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
					base := filepath.Join(target.WorkRoot, "PLAN-ONLY-"+c.Role)
					rendered, e := dingofs.RenderWithBase(ctx, o.HelperPath, remoteEndpoint(g, c), target, c, dingofs.RuntimePaths{Mount: filepath.Join(base, "mount"), CacheDir: filepath.Join(base, "cache"), LogDir: filepath.Join(base, "log"), ConfigPath: filepath.Join(base, "client.conf")}, evidence.Version)
					if e == nil {
						e = dingofs.ValidateTemplate(evidence.Template, rendered)
					}
					problem = errors.Join(problem, e)
					if e == nil && rendered.BaseConfig != nil {
						planned, _ := json.Marshal(rendered)
						result.ClientConfigs = append(result.ClientConfigs, report.ClientConfigEvidence{GroupID: g.ID, SlotID: g.SlotID, Role: c.Role, Host: c.Host, Status: "planned", Planned: planned})
					}
				}
			} else if len(g.Clients) > 0 {
				output, _ := filepath.Abs(cfg.OutputDir)
				result.ClientConfigs = append(result.ClientConfigs, collectAttachedClientConfigs(ctx, o.HelperPath, g)...)
				identities, processes, probeErr := probeAttachedGroup(ctx, o.HelperPath, g, output, o.Timeout)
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
					for _, client := range g.Clients {
						paths[client.Role] = client.Mount
					}
					access, accessErr := preflightCrossHostGroup(ctx, o.HelperPath, g, identities, paths, output, o.Timeout)
					if access.Status != "" {
						result.CrossHostAccess = append(result.CrossHostAccess, access)
					}
					problem = errors.Join(problem, accessErr)
				}
				problem = errors.Join(problem, probeErr)
			}
		}
		for _, id := range g.Cases {
			item := PlanItem{SlotID: g.SlotID, GroupID: g.ID, CaseID: id, Applicability: "READY"}
			if o.Describe {
				item.Name, item.Description = caseSummary(id)
			}
			if problem != nil {
				item.Applicability = "BLOCKED"
				item.Missing = []string{problem.Error()}
			}
			c, _ := cases.Lookup(id)
			if missing := applicability.Missing(c, g); len(missing) > 0 {
				item.Applicability = "SKIP"
				item.Missing = missing
			}
			result.Items = append(result.Items, item)
		}
		for _, id := range missingRequired(cfg, g) {
			item := PlanItem{SlotID: g.SlotID, GroupID: g.ID, CaseID: id, Applicability: "MISSING", Missing: []string{"required case not selected"}}
			if o.Describe {
				item.Name, item.Description = caseSummary(id)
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

func caseSummary(id string) (string, string) {
	testCase, ok := cases.Lookup(id)
	if !ok {
		return "", ""
	}
	return testCase.Definition.Name, strings.Join(strings.Fields(testCase.Definition.Description), " ")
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
