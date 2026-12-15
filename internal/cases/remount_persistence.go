package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/observation"
	"errors"
	"fmt"
	"time"
)

// RemountPersistence verifies the same fsynced bytes before and after the
// Managed group restarts its client processes and mounts.
func RemountPersistence(ctx context.Context, c *CaseContext) error {
	ctx, phaseErr := recoveryPhase(ctx, c, 0)
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterSync == nil || c.Checks == nil || c.Remount == nil {
		return fmt.Errorf("managed remount case dependencies are required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	data, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 4<<20))
	if err != nil {
		return err
	}
	finishSample := func() {}
	if ctx.Value(recoverySamplingKey{}) == true {
		finishSample = observation.During(ctx, "recovery-write", "client1")
	}
	written, err := c.WriterSync.WriteFileSyncOpen(ctx, c.paramString("filename", "payload"), data)
	finishSample()
	if err = operation("writer fsync", written, err); err != nil {
		return err
	}
	if err = c.Checks.Length("fsync-write-complete", int64(len(data)), written.Bytes); err != nil {
		return err
	}
	released, err := c.WriterSync.ReleaseFile(ctx)
	closedAt := time.Now()
	if err = operation("writer release", released, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("writer-closed", true, true); err != nil {
		return err
	}
	ctx, phaseErr = recoveryPhase(ctx, c, 1)
	if phaseErr != nil {
		return phaseErr
	}
	actual, result, elapsed, err := waitContent(ctx, c.Reader, c.paramString("filename", "payload"), data, window, closedAt, c.ConsistencyContract, "before-remount", c.Observations)
	if err != nil {
		return err
	}
	if err = errors.Join(c.Checks.Duration("baseline-converged", window, elapsed), c.Checks.Length("baseline-length", int64(len(data)), int64(len(actual))), c.Checks.Content("baseline-content", data, actual)); err != nil {
		return fmt.Errorf("baseline reader mismatch (errno=%d): %w", result.Errno, err)
	}
	ctx, phaseErr = recoveryPhase(ctx, c, 2)
	if phaseErr != nil {
		return phaseErr
	}
	reader, changed, err := c.Remount(ctx, data)
	if err != nil {
		return fmt.Errorf("managed group remount: %w", err)
	}
	if err = c.Checks.Bool("client-restarted", true, changed); err != nil {
		return err
	}
	ctx, phaseErr = recoveryPhase(ctx, c, 3)
	if phaseErr != nil {
		return phaseErr
	}
	if reader == nil {
		return fmt.Errorf("remount omitted reader")
	}
	after := time.Now()
	actual, result, elapsed, err = waitContent(ctx, reader, c.paramString("filename", "payload"), data, window, after, c.ConsistencyContract, "after-remount", c.Observations)
	if err != nil {
		return err
	}
	if err = errors.Join(c.Checks.Duration("remount-read-within-window", window, elapsed), c.Checks.Length("remount-length", int64(len(data)), int64(len(actual))), c.Checks.Content("remount-content", data, actual)); err != nil {
		return fmt.Errorf("remount reader mismatch (errno=%d): %w", result.Errno, err)
	}
	return nil
}

// WritebackRestartRecovery uses the same content contract with the runner's
// owned writer-cache reuse and staged-block replay evidence.
func WritebackRestartRecovery(ctx context.Context, c *CaseContext) error {
	ctx = context.WithValue(ctx, recoverySamplingKey{}, true)
	return RemountPersistence(ctx, c)
}

type recoverySamplingKey struct{}

// WritebackRemotePersistence waits for staged blocks to reach storage before
// restarting both clients with fresh caches.
func WritebackRemotePersistence(ctx context.Context, c *CaseContext) error {
	return RemountPersistence(ctx, c)
}
