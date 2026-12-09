package runner

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/control"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/observation"
	"dingofs-test/internal/report"
	"path"
	"slices"
	"time"
)

func usesRemountRunner(task caseTask) bool {
	if task.Case.Execution.Clients.Mode == cases.WriterReaders {
		return false
	}
	if slices.Contains(task.Case.Execution.Capabilities, "client.remount") {
		return true
	}
	// A changed definition version falls back to RunAlone/Unreviewed,
	// but an already known lifecycle case still needs the remount runner.
	for key, policy := range casePolicies {
		if key.id == task.Case.ID && policy == clientLifecyclePolicy {
			return true
		}
	}
	return false
}

func afterLifecycleCase(task caseTask, outcome *caseOutcome, byRole map[string]environment.Resource, session *environment.Session) {
	if !usesRemountRunner(task) && task.Policy != clientLifecyclePolicy {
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
	if g.MutableTestFilesystem && g.DingoBinary != "" && caseNeedsFilesystemControl(testCase) {
		if len(g.MDS) != 1 {
			outcome.Result = pendingCaseResult(testCase.ID, g.ID, "control initialization requires one MDS")
			outcome.Result.Status = report.Error
			return outcome
		}
		controller, controlErr := control.New(control.Config{DingoBinary: g.DingoBinary, Namespace: path.Join("/", ".dingofs-test", runID, instanceID), Filesystem: g.Filesystem, MDS: g.MDS[0], OutputDir: output, SessionID: instanceID, Timeout: timeout})
		if controlErr != nil {
			outcome.Result = pendingCaseResult(testCase.ID, g.ID, "control initialization: "+controlErr.Error())
			outcome.Result.Status = report.Error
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
		outcome.Result = pendingCaseResult(testCase.ID, g.ID, err.Error())
		outcome.Result.Status = report.Error
		outcome.Result.InstanceID = instanceID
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
	} else if testCase.Execution.Clients.Mode == cases.WriterReader {
		writer, reader := byRole["client1"], byRole["client2"]
		var writerClient, readerClient environment.ClientSpec
		for _, client := range g.Clients {
			if client.Role == "client1" {
				writerClient = client
			} else if client.Role == "client2" {
				readerClient = client
			}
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
				result, eventFiles, cleanupErr = runRemountCase(ctx, helper, remoteEndpoint(g, writerClient), remoteEndpoint(g, readerClient), writerSpec, readerSpec, testCase, seed, g.ConsistencyWindow, g.ConsistencyContract, session, g.Profiles[writerClient.Profile].Writeback)
			} else {
				result, eventFiles, cleanupErr = runDualCase(ctx, helper, remoteEndpoint(g, writerClient), remoteEndpoint(g, readerClient), writerSpec, readerSpec, testCase, seed, g.ConsistencyWindow, g.ConsistencyContract, g.Lifecycle.WithDefaults().CleanupTimeout, options.FsyncExecution)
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
		if testCase.ID == "cache.local_stage_remote_fill_false_writeback_read" || testCase.ID == "cache.local_stage_remote_fill_true_writeback_read" {
			spec.CacheAPIPort = binding.DummyServerPort
		}
		spec.ExpectedIdentity = &client.Identity
		var events []executor.Event
		if testCase.Execution.JointMode != "" {
			result, events, cleanupErr = runJointNormalCase(ctx, helper, remoteEndpoint(g, binding), spec, testCase, seed, session, client)
		} else {
			result, events, cleanupErr = runCase(ctx, helper, remoteEndpoint(g, binding), spec, testCase, seed)
		}
		eventFiles = map[string][]executor.Event{"": events}
	} else {
		result = pendingCaseResult(testCase.ID, g.ID, "client-free cases require the cache-resource runner")
		result.Status = report.Error
	}
	result.GroupID = g.ID
	result.ConsistencyContract = g.ConsistencyContract
	outcome.Result, outcome.Events, outcome.CleanupErr = result, eventFiles, cleanupErr
	return outcome
}
