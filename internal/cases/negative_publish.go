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

// NegativeDentryRenamePublish primes a reader's absent-path lookup, then
// publishes a file by rename and verifies namespace, attributes and content.
// It measures observations after rename returns, not concurrent atomicity.
func NegativeDentryRenamePublish(ctx context.Context, c *CaseContext) error {
	return phasesNegativeDentryRenamePublish(ctx, c, directMetadataPhase(ctx))
}

func phasesNegativeDentryRenamePublish(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("查询尚未发布的目标")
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
	_, prime, err := c.ReaderMetadata.Stat(ctx, c.paramString("destination", "published"))
	if err != nil {
		return fmt.Errorf("reader negative lookup transport: %w", err)
	}
	if prime.Errno != 0 && prime.Errno != int(syscall.ENOENT) {
		return &TargetError{Op: "reader negative lookup", Errno: prime.Errno}
	}
	if c.Observations != nil {
		exists := prime.Errno == 0
		*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: "negative-prime", Attempt: 1, Errno: prime.Errno, Exists: &exists})
	}
	if err = c.Checks.Errno("reader-target-absent", int(syscall.ENOENT), prime.Errno); err != nil {
		return err
	}
	ctx, phaseErr = begin("写入暂存文件")
	if phaseErr != nil {
		return phaseErr
	}
	data, err := check.Payload(c.Seed, c.paramString("source", "staging"), 1, 0, c.paramSize("version_size", 65536))
	if err != nil {
		return err
	}
	written, err := c.Client.WriteFile(ctx, c.paramString("source", "staging"), data)
	if err = operation("writer staging write", written, err); err != nil {
		return err
	}
	if err = c.Checks.Length("write-complete", int64(len(data)), written.Bytes); err != nil {
		return err
	}
	source, sourceResult, err := c.WriterMetadata.Stat(ctx, c.paramString("source", "staging"))
	if err = operation("writer staging stat", sourceResult, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("writer-source-regular", true, !source.IsDir); err != nil {
		return err
	}
	ctx, phaseErr = begin("将暂存文件改名发布")
	if phaseErr != nil {
		return phaseErr
	}
	renamed, err := c.WriterMetadata.Rename(ctx, c.paramString("source", "staging"), c.paramString("destination", "published"))
	mutationDone := time.Now()
	if err = operation("writer publish rename", renamed, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("rename-complete", 0, renamed.Errno); err != nil {
		return err
	}

	ctx, phaseErr = begin("核验负目录项失效后的文件")
	if phaseErr != nil {
		return phaseErr
	}
	var oldExists, exists bool
	var meta executor.FileMetadata
	var actual []byte
	var names []string
	var elapsed time.Duration
	var readResult executor.OpResult
	var sourceRead executor.OpResult
	var progress visibilityProgress
	for attempt := 1; ; attempt++ {
		if err := waitBeforeObservation(ctx, c.ConsistencyContract, mutationDone, window); err != nil {
			return err
		}
		progress.begin(mutationDone)
		if err = ctx.Err(); err != nil {
			return err
		}
		_, oldResult, e := c.ReaderMetadata.Stat(ctx, c.paramString("source", "staging"))
		if e != nil {
			return fmt.Errorf("reader staging stat transport: %w", e)
		}
		if oldResult.Errno != 0 && oldResult.Errno != int(syscall.ENOENT) {
			return &TargetError{Op: "reader staging stat", Errno: oldResult.Errno}
		}
		oldExists = oldResult.Errno == 0
		var statResult executor.OpResult
		meta, statResult, e = c.ReaderMetadata.Stat(ctx, c.paramString("destination", "published"))
		if e != nil {
			return fmt.Errorf("reader published stat transport: %w", e)
		}
		if statResult.Errno != 0 && statResult.Errno != int(syscall.ENOENT) {
			return &TargetError{Op: "reader published stat", Errno: statResult.Errno}
		}
		exists = statResult.Errno == 0
		var dirResult executor.OpResult
		names, dirResult, e = c.ReaderMetadata.ReadDir(ctx)
		if e = operation("reader published readdir", dirResult, e); e != nil {
			return e
		}
		actual, readResult, e = c.Reader.ReadFile(ctx, c.paramString("destination", "published"))
		if e != nil {
			return fmt.Errorf("reader published read transport: %w", e)
		}
		if readResult.Errno != 0 && readResult.Errno != int(syscall.ENOENT) {
			return &TargetError{Op: "reader published read", Errno: readResult.Errno}
		}
		if readResult.Errno != 0 {
			actual = nil
		}
		_, sourceRead, e = c.Reader.ReadFile(ctx, c.paramString("source", "staging"))
		if e = appendReadResult("reader staging open", sourceRead, e); e != nil {
			return e
		}
		elapsed = time.Since(mutationDone)
		if c.Observations != nil {
			digest := sha256.Sum256(actual)
			oldValue, newValue := oldExists, exists
			*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: mutationDone.UnixNano(), RoundStartedElapsed: progress.roundStarted, Phase: "rename-publish", Attempt: attempt, Elapsed: elapsed, Errno: statResult.Errno, Exists: &newValue, OldExists: &oldValue, Names: slices.Clone(names), MetadataSize: meta.Size, Length: len(actual), Digest: hex.EncodeToString(digest[:])})
		}
		if readResult.Errno == 0 && c.ConsistencyContract != "final-consistency" {
			if err = checkVisibleContent(actual, data); err != nil {
				return errors.Join(err, c.Checks.Content("reader-target-content", data, actual))
			}
		}
		sourceAbsent := !oldExists && sourceRead.Errno == int(syscall.ENOENT)
		done, e := progress.advance(sourceAbsent && exists && !meta.IsDir && meta.Mode == source.Mode && meta.Size == int64(len(data)) && slices.Equal(names, []string{c.paramString("destination", "published")}) && readResult.Errno == 0 && bytes.Equal(actual, data), elapsed, window, c.ConsistencyContract)
		if e != nil {
			if sourceRead.Errno == 0 {
				return errors.Join(e, c.Checks.Errno("reader-source-open-absent", int(syscall.ENOENT), sourceRead.Errno))
			}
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
	if err = errors.Join(
		c.Checks.Duration("reader-publish-converged", window, elapsed),
		c.Checks.Bool("reader-source-absent", false, oldExists),
		c.Checks.Errno("reader-source-open-absent", int(syscall.ENOENT), sourceRead.Errno),
		c.Checks.Bool("reader-target-present", true, exists),
		c.Checks.Length("reader-target-size", int64(len(data)), meta.Size),
		c.Checks.Bool("reader-target-mode", true, exists && !meta.IsDir && meta.Mode == source.Mode),
		c.Checks.Bool("reader-target-directory", true, slices.Equal(names, []string{c.paramString("destination", "published")})),
		c.Checks.Errno("reader-target-open", 0, readResult.Errno),
		c.Checks.Length("reader-target-length", int64(len(data)), int64(len(actual))),
		c.Checks.Content("reader-target-content", data, actual),
	); err != nil {
		return fmt.Errorf("reader publication did not converge: %w", err)
	}
	ctx, phaseErr = begin("删除已发布文件")
	if phaseErr != nil {
		return phaseErr
	}
	removed, err := c.Client.Remove(ctx, c.paramString("destination", "published"))
	mutationDone = time.Now()
	if err = operation("writer published remove", removed, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("delete-complete", 0, removed.Errno); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验已发布路径消失")
	if phaseErr != nil {
		return phaseErr
	}
	exists, elapsed, err = waitDeleted(ctx, c.Reader, c.paramString("destination", "published"), window, mutationDone, c.ConsistencyContract, "delete", c.Observations)
	if err != nil {
		return err
	}
	return errors.Join(c.Checks.Duration("reader-delete-converged", window, elapsed), c.Checks.Bool("reader-deleted", false, exists))
}
