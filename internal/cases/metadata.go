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

// RenameVisibility 验证双客户端对 rename 前后目录项、属性和内容的一致观察。
// 步骤：写端建立 old，读端核对基线；写端改名为 new，读端按契约检查旧名消失、
// 新名的大小、权限、内容及目录清单；删除 new 后检查读端不再可见。
// 判定：任何一项超出约定窗口仍不一致为 FAIL，执行或传输错误为 ERROR。
func RenameVisibility(ctx context.Context, c *CaseContext) error {
	return phasesRenameVisibility(ctx, c, directMetadataPhase(ctx))
}

func phasesRenameVisibility(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建并核验改名前基线")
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
	data, err := check.Payload(c.Seed, c.paramString("source", "old"), 1, 0, c.paramSize("version_size", 65536))
	if err != nil {
		return err
	}
	written, err := c.Client.WriteFile(ctx, c.paramString("source", "old"), data)
	mutationDone := time.Now()
	if err = operation("writer create", written, err); err != nil {
		return err
	}
	if err = c.Checks.Length("write-complete", int64(len(data)), written.Bytes); err != nil {
		return err
	}
	writerSource, writerStatResult, err := c.WriterMetadata.Stat(ctx, c.paramString("source", "old"))
	if err = operation("writer source stat", writerStatResult, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("writer-source-regular", true, !writerSource.IsDir); err != nil {
		return err
	}
	var actual []byte
	var read executor.OpResult
	var baseline executor.FileMetadata
	var names []string
	var baselineErrno int
	var statResult, dirResult executor.OpResult
	var baselineElapsed time.Duration
	var baselineProgress visibilityProgress
	for attempt := 1; ; attempt++ {
		if err := waitBeforeObservation(ctx, c.ConsistencyContract, mutationDone, window); err != nil {
			return err
		}
		baselineProgress.begin(mutationDone)
		roundStarted := time.Since(mutationDone)
		ctx := executor.WithOperationTrace(ctx, "baseline-metadata", attempt, mutationDone)
		if err = ctx.Err(); err != nil {
			return err
		}
		baseline, statResult, err = c.ReaderMetadata.Stat(ctx, c.paramString("source", "old"))
		if err != nil {
			return fmt.Errorf("reader baseline stat transport: %w", err)
		}
		if statResult.Errno != 0 && statResult.Errno != int(syscall.ENOENT) {
			return &TargetError{Op: "reader baseline stat", Errno: statResult.Errno}
		}
		baselineErrno = statResult.Errno
		names, dirResult, err = c.ReaderMetadata.ReadDir(ctx)
		if err = operation("reader baseline readdir", dirResult, err); err != nil {
			return err
		}
		actual, read, err = c.Reader.ReadFile(ctx, c.paramString("source", "old"))
		if err = appendReadResult("reader baseline read", read, err); err != nil {
			return err
		}
		baselineElapsed = time.Since(mutationDone)
		if c.Observations != nil {
			found := baselineErrno == 0
			*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: mutationDone.UnixNano(), RoundStartedElapsed: roundStarted, Phase: "baseline-metadata", Attempt: attempt, Elapsed: baselineElapsed, Errno: baselineErrno, Exists: &found, Names: slices.Clone(names), MetadataSize: baseline.Size})
		}
		if read.Errno == 0 && c.ConsistencyContract != "final-consistency" {
			if err = checkVisibleWriteContent(actual, data); err != nil {
				return err
			}
		}
		done, e := baselineProgress.advance(baselineErrno == 0 && baseline.Size == int64(len(data)) && !baseline.IsDir && baseline.Mode == writerSource.Mode && slices.Equal(names, []string{c.paramString("source", "old")}) && read.Errno == 0 && bytes.Equal(actual, data), baselineElapsed, window, c.ConsistencyContract)
		if e != nil {
			return e
		}
		if done {
			baselineElapsed = baselineProgress.elapsed(baselineElapsed)
			break
		}
		if err = pauseForVisibility(ctx, baselineProgress.remaining(baselineElapsed, window)); err != nil {
			return err
		}
	}
	if err = errors.Join(c.Checks.Length("reader-baseline-length", int64(len(data)), int64(len(actual))), c.Checks.Content("reader-baseline-content", data, actual), c.Checks.Duration("reader-baseline-converged", window, baselineElapsed), c.Checks.Length("reader-baseline-size", int64(len(data)), baseline.Size), c.Checks.Bool("reader-baseline-mode", true, baselineErrno == 0 && !baseline.IsDir && baseline.Mode == writerSource.Mode), c.Checks.Bool("reader-baseline-directory", true, baselineErrno == 0 && slices.Equal(names, []string{c.paramString("source", "old")}))); err != nil {
		return err
	}
	ctx, phaseErr = begin("改名并核验目录项及文件内容")
	if phaseErr != nil {
		return phaseErr
	}
	renamed, err := c.WriterMetadata.Rename(ctx, c.paramString("source", "old"), c.paramString("destination", "new"))
	mutationDone = time.Now()
	if err = operation("writer rename", renamed, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("rename-complete", 0, renamed.Errno); err != nil {
		return err
	}
	var oldExists, newExists bool
	var newMeta executor.FileMetadata
	var newData []byte
	var newNames []string
	var renameElapsed time.Duration
	attempt := 0
	window = c.renameWindow(window)
	var renameProgress visibilityProgress
	for {
		if err := waitBeforeObservation(ctx, c.ConsistencyContract, mutationDone, window); err != nil {
			return err
		}
		renameProgress.begin(mutationDone)
		roundStarted := time.Since(mutationDone)
		ctx := executor.WithOperationTrace(ctx, "rename", attempt+1, mutationDone)
		if err = ctx.Err(); err != nil {
			return err
		}
		oldMeta, oldResult, e := c.ReaderMetadata.Stat(ctx, c.paramString("source", "old"))
		_ = oldMeta
		if e != nil {
			return fmt.Errorf("reader old stat transport: %w", e)
		}
		if oldResult.Errno != 0 && oldResult.Errno != int(syscall.ENOENT) {
			return &TargetError{Op: "reader old stat", Errno: oldResult.Errno}
		}
		oldExists = oldResult.Errno == 0
		newMeta, statResult, e = c.ReaderMetadata.Stat(ctx, c.paramString("destination", "new"))
		if e != nil {
			return fmt.Errorf("reader new stat transport: %w", e)
		}
		if statResult.Errno != 0 && statResult.Errno != int(syscall.ENOENT) {
			return &TargetError{Op: "reader new stat", Errno: statResult.Errno}
		}
		newExists = statResult.Errno == 0
		newNames, dirResult, e = c.ReaderMetadata.ReadDir(ctx)
		if e = operation("reader readdir", dirResult, e); e != nil {
			return e
		}
		newData, read, e = c.Reader.ReadFile(ctx, c.paramString("destination", "new"))
		if e != nil {
			return fmt.Errorf("reader new read transport: %w", e)
		}
		if read.Errno != 0 && read.Errno != int(syscall.ENOENT) {
			return &TargetError{Op: "reader new read", Errno: read.Errno}
		}
		if read.Errno == int(syscall.ENOENT) {
			newData = nil
		}
		renameElapsed = time.Since(mutationDone)
		attempt++
		if c.Observations != nil {
			digest := sha256.Sum256(newData)
			oldValue, newValue := oldExists, newExists
			*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: mutationDone.UnixNano(), RoundStartedElapsed: roundStarted, Phase: "rename", Attempt: attempt, Elapsed: renameElapsed, Errno: statResult.Errno, Length: len(newData), Digest: hex.EncodeToString(digest[:]), Exists: &newValue, OldExists: &oldValue, Names: slices.Clone(newNames), MetadataSize: newMeta.Size})
		}
		if read.Errno == 0 && c.ConsistencyContract != "final-consistency" {
			if err = checkVisibleContent(newData, data); err != nil {
				return err
			}
		}
		done, e := renameProgress.advance(!oldExists && newExists && newMeta.Size == int64(len(data)) && !newMeta.IsDir && newMeta.Mode == writerSource.Mode && slices.Equal(newNames, []string{c.paramString("destination", "new")}) && read.Errno == 0 && bytes.Equal(newData, data), renameElapsed, window, c.ConsistencyContract)
		if e != nil {
			return e
		}
		if done {
			renameElapsed = renameProgress.elapsed(renameElapsed)
			break
		}
		if err = pauseForVisibility(ctx, renameProgress.remaining(renameElapsed, window)); err != nil {
			return err
		}
	}
	if err = errors.Join(
		c.Checks.Duration("reader-rename-converged", window, renameElapsed),
		c.Checks.Bool("reader-old-absent", false, oldExists),
		c.Checks.Length("reader-new-size", int64(len(data)), newMeta.Size),
		c.Checks.Bool("reader-new-mode", true, newExists && !newMeta.IsDir && newMeta.Mode == writerSource.Mode),
		c.Checks.Bool("reader-new-directory", true, slices.Equal(newNames, []string{c.paramString("destination", "new")})),
		c.Checks.Content("reader-new-content", data, newData),
	); err != nil {
		return fmt.Errorf("reader rename did not converge: %w", err)
	}
	ctx, phaseErr = begin("删除目标并核验不可见")
	if phaseErr != nil {
		return phaseErr
	}
	removed, err := c.Client.Remove(ctx, c.paramString("destination", "new"))
	mutationDone = time.Now()
	if err = operation("writer remove", removed, err); err != nil {
		return err
	}
	// The rename checks just warmed the destination on this reader.
	// Start a new Dentry expiry interval when unlink returns.
	exists, elapsed, err := waitDeleted(ctx, c.Reader, c.paramString("destination", "new"), window, mutationDone, c.ConsistencyContract, "delete", c.Observations)
	if err != nil {
		var mismatch *ConsistencyError
		if errors.As(err, &mismatch) {
			return errors.Join(err, c.Checks.Bool("reader-delete-converged", true, false), c.Checks.Bool("reader-deleted", false, exists))
		}
		return err
	}
	return errors.Join(c.Checks.Duration("reader-delete-converged", window, elapsed), c.Checks.Bool("reader-deleted", false, exists))
}
