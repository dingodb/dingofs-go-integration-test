package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"encoding/hex"
	"errors"
	"fmt"
	"sync/atomic"
	"syscall"
	"time"
)

const renameOverwriteRounds = 200
const renameOverwriteSize = 1024 * 1024

// RenameOverwriteAtomicity observes complete target reads while another client
// repeatedly replaces the target through rename. Each open may see any
// published version, but may never see a missing or mixed version.
func RenameOverwriteAtomicity(ctx context.Context, c *CaseContext) error {
	return renameOverwriteAtomicity(ctx, c, false)
}

// RemoteCacheRenameOverwriteAtomicity additionally measures an attributable
// remote-cache hit for the final renamed version on the independent reader.
func RemoteCacheRenameOverwriteAtomicity(ctx context.Context, c *CaseContext) error {
	if c == nil || c.Cache == nil || c.CacheEvidence == nil {
		return fmt.Errorf("remote cache observer and evidence are required")
	}
	return renameOverwriteAtomicity(ctx, c, true)
}

func renameOverwriteAtomicity(ctx context.Context, c *CaseContext, measureCache bool) error {
	return phasesRenameOverwriteAtomicity(ctx, c, renameOptions{measureCache: measureCache}, directMetadataPhase(ctx))
}

type renameOptions struct {
	measureCache bool
	strictReads  bool
}

