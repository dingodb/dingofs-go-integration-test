package runner

import (
	"context"
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/drivers/dingofs"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/filesystem"
	"dingofs-test/internal/report"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

func groupEvidence(ctx context.Context, o Options, g environment.GroupSpec, output string, r *report.Report) (map[string]executor.Identity, error) {
	var probed map[string]executor.Identity
	if !applicability.GroupRunnable(g) {
		return nil, nil
	}
	if g.Mode == "managed" {
		l := g.Lifecycle.WithDefaults()
		r.Environment[g.ID+".lifecycle"] = fmt.Sprintf("health=%s unmount=%s stop=%s cleanup=%s", l.HealthTimeout, l.UnmountTimeout, l.StopTimeout, l.CleanupTimeout)
	}
	if g.TestSubdir != "" {
		r.Environment[g.ID+".test_subdir"] = g.TestSubdir
	}
	if g.ExpectedMountSource != "" {
		r.Environment[g.ID+".expected_mount"] = g.ExpectedMountSource + " " + g.ExpectedMountRoot
	}
	if len(g.Clients) >= 2 {
		r.Environment[g.ID+".consistency_window"] = g.ConsistencyWindow.String()
		r.Environment[g.ID+".consistency_contract"] = g.ConsistencyContract
	}
	if g.Mode == "attached" {
		r.ClientConfigs = append(r.ClientConfigs, collectAttachedClientConfigs(ctx, o.HelperPath, g)...)
		identities, processes, e := probeAttachedGroup(ctx, o, g, output)
		if e != nil {
			return nil, e
		}
		probed = identities
		r.AttachedMounts = attachedMountEvidence(g, identities, processes)
		for role, identity := range identities {
			r.Environment[g.ID+"."+role+".host_id"] = identity.HostID
			key := g.ID + ".identity"
			if len(g.Clients) >= 2 {
				key = g.ID + "." + role + ".identity"
			}
			r.Environment[key] = fmt.Sprintf("%+v", identity)
		}
		if len(g.Clients) >= 2 && identities["client1"].HostID != identities["client2"].HostID {
			r.Environment[g.ID+".cross_host_permissions"] = fmt.Sprintf("%04o/%04o", g.CrossHostDirectoryMode, g.CrossHostFileMode)
		}
		for _, client := range g.Clients {
			host := client.Host
			if host == "" {
				host = "local"
			}
			r.Environment[g.ID+"."+client.Role+".host"] = host
			if client.Host != "" {
				endpoint := remoteEndpoint(g, client)
				r.Environment[g.ID+"."+client.Role+".remote_helper"] = endpoint.Helper
				r.Environment[g.ID+"."+client.Role+".ssh_port"] = fmt.Sprint(endpoint.Port)
				r.Environment[g.ID+"."+client.Role+".ssh_connect_timeout"] = endpoint.ConnectTimeout.String()
			}
		}
	}
	return probed, nil
}

// Shared by execution and the offline lifecycle preview.
func batchJobs(g environment.GroupSpec, jobs int) int {
	if _, joint := jointCacheResource(g); joint || len(g.Clients) == 0 {
		return 1
	}
	return max(1, jobs)
}

func (engine Engine) executeGroup(ctx context.Context, cfg environment.Config, g environment.GroupSpec, o Options, output, runID string, pending []report.CaseResult, manager *environment.Manager, claimed map[string]executor.Identity) (r report.Report) {
	ctx = context.WithValue(ctx, stepGroupKey{}, g.ID)
	if len(g.Clients) == 0 && len(g.CacheResources) > 0 {
		return engine.executeCacheGroup(ctx, cfg, g, o, output, runID, pending)
	}
	r = report.Report{RunID: runID, Cases: append([]report.CaseResult(nil), pending...), Environment: map[string]string{}}
	index := 0
	groupStarted := time.Now()
	g.RunID = r.RunID
	g.SessionID = ID()
	g.OutputDir = output
	_, joint := jointCacheResource(g)
	jobs := batchJobs(g, cfg.Jobs)
	group := report.GroupResult{ResourcePolicies: resourcePolicies(g), SlotID: g.SlotID, GroupID: g.ID, SessionID: g.SessionID, Jobs: jobs, ClientBindings: map[string]string{}, ClientHosts: map[string]string{}}
	for _, c := range g.Clients {
		id := c.ID
		if id == "" {
			id = c.Role
		}
		group.ClientBindings[c.Role] = id
		host := c.Host
		if host == "" {
			host = "local"
		}
		group.ClientHosts[c.Role] = host
	}
	if !applicability.GroupRunnable(g) {
		group.State = "Skipped"
		group.WallDuration = time.Since(groupStarted)
		r.Groups = append(r.Groups, group)
		index += len(g.Cases)
		return r
	}
	tracker := trackerFrom(ctx)
	var probed map[string]executor.Identity
	evidenceErr := tracker.preparing(g)
	if evidenceErr == nil {
		probed, evidenceErr = groupEvidence(ctx, o, g, output, &r)
	}
	if evidenceErr == nil && g.Mode == "attached" {
		evidenceErr = validateClaimedIdentities(claimed, probed)
	}
	if evidenceErr != nil {
		group.State = "Quarantined"
		group.Errors = []string{evidenceErr.Error()}
		group.WallDuration = time.Since(groupStarted)
		r.Groups = append(r.Groups, group)
		for i := range r.Cases {
			if r.Cases[i].Status != report.Skip {
				r.Cases[i].Status = report.Error
				r.Cases[i].Errors = []string{evidenceErr.Error()}
			}
		}
		return r
	}

	var cacheGroupProblem error
	if g.Mode == "attached" {
		metrics, metricsErr := probeAttachedCacheMetrics(ctx, g, probed)
		if len(metrics) > 0 {
			raw, _ := json.Marshal(metrics)
			r.Environment[g.ID+".attached_cache_metrics"] = string(raw)
		}
		cacheGroupProblem = metricsErr
	}
	for _, spec := range selectedCacheGroups(cfg, g) {
		evidence := cachegroup.Observe(ctx, spec, g.MDS[0])
		r.CacheGroups = append(r.CacheGroups, evidence)
		if evidence.Status != cachegroup.Ready {
			cacheGroupProblem = errors.Join(cacheGroupProblem, fmt.Errorf("cache group %s: %s", spec.Name, evidence.Reason))
		}
	}
	if cacheGroupProblem != nil {
		group.State = "Blocked"
		group.Errors = []string{cacheGroupProblem.Error()}
		for range g.Cases {
			if r.Cases[index].Status == report.Skip {
				index++
				continue
			}
			r.Cases[index].SessionID = g.SessionID
			r.Cases[index].Status = report.Blocked
			r.Cases[index].Errors = []string{"group preparation blocked: " + group.Errors[0]}
			index++
		}
		group.WallDuration = time.Since(groupStarted)
		r.Groups = append(r.Groups, group)
		return r
	}

	if g.Mode == "managed" && len(g.Clients) > 0 {
		if g.FilesystemLifecycle == nil {
			r.Environment[g.ID+".filesystem.status"] = "legacy-unverified"
			r.Environment[g.ID+".filesystem.name"] = g.Filesystem
		} else {
			fs, fsErr := filesystem.Prepare(ctx, *g.FilesystemLifecycle, g.Filesystem, g.MDS[0], g.SessionID, output)
			if fs != nil {
				g.Filesystem = fs.Evidence.Name
				b, _ := json.Marshal(g)
				r.EffectiveGroups = map[string]json.RawMessage{g.ID: b}
				r.Environment[g.ID+".filesystem.name"] = g.Filesystem
				defer func() {
					success := fsErr == nil && group.State == "Closed" && len(r.CleanupErrors) == 0
					for _, c := range r.Cases {
						if c.Status != report.Pass && c.Status != report.Skip {
							success = false
						}
					}
					cleanup, cancel := context.WithTimeout(context.Background(), time.Minute)
					err := fs.Close(cleanup, success)
					cancel()
					if err != nil {
						r.CleanupErrors = append(r.CleanupErrors, err.Error())
					}
					b, _ := json.Marshal(fs.Evidence)
					r.Environment[g.ID+".filesystem"] = string(b)
				}()
			}
			if fsErr != nil {
				group.State = "Blocked"
				group.Errors = []string{fsErr.Error()}
				group.WallDuration = time.Since(groupStarted)
				r.Groups = append(r.Groups, group)
				for i := range r.Cases {
					if r.Cases[i].Status != report.Skip {
						r.Cases[i].Status = report.Blocked
						r.Cases[i].Errors = []string{"filesystem preparation: " + fsErr.Error()}
					}
				}
				return r
			}
		}
	}
	clientSafe := true
	if joint {
		lease, _ := ctx.Value(dedicatedLeaseKey{}).(*dedicatedLease)
		controller, cacheErr := lease.prepare(ctx, engine, g, o, output, runID)
		defer func() {
			if lease != nil {
				lease.releaseClient(clientSafe, group, r)
				return
			}
			finishJointCache(controller, g, o, clientSafe, &group, &r)
		}()
		if cacheErr != nil {
			group.State = "Blocked"
			group.Errors = append(group.Errors, cacheErr.Error())
			for i := range r.Cases {
				if r.Cases[i].Status != report.Skip {
					r.Cases[i].Status = report.Blocked
					r.Cases[i].Errors = []string{"cache preparation: " + cacheErr.Error()}
				}
			}
			group.WallDuration = time.Since(groupStarted)
			r.Groups = append(r.Groups, group)
			return r
		}
		g = bindJointCache(g, controller.Evidence().GroupName)
		b, _ := json.Marshal(g)
		r.EffectiveGroups = map[string]json.RawMessage{g.ID: b}
		ctx = context.WithValue(ctx, jointCacheContextKey{}, controller)
	}
	var portLeases []*executor.PortLease
	if hasDynamicClients(g) {
		var portErr error
		g, portLeases, portErr = prepareClientRuntime(ctx, g, cfg, o.HelperPath)
		if portErr != nil {
			group.State = "Blocked"
			group.Errors = append(group.Errors, portErr.Error())
			var dirty *portCleanupError
			if errors.As(portErr, &dirty) {
				group.State = "Quarantined"
				r.CleanupErrors = append(r.CleanupErrors, "release partial client port leases: "+portErr.Error())
			}
			for i := range r.Cases {
				if r.Cases[i].Status != report.Skip {
					r.Cases[i].Status = report.Blocked
					r.Cases[i].Errors = []string{"client runtime allocation: " + portErr.Error()}
				}
			}
			group.WallDuration = time.Since(groupStarted)
			r.Groups = append(r.Groups, group)
			return r
		}
		r.Environment[g.ID+".client_port_leases"] = runtimeLeaseEvidence(portLeases)
		bytes, _ := json.Marshal(g)
		r.EffectiveGroups = map[string]json.RawMessage{g.ID: bytes}
		group.ClientPorts = map[string]int{}
		for _, c := range g.Clients {
			group.ClientPorts[c.Role] = c.DummyServerPort
		}
		group.ResourcePolicies = resourcePolicies(g)
		// Run after client cleanup, before cache/filesystem cleanup. Unconfirmed
		// client exit deliberately retains host-side port records.
		defer func() {
			clean, cancel := context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
			defer cancel()
			for _, l := range portLeases {
				if clientSafe {
					if e := l.Release(clean); e != nil {
						r.CleanupErrors = append(r.CleanupErrors, e.Error())
						clientSafe = false
					}
				} else {
					l.Close()
				}
			}
		}()
		if e := report.AtomicWrite(output, g.SessionID+"-client-ports.json", []byte(r.Environment[g.ID+".client_port_leases"])); e != nil {
			group.State = "Blocked"
			group.Errors = append(group.Errors, e.Error())
			for i := range r.Cases {
				if r.Cases[i].Status != report.Skip {
					r.Cases[i].Status = report.Error
					r.Cases[i].Errors = []string{"port allocation journal: " + e.Error()}
				}
			}
			group.WallDuration = time.Since(groupStarted)
			r.Groups = append(r.Groups, group)
			return r
		}
		for _, l := range portLeases {
			if e := l.Handoff(ctx); e != nil {
				// No clients have started: explicit release is safe, even after handoff.
				group.State = "Blocked"
				group.Errors = append(group.Errors, e.Error())
				for i := range r.Cases {
					if r.Cases[i].Status != report.Skip {
						r.Cases[i].Status = report.Blocked
						r.Cases[i].Errors = []string{"port handoff: " + e.Error()}
					}
				}
				group.WallDuration = time.Since(groupStarted)
				r.Groups = append(r.Groups, group)
				return r
			}
		}
	}
	var driver environment.Driver
	if engine.DriverFactory != nil {
		driver = engine.DriverFactory(g)
	} else if g.Mode == "attached" {
		driver = environment.Attached{Helper: o.HelperPath, Timeout: o.Timeout}
	} else {
		driver = &dingofs.Driver{Helper: o.HelperPath}
	}
	group.PrepareCount = 1
	clientSafe = false
	prepareStarted := time.Now()
	session, prepErr := manager.Prepare(ctx, g, driver)
	group.PrepareDuration = time.Since(prepareStarted)
	if prepErr == nil && cfg.PriorReport != nil {
		prepErr = verifyReplayResources(g, *cfg.PriorReport, session.Resources(), r.ClientConfigs)
	}
	if prepErr == nil && g.Mode == "attached" {
		prepErr = validatePreparedAttached(g, probed, session.Resources())
		if prepErr != nil {
			session.Quarantine()
		}
	}
	topology, topologyErr := g.SubdirTopology()
	if prepErr == nil && topologyErr != nil {
		prepErr = topologyErr
	}
	if prepErr == nil && g.Mode == "managed" && len(g.Clients) >= 2 && topology.SourceRole == "" {
		prepErr = validatePreparedManagedPair(session.Resources(), g.CrossHostPermissionsExplicit)
		if prepErr != nil {
			session.Quarantine()
		}
	}
	if prepErr == nil && len(g.Clients) >= 2 && topology.SourceRole == "" {
		identities := make(map[string]executor.Identity, len(g.Clients))
		paths := make(map[string]string, len(g.Clients))
		for _, resource := range session.Resources() {
			identities[resource.Role] = resource.Identity
			paths[resource.Role] = resource.Path
		}
		access, accessErr := preflightCrossHostGroup(ctx, o.HelperPath, g, identities, paths, output, o.mountProbeTimeout())
		if access.Status != "" {
			r.CrossHostAccess = append(r.CrossHostAccess, access)
		}
		if accessErr != nil {
			prepErr = accessErr
			session.Quarantine()
		}
	}
	if prepErr == nil && tracker != nil {
		prepErr = tracker.ready(g, session.Resources(), portLeases)
	}
	if prepErr != nil {
		group.Errors = append(group.Errors, prepErr.Error())
		for range g.Cases {
			if r.Cases[index].Status == report.Skip {
				index++
				continue
			}
			r.Cases[index].SessionID = g.SessionID
			r.Cases[index].Status = report.Blocked
			r.Cases[index].Errors = []string{"group preparation failed: " + prepErr.Error()}
			index++
		}
	}
	if prepErr == nil {
		_ = session.Running()
		resources := session.Resources()
		byRole := make(map[string]environment.Resource, len(resources))
		for _, resource := range resources {
			byRole[resource.Role] = resource
		}
		tasks := make([]caseTask, 0, len(g.Cases))
		for i, id := range g.Cases {
			if r.Cases[index+i].Status == report.Skip {
				continue
			}
			testCase, _ := g.LookupCase(id)
			tasks = append(tasks, caseTask{Index: i, Case: testCase, InstanceID: ID(), Policy: policyFor(testCase)})
		}
		outcomes, peak := scheduleCases(ctx, jobs, tasks, func(caseCtx context.Context, task caseTask) caseOutcome {
			p := progressFrom(caseCtx)
			c := report.CaseResult{GroupID: g.ID, ID: task.Case.ID, InstanceID: task.InstanceID, SessionID: g.SessionID}
			if err := p.record(c, false); err != nil {
				c.Status, c.Errors = report.Error, []string{err.Error()}
				return caseOutcome{Result: c}
			}
			changing := tracker != nil && changesClientLifecycle(task)
			if changing {
				if err := tracker.preparing(g); err != nil {
					c.Status, c.Errors = report.Error, []string{err.Error()}
					_ = p.record(c, true)
					return caseOutcome{Result: c}
				}
			}
			if o.ClientNotify != nil && g.Mode == "managed" && len(g.Clients) > 0 {
				o.ClientNotify(fmt.Sprintf("用例 %s  session=%s  instance=%s", task.Case.ID, g.SessionID, task.InstanceID))
			}
			windowStart := time.Now().UTC()
			outcome := executeGroupCase(caseCtx, task, cfg, g, byRole, o, output, r.RunID, cfg.Seed, session)
			afterLifecycleCase(task, &outcome, byRole, session)
			outcome.Result.ClientWindowStart = windowStart
			outcome.Result.ClientWindowEnd = time.Now().UTC()
			if tracker != nil && (outcome.SafetyErr != nil || outcome.CleanupErr != nil) {
				tracker.unsafe(g.ID)
			} else if changing {
				if err := tracker.ready(g, session.Resources(), portLeases); err != nil {
					outcome.Result.Status = report.Error
					outcome.Result.Errors = append(outcome.Result.Errors, err.Error())
				}
			}
			result := &outcome.Result
			result.GroupID, result.SessionID, result.InstanceID = g.ID, g.SessionID, task.InstanceID
			result.EnvironmentMode = g.Mode
			setCaseSources(result, cfg, g)
			result.ConcurrencyMode, result.IsolationReason = string(task.Policy.Mode), string(task.Policy.Reason)
			outcome.ArtifactErr = saveCaseEvents(output, result, outcome.Events)
			outcome.Events = nil
			if err := p.record(*result, true); err != nil {
				result.Status = report.Error
				result.Errors = append(result.Errors, err.Error())
			}
			return outcome
		})
		group.PeakJobs = peak
		reason := pendingCaseReason(ctx, outcomes)
		expanded := make([]caseOutcome, len(g.Cases))
		for _, outcome := range outcomes {
			expanded[outcome.Index] = outcome
		}
		applyCaseOutcomes(&r, index, g.ID, g.SessionID, output, expanded, session, reason)
		index += len(g.Cases)
	}
	if session != nil {
		hasFailure := len(group.Errors) > 0 || len(r.CleanupErrors) > 0
		for i := range r.Cases {
			c := &r.Cases[i]
			if c.NeedsDiagnosis() {
				hasFailure = true
				if ctrl, ok := ctx.Value(jointCacheContextKey{}).(cachegroup.Controller); ok {
					c.CaptureMembers(ctrl.Evidence())
				}
			}
		}
		if hasFailure && g.Mode == "managed" {
			group.Logs = collectFailureLogs(g, session.ClientConfigEvidence())
		}
		cleanup, cc := context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
		closeStarted := time.Now()
		e := session.Close(cleanup)
		group.CloseDuration = time.Since(closeStarted)
		counts := session.LifecycleEvidence()
		group.ClientLifecycle = &counts
		cc()
		group.CloseCount = 1
		group.RestartCount = session.Restarts()
		group.State = session.State()
		clientSafe = e == nil && group.State == "Closed"
		group.ResourceJournal = session.Journal()
		r.ClientConfigs = append(r.ClientConfigs, session.ClientConfigEvidence()...)
		if e != nil {
			r.CleanupErrors = append(r.CleanupErrors, e.Error())
			group.Errors = append(group.Errors, e.Error())
			for i := range r.Cases {
				c := &r.Cases[i]
				if c.GroupID == g.ID && c.Diagnostic != nil && c.Status == report.Observed {
					c.Status = report.Error
					c.Errors = append(c.Errors, fmt.Sprintf("diagnostic group cleanup: %v", e))
				}
			}
		}
	} else {
		group.State = "Quarantined"
	}
	group.WallDuration = time.Since(groupStarted)
	r.Groups = append(r.Groups, group)
	return r
}
