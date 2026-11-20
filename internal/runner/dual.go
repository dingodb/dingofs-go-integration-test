package runner

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"time"
)

func runDualCase(ctx context.Context, helper string, writerEndpoint, readerEndpoint executor.RemoteEndpoint, writerSpec, readerSpec executor.StartSpec, testCase cases.Case, seed uint64, window time.Duration, contract string, cleanupTimeout time.Duration) (report.CaseResult, map[string][]executor.Event, error) {
	ledger, _ := check.New(testCase.Spec)
	var pathEvidence cachepath.Evidence
	var baselineEvidence cachepath.Evidence
	var observations []report.VisibilityObservation
	finish := func(err error) report.CaseResult {
		r := ledger.Finish()
		addCaseMetadata(&r, testCase)
		r.ID = testCase.ID
		r.InstanceID = writerSpec.InstanceID
		r.SessionID = writerSpec.SessionID
		r.Observations = observations
		if pathEvidence.Status != "" {
			r.CachePath = &pathEvidence
		}
		if baselineEvidence.Status != "" {
			r.CachePathBaseline = &baselineEvidence
		}
		return applyCaseError(r, err)
	}
	writer, err := executor.StartOnEndpoint(ctx, helper, writerEndpoint, writerSpec)
	if err != nil {
		var residual *executor.ResidualError
		if errors.As(err, &residual) {
			return finish(err), nil, residual
		}
		return finish(err), nil, nil
	}
	reader, err := executor.StartOnEndpoint(ctx, helper, readerEndpoint, readerSpec)
	if err != nil {
		var residual *executor.ResidualError
		if errors.As(err, &residual) {
			writer.Retain()
		}
		clean, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		cleanupErr := writer.Close(clean)
		cancel()
		if errors.As(err, &residual) {
			cleanupErr = errors.Join(cleanupErr, residual)
		}
		return finish(err), map[string][]executor.Event{"client1": writer.Events()}, cleanupErr
	}
	err = testCase.Run(ctx, attachControlContext(ctx, &cases.CaseContext{Clients: map[string]cases.Client{"client1": writer, "client2": reader}, Client: writer, Reader: reader, WriterMetadata: writer, WriterRenameReplace: writer, ReaderMetadata: reader, WriterMutation: writer, WriterMode: writer, WriterCTOMutation: writer, WriterBoundary: writer, ReaderBoundary: reader, ReaderCTO: reader, WriterAppend: writer, WriterSync: writer, WriterDirectory: writer, ReaderDirectory: reader, Cache: reader, Checks: ledger, Seed: seed, ConsistencyWindow: window, ConsistencyContract: contract, Observations: &observations, CacheEvidence: &pathEvidence, BaselineCacheEvidence: &baselineEvidence}))
	if err != nil {
		writer.Retain()
	}
	clean, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	readerClose := reader.Close(clean)
	cancel()
	if readerClose != nil {
		writer.Retain()
	}
	// Reader cleanup and termination must not consume the writer's budget.
	clean, cancel = context.WithTimeout(context.Background(), cleanupTimeout)
	writerClose := writer.Close(clean)
	cancel()
	events := map[string][]executor.Event{"client1": writer.Events(), "client2": reader.Events()}
	return finish(err), events, errors.Join(readerClose, writerClose)
}
