package runner

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"fmt"
	"time"
)

func runMultiCase(ctx context.Context, helper string, g environment.GroupSpec, resources map[string]environment.Resource, output, runID, instanceID string, timeout time.Duration, testCase cases.Case, seed uint64, session *environment.Session) (report.CaseResult, map[string][]executor.Event, error) {
	ledger, _ := check.New(testCase.Spec)
	journalSpec := executor.StartSpec{RunID: runID, SessionID: g.SessionID, InstanceID: instanceID, OutputDir: output}
	ctx, journal, journalErr := newStepJournal(ctx, journalSpec, testCase, ledger)
	dispatched := false
	var observations []report.VisibilityObservation
	var pathEvidence cachepath.Evidence
	var boundaries []report.CacheBoundary
	var trace stageTrace
	defer trace.close()
	finish := func(err error) report.CaseResult {
		r := ledger.Finish()
		addCaseMetadata(&r, testCase)
		r.ID = testCase.ID
		r.InstanceID = instanceID
		r.SessionID = g.SessionID
		r.Observations = observations
		if pathEvidence.Status != "" {
			r.CachePath = &pathEvidence
		}
		r.CacheBoundaries = boundaries
		r.StageFiles = trace.evidence
		r = applyCaseError(r, err)
		journal.finish(ctx, &r, dispatched)
		return r
	}
	if journalErr != nil {
		return finish(journalErr), nil, nil
	}
	clients := map[string]environment.ClientSpec{}
	available := make([]string, 0, len(g.Clients))
	for _, client := range g.Clients {
		available = append(available, client.Role)
	}
	roles, bindErr := testCase.Execution.Clients.BindRoles(available)
	if bindErr != nil {
		return finish(bindErr), nil, nil
	}
	crossHost := false
	for _, client := range g.Clients {
		clients[client.Role] = client
		crossHost = crossHost || resources[client.Role].HostID != resources["client1"].HostID
	}
	for _, role := range roles {
		b, err := readerCacheBoundaries(ctx, testCase.ID, g, clients[role], resources[role])
		if err != nil {
			return finish(err), nil, nil
		}
		boundaries = append(boundaries, b...)
	}
	started := map[string]*executor.Supervisor{}
	startSpecs := map[string]executor.StartSpec{}
	caseClients := map[string]cases.Client{}
	ownerRole := "client1"
	events := map[string][]executor.Event{}
	var runErr, cleanupErr error
	for _, role := range roles {
		resource := resources[role]
		spec := executor.StartSpec{RunID: runID, SessionID: g.SessionID, InstanceID: instanceID, ActorID: role, Mount: resource.Path, OutputDir: output, TestSubdir: g.TestSubdir, RequestTimeout: timeout, ExpectedMountID: resource.MountID, ExpectedIdentity: &resource.Identity, JoinExisting: role != "client1", CrossHost: crossHost, CrossHostDirectoryMode: g.CrossHostDirectoryMode, CrossHostFileMode: g.CrossHostFileMode}
		if posix.IsAtomicRace(testCase.ID) || testCase.ID == posix.CloseHistory || posix.IsTripleIO(testCase.ID) || testCase.ID == "data.pwrite_history" || testCase.ID == "meta.rmdir_create_race" || testCase.ID == "meta.rename_unlink_race" || testCase.ID == "meta.publish_peer_changes" {
			spec.MetadataCase = testCase.ID
		}
		switch testCase.ID {
		case "meta.exclusive_create_race", "meta.warm_exclusive_create", "meta.mkdir_race", "meta.file_directory_race", "meta.parallel_create_unlink", "meta.parallel_rename":
			spec.AllowSharedMutation = role == "client2"
		}
		spec.AllowWriterHandoff = testCase.ID == "data.writeback_stale_stage_no_replay" && role == "client3"
		startSpecs[role] = spec
		supervisor, err := executor.StartOnEndpoint(ctx, helper, remoteEndpoint(g, clients[role]), spec)
		if err != nil {
			runErr = err
			var residual *executor.ResidualError
			if errors.As(err, &residual) {
				cleanupErr = residual
			}
			break
		}
		started[role] = supervisor
		caseClients[role] = supervisor
	}
	if runErr == nil {
		prepareOwnerTransfer := func(ctx context.Context, token string, expected []byte) error {
			b := started["client3"]
			if b == nil || !startSpecs["client3"].AllowWriterHandoff || ownerRole != "client1" {
				return fmt.Errorf("no eligible new writer")
			}
			return b.PrepareWriterHandoff(ctx, token, fmt.Sprintf("%x", sha256.Sum256(expected)), int64(len(expected)))
		}
		transferOwner := func(ctx context.Context, from, to, token string, expected []byte) (cases.Client, error) {
			if from != ownerRole || from == to || to == "client2" || started[to] == nil || len(expected) == 0 || token == "" || session == nil {
				return nil, fmt.Errorf("invalid multi-client ownership transfer %q to %q", from, to)
			}
			started[from].Retain()
			if err := started[from].Close(ctx); err != nil {
				session.HoldCleanup(err)
				return nil, err
			}
			if startSpecs[to].AllowWriterHandoff {
				err := started[to].ActivateWriterHandoff(ctx, token, fmt.Sprintf("%x", sha256.Sum256(expected)), int64(len(expected)))
				if err != nil {
					session.HoldCleanup(err)
					return nil, err
				}
				ownerRole = to
				return started[to], nil
			}
			if err := started[to].Close(ctx); err != nil {
				session.HoldCleanup(err)
				return nil, err
			}
			spec := startSpecs[to]
			spec.JoinExisting, spec.Reclaim = false, true
			digest := sha256.Sum256(expected)
			spec.ReclaimToken, spec.ReclaimSHA256, spec.ReclaimSize = token, fmt.Sprintf("%x", digest), int64(len(expected))
			client, err := executor.StartOnEndpoint(ctx, helper, remoteEndpoint(g, clients[to]), spec)
			if err != nil {
				session.HoldCleanup(err)
				return nil, err
			}
			started[to], caseClients[to], ownerRole = client, client, to
			return client, nil
		}
		stopClient := func(ctx context.Context, role string) error {
			if role == ownerRole || role == "client2" || started[role] == nil || session == nil {
				return errors.New("only a non-owner client may be stopped during a multi-client case")
			}
			if err := started[role].Close(ctx); err != nil {
				session.HoldCleanup(err)
				return err
			}
			return session.StopRole(ctx, role)
		}
		var baseKeys, trackedKeys []string
		stageCheckpoint := func(ctx context.Context, phase string) (uint64, error) {
			s, e := trace.capture(ctx, remoteEndpoint(g, clients["client1"]), resources["client1"], phase)
			if e != nil {
				return 0, e
			}
			switch phase {
			case "before-rewrite":
				baseKeys = s.Pending
			case "before-transfer":
				trackedKeys = selectStageKeys(s.Pending, baseKeys, false)
			case "after-v2-publish":
				trackedKeys = selectStageKeys(selectStageKeys(s.Pending, trackedKeys, true), s.Uploaded, false)
			case "old-writer-stopped":
				if len(selectStageKeys(trackedKeys, s.Uploaded, true)) != len(trackedKeys) || len(selectStageKeys(trackedKeys, s.Pending, true)) != 0 {
					return 0, nil
				}
			default:
				return 0, fmt.Errorf("unknown stage checkpoint %q", phase)
			}
			return uint64(len(trackedKeys)), nil
		}
		restartClient := func(ctx context.Context, role string) (cases.Client, error) {
			if role == ownerRole || started[role] == nil || session == nil {
				return nil, fmt.Errorf("cannot restart role %q", role)
			}
			if err := started[role].Close(ctx); err != nil {
				session.HoldCleanup(err)
				return nil, err
			}
			resource, err := session.RestartRole(ctx, role, true)
			if err != nil {
				return nil, err
			}
			spec := startSpecs[role]
			spec.Mount, spec.ExpectedMountID, spec.ExpectedIdentity = resource.Path, resource.MountID, &resource.Identity
			client, err := executor.StartOnEndpoint(ctx, helper, remoteEndpoint(g, clients[role]), spec)
			if err != nil {
				session.HoldCleanup(err)
				return nil, err
			}
			events[role+"-before-remount"] = started[role].Events()
			started[role], caseClients[role] = client, client
			return client, nil
		}
		freshRead := func(ctx context.Context, role string, phase int) (executor.HistoryRead, error) {
			v, trace, readErr, closeErr := started[role].ReadHistoryOnEndpoint(ctx, helper, remoteEndpoint(g, clients[role]), g.Lifecycle.WithDefaults().CleanupTimeout)
			events[fmt.Sprintf("%s-read-%02d", role, phase)] = trace
			cleanupErr = errors.Join(cleanupErr, closeErr)
			return v, errors.Join(readErr, closeErr)
		}
		dispatched = true
		runErr = testCase.Run(ctx, attachControlContext(ctx, &cases.CaseContext{CacheEvidence: &pathEvidence, FreshHistoryRead: freshRead, Clients: caseClients, Client: caseClients["client1"], Reader: caseClients["client2"], StopClient: stopClient, StageFileCheckpoint: stageCheckpoint, PrepareOwnerTransfer: prepareOwnerTransfer, TransferOwner: transferOwner, RestartClient: restartClient, Checks: ledger, Seed: seed, CacheBoundaries: boundaries, ConsistencyWindow: testCase.PublicationWindow(), ConsistencyContract: testCase.Execution.Contract(), Observations: &observations}))
	}
	if runErr != nil && started[ownerRole] != nil {
		started[ownerRole].Retain()
		// The creator owns the pinned child. Preserve it with the owner's
		// directory when retaining a failed race for diagnosis.
		if testCase.ID == "meta.rmdir_create_race" && started["client2"] != nil {
			started["client2"].Retain()
		}
	}
	// Joiners never own the shared directory. Close all of them before its owner,
	// using a separate cleanup budget for each helper.
	cleanupRoles := make([]string, 0, len(roles))
	for i := len(roles) - 1; i >= 0; i-- {
		if roles[i] != ownerRole {
			cleanupRoles = append(cleanupRoles, roles[i])
		}
	}
	cleanupRoles = append(cleanupRoles, ownerRole)
	for _, role := range cleanupRoles {
		supervisor := started[role]
		if supervisor == nil {
			continue
		}
		clean, cancel := context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
		err := supervisor.Close(clean)
		cancel()
		cleanupErr = errors.Join(cleanupErr, err)
		if err != nil && started[ownerRole] != nil {
			started[ownerRole].Retain()
		}
		events[role] = supervisor.Events()
	}
	return finish(runErr), events, cleanupErr
}
