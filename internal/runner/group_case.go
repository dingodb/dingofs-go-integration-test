package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/control"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/observation"
	"dingofs-test/internal/report"
	"path"
	"slices"
	"time"
)

func usesRemountRunner(task caseTask) bool {
	e := task.Case.Execution
	return e.Clients.Mode != cases.WriterReaders && slices.Contains(e.Capabilities, "client.remount")
}

func changesClientLifecycle(task caseTask) bool {
	return usesRemountRunner(task) || slices.Contains(task.Case.Execution.Capabilities, "client.role-restart")
}
func afterLifecycleCase(task caseTask, outcome *caseOutcome, byRole map[string]environment.Resource, session *environment.Session) {
	if !changesClientLifecycle(task) {
		return
	}
	outcome.SafetyErr = session.UnsafeReason()
	if outcome.SafetyErr != nil {
		return
	}
	for _, resource := range session.Resources() {
		byRole[resource.Role] = resource
	}
}

func executeGroupCase(ctx context.Context, task caseTask, cfg environment.Config, g environment.GroupSpec, byRole map[string]environment.Resource, options Options, output, runID string, seed uint64, session *environment.Session) (outcome caseOutcome) {
	helper, timeout := options.HelperPath, options.Timeout
	testCase := task.Case
	instanceID := task.InstanceID
	outcome = caseOutcome{Index: task.Index, InstanceID: instanceID, Policy: task.Policy}
	blocked := func(reason string) report.CaseResult {
		r := pendingFor(g.Draft, testCase.ID, g.ID, reason)
		r.Status = report.Error
		r.InstanceID, r.SessionID = instanceID, g.SessionID
		spec := executor.StartSpec{RunID: runID, SessionID: g.SessionID, InstanceID: instanceID, OutputDir: output}
		stepCtx, journal, err := newStepJournal(ctx, spec, testCase, nil)
		if err != nil {
			r.Errors = append(r.Errors, err.Error())
		}
		journal.finish(stepCtx, &r, false)
		return r
	}

	if g.MutableTestFilesystem && g.DingoBinary != "" && caseNeedsFilesystemControl(testCase) {
		if len(g.MDS) != 1 {
			outcome.Result = blocked("control initialization requires one MDS")
			return outcome
		}
		controller, controlErr := control.New(control.Config{DingoBinary: g.DingoBinary, Namespace: path.Join("/", ".dingofs-test", runID, instanceID), Filesystem: g.Filesystem, MDS: g.MDS[0], OutputDir: output, SessionID: instanceID, Timeout: timeout})
		if controlErr != nil {
			outcome.Result = blocked("control initialization: " + controlErr.Error())
			return outcome
		}
		ctx = withControlContext(ctx, controller)
		defer func() {
			restoreCtx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			if restoreErr := controller.Restore(restoreCtx); restoreErr != nil {
				session.Quarantine()
				outcome.SafetyErr = restoreErr
				outcome.Result.Status = report.Error
				outcome.Result.Errors = append(outcome.Result.Errors, "control restore: "+restoreErr.Error())
			}
		}()
	}
	if testCase.ID == "" {
		outcome.Result = report.CaseResult{Status: report.Error, Errors: []string{"unsupported case"}}
		return outcome
	}
	if _, err := validateCaseClients(testCase, g, byRole); err != nil {
		outcome.Result = blocked(err.Error())
		return outcome
	}
	if testCase.Execution.CacheMemberFault != "" && testCase.Execution.Clients.Mode != cases.NoClients {
		controller, ok := ctx.Value(jointCacheContextKey{}).(cachegroup.ProcessFaultController)
		if !ok || g.Mode != "managed" {
			outcome.Result = blocked("cache fault requires managed clients and an isolated recovering controller")
			return outcome
		}
		for _, client := range g.Clients {
			res := byRole[client.Role]
			if _, err := jointBinding(controller.Evidence().GroupName, res); !res.Owned || err != nil {
				outcome.Result = blocked("unverified owned client/cache binding for " + client.Role)
				return outcome
			}
		}
	}
	if err := checkConsistencyConditions(ctx, options, testCase, g, byRole); err != nil {
		if ctx.Err() != nil {
			outcome.Result = blocked(ctx.Err().Error())
		} else {
			outcome.Result = conditionResult(options, g, testCase.ID, err)
		}
		return outcome
	}
	beforeMetrics := collectCaseDiskMetrics(ctx, cfg, g, session.Resources(), testCase.ID, instanceID, "before")
	ctx = observation.WithCollector(ctx, func(sampleCtx context.Context, phase, role string) {
		resources := session.Resources()
		if role != "" {
			var selected []environment.Resource
			for _, r := range resources {
				if r.Role == role {
					selected = append(selected, r)
				}
			}
			resources = selected
		}
		beforeMetrics = append(beforeMetrics, collectCaseDiskMetrics(sampleCtx, cfg, g, resources, testCase.ID, instanceID, phase)...)
	})
	defer func() {
		metricsCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		outcome.Result.DiskMetrics = append(beforeMetrics, collectCaseDiskMetrics(metricsCtx, cfg, g, session.Resources(), testCase.ID, instanceID, "after")...)
	}()
	var result report.CaseResult
	var cleanupErr error
	var eventFiles map[string][]executor.Event
	if testCase.Execution.Clients.Mode == cases.WriterReaders {
		result, eventFiles, cleanupErr = runMultiCase(ctx, helper, g, byRole, output, runID, instanceID, timeout, testCase, seed, session)
	} else if testCase.Execution.Clients.Mode == cases.WriterReader || testCase.Execution.Clients.Mode == cases.SameMountCTO {
		writer, reader := byRole["client1"], byRole["client2"]
		var writerClient, readerClient environment.ClientSpec
		for _, client := range g.Clients {
			if client.Role == "client1" {
				writerClient = client
			} else if client.Role == "client2" {
				readerClient = client
			}
		}
		if testCase.Execution.Clients.Mode == cases.SameMountCTO {
			reader, readerClient = writer, writerClient
		}
		if readerClient.SubdirSourceRole != "" {
			result, eventFiles, cleanupErr = runSubdirCase(ctx, helper, g, session, writerClient, readerClient, writer, output, runID, instanceID, timeout, testCase, seed)
		} else {
			crossHost := writer.HostID != reader.HostID
			writerSpec := executor.StartSpec{RunID: runID, SessionID: g.SessionID, InstanceID: instanceID, ActorID: "client1", Mount: writer.Path, OutputDir: output, TestSubdir: g.TestSubdir, RequestTimeout: timeout, ExpectedMountID: writer.MountID, CrossHost: crossHost, CrossHostDirectoryMode: g.CrossHostDirectoryMode, CrossHostFileMode: g.CrossHostFileMode}
			readerSpec := executor.StartSpec{RunID: runID, SessionID: g.SessionID, InstanceID: instanceID, ActorID: "client2", Mount: reader.Path, OutputDir: output, TestSubdir: g.TestSubdir, RequestTimeout: timeout, ExpectedMountID: reader.MountID, JoinExisting: true, CrossHost: crossHost, CrossHostDirectoryMode: g.CrossHostDirectoryMode, CrossHostFileMode: g.CrossHostFileMode}
			writerSpec.ExpectedIdentity = &writer.Identity
			readerSpec.ExpectedIdentity = &reader.Identity
			if usesRemountRunner(task) {
				result, eventFiles, cleanupErr = runRemountCase(ctx, helper, remoteEndpoint(g, writerClient), remoteEndpoint(g, readerClient), writerSpec, readerSpec, testCase, seed, testCase.PublicationWindow(), testCase.Execution.Contract(), session, g.Profiles[writerClient.Profile].Writeback, g.Lifecycle.WithDefaults().CleanupTimeout)
			} else {
				policy, err := resolveReaderPolicy(ctx, options, testCase, g, readerClient, reader)
				if err != nil {
					if ctx.Err() != nil {
						outcome.Result = blocked(ctx.Err().Error())
					} else {
						outcome.Result = conditionResult(options, g, testCase.ID, err)
					}
					return outcome
				}
				result, eventFiles, cleanupErr = runDualCase(ctx, helper, remoteEndpoint(g, writerClient), remoteEndpoint(g, readerClient), writerSpec, readerSpec, testCase, seed, testCase.PublicationWindow(), testCase.Execution.Contract(), policy, g.Lifecycle.WithDefaults().CleanupTimeout, options.FsyncExecution)
				if policy.diagnosticErr != nil && result.Status == report.Fail {
					result.CTOExpiryControls = []report.CTOExpiryControl{{Mode: "setup", Status: report.Error, Detail: policy.diagnosticErr.Error()}}
				}
			}
		}
	} else if testCase.Execution.Clients.Mode == cases.SingleClient {
		var binding environment.ClientSpec
		for _, configured := range g.Clients {
			if configured.Role == "client1" {
				binding = configured
				break
			}
		}
		client := byRole["client1"]
		spec := executor.StartSpec{RunID: runID, SessionID: g.SessionID, InstanceID: instanceID, ActorID: "client1", Mount: client.Path, OutputDir: output, TestSubdir: g.TestSubdir, RequestTimeout: timeout, ExpectedMountID: client.MountID}
		if testCase.Execution.CacheReadProfile == "local-expiry-cto" || testCase.Definition.Parameters["cache_clear_wait"] != "" {
			spec.CacheAPIPort = binding.DummyServerPort
		}
		spec.ExpectedIdentity = &client.Identity
		if posix.IsSingleClientIO(testCase.ID) || cases.IsBasicIO(testCase.ID) || testCase.ID == "fs.metadata_single" || testCase.ID == "fs.metadata_errno" || testCase.ID == "fs.hardlink_failure_integrity" || testCase.ID == "fs.rename_nonempty_integrity" || testCase.ID == "fs.open_offsets_eof" {
			spec.MetadataCase = testCase.ID
		}
		var events []executor.Event
		if testCase.Execution.JointMode != "" {
			result, events, cleanupErr = runJointNormalCase(ctx, helper, remoteEndpoint(g, binding), spec, testCase, seed, session, client)
		} else {
			result, events, cleanupErr = runCase(ctx, helper, remoteEndpoint(g, binding), spec, testCase, seed)
		}
		eventFiles = map[string][]executor.Event{"": events}
	} else {
		result = blocked("client-free cases require the cache-resource runner")
	}
	result.GroupID = g.ID
	if len(testCase.Execution.ConsistencyContracts) == 1 {
		result.ConsistencyContract = testCase.Execution.Contract()
		result.PublicationWindow = testCase.PublicationWindow()
		if result.CTOPolicy != nil && result.CTOPolicy.WindowS > 0 {
			result.ConsistencyContract = cases.CacheExpiry
		}
	}
	outcome.Result, outcome.Events, outcome.CleanupErr = result, eventFiles, cleanupErr
	return outcome
}