func phasesRenameOverwriteAtomicity(ctx context.Context, c *CaseContext, opts renameOptions, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布并核验覆盖基线")
	if phaseErr != nil {
		return phaseErr
	}
	if opts.measureCache && (c == nil || c.Cache == nil || c.CacheEvidence == nil) {
		return fmt.Errorf("remote cache observer and evidence are required")
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterRenameReplace == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, writer metadata and checks are required")
	}
	window, err := c.observationWindow("")
	if err != nil {
		return err
	}
	rounds := c.paramInt("rounds", renameOverwriteRounds)
	size := c.paramSize("version_size", renameOverwriteSize)
	versions := make([][]byte, rounds+1)
	for i := range versions {
		versions[i], err = check.Payload(c.Seed, "rename-overwrite", uint64(i), 0, size)
		if err != nil {
			return err
		}
	}
	result, err := c.Client.WriteFile(ctx, c.paramString("target", "target"), versions[0])
	if err = operation("writer baseline", result, err); err != nil {
		return err
	}
	if err = c.Checks.Length("baseline-write-complete", int64(size), result.Bytes); err != nil {
		return err
	}
	baseline, read, elapsed, err := waitContent(ctx, c.Reader, c.paramString("target", "target"), versions[0], window, time.Now(), c.ConsistencyContract, "baseline", c.Observations)
	if err != nil {
		var mismatch *ConsistencyError
		if c.rule == Atomicity && errors.As(err, &mismatch) {
			return errors.Join(err, c.Checks.Bool("baseline-visible", true, false))
		}
		return err
	}
	if err = errors.Join(c.checkBoundary("baseline-visible", window, elapsed, read.Errno == 0 && bytes.Equal(baseline, versions[0])), c.Checks.Content("baseline-content", versions[0], baseline)); err != nil {
		return err
	}
	if read.Errno != 0 {
		return fmt.Errorf("baseline read errno=%d", read.Errno)
	}

	ctx, phaseErr = begin("并发改名覆盖与读端采样")
	if phaseErr != nil {
		return phaseErr
	}
	// All registered atomicity cases reject a single invalid concurrent read.
	strict := opts.strictReads || c.rule == Atomicity || c.ConsistencyContract != "final-consistency"
	readCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	ready := make(chan struct{})
	done := make(chan struct{})
	var writerActive atomic.Bool
	var latestRenameStarted atomic.Int32
	type observationResult struct {
		count, overlapping int
		bad                error
		observations       []report.VisibilityObservation
	}
	observed := make(chan observationResult, 1)
	go func() {
		out := observationResult{}
		defer func() { observed <- out }()
		start := time.Now()
		for {
			duringWrite := writerActive.Load()
			data, op, e := c.Reader.ReadFile(readCtx, c.paramString("target", "target"))
			// Include a rename that overlaps this read, even before its reply.
			// Freeze the bound before readiness can unblock the writer.
			latestPossibleVersion := int(latestRenameStarted.Load())
			if out.count == 0 {
				close(ready)
			}
			out.count++
			if duringWrite {
				out.overlapping++
			}
			if duringWrite && c.Observations != nil {
				digest := sha256.Sum256(data)
				out.observations = append(out.observations, report.VisibilityObservation{Phase: "concurrent-read", Attempt: out.overlapping, Elapsed: time.Since(start), Errno: op.Errno, Length: len(data), Digest: hex.EncodeToString(digest[:])})
			}
			if e != nil && readCtx.Err() != nil {
				return
			}
			if e != nil {
				out.bad = fmt.Errorf("reader transport: %w", e)
				return
			}
			if op.Errno == int(syscall.ENOENT) && strict {
				out.bad = fmt.Errorf("target disappeared during overwrite")
				return
			}
			if op.Errno != 0 && op.Errno != int(syscall.ENOENT) {
				out.bad = &TargetError{Op: "concurrent read", Errno: op.Errno}
				return
			}
			if (opts.strictReads || c.rule == Atomicity) && op.Bytes != int64(size) {
				out.bad = fmt.Errorf("concurrent read returned %d bytes, expected %d", op.Bytes, size)
				return
			}
			valid := false
			for generation, version := range versions {
				if bytes.Equal(data, version) {
					if generation > latestPossibleVersion && strict {
						out.bad = fmt.Errorf("reader observed unpublished version %d; latest rename started at read completion was %d", generation, latestPossibleVersion)
						return
					}
					valid = true
					break
				}
			}
			if !valid && strict {
				out.bad = fmt.Errorf("reader observed partial or mixed version: length=%d", len(data))
				return
			}
			select {
			case <-done:
				return
			case <-readCtx.Done():
				return
			default:
			}
		}
	}()
	select {
	case <-ready:
	case <-ctx.Done():
		cancel()
		<-observed
		return ctx.Err()
	}
	var writerErr error
	writerActive.Store(true)
	for i := 1; i <= rounds; i++ {
		if e := ctx.Err(); e != nil {
			writerErr = e
			break
		}
		result, e := c.Client.WriteFile(ctx, c.paramString("staged", "staged"), versions[i])
		if writerErr = operation("writer stage", result, e); writerErr != nil {
			break
		}
		if result.Bytes != int64(size) {
			writerErr = fmt.Errorf("short staged write: %d", result.Bytes)
			break
		}
		latestRenameStarted.Store(int32(i))
		result, e = c.WriterRenameReplace.RenameReplace(ctx, c.paramString("staged", "staged"), c.paramString("target", "target"))
		if writerErr = operation("writer rename overwrite", result, e); writerErr != nil {
			break
		}
	}
	published := time.Now()
	writerActive.Store(false)
	close(done)
	readerResult := <-observed
	if c.Observations != nil {
		*c.Observations = append(*c.Observations, readerResult.observations...)
	}
	if writerErr != nil {
		return writerErr
	}
	if readerResult.bad != nil {
		_ = c.Checks.Bool("concurrent-reads-recorded", true, false)
		return readerResult.bad
	}
	if err = errors.Join(c.Checks.Bool("concurrent-reads-recorded", true, true), requireOverlap(c, "concurrent-read-sampled", readerResult.overlapping > 0)); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验最终覆盖版本")
	if phaseErr != nil {
		return phaseErr
	}
	if err = finalConsistencyBarrierAt(ctx, c, "final", published); err != nil {
		return err
	}
	final, op, elapsed, err := waitPublishedContent(ctx, c.Reader, c.paramString("target", "target"), versions[rounds], window, time.Now(), c.ConsistencyContract, "final", c.Observations, versions[:rounds]...)
	if err != nil {
		var mismatch *ConsistencyError
		if c.rule == Atomicity && errors.As(err, &mismatch) {
			return errors.Join(err, c.Checks.Bool("final-visible", true, false))
		}
		return err
	}
	if err = errors.Join(c.checkBoundary("final-visible", window, elapsed, op.Errno == 0 && bytes.Equal(final, versions[rounds])), c.Checks.Length("final-length", int64(size), int64(len(final))), c.Checks.Content("final-content", versions[rounds], final)); err != nil {
		return err
	}
	if op.Errno != 0 {
		return fmt.Errorf("final read errno=%d", op.Errno)
	}
	if opts.measureCache {
		ctx, phaseErr = begin("测量最终版本的远端缓存命中")
		if phaseErr != nil {
			return phaseErr
		}

		copied := *c
		copied.CacheQuietPeriod = c.paramDuration("cache_quiet_period", c.CacheQuietPeriod)
		c = &copied
		pathErr := measureVisibilityCacheRead(ctx, c, c.paramString("target", "target"), versions[rounds], "cache-read-length", "cache-read-content", "cache-path", c.CacheEvidence)
		removed, cleanupErr := c.Client.Remove(ctx, c.paramString("target", "target"))
		return errors.Join(pathErr, operation("writer cleanup", removed, cleanupErr))
	}
	removed, err := c.Client.Remove(ctx, c.paramString("target", "target"))
	return operation("writer cleanup", removed, err)
}
