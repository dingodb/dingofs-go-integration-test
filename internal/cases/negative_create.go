package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"syscall"
	"time"
)

// NegativeDentryCreatePublish checks direct creation after a reader cached ENOENT.
func NegativeDentryCreatePublish(ctx context.Context, c *CaseContext) error {
	return phasesNegativeDentryCreatePublish(ctx, c, directMetadataPhase(ctx))
}

func phasesNegativeDentryCreatePublish(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("查询尚未创建的文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterMetadata == nil || c.ReaderMetadata == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, metadata clients and checks are required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	_, prime, err := c.ReaderMetadata.Stat(ctx, c.paramString("filename", "published"))
	if err != nil {
		return fmt.Errorf("reader negative stat transport: %w", err)
	}
	if prime.Errno != 0 && prime.Errno != int(syscall.ENOENT) {
		return &TargetError{Op: "reader negative stat", Errno: prime.Errno}
	}
	if c.Observations != nil {
		exists := prime.Errno == 0
		*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: "negative-prime", Attempt: 1, Errno: prime.Errno, Exists: &exists})
	}
	if err = c.Checks.Errno("reader-target-absent", int(syscall.ENOENT), prime.Errno); err != nil {
		return err
	}
	ctx, phaseErr = begin("写入并关闭目标文件")
	if phaseErr != nil {
		return phaseErr
	}
	data, err := check.Payload(c.Seed, c.paramString("filename", "published"), 1, 0, c.paramSize("version_size", 1<<20))
	if err != nil {
		return err
	}
	written, e := c.Client.WriteFile(ctx, c.paramString("filename", "published"), data)
	start := time.Now()
	if err = operation("writer create", written, e); err != nil {
		return err
	}
	if err = c.Checks.Length("write-complete", int64(len(data)), written.Bytes); err != nil {
		return err
	}
	source, sourceOp, e := c.WriterMetadata.Stat(ctx, c.paramString("filename", "published"))
	if err = operation("writer stat", sourceOp, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("writer-source-regular", true, !source.IsDir); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验新文件属性和内容")
	if phaseErr != nil {
		return phaseErr
	}
	var meta executor.FileMetadata
	var statOp, readOp executor.OpResult
	var names []string
	var actual []byte
	var elapsed time.Duration
	var progress visibilityProgress
	for attempt := 1; ; attempt++ {
		if err := waitBeforeObservation(ctx, c.ConsistencyContract, start, window); err != nil {
			return err
		}
		progress.begin(start)
		if err = ctx.Err(); err != nil {
			return err
		}
		meta, statOp, e = c.ReaderMetadata.Stat(ctx, c.paramString("filename", "published"))
		if e != nil {
			return fmt.Errorf("reader published stat transport: %w", e)
		}
		if statOp.Errno != 0 && statOp.Errno != int(syscall.ENOENT) {
			return &TargetError{Op: "reader published stat", Errno: statOp.Errno}
		}
		var dirOp executor.OpResult
		names, dirOp, e = c.ReaderMetadata.ReadDir(ctx)
		if err = operation("reader readdir", dirOp, e); err != nil {
			return err
		}
		actual, readOp, e = c.Reader.ReadFile(ctx, c.paramString("filename", "published"))
		if e != nil {
			return fmt.Errorf("reader published read transport: %w", e)
		}
		if readOp.Errno != 0 && readOp.Errno != int(syscall.ENOENT) {
			return &TargetError{Op: "reader published read", Errno: readOp.Errno}
		}
		if readOp.Errno != 0 {
			actual = nil
		}
		elapsed = time.Since(start)
		if c.Observations != nil {
			digest := sha256.Sum256(actual)
			exists := statOp.Errno == 0
			*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: progress.roundStarted, Phase: "create-publish", Attempt: attempt, Elapsed: elapsed, Errno: statOp.Errno, Exists: &exists, Names: slices.Clone(names), MetadataSize: meta.Size, Length: len(actual), Digest: hex.EncodeToString(digest[:])})
		}
		if readOp.Errno == 0 && c.ConsistencyContract != "final-consistency" {
			if err = checkVisibleWriteContent(actual, data); err != nil {
				return errors.Join(err, c.Checks.Content("reader-target-content", data, actual))
			}
		}
		done, e := progress.advance(statOp.Errno == 0 && !meta.IsDir && meta.Mode == source.Mode && meta.Size == int64(len(data)) && slices.Equal(names, []string{c.paramString("filename", "published")}) && readOp.Errno == 0 && bytes.Equal(actual, data), elapsed, window, c.ConsistencyContract)
		if e != nil {
			return e
		}
		if done {
			elapsed = progress.elapsed(elapsed)
			break
		}
		if err = pauseForVisibility(ctx, progress.remaining(elapsed, window)); err != nil {
			return err
		}
	}
	if err = errors.Join(c.Checks.Duration("reader-create-converged", window, elapsed), c.Checks.Bool("reader-target-present", true, statOp.Errno == 0), c.Checks.Length("reader-target-size", int64(len(data)), meta.Size), c.Checks.Bool("reader-target-mode", true, statOp.Errno == 0 && !meta.IsDir && meta.Mode == source.Mode), c.Checks.Bool("reader-target-directory", true, slices.Equal(names, []string{c.paramString("filename", "published")})), c.Checks.Errno("reader-target-open", 0, readOp.Errno), c.Checks.Length("reader-target-length", int64(len(data)), int64(len(actual))), c.Checks.Content("reader-target-content", data, actual)); err != nil {
		return fmt.Errorf("reader create publication did not converge: %w", err)
	}
	ctx, phaseErr = begin("删除并核验目标路径")
	if phaseErr != nil {
		return phaseErr
	}
	removed, e := c.Client.Remove(ctx, c.paramString("filename", "published"))
	start = time.Now()
	if err = operation("writer remove", removed, e); err != nil {
		return err
	}
	exists, elapsed, e := waitDeleted(ctx, c.Reader, c.paramString("filename", "published"), window, start, c.ConsistencyContract, "delete", c.Observations)
	if e != nil {
		return e
	}
	return errors.Join(c.Checks.Duration("reader-delete-converged", window, elapsed), c.Checks.Bool("reader-deleted", false, exists))
}
