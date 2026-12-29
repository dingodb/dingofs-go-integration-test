package runner

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/observation"
	"dingofs-test/internal/report"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

func runRemountCase(ctx context.Context, helper string, writerEndpoint, readerEndpoint executor.RemoteEndpoint, writerSpec, readerSpec executor.StartSpec, testCase cases.Case, seed uint64, window time.Duration, contract string, session *environment.Session, writerWriteback bool, cleanupTimeout time.Duration) (report.CaseResult, map[string][]executor.Event, error) {
	ledger, _ := check.New(testCase.Spec)
	ctx, journal, journalErr := newStepJournal(ctx, writerSpec, testCase, ledger)
	dispatched := false
	var observations []report.VisibilityObservation
	var remountEvidence *report.RemountEvidence
	crashMode := cases.CrashBoundary(testCase.ID) != ""
	diagnosticMode := cases.CrashDiagnosticBoundary(testCase.ID) != ""
	var diagnostic *report.CrashDiagnostic
	if diagnosticMode {
		diagnostic = &report.CrashDiagnostic{Boundary: cases.CrashDiagnosticBoundary(testCase.ID)}
	}
	recoveryMode := testCase.ID == "data.writeback_restart_recovery"
	randomRemount := testCase.ID == cases.RandomOverwriteRemount || testCase.ID == cases.RandomOverwriteDrained
	deferReclaim := crashMode || randomRemount
	freshMode := testCase.ID == "data.writeback_remote_persistence" || testCase.ID == cases.RandomOverwriteDrained
	var recoveryStageBefore uint64
	var recoveryGap string
	var uploadedBefore []string
	var trace stageTrace
	defer trace.close()
	var trackedKeys, handoffKeys []string
	finish := func(err error) report.CaseResult {
		r := ledger.Finish()
		addCaseMetadata(&r, testCase)
		r.ID, r.InstanceID, r.SessionID = testCase.ID, writerSpec.InstanceID, writerSpec.SessionID
		r.Observations = observations
		r.StageFiles = trace.evidence
		r.Remount = remountEvidence
		r.Diagnostic = diagnostic
		if err == nil && recoveryGap != "" {
			err = &cases.InconclusiveError{Reason: recoveryGap}
		}
		r = applyCaseError(r, err)
		if diagnosticMode && r.Status == report.Pass {
			if diagnostic.Completed {
				r.Status = report.Observed
			} else {
				r.Status = report.Inconclusive
			}
		}
		journal.finish(ctx, &r, dispatched)
		return r
	}
	if journalErr != nil {
		return finish(journalErr), nil, nil
	}
	if session == nil {
		return finish(fmt.Errorf("managed session required")), nil, nil
	}
	writer, err := executor.StartOnEndpoint(ctx, helper, writerEndpoint, writerSpec)
	if err != nil {
		return finish(err), nil, err
	}
	reader, err := executor.StartOnEndpoint(ctx, helper, readerEndpoint, readerSpec)
	if err != nil {
		writer.Retain()
		clean, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		ce := writer.Close(clean)
		cancel()
		return finish(err), map[string][]executor.Event{"writer-before": writer.Events()}, errors.Join(err, ce)
	}
	var nextWriter, nextReader *executor.Supervisor
	var token string
	faultAttempted := false
	closeOldHelpers := func(ownerCtx context.Context) error {
		started := time.Now()
		var closed error
		for _, helper := range []*executor.Supervisor{reader, writer} {
			clean, cancel := context.WithTimeout(context.WithoutCancel(ownerCtx), 5*time.Second)
			if faultAttempted && (helper == writer || readerEndpoint.Host == "") {
				closed = errors.Join(closed, helper.AbortRetained(clean))
			} else {
				closed = errors.Join(closed, helper.Close(clean))
			}
			cancel()
		}
		if faultAttempted && remountEvidence != nil {
			crash := remountEvidence.Crash
			if crash.HelpersShutdown == "" {
				crash.HelpersShutdown = "SIGKILL-owned-local-helpers"
				if readerEndpoint.Host != "" {
					crash.HelpersShutdown = "SIGKILL-owned-writer-helper; graceful-remote-reader-close"
				}
				crash.HelpersCloseDuration = time.Since(started)
				crash.HelpersExited = closed == nil
			}
		}
		return closed
	}
	captureBaseline := func(ctx context.Context) {
		recoveryGap = "missing original writer for stage baseline"
		for _, resource := range session.Resources() {
			if resource.Role != "client1" {
				continue
			}
			base, err := trace.capture(ctx, writerEndpoint, resource, "writer-before-publish")
			if err != nil {
				recoveryGap = err.Error()
			} else if len(base.Pending) != 0 {
				recoveryGap = "writer stage not empty before publish"
			} else {
				recoveryGap, uploadedBefore = "", base.Uploaded
			}
			break
		}
	}

	prepareOwnership := func(ctx context.Context) error {
		if token != "" {
			return fmt.Errorf("ownership already prepared")
		}
		token = ID()
		marker, e := writer.WriteFileSyncOpen(ctx, ".owner", []byte(token))
		if e != nil || marker.Errno != 0 || marker.Bytes != int64(len(token)) {
			return fmt.Errorf("write remount ownership marker: result=%+v error=%w", marker, e)
		}
		released, e := writer.ReleaseFile(ctx)
		if e != nil || released.Errno != 0 {
			return fmt.Errorf("release fsynced remount ownership marker: result=%+v error=%w", released, e)
		}
		if freshMode && randomRemount {
			// Exclude the ownership marker from the upload delta.
			if _, e = waitStageDrained(ctx, writer); e != nil {
				return &cases.InconclusiveError{Reason: e.Error()}
			}
			captureBaseline(ctx)
		}
		return nil
	}
	toEvidence := func(resource environment.Resource) report.ClientLifecycleIdentity {
		return report.ClientLifecycleIdentity{MountPath: resource.Path, PID: resource.PID, StartToken: resource.StartToken, MountID: resource.MountID, Source: resource.Identity.Source, HostID: resource.HostID}
	}
	restartCore := func(ctx context.Context, expected []byte, manifest []cases.ExpectedFile) (cases.Client, bool, error) {
		var e error
		if randomRemount && (token == "" || len(manifest) != 2) {
			return nil, false, fmt.Errorf("missing random remount marker or manifest")
		}
		if !crashMode && !randomRemount {
			if e = prepareOwnership(ctx); e != nil {
				return nil, false, e
			}
		}
		before := session.Resources()
		oldByRole := map[string]environment.Resource{}
		for _, r := range before {
			oldByRole[r.Role] = r
		}
		if crashMode {
			if readerEndpoint.Host != "" && (oldByRole["client1"].HostID == "" || oldByRole["client2"].HostID == "" || oldByRole["client1"].HostID == oldByRole["client2"].HostID) {
				return nil, false, fmt.Errorf("mixed crash acceptance requires distinct verified writer and reader hosts")
			}
			if token == "" || len(expected) == 0 {
				return nil, false, fmt.Errorf("crash ownership or oracle unavailable")
			}
			cache, err := ownedCacheIdentity(oldByRole["client1"].CacheDir)
			if err != nil {
				return nil, false, err
			}
			crash := &report.ClientCrashEvidence{Signal: "SIGKILL", Target: toEvidence(oldByRole["client1"]), StartedAt: time.Now().UTC(), CacheBefore: cache}
			remountEvidence = &report.RemountEvidence{BeforeWriter: toEvidence(oldByRole["client1"]), BeforeReader: toEvidence(oldByRole["client2"]), Crash: crash, CacheMode: "reuse-writer-cache", CacheBefore: oldByRole["client1"].CacheDir}
			faultAttempted = true
			e = session.CrashWriter(ctx)
			crash.FaultDuration = time.Since(crash.StartedAt)
			if e != nil {
				session.HoldCleanup(e)
				return nil, false, e
			}
			exited := time.Now().UTC()
			crash.ExitedAt = &exited
		}
		if recoveryMode {
			// Refresh the payload after the independent reader baseline. The
			// visibility wait can outlast the entire original upload.
			name := testCase.Definition.Parameters["filename"]
			if name == "" {
				name = "payload"
			}
			base, baseErr := trace.capture(ctx, writerEndpoint, oldByRole["client1"], "before-rewrite")
			if baseErr != nil {
				return nil, false, &cases.InconclusiveError{Reason: baseErr.Error()}
			}
			written, writeErr := writer.WriteFile(ctx, name, expected)
			if writeErr != nil || written.Errno != 0 || written.Bytes != int64(len(expected)) {
				return nil, false, fmt.Errorf("pre-restart rewrite: result=%+v error=%v", written, writeErr)
			}
			stage, e := trace.capture(ctx, writerEndpoint, oldByRole["client1"], "before-restart")
			if e != nil {
				return nil, false, &cases.InconclusiveError{Reason: e.Error()}
			}
			trackedKeys = selectStageKeys(stage.Pending, base.Pending, false)
			recoveryStageBefore = uint64(len(trackedKeys))
			if recoveryStageBefore == 0 {
				recoveryGap = "no newly staged payload block before writer restart"
			}
			observation.Capture(ctx, "before-restart", "client1")
		} else if freshMode {
			if _, e = waitStageDrained(ctx, writer); e != nil {
				return nil, false, &cases.InconclusiveError{Reason: e.Error()}
			}
			// Zero pending blocks alone can also mean that no upload occurred.
			if recoveryGap == "" {
				after, err := trace.capture(ctx, writerEndpoint, oldByRole["client1"], "writer-drained")
				if err != nil {
					recoveryGap = err.Error()
				} else if !confirmedStageUpload(uploadedBefore, after) {
					recoveryGap = "no confirmed new writer PUT with an empty stage before remount"
				}
			}
		}
		reader.Retain()
		writer.Retain()
		closeErr := closeOldHelpers(ctx)
		if closeErr != nil {
			session.HoldCleanup(closeErr)
			return nil, false, closeErr
		}
		restartStarted := time.Now()
		if recoveryMode {
			e = session.RestartObservingWriterCache(ctx, func(ctx context.Context) {
				stage, err := trace.capture(ctx, writerEndpoint, oldByRole["client1"], "old-writer-stopped")
				if err != nil {
					recoveryGap = err.Error()
					return
				}
				handoffKeys = selectStageKeys(trackedKeys, stage.Pending, true)
				if len(trackedKeys) > 0 && len(handoffKeys) == 0 {
					recoveryGap = "tracked blocks no longer staged after old writer stopped; no replay handoff"
				}
			})
		} else if crashMode {
			e = session.RestartReusingWriterCache(ctx)
		} else {
			e = session.Restart(ctx)
		}
		if crashMode {
			remountEvidence.Crash.RestartDuration = time.Since(restartStarted)
		}
		if e != nil {
			return nil, false, e
		}
		after := session.Resources()
		if e = validatePreparedManagedPair(after); e != nil {
			session.HoldCleanup(e)
			return nil, false, e
		}
		if e = validateRestartReplaced(before, after, testCase.ID); e != nil {
			session.HoldCleanup(e)
			return nil, false, e
		}
		newByRole := map[string]environment.Resource{}
		for _, r := range before {
			oldByRole[r.Role] = r
		}
		for _, r := range after {
			newByRole[r.Role] = r
		}
		w, r := newByRole["client1"], newByRole["client2"]
		if (recoveryMode || crashMode) && w.CacheDir != oldByRole["client1"].CacheDir || freshMode && w.CacheDir == oldByRole["client1"].CacheDir {
			e = fmt.Errorf("writer cache directory did not follow remount mode")
			session.HoldCleanup(e)
			return nil, false, e
		}
		var crash *report.ClientCrashEvidence
		if crashMode {
			crash = remountEvidence.Crash
			cache, err := ownedCacheIdentity(w.CacheDir)
			if err == nil {
				crash.CacheAfter = &cache
			}
			if err != nil || cache != crash.CacheBefore {
				e = fmt.Errorf("writer cache identity changed: %v", err)
				session.HoldCleanup(e)
				return nil, false, e
			}
		}
		remountEvidence = &report.RemountEvidence{BeforeWriter: toEvidence(oldByRole["client1"]), BeforeReader: toEvidence(oldByRole["client2"]), AfterWriter: toEvidence(w), AfterReader: toEvidence(r), Crash: crash}
		if randomRemount {
			remountEvidence.CacheMode = "fresh-on-close"
			remountEvidence.CacheBefore, remountEvidence.CacheAfter = oldByRole["client1"].CacheDir, w.CacheDir
			remountEvidence.ReaderCacheBefore, remountEvidence.ReaderCacheAfter = oldByRole["client2"].CacheDir, r.CacheDir
		}
		if recoveryMode || freshMode || crashMode {
			remountEvidence.CacheBefore, remountEvidence.CacheAfter = oldByRole["client1"].CacheDir, w.CacheDir
			if recoveryMode || crashMode {
				remountEvidence.CacheMode = "reuse-writer-cache"
				if recoveryMode {
					remountEvidence.StageBefore = &recoveryStageBefore
				}
			} else {
				remountEvidence.CacheMode = "fresh-after-stage-drain"
				zero := uint64(0)
				remountEvidence.StageBefore = &zero
			}
		}
		writerSpec.Mount, writerSpec.ExpectedMountID, writerSpec.ExpectedIdentity = w.Path, w.MountID, &w.Identity
		writerSpec.Reclaim = true
		writerSpec.ReclaimToken = token
		if len(manifest) > 0 {
			writerSpec.ReclaimFiles = make([]posix.FileClaim, len(manifest))
			for i, claim := range manifest {
				writerSpec.ReclaimFiles[i] = posix.FileClaim{Name: claim.Name, Size: claim.Size, SHA256: claim.SHA256}
			}
			writerSpec.ReclaimSHA256, writerSpec.ReclaimSize = "", 0
		} else {
			name := testCase.Definition.Parameters["filename"]
			if name == "" {
				name = "payload"
			}
			setReclaimExpected(&writerSpec, name, expected)
		}
		nextWriterSpec := writerSpec
		if deferReclaim {
			// Avoid reading either file in the writer reclaim handshake.
			// Cleanup ownership is acquired only after the fresh reader has verified it.
			nextWriterSpec.Reclaim, nextWriterSpec.JoinExisting = false, true
		}
		nextWriter, e = executor.StartOnEndpoint(ctx, helper, writerEndpoint, nextWriterSpec)
		if deferReclaim && nextWriter != nil {
			nextWriter.Retain()
		}
		if e != nil {
			session.HoldCleanup(e)
			return nil, false, e
		}
		if recoveryMode || freshMode || crashMode && writerWriteback {
			stageStarted := time.Now()
			var after uint64
			observedAfter := false
			if crashMode {
				after, e = waitStageDrained(ctx, nextWriter)
			} else if freshMode {
				after, e = readStageBlocks(ctx, nextWriter)
			}
			if recoveryMode {
				observation.Capture(ctx, "after-restart", "client1")
				// Only a successful PUT in the replacement PID's own log proves
				// that it replayed a block carried across the stop boundary.
				until := time.Now().Add(2 * time.Minute)
				for {
					actual, err := trace.capture(ctx, writerEndpoint, w, "replacement-writer")
					if err != nil {
						recoveryGap = err.Error()
						break
					}
					after = uint64(len(actual.Pending))
					observedAfter = true
					if len(handoffKeys) == 0 || (after == 0 && len(selectStageKeys(handoffKeys, actual.Uploaded, true)) == len(handoffKeys)) {
						break
					}
					if ctx.Err() != nil || time.Now().After(until) {
						recoveryGap = "replacement writer replay not confirmed for all handed-off blocks"
						break
					}
					select {
					case <-ctx.Done():
					case <-time.After(time.Second):
					}
				}
			}
			if e == nil && (!recoveryMode || observedAfter) {
				remountEvidence.StageAfter = &after
			}
			if crashMode {
				remountEvidence.Crash.StageDrainDuration = time.Since(stageStarted)
			}
			if e != nil {
				session.HoldCleanup(e)
				return nil, false, &cases.InconclusiveError{Reason: e.Error()}
			}
			if freshMode && after != 0 {
				e = fmt.Errorf("fresh writer cache unexpectedly contains staged blocks")
				session.HoldCleanup(e)
				return nil, false, e
			}
		}
		readerSpec.Mount, readerSpec.ExpectedMountID, readerSpec.ExpectedIdentity = r.Path, r.MountID, &r.Identity
		nextReader, e = executor.StartOnEndpoint(ctx, helper, readerEndpoint, readerSpec)
		if e != nil {
			nextWriter.Retain()
			session.HoldCleanup(e)
			return nil, false, e
		}
		return nextReader, true, nil
	}
	restart := func(ctx context.Context, expected []byte) (cases.Client, bool, error) {
		return restartCore(ctx, expected, nil)
	}
	restartFiles := func(ctx context.Context, files []cases.ExpectedFile) (cases.Client, bool, error) {
		return restartCore(ctx, nil, files)
	}
	verifyStarted := time.Time{}
	wrappedRestart := func(ctx context.Context, expected []byte) (cases.Client, bool, error) {
		r, changed, e := restart(ctx, expected)
		if e == nil {
			verifyStarted = time.Now()
		}
		return r, changed, e
	}
	if freshMode && !randomRemount {
		captureBaseline(ctx)
	}
	dispatched = true
	err = testCase.Run(ctx, attachControlContext(ctx, &cases.CaseContext{Client: writer, Reader: reader, WriterMetadata: writer, ReaderMetadata: reader, PrepareRecovery: prepareOwnership, WriterSync: writer, WriterDataSync: writer, WriterUnsynced: writer, Diagnostic: diagnostic, WriterBoundary: writer, ReaderBoundary: reader, Checks: ledger, Seed: seed, ConsistencyWindow: window, ConsistencyContract: contract, Observations: &observations, Remount: wrappedRestart, RemountFiles: restartFiles}))
	if crashMode && !verifyStarted.IsZero() {
		remountEvidence.Crash.VerifyDuration = time.Since(verifyStarted)
	}
	if err != nil {
		writer.Retain()
		if nextWriter != nil {
			nextWriter.Retain()
		}
	}
	clean, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	var cleanup error
	if nextReader != nil {
		e := nextReader.Close(clean)
		if e != nil {
			if nextWriter != nil {
				nextWriter.Retain()
			}
			session.HoldCleanup(e)
		}
		cleanup = errors.Join(cleanup, e)
	}
	if nextWriter != nil {
		e := nextWriter.Close(clean)
		if e != nil {
			session.HoldCleanup(e)
		}
		cleanup = errors.Join(cleanup, e)
	}
	oldCleanup := closeOldHelpers(ctx)
	if oldCleanup != nil {
		session.HoldCleanup(oldCleanup)
	}
	cleanup = errors.Join(cleanup, oldCleanup)
	cancel()
	var reclaimEvents []executor.Event
	if deferReclaim && !diagnosticMode && err == nil && cleanup == nil && nextWriter != nil && session.UnsafeReason() == nil {
		// The reclaim handshake verifies the complete payload on a potentially
		// cold mount. Budget it separately from closing existing helpers.
		clean, cancel := context.WithTimeout(context.Background(), min(cleanupTimeout, time.Minute))
		reclaimer, e := executor.StartOnEndpoint(clean, helper, writerEndpoint, writerSpec)
		if e == nil {
			e = reclaimer.Close(clean)
			reclaimEvents = reclaimer.Events()
		}
		if e != nil {
			session.HoldCleanup(e)
		}
		cleanup = errors.Join(cleanup, e)
		cancel()
	}
	events := map[string][]executor.Event{"writer-before": writer.Events(), "reader-before": reader.Events()}
	if nextWriter != nil {
		events["writer-after"] = nextWriter.Events()
	}
	if nextReader != nil {
		events["reader-after"] = nextReader.Events()
	}
	if reclaimEvents != nil {
		events["writer-reclaim"] = reclaimEvents
	}
	if diagnosticMode && cleanup != nil {
		err = errors.Join(err, fmt.Errorf("diagnostic cleanup: %w", cleanup))
	}
	result := finish(err)
	if diagnosticMode && cleanup != nil {
		result.Status = report.Error
	}
	return result, events, cleanup
}

