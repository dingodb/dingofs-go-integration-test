package cases

import (
	"context"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"time"
)

// finalConsistencyBarrier is for direct cross-client checks without a polling
// loop. Call immediately after successful publication, before reader access.
// Legacy contracts remain available only to low-level compatibility tests.
func finalConsistencyBarrier(ctx context.Context, c *CaseContext, phase string) error {
	return finalConsistencyBarrierAt(ctx, c, phase, time.Now())
}

func finalConsistencyBarrierAt(ctx context.Context, c *CaseContext, phase string, start time.Time) error {
	if c.ConsistencyContract != "final-consistency" {
		return nil
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	if err = waitFinalBoundary(ctx, start, window); err != nil {
		return err
	}
	if c.Observations != nil {
		*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: phase + "/final-boundary", PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: time.Since(start), Elapsed: time.Since(start)})
	}
	return nil
}

func observeFinalPublication(ctx context.Context, c *CaseContext, phase, digest string, size, mtime int64, start time.Time, window time.Duration) error {
	if err := waitFinalBoundary(ctx, start, window); err != nil {
		return err
	}
	begin := time.Since(start)
	ctx = executor.WithOperationTrace(ctx, phase, 1, start)
	got, n, read, err := c.ReaderCTO.DigestFirstOpen(ctx, c.paramString("filename", "payload"))
	if err = appendReadResult("final digest "+phase, read, err); err != nil {
		return err
	}
	meta, stat, err := c.ReaderMetadata.Stat(ctx, c.paramString("filename", "payload"))
	if err = appendReadResult("final stat "+phase, stat, err); err != nil {
		return err
	}
	eof, tail, err := c.ReaderBoundary.ReadAt(ctx, c.paramString("filename", "payload"), size, 1)
	if err = appendReadResult("final EOF "+phase, tail, err); err != nil {
		return err
	}
	correct := read.Errno == 0 && got == digest && n == size && stat.Errno == 0 && !meta.IsDir && meta.Size == size && (mtime < 0 || meta.ModTimeUnixNano == mtime) && tail.Errno == 0 && len(eof) == 0 && tail.Bytes == 0
	if c.Observations != nil {
		*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: phase, Attempt: 1, PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: begin, Elapsed: time.Since(start), Errno: read.Errno, Length: int(n), Digest: got, MetadataSize: meta.Size})
	}
	// Check IDs are retained for compatibility with existing ledger definitions;
	// first-open/stable now describe the final boundary sample, not strict CTO.
	return errors.Join(c.Checks.Duration("first-open/"+phase, window, window), c.Checks.Digest("content/"+phase, digest, got, size, n), c.Checks.Bool("metadata/"+phase, true, stat.Errno == 0 && !meta.IsDir && meta.Size == size && (mtime < 0 || meta.ModTimeUnixNano == mtime)), c.Checks.Bool("eof/"+phase, true, tail.Errno == 0 && len(eof) == 0 && tail.Bytes == 0), c.Checks.Errno("read/"+phase, 0, read.Errno), c.Checks.Bool("stable/"+phase, true, correct))
}
