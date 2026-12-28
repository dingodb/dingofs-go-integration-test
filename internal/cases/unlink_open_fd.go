package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"fmt"
	"syscall"
	"time"
)

type heldReader interface {
	OpenReadHeld(context.Context, string) (executor.OpResult, error)
	ReadHeld(context.Context) ([]byte, executor.OpResult, error)
	CloseReadHeld(context.Context) (executor.OpResult, error)
}

func UnlinkOpenFD(ctx context.Context, c *CaseContext) error { return unlinkOpenFD(ctx, c) }

func unlinkOpenFD(ctx context.Context, c *CaseContext) (err error) {
	return unlinkOpenFDPhases(ctx, c, directDataPhases(ctx))
}

func unlinkOpenFDPhases(ctx context.Context, c *CaseContext, begin workflowBegin) (err error) {
	var phaseErr error
	ctx, phaseErr = begin("创建文件并保留读句柄")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader and checks required")
	}
	held, ok := c.Reader.(heldReader)
	if !ok {
		return fmt.Errorf("reader does not support retained read FD")
	}
	name := c.paramString("filename", "payload")
	payload, e := check.Payload(c.Seed, name, 1, 0, c.paramSize("version_size", 4<<20))
	if e != nil {
		return e
	}
	written, e := c.Client.WriteFile(ctx, name, payload)
	if e = operation("writer create", written, e); e != nil {
		return e
	}
	if e = c.Checks.Length("write-complete", int64(len(payload)), written.Bytes); e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "created"); e != nil {
		return e
	}
	opened, e := held.OpenReadHeld(ctx, name)
	if e = operation("reader open held FD", opened, e); e != nil {
		return e
	}
	defer func() {
		closed, closeErr := held.CloseReadHeld(context.WithoutCancel(ctx))
		if closeErr = operation("reader close held FD", closed, closeErr); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()
	ctx, phaseErr = begin("删除路径并验证打开的句柄")
	if phaseErr != nil {
		return phaseErr
	}
	removed, e := c.Client.Remove(ctx, name)
	mutationDone := time.Now()
	if e = operation("writer unlink", removed, e); e != nil {
		return e
	}
	window, e := c.observationWindow("")
	if e != nil {
		return e
	}
	actual, read, e := held.ReadHeld(ctx)
	if e = operation("reader held read", read, e); e != nil {
		return e
	}
	if e = c.Checks.Content("held-content", payload, actual); e != nil {
		return e
	}
	// Check the held descriptor immediately. Only the path lookup
	// depends on directory-entry expiry.
	if c.rule == FileHandle {
		window = c.cacheWindow("client2", DentryTTLFlag)
	}
	var progress visibilityProgress
	var errno int
	var elapsed time.Duration
	for attempt := 1; ; attempt++ {
		if err := waitBeforeObservation(ctx, c.ConsistencyContract, mutationDone, window); err != nil {
			return err
		}
		progress.begin(mutationDone)
		if e = ctx.Err(); e != nil {
			return e
		}
		readCtx := executor.WithOperationTrace(ctx, "path-open-after-unlink", attempt, mutationDone)
		data, newOpen, readErr := c.Reader.ReadFile(readCtx, name)
		if readErr != nil {
			return fmt.Errorf("reader new path open: %w", readErr)
		}
		errno = newOpen.Errno
		if errno != 0 && errno != int(syscall.ENOENT) {
			return errors.Join(c.Checks.Errno("path-enoent", int(syscall.ENOENT), errno), &TargetError{Op: "reader new path open", Errno: errno})
		}
		if errno == 0 && c.ConsistencyContract != "final-consistency" {
			if e = checkVisibleContent(data, payload); e != nil {
				return errors.Join(c.Checks.Errno("path-enoent", int(syscall.ENOENT), errno), e)
			}
		}
		elapsed = time.Since(mutationDone)
		if c.Observations != nil {
			*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: mutationDone.UnixNano(), RoundStartedElapsed: progress.roundStarted, Phase: "path-open-after-unlink", Attempt: attempt, Elapsed: elapsed, Errno: errno, Length: len(data)})
		}
		done, advanceErr := progress.advance(errno == int(syscall.ENOENT), elapsed, window, c.ConsistencyContract)
		if advanceErr != nil {
			return errors.Join(c.Checks.Errno("path-enoent", int(syscall.ENOENT), errno), advanceErr)
		}
		if done {
			break
		}
		if e = pauseForVisibility(ctx, progress.remaining(elapsed, window)); e != nil {
			return e
		}
	}
	return errors.Join(c.Checks.Errno("path-enoent", int(syscall.ENOENT), errno), c.Checks.Duration("path-converged", window, progress.elapsed(elapsed)))
}
