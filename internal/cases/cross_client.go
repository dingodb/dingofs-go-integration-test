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
	"syscall"
	"time"
)

const defaultConsistencyWindow = 10 * time.Second
const maxConsistencyWindow = 60 * time.Second
const visibilityPollInterval = 100 * time.Millisecond

// Base final-consistency cases do not touch the reader during the window.
func waitBeforeObservation(ctx context.Context, contract string, start time.Time, window time.Duration) error {
	if contract != "final-consistency" {
		return ctx.Err()
	}
	return waitFinalBoundary(ctx, start, window)
}

func visibilityWindow(configured time.Duration) (time.Duration, error) {
	if configured == 0 {
		return defaultConsistencyWindow, nil
	}
	if configured < 0 || configured > maxConsistencyWindow {
		return 0, fmt.Errorf("consistency window must be within (0, 60s]")
	}
	return configured, nil
}

func pauseForVisibility(ctx context.Context, remaining time.Duration) error {
	timer := time.NewTimer(min(visibilityPollInterval, remaining))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func waitContent(ctx context.Context, reader Client, path string, expected []byte, window time.Duration, start time.Time, contract, phase string, observations *[]report.VisibilityObservation, previous ...[]byte) ([]byte, executor.OpResult, time.Duration, error) {
	return waitContentWith(ctx, reader, path, expected, checkVisibleWriteContent, window, start, contract, phase, observations, previous...)
}

func waitPublishedContent(ctx context.Context, reader Client, path string, expected []byte, window time.Duration, start time.Time, contract, phase string, observations *[]report.VisibilityObservation, previous ...[]byte) ([]byte, executor.OpResult, time.Duration, error) {
	return waitContentWith(ctx, reader, path, expected, checkVisibleContent, window, start, contract, phase, observations, previous...)
}

func waitContentWith(ctx context.Context, reader Client, path string, expected []byte, validateContent contentValidator, window time.Duration, start time.Time, contract, phase string, observations *[]report.VisibilityObservation, previous ...[]byte) ([]byte, executor.OpResult, time.Duration, error) {
	attempt := 0
	var progress visibilityProgress
	for {
		if err := waitBeforeObservation(ctx, contract, start, window); err != nil {
			return nil, executor.OpResult{}, time.Since(start), err
		}
		progress.begin(start)
		if err := ctx.Err(); err != nil {
			return nil, executor.OpResult{}, time.Since(start), err
		}
		roundStarted := time.Since(start)
		readCtx := executor.WithOperationTrace(ctx, phase, attempt+1, start)
		actual, result, err := reader.ReadFile(readCtx, path)
		attempt++
		elapsed := time.Since(start)
		if observations != nil {
			digest := sha256.Sum256(actual)
			*observations = append(*observations, report.VisibilityObservation{PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: roundStarted, Phase: phase, Attempt: attempt, Elapsed: elapsed, Errno: result.Errno, Length: len(actual), Digest: hex.EncodeToString(digest[:])})
		}
		if err != nil {
			return actual, result, elapsed, fmt.Errorf("reader read transport: %w", err)
		}
		if result.Errno != 0 && result.Errno != int(syscall.ENOENT) {
			return actual, result, elapsed, &TargetError{Op: "reader read", Errno: result.Errno}
		}
		if result.Errno == 0 && contract != "final-consistency" {
			if err = validateContent(actual, expected, previous...); err != nil {
				return actual, result, elapsed, fmt.Errorf("%s: %w", phase, err)
			}
		}
		done, err := progress.advance(result.Errno == 0 && bytes.Equal(actual, expected), elapsed, window, contract)
		if err != nil || done {
			return actual, result, progress.elapsed(elapsed), err
		}
		if err := pauseForVisibility(ctx, progress.remaining(elapsed, window)); err != nil {
			return actual, result, time.Since(start), err
		}
	}
}

func waitDeleted(ctx context.Context, reader Client, path string, window time.Duration, start time.Time, contract, phase string, observations *[]report.VisibilityObservation) (bool, time.Duration, error) {
	attempt := 0
	var progress visibilityProgress
	for {
		if err := waitBeforeObservation(ctx, contract, start, window); err != nil {
			return true, time.Since(start), err
		}
		progress.begin(start)
		roundStarted := time.Since(start)
		ctx := executor.WithOperationTrace(ctx, phase, attempt+1, start)
		if err := ctx.Err(); err != nil {
			return true, time.Since(start), err
		}
		exists, result, err := reader.Exists(ctx, path)
		attempt++
		elapsed := time.Since(start)
		if observations != nil {
			value := exists
			*observations = append(*observations, report.VisibilityObservation{PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: roundStarted, Phase: phase, Attempt: attempt, Elapsed: elapsed, Errno: result.Errno, Exists: &value})
		}
		if err = operation("reader exists", result, err); err != nil {
			return exists, elapsed, err
		}
		done, err := progress.advance(!exists, elapsed, window, contract)
		if err != nil || done {
			return exists, progress.elapsed(elapsed), err
		}
		if err := pauseForVisibility(ctx, progress.remaining(elapsed, window)); err != nil {
			return exists, time.Since(start), err
		}
	}
}

// OverwriteVisibility 实现 data.overwrite_visibility，验证双客户端覆盖写可见性。
// 步骤：写端依次发布 64 KiB 的 v1、v2，独立读端在每次写入后重复读取；
// 写端删除文件后，读端重复查询文件是否存在。
// 判定：读端须在各自的收敛窗口内读到每版完整内容，并在删除后观察到不存在；
// 超时仍读到旧版或错误内容为 FAIL。窗口由 consistency_window 指定，最多 60 秒。
func OverwriteVisibility(ctx context.Context, c *CaseContext) error {
	return overwriteVisibilityPhases(ctx, c, directDataPhases(ctx))
}

func overwriteVisibilityPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("写入并验证第一版")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader and checks are required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	var firstVersion []byte
	for _, generation := range []uint64{1, 2} {
		if generation == 2 {
			ctx, phaseErr = begin("覆盖并验证第二版")
			if phaseErr != nil {
				return phaseErr
			}
		}
		data, err := check.Payload(c.Seed, c.paramString("filename", "payload"), generation, 0, c.paramSize("version_size", 65536))
		if err != nil {
			return err
		}
		if generation == 1 {
			firstVersion = data
		}
		written, err := c.Client.WriteFile(ctx, c.paramString("filename", "payload"), data)
		mutationDone := time.Now()
		if err = operation("writer write", written, err); err != nil {
			return err
		}
		version := fmt.Sprintf("v%d", generation)
		if err = c.Checks.Length("write-complete/"+version, int64(len(data)), written.Bytes); err != nil {
			return err
		}
		contract := c.ConsistencyContract
		if generation == 1 {
			contract = baselineObservation(contract)
		}
		actual, read, elapsed, err := waitContent(ctx, c.Reader, c.paramString("filename", "payload"), data, window, mutationDone, contract, version, c.Observations, firstVersion, nil)
		if err != nil {
			return err
		}
		if read.Errno == int(syscall.ENOENT) {
			actual = nil
		}
		err = errors.Join(
			c.Checks.Duration("reader-converged/"+version, window, elapsed),
			c.Checks.Length("reader-length/"+version, int64(len(data)), int64(len(actual))),
			c.Checks.Content("reader-content/"+version, data, actual),
		)
		if err != nil {
			if generation == 2 && bytes.Equal(actual, firstVersion) {
				return fmt.Errorf("reader observed stale version 1 beyond %s (elapsed %s): %w", window, elapsed, err)
			}
			return fmt.Errorf("reader did not converge within %s (elapsed %s, errno=%d, expected=%x actual=%x): %w", window, elapsed, read.Errno, sha256.Sum256(data), sha256.Sum256(actual), err)
		}
	}
	ctx, phaseErr = begin("删除并确认路径消失")
	if phaseErr != nil {
		return phaseErr
	}
	removed, err := c.Client.Remove(ctx, c.paramString("filename", "payload"))
	mutationDone := time.Now()
	if err = operation("writer remove", removed, err); err != nil {
		return err
	}
	exists, elapsed, err := waitDeleted(ctx, c.Reader, c.paramString("filename", "payload"), window, mutationDone, c.ConsistencyContract, "delete", c.Observations)
	if err != nil {
		return err
	}
	if err = errors.Join(c.Checks.Duration("reader-delete-converged", window, elapsed), c.Checks.Bool("reader-deleted", false, exists)); err != nil {
		return fmt.Errorf("reader deletion did not converge within %s (elapsed %s): %w", window, elapsed, err)
	}
	return nil
}

// waitFinalBoundary waits until a fresh observation round can start at the
// publication boundary. Callers must still validate every final operation.
func waitFinalBoundary(ctx context.Context, published time.Time, window time.Duration) error {
	for time.Since(published) < window {
		if err := pauseForVisibility(ctx, window-time.Since(published)); err != nil {
			return err
		}
	}
	return ctx.Err()
}
