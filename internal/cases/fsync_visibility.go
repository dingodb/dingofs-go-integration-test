package cases

import (
	"context"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"time"
)

// FsyncVisibility verifies a complete cross-client read after fsync while
// the writer's descriptor remains open.
func FsyncVisibility(ctx context.Context, c *CaseContext) (err error) {
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterSync == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, sync writer and checks are required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	data, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 4<<20))
	if err != nil {
		return err
	}
	written, err := c.WriterSync.WriteFileSyncOpen(ctx, c.paramString("filename", "payload"), data)
	syncedAt := time.Now()
	if e := operation("writer fsync", written, err); e != nil {
		return e
	}
	defer func() {
		if release, e := c.WriterSync.ReleaseFile(ctx); e != nil || release.Errno != 0 {
			err = errors.Join(err, operation("writer release", release, e))
		}
	}()
	if err = c.Checks.Length("fsync-write-complete", int64(len(data)), written.Bytes); err != nil {
		return err
	}
	actual, result, elapsed, err := waitContent(ctx, c.Reader, c.paramString("filename", "payload"), data, window, syncedAt, c.ConsistencyContract, "after-fsync", c.Observations)
	if err != nil {
		return err
	}
	if err = errors.Join(
		c.Checks.Duration("reader-converged", window, elapsed),
		c.Checks.Length("reader-length", int64(len(data)), int64(len(actual))),
		c.Checks.Content("reader-content", data, actual),
	); err != nil {
		return fmt.Errorf("reader did not observe complete fsynced content (errno=%d): %w", result.Errno, err)
	}
	return nil
}
