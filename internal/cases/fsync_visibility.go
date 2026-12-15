package cases

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type seededSyncWriter interface {
	WriteSeededSyncOpen(context.Context, string, uint64, int) (executor.OpResult, error)
}

// ValidateFsyncExecution accepts the default operation path and opt-in actor stages.
func ValidateFsyncExecution(mode string) error {
	switch mode {
	case "", "operations", "stages":
		return nil
	default:
		return fmt.Errorf("invalid fsync execution %q (expected operations or stages)", mode)
	}
}

// FsyncVisibility verifies a complete cross-client read after fsync while
// the writer's descriptor remains open.
func FsyncVisibility(ctx context.Context, c *CaseContext) (err error) {
	return fsyncVisibilityPhases(ctx, c, directDataPhases(ctx))
}

func fsyncVisibilityPhases(ctx context.Context, c *CaseContext, begin workflowBegin) (err error) {
	var phaseErr error
	ctx, phaseErr = begin("写入并同步保留句柄")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterSync == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, sync writer and checks are required")
	}
	if err := ValidateFsyncExecution(c.FsyncExecution); err != nil {
		return err
	}
	staged := c.FsyncExecution == "stages"
	stageWriter, _ := c.WriterSync.(seededSyncWriter)
	if staged && (stageWriter == nil || c.ReaderCTO == nil) {
		return fmt.Errorf("staged fsync requires a seeded writer and a first-open digest reader")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	path := c.paramString("filename", "payload")
	data, err := check.Payload(c.Seed, path, 1, 0, c.paramSize("version_size", 4<<20))
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	write := report.PhaseRecord{Phase: "sync-open", State: "intent", ActorID: "client1", TaskID: "write_sync", Path: path}
	read := report.PhaseRecord{Phase: "reader-open", State: "intent", ActorID: "client2", TaskID: "read", Path: path}
	if staged {
		write.TaskID, read.TaskID = "write_seeded_sync_open", "digest_first_open"
	}
	if err := c.recordFsyncPhase(write); err != nil {
		return err
	}
	var written executor.OpResult
	if staged {
		written, err = stageWriter.WriteSeededSyncOpen(ctx, path, c.Seed, len(data))
	} else {
		written, err = c.WriterSync.WriteFileSyncOpen(ctx, path, data)
	}
	syncedAt := time.Now()
	err = operation("writer fsync", written, err)
	if err == nil {
		defer func() { err = errors.Join(err, c.releaseFsyncFile(ctx, path)) }()
		err = c.Checks.Length("fsync-write-complete", int64(len(data)), written.Bytes)
	}
	if err = c.finishFsyncPhase(write, written, "", err); err != nil {
		return err
	}
	ctx, phaseErr = begin("从独立读端打开并校验")
	if phaseErr != nil {
		return phaseErr
	}
	// Production final observations and actor stages both open the reader
	// exactly once, after the publication window.
	contract := c.ConsistencyContract
	if staged {
		contract = "final-consistency"
	}
	if err = waitBeforeObservation(ctx, contract, syncedAt, window); err != nil {
		return err
	}
	if err = c.recordFsyncPhase(read); err != nil {
		return err
	}
	if contract == "final-consistency" {
		return c.observeFsyncFile(ctx, read, data, syncedAt, window, staged)
	}
	// Other contracts are retained for older operation-level callers.
	actual, result, elapsed, err := waitContent(ctx, c.Reader, path, data, window, syncedAt, c.ConsistencyContract, "after-fsync", c.Observations)
	if err == nil {
		err = errors.Join(
			c.Checks.Duration("reader-converged", window, elapsed),
			c.Checks.Length("reader-length", int64(len(data)), int64(len(actual))),
			c.Checks.Content("reader-content", data, actual),
		)
	}
	var digest string
	if actual != nil {
		digest = fmt.Sprintf("%x", sha256.Sum256(actual))
	}
	return c.finishFsyncPhase(read, result, digest, err)
}

func (c *CaseContext) observeFsyncFile(ctx context.Context, phase report.PhaseRecord, expected []byte, syncedAt time.Time, window time.Duration, staged bool) error {
	var data []byte
	var digest string
	var size int64
	var result executor.OpResult
	var err error
	ctx = executor.WithOperationTrace(ctx, "after-fsync", 1, syncedAt)
	begin := time.Since(syncedAt)
	if staged {
		digest, size, result, err = c.ReaderCTO.DigestFirstOpen(ctx, phase.Path)
	} else {
		data, result, err = c.Reader.ReadFile(ctx, phase.Path)
		size = int64(len(data))
		if err == nil && result.Errno == 0 {
			digest = fmt.Sprintf("%x", sha256.Sum256(data))
		}
	}
	elapsed := time.Since(syncedAt)
	if c.Observations != nil {
		*c.Observations = append(*c.Observations, report.VisibilityObservation{
			Phase: "after-fsync", Attempt: 1, PhaseStartedUnixNano: syncedAt.UnixNano(),
			RoundStartedElapsed: begin, Elapsed: elapsed, Errno: result.Errno, Length: int(size), Digest: digest,
		})
	}
	if err = operation("reader after fsync", result, err); err == nil {
		want := fmt.Sprintf("%x", sha256.Sum256(expected))
		correct := size == int64(len(expected)) && digest == want
		progress := visibilityProgress{roundStarted: begin}
		_, consistencyErr := progress.advance(correct, elapsed, window, "final-consistency")
		durationErr := c.Checks.Duration("reader-converged", window, progress.elapsed(elapsed))
		lengthErr := c.Checks.Length("reader-length", int64(len(expected)), size)
		var contentErr error
		if staged {
			contentErr = c.Checks.Digest("reader-content", want, digest, int64(len(expected)), size)
		} else {
			contentErr = c.Checks.Content("reader-content", expected, data)
		}
		err = errors.Join(consistencyErr, durationErr, lengthErr, contentErr)
	}
	return c.finishFsyncPhase(phase, result, digest, err)
}

func (c *CaseContext) recordFsyncPhase(p report.PhaseRecord) error {
	if c.RecordPhase == nil {
		return nil
	}
	return c.RecordPhase(p)
}

func (c *CaseContext) finishFsyncPhase(p report.PhaseRecord, result executor.OpResult, digest string, err error) error {
	p.State = "succeeded"
	p.Bytes, p.Errno, p.Digest = result.Bytes, result.Errno, digest
	if err != nil {
		p.State, p.Error = "failed", err.Error()
		if errors.Is(err, executor.ErrMutationUnknown) {
			p.State = "unknown"
		}
	}
	return errors.Join(err, c.recordFsyncPhase(p))
}

func (c *CaseContext) releaseFsyncFile(ctx context.Context, path string) error {
	p := report.PhaseRecord{Phase: "release", State: "intent", ActorID: "client1", TaskID: "release_file", Path: path}
	journalErr := c.recordFsyncPhase(p)
	timeout := c.CleanupTimeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	r, err := c.WriterSync.ReleaseFile(clean)
	return errors.Join(journalErr, c.finishFsyncPhase(p, r, "", operation("writer release", r, err)))
}
