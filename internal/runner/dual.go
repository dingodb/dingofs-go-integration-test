package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"time"
)

func runDualCase(ctx context.Context, helper string, writerEndpoint, readerEndpoint executor.RemoteEndpoint, writerSpec, readerSpec executor.StartSpec, testCase cases.Case, seed uint64, window time.Duration, contract string, cleanupTimeout time.Duration, fsyncExecution string) (report.CaseResult, map[string][]executor.Event, error) {
	ledger, _ := check.New(testCase.Spec)
	ctx, journal, journalErr := newStepJournal(ctx, writerSpec, testCase, ledger)
	dispatched := false
	var cachePhases []cachepath.JointPhaseEvidence
	var nodeReads []cachegroup.NodeReadEvidence
	var pathEvidence cachepath.Evidence
	var baselineEvidence cachepath.Evidence
	var observations []report.VisibilityObservation
	var phases *phaseJournal
	finish := func(err error) report.CaseResult {
		r := ledger.Finish()
		addCaseMetadata(&r, testCase)
		r.ID = testCase.ID
		r.InstanceID = writerSpec.InstanceID
		r.SessionID = writerSpec.SessionID
		r.Observations = observations
		r.JointPhases = cachePhases
		r.NodeReads = nodeReads
		if pathEvidence.Status != "" {
			r.CachePath = &pathEvidence
		}
		if baselineEvidence.Status != "" {
			r.CachePathBaseline = &baselineEvidence
		}
		r = applyCaseError(r, err)
		if testCase.ID == "data.fsync_visibility" {
			r.FsyncExecution = fsyncExecution
		}
		if phases != nil {
			phases.finish(&r, err)
		}
		journal.finish(ctx, &r, dispatched)
		return r
	}
	if journalErr != nil {
		return finish(journalErr), nil, nil
	}
	var err error
	if testCase.ID == "data.fsync_visibility" {
		phases, err = newPhaseJournal(writerSpec, testCase.ID)
		if err != nil {
			return finish(err), nil, nil
		}
	}
	if testCase.ID == "metadata.creation_mask" || testCase.ID == "metadata.group_mask" || testCase.ID == "metadata.setgid_directory" {
		writerSpec.MetadataCase = testCase.ID
	}
	writer, err := phases.startActor(ctx, helper, writerEndpoint, writerSpec)
	if writer == nil {
		var residual *executor.ResidualError
		if errors.As(err, &residual) {
			return finish(err), nil, residual
		}
		return finish(err), nil, nil
	}
	var reader *executor.Supervisor
	if err == nil {
		if testCase.ID == "metadata.denied_mutations" || testCase.ID == "metadata.alias_permission" || testCase.ID == "metadata.replace_permission" {
			readerSpec.MetadataCase = testCase.ID
		}
		reader, err = phases.startActor(ctx, helper, readerEndpoint, readerSpec)
	}
	var startupResidual error
	if err != nil {
		var residual *executor.ResidualError
		if errors.As(err, &residual) {
			startupResidual = residual
		}
	} else {
		c := &cases.CaseContext{
			Clients: map[string]cases.Client{"client1": writer, "client2": reader}, Client: writer, Reader: reader,
			WriterMetadata: writer, WriterRenameReplace: writer, ReaderMetadata: reader,
			WriterMutation: writer, WriterMode: writer, WriterCTOMutation: writer,
			WriterBoundary: writer, ReaderBoundary: reader, ReaderCTO: reader,
			WriterAppend: writer, WriterSync: writer, WriterDirectory: writer, ReaderDirectory: reader, Cache: reader,
			Checks: ledger, Seed: seed, ConsistencyWindow: window, ConsistencyContract: contract,
			NodeReads: &nodeReads, JointPhases: &cachePhases, Observations: &observations, CacheEvidence: &pathEvidence, BaselineCacheEvidence: &baselineEvidence,
		}
		if phases != nil {
			c.RecordPhase, c.FsyncExecution, c.CleanupTimeout = phases.record, fsyncExecution, cleanupTimeout
		}
		dispatched = true
		err = testCase.Run(ctx, attachControlContext(ctx, c))
	}
	if err != nil && (reader != nil || startupResidual != nil) {
		writer.Retain()
	}
	events := make(map[string][]executor.Event)
	var readerClose error
	if reader != nil {
		readerClose = phases.closeActor(readerSpec.ActorID, cleanupTimeout, reader.Close)
		events["client2"] = reader.Events()
		if readerClose != nil {
			writer.Retain()
		}
	}
	// Reader cleanup and termination must not consume the writer's budget.
	writerClose := phases.closeActor(writerSpec.ActorID, cleanupTimeout, func(clean context.Context) error {
		if phases != nil && phases.err != nil {
			writer.Retain()
		}
		return writer.Close(clean)
	})
	events["client1"] = writer.Events()
	cleanupErr := errors.Join(startupResidual, readerClose, writerClose)
	return finish(err), events, cleanupErr
}
