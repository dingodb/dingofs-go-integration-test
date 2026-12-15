package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"time"
)

// FsyncCrashRecovery publishes a single version before an explicit writer
// crash. There is no reader warmup or convergence retry after recovery.
func FsyncCrashRecovery(ctx context.Context, c *CaseContext) error {
	ctx, phaseErr := recoveryPhase(ctx, c, 0)
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.WriterSync == nil || c.WriterMetadata == nil || c.Checks == nil || c.PrepareRecovery == nil || c.Remount == nil {
		return fmt.Errorf("managed crash recovery dependencies required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("crash recovery requires close-to-open contract")
	}
	if err = c.PrepareRecovery(ctx); err != nil {
		return err
	}
	if err = c.Checks.Bool("ownership-prepared", true, true); err != nil {
		return err
	}
	ctx, phaseErr = recoveryPhase(ctx, c, 1)
	if phaseErr != nil {
		return phaseErr
	}
	data, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 16<<20))
	if err != nil {
		return err
	}
	written, err := c.WriterSync.WriteFileSyncOpen(ctx, c.paramString("filename", "payload"), data)
	if err = operation("writer fsync", written, err); err != nil {
		return err
	}
	if err = c.Checks.Length("fsync-write-complete", int64(len(data)), written.Bytes); err != nil {
		return err
	}
	closed, err := c.WriterSync.ReleaseFile(ctx)
	if err = operation("writer release", closed, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("writer-closed", true, true); err != nil {
		return err
	}
	meta, stat, err := c.WriterMetadata.Stat(ctx, c.paramString("filename", "payload"))
	if err = operation("writer metadata", stat, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("writer-metadata", true, !meta.IsDir && meta.Size == int64(len(data)) && meta.ModTimeUnixNano > 0); err != nil {
		return err
	}
	ctx, phaseErr = recoveryPhase(ctx, c, 2)
	if phaseErr != nil {
		return phaseErr
	}
	reader, replaced, err := c.Remount(ctx, data)
	if err != nil {
		return fmt.Errorf("writer crash recovery: %w", err)
	}
	if err = c.Checks.Bool("client-restarted", true, replaced); err != nil {
		return err
	}
	ctx, phaseErr = recoveryPhase(ctx, c, 3)
	if phaseErr != nil {
		return phaseErr
	}
	cto, ctoOK := reader.(CTOReader)
	metadata, metaOK := reader.(MetadataClient)
	boundary, eofOK := reader.(BoundaryClient)
	if !ctoOK || !metaOK || !eofOK {
		return fmt.Errorf("recovered reader lacks strict integrity capabilities")
	}
	copy := *c
	copy.ReaderCTO, copy.ReaderMetadata, copy.ReaderBoundary = cto, metadata, boundary
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	bounded, cancel := context.WithTimeout(ctx, window+30*time.Second)
	defer cancel()
	started := time.Now()
	err = observeStrictCTO(bounded, &copy, "after-recovery", digest, int64(len(data)), meta.ModTimeUnixNano, started, window)
	if err != nil {
		return errors.Join(fmt.Errorf("recovered file integrity validation failed"), err)
	}
	return nil
}