func validateRestartReplaced(before, after []environment.Resource, caseID string) error {
	oldByRole, newByRole := map[string]environment.Resource{}, map[string]environment.Resource{}
	for _, resource := range before {
		oldByRole[resource.Role] = resource
	}
	for _, resource := range after {
		newByRole[resource.Role] = resource
	}
	for _, role := range []string{"client1", "client2"} {
		old, oldOK := oldByRole[role]
		newer, newOK := newByRole[role]
		if !oldOK || !newOK || newer.PID == 0 || newer.StartToken == "" || old.PID == newer.PID && old.StartToken == newer.StartToken {
			return fmt.Errorf("restart did not replace both client processes")
		}
		if old.HostID != newer.HostID || old.Identity.Source != newer.Identity.Source || old.Identity.Root != newer.Identity.Root {
			return fmt.Errorf("restart changed client host or filesystem identity")
		}
		if cases.CrashBoundary(caseID) != "" && (old.Path == newer.Path || old.Identity.Source != newer.Identity.Source || old.HostID != newer.HostID || role == "client2" && old.CacheDir == newer.CacheDir) {
			return fmt.Errorf("crash recovery requires replacement mounts and a fresh reader cache on the same host/filesystem")
		}
		if caseID == cases.RandomOverwriteRemount || caseID == cases.RandomOverwriteDrained {
			// The kernel can reuse mount IDs. Require replacement processes plus
			// fresh per-role paths, rejecting even a swap of the two old caches.
			if !old.Owned || !newer.Owned || old.PID == 0 || old.StartToken == "" || old.MountID == 0 || newer.MountID == 0 || old.Identity.Source == "" || old.HostID == "" || old.Path == "" || newer.Path == "" || newer.CacheDir == "" || old.CacheDir == "" {
				return fmt.Errorf("incomplete remount identity for %s", role)
			}
			for _, prev := range before {
				if prev.HostID == newer.HostID && (prev.Path == newer.Path || prev.CacheDir == newer.CacheDir) {
					return fmt.Errorf("reused mount or cache for %s", role)
				}
			}
			other := newByRole["client1"]
			if role == "client2" && newer.HostID == other.HostID && newer.CacheDir == other.CacheDir {
				return fmt.Errorf("shared replacement cache")
			}
		}
		if caseID == "data.chunk_boundary_partial_overwrite" && (old.Path == newer.Path || old.Identity.Source != newer.Identity.Source || old.CacheDir == newer.CacheDir) {
			return fmt.Errorf("restart did not replace both client processes")
		}
	}
	return nil
}

// Bind reclaim ownership to the same input-derived expected content and filename
// used by the case, including the deferred reclaim after crash verification.
func setReclaimExpected(spec *executor.StartSpec, name string, expected []byte) {
	digest := sha256.Sum256(expected)
	spec.ReclaimFiles = []posix.FileClaim{{Name: name, Size: int64(len(expected)), SHA256: hex.EncodeToString(digest[:])}}
	spec.ReclaimSHA256, spec.ReclaimSize = "", 0
}
