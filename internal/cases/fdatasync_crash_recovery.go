package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"time"
)

// FdatasyncOpenCrashRecovery crashes the owned writer while its successfully
// fdatasynced payload descriptor is still open.
func FdatasyncOpenCrashRecovery(ctx context.Context, c *CaseContext) error {
	ctx, phaseErr := recoveryPhase(ctx, c, 0)
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.WriterDataSync == nil || c.Checks == nil || c.PrepareRecovery == nil || c.Remount == nil {
		return fmt.Errorf("managed fdatasync crash dependencies required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("fdatasync crash requires close-to-open contract")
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
	name := c.paramString("filename", "payload")
	data, err := check.Payload(c.Seed, name, 1, 0, c.paramSize("version_size", 32768))
	if err != nil {
		return err
	}
	written, err := c.WriterDataSync.WriteFileDataSyncOpen(ctx, name, data)
	if err = operation("writer fdatasync", written, err); err != nil {
		return err
	}
	if err = c.Checks.Length("fdatasync-write-complete", int64(len(data)), written.Bytes); err != nil {
		return err
	}
	ctx, phaseErr = recoveryPhase(ctx, c, 2)
	if phaseErr != nil {
		return phaseErr
	}
	reader, replaced, err := c.Remount(ctx, data)
	if err != nil {
		return fmt.Errorf("writer fdatasync crash: %w", err)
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
		return fmt.Errorf("recovered reader lacks integrity capabilities")
	}
	copy := *c
	copy.ReaderCTO, copy.ReaderMetadata, copy.ReaderBoundary = cto, metadata, boundary
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	bounded, cancel := context.WithTimeout(ctx, window+30*time.Second)
	defer cancel()
	started := time.Now()
	if err = observeStrictCTO(bounded, &copy, "after-recovery", digest, int64(len(data)), -1, started, window); err != nil {
		return errors.Join(fmt.Errorf("recovered fdatasynced file integrity validation failed"), err)
	}
	return nil
}
