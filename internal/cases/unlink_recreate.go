package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"syscall"
	"time"
)

// UnlinkRecreateVisibility verifies that an independent reader does not keep
// returning data from a deleted object after the writer recreates the path.
func UnlinkRecreateVisibility(ctx context.Context, c *CaseContext) error {
	return unlinkRecreateVisibilityPhases(ctx, c, directDataPhases(ctx))
}

func unlinkRecreateVisibilityPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return runUnlinkRecreate(ctx, c, begin, false)
}

func immediateRecreate(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return runUnlinkRecreate(ctx, c, begin, true)
}

func runUnlinkRecreate(ctx context.Context, c *CaseContext, begin workflowBegin, immediate bool) error {
	var phaseErr error
	ctx, phaseErr = begin("写入并观察原版本")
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
	first, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 65536))
	if err != nil {
		return err
	}
	second, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 2, 0, c.paramSize("version_size", 65536))
	if err != nil {
		return err
	}
	if err = publishAndObserve(ctx, c, first, "v1", window, nil); err != nil {
		return err
	}
	phase := "删除并观察旧路径消失"
	if immediate {
		phase = "删除后直接同名重建并核验新版"
	}
	ctx, phaseErr = begin(phase)
	if phaseErr != nil {
		return phaseErr
	}
	removed, err := c.Client.Remove(ctx, c.paramString("filename", "payload"))
	mutationDone := time.Now()
	if err = operation("writer remove v1", removed, err); err != nil {
		return err
	}
	// The immediate path must not touch the reader or wait for invalidation
	// between unlink and the new creation.
	if !immediate {
		exists, elapsed, err := waitDeleted(ctx, c.Reader, c.paramString("filename", "payload"), window, mutationDone, c.ConsistencyContract, "delete-v1", c.Observations)
		if err != nil {
			return err
		}
		if err = errors.Join(c.Checks.Duration("reader-delete-converged/v1", window, elapsed), c.Checks.Bool("reader-deleted/v1", false, exists)); err != nil {
			return fmt.Errorf("reader did not observe deletion before recreate within %s (elapsed %s): %w", window, elapsed, err)
		}
		ctx, phaseErr = begin("重建路径并读取新版")
		if phaseErr != nil {
			return phaseErr
		}
	} else if err = c.Checks.Bool("unlink-success", true, true); err != nil {
		return err
	}
	if err = publishAndObserve(ctx, c, second, "v2", window, first); err != nil {
		return err
	}
	ctx, phaseErr = begin("删除重建的文件")
	if phaseErr != nil {
		return phaseErr
	}
	removed, err = c.Client.Remove(ctx, c.paramString("filename", "payload"))
	mutationDone = time.Now()
	if err = operation("writer cleanup", removed, err); err != nil {
		return err
	}
	exists, elapsed, err := waitDeleted(ctx, c.Reader, c.paramString("filename", "payload"), window, mutationDone, c.ConsistencyContract, "cleanup", c.Observations)
	if err != nil {
		return err
	}
	if err = errors.Join(c.Checks.Duration("reader-cleanup-converged", window, elapsed), c.Checks.Bool("reader-cleaned", false, exists)); err != nil {
		return fmt.Errorf("reader cleanup did not converge within %s (elapsed %s): %w", window, elapsed, err)
	}
	return nil
}

func publishAndObserve(ctx context.Context, c *CaseContext, expected []byte, version string, window time.Duration, stale []byte) error {
	written, err := c.Client.WriteFile(ctx, c.paramString("filename", "payload"), expected)
	mutationDone := time.Now()
	if err = operation("writer write "+version, written, err); err != nil {
		return err
	}
	if err = c.Checks.Length("write-complete/"+version, int64(len(expected)), written.Bytes); err != nil {
		return err
	}
	actual, read, elapsed, err := waitContent(ctx, c.Reader, c.paramString("filename", "payload"), expected, window, mutationDone, c.ConsistencyContract, version, c.Observations, stale)
	if err != nil {
		var mismatch *ConsistencyError
		if c.ConsistencyContract == "final-consistency" && errors.As(err, &mismatch) {
			// The final sample is already available. Preserve its length and
			// first differing byte without making a second (cache-warming) read.
			return errors.Join(err,
				c.Checks.Length("reader-length/"+version, int64(len(expected)), int64(len(actual))),
				c.Checks.Content("reader-content/"+version, expected, actual))
		}
		return err
	}
	if read.Errno == int(syscall.ENOENT) {
		actual = nil
	}
	err = errors.Join(
		c.Checks.Duration("reader-converged/"+version, window, elapsed),
		c.Checks.Length("reader-length/"+version, int64(len(expected)), int64(len(actual))),
		c.Checks.Content("reader-content/"+version, expected, actual),
	)
	if err == nil {
		return nil
	}
	if stale != nil && bytes.Equal(actual, stale) {
		return fmt.Errorf("reader observed stale pre-delete version beyond %s (elapsed %s): %w", window, elapsed, err)
	}
	return fmt.Errorf("reader did not converge to %s within %s (elapsed %s, errno=%d, expected=%x actual=%x): %w", version, window, elapsed, read.Errno, sha256.Sum256(expected), sha256.Sum256(actual), err)
}
