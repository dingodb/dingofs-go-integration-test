package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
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

func (c *CaseContext) renameWindow(ordinaryWindow time.Duration) time.Duration {
	if c.ConsistencyContract != FinalConsistency {
		return ordinaryWindow
	}
	return c.cacheWindow("client2", DentryTTLFlag)
}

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

// OverwriteVisibility 供直接调用。用例目录使用同一组动作，按展开后的定义记录步骤证据。
func OverwriteVisibility(ctx context.Context, c *CaseContext) error {
	next := overwriteActions(c)
	for _, step := range overwriteStepDefaults() {
		if err := next(ctx, step); err != nil {
			return err
		}
	}
	return nil
}

func verifyOverwriteVersion(ctx context.Context, c *CaseContext, step StepDefinition, path string, expected, firstVersion []byte, window time.Duration, published time.Time) error {
	contract := c.ConsistencyContract
	if step.Generation == 1 {
		contract = baselineObservation(contract)
	}
	version := fmt.Sprintf("v%d", step.Generation)
	actual, read, elapsed, err := waitContent(ctx, c.Reader, path, expected, window, published, contract, version, c.Observations, firstVersion, nil)
	if err != nil {
		return err
	}
	if read.Errno == int(syscall.ENOENT) {
		actual = nil
	}
	err = errors.Join(
		c.Checks.Duration(step.Checks[0], window, elapsed),
		c.Checks.Length(step.Checks[1], int64(len(expected)), int64(len(actual))),
		c.Checks.Content(step.Checks[2], expected, actual),
	)
	if err != nil {
		if step.Generation == 2 && bytes.Equal(actual, firstVersion) {
			return fmt.Errorf("reader observed stale version 1 beyond %s (elapsed %s): %w", window, elapsed, err)
		}
		return fmt.Errorf("reader did not converge within %s (elapsed %s, errno=%d, expected=%x actual=%x): %w", window, elapsed, read.Errno, sha256.Sum256(expected), sha256.Sum256(actual), err)
	}
	return nil
}

func verifyOverwriteDeletion(ctx context.Context, c *CaseContext, step StepDefinition, path string, window time.Duration, published time.Time) error {
	exists, elapsed, err := waitDeleted(ctx, c.Reader, path, window, published, c.ConsistencyContract, "delete", c.Observations)
	if err != nil {
		return err
	}
	if err = errors.Join(c.Checks.Duration(step.Checks[0], window, elapsed), c.Checks.Bool(step.Checks[1], false, exists)); err != nil {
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
