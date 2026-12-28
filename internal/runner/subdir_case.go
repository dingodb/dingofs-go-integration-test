package runner

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"path"
	"strings"
	"time"
)

func mkdirSubdirView(ctx context.Context, writer *executor.Supervisor, subdir string) error {
	current := ""
	for _, part := range strings.Split(subdir, "/") {
		current = path.Join(current, part)
		result, err := writer.Mkdir(ctx, current)
		if err != nil || result.Errno != 0 {
			return errors.Join(err, errors.New("create Case subdirectory view failed"))
		}
	}
	return nil
}

func runSubdirCase(ctx context.Context, helper string, g environment.GroupSpec, session *environment.Session, writerClient, readerClient environment.ClientSpec, writerResource environment.Resource, output, runID, instanceID string, timeout time.Duration, testCase cases.Case, seed uint64) (report.CaseResult, map[string][]executor.Event, error) {
	ledger, _ := check.New(testCase.Spec)
	writerSpec := executor.StartSpec{RunID: runID, SessionID: g.SessionID, InstanceID: instanceID, ActorID: "client1", Mount: writerResource.Path, OutputDir: output, TestSubdir: g.TestSubdir, RequestTimeout: timeout, ExpectedMountID: writerResource.MountID, ExpectedIdentity: &writerResource.Identity}
	ctx, journal, journalErr := newStepJournal(ctx, writerSpec, testCase, ledger)
	dispatched := false
	var observations []report.VisibilityObservation
	var pathEvidence, baselineEvidence cachepath.Evidence
	finish := func(err error) report.CaseResult {
		r := ledger.Finish()
		addCaseMetadata(&r, testCase)
		r.ID, r.InstanceID, r.SessionID = testCase.ID, instanceID, g.SessionID
		r.Observations = observations
		r = applyCaseError(r, err)
		journal.finish(ctx, &r, dispatched)
		return r
	}
	if journalErr != nil {
		return finish(journalErr), nil, nil
	}
	writer, err := executor.StartOnEndpoint(ctx, helper, remoteEndpoint(g, writerClient), writerSpec)
	if err != nil {
		return finish(err), nil, err
	}
	if err = mkdirSubdirView(ctx, writer, readerClient.Subdir); err != nil {
		writer.Retain()
		_ = writer.Close(context.Background())
		return finish(err), map[string][]executor.Event{"client1": writer.Events()}, err
	}
	effectiveSubdir := path.Join(".dingofs-test", runID, instanceID, readerClient.Subdir)
	readerResource, err := session.StartDeferredRole(ctx, readerClient.Role, effectiveSubdir)
	if err != nil {
		writer.Retain()
		_ = writer.Close(context.Background())
		return finish(err), map[string][]executor.Event{"client1": writer.Events()}, err
	}
	readerSpec := executor.StartSpec{RunID: runID, SessionID: g.SessionID, InstanceID: instanceID, ActorID: "client2", Mount: readerResource.Path, OutputDir: output, RequestTimeout: timeout, ExpectedMountID: readerResource.MountID, ExpectedIdentity: &readerResource.Identity, OperationViewRoot: true}
	reader, err := executor.StartOnEndpoint(ctx, helper, remoteEndpoint(g, readerClient), readerSpec)
	if err != nil {
		writer.Retain()
		_ = session.StopRole(context.Background(), readerClient.Role)
		_ = writer.Close(context.Background())
		return finish(err), map[string][]executor.Event{"client1": writer.Events()}, err
	}
	readerEvents := []executor.Event{}
	remount := func(remountCtx context.Context, _ []byte) (cases.Client, bool, error) {
		clean, cancel := context.WithTimeout(context.WithoutCancel(remountCtx), g.Lifecycle.WithDefaults().CleanupTimeout)
		closeErr := reader.Close(clean)
		cancel()
		readerEvents = append(readerEvents, reader.Events()...)
		if closeErr != nil {
			return nil, false, closeErr
		}
		clean, cancel = context.WithTimeout(context.WithoutCancel(remountCtx), g.Lifecycle.WithDefaults().CleanupTimeout)
		stopErr := session.StopRole(clean, readerClient.Role)
		cancel()
		if stopErr != nil {
			return nil, false, stopErr
		}
		readerResource, startErr := session.StartDeferredRole(remountCtx, readerClient.Role, effectiveSubdir)
		if startErr != nil {
			return nil, false, startErr
		}
		readerSpec.Mount = readerResource.Path
		readerSpec.ExpectedMountID = readerResource.MountID
		readerSpec.ExpectedIdentity = &readerResource.Identity
		reader, startErr = executor.StartOnEndpoint(remountCtx, helper, remoteEndpoint(g, readerClient), readerSpec)
		if startErr != nil {
			return nil, false, startErr
		}
		return reader, true, nil
	}
	caseContext := &cases.CaseContext{Clients: map[string]cases.Client{"client1": writer, "client2": reader}, Client: writer, Reader: reader, WriterMetadata: writer, WriterRenameReplace: writer, ReaderMetadata: reader, WriterMutation: writer, WriterMode: writer, WriterCTOMutation: writer, WriterBoundary: writer, ReaderBoundary: reader, ReaderCTO: reader, WriterAppend: writer, WriterSync: writer, WriterDirectory: writer, ReaderDirectory: reader, Cache: reader, Checks: ledger, Seed: seed, ConsistencyWindow: testCase.PublicationWindow(), ConsistencyContract: testCase.Execution.Contract(), Observations: &observations, CacheEvidence: &pathEvidence, BaselineCacheEvidence: &baselineEvidence}
	if testCase.ID == "mount_subdir.remount_persistence" {
		caseContext.Remount = remount
	}
	dispatched = true
	err = testCase.Run(ctx, attachControlContext(ctx, caseContext))
	if err != nil {
		writer.Retain()
	}
	clean, cancel := context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
	readerClose := reader.Close(clean)
	cancel()
	if readerClose != nil {
		writer.Retain()
	}
	clean, cancel = context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
	readerStop := session.StopRole(clean, readerClient.Role)
	cancel()
	if readerStop != nil {
		writer.Retain()
	}
	clean, cancel = context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
	writerClose := writer.Close(clean)
	cancel()
	readerEvents = append(readerEvents, reader.Events()...)
	return finish(err), map[string][]executor.Event{"client1": writer.Events(), "client2": readerEvents}, errors.Join(readerClose, readerStop, writerClose)
}
