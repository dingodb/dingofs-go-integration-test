package cases

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func (c *CaseContext) ctoExpiryWindow() int {
	var window int
	for _, b := range c.CacheBoundaries {
		if b.Role == "client2" {
			window = max(window, b.WindowS)
		}
	}
	return window
}

func SupportsCTOExpiryControl(id string) bool {
	switch id {
	case "data.close_to_open_overwrite_visibility", "data.close_to_open_shrink_visibility",
		"data.close_to_open_extend_visibility", "data.close_to_open_append_visibility", "data.close_to_open_chunk_visibility":
		return true
	}
	return false
}

// Keep both controls outside the assertion ledger and the first-open observation
// stream. Even a successful control must leave the original failure intact.
func (c *CaseContext) checkCTOExpiry(ctx context.Context, phase string, published time.Time, mtime int64, previous, next []byte, mutation *executor.FileMutation) {
	if c.SameMountCTO || c.CTOExpiryControls == nil || c.Observations == nil || len(*c.Observations) == 0 || ctx.Err() != nil {
		return
	}
	last := (*c.Observations)[len(*c.Observations)-1]
	if last.Phase != phase || last.Attempt != 1 || last.PhaseStartedUnixNano != published.UnixNano() {
		return
	}
	window := c.ctoExpiryWindow()
	current := fmt.Sprintf("%x", sha256.Sum256(next))
	prior := fmt.Sprintf("%x", sha256.Sum256(previous))
	base := report.CTOExpiryControl{Phase: phase, Status: report.Error, WindowS: window, ExpectedSize: int64(len(next)), ExpectedDigest: current}
	record := func(row report.CTOExpiryControl, err error) {
		if err != nil {
			row.Status = report.Error
			if row.Detail != "" {
				row.Detail += " "
			}
			row.Detail += err.Error()
		}
		*c.CTOExpiryControls = append(*c.CTOExpiryControls, row)
	}
	same := base
	same.Mode, same.ExpectedMtime, same.Published = "same-file", mtime, published.UnixNano()
	err := c.readExpiredCTO(ctx, c.paramString("filename", "payload"), published, prior, int64(len(previous)), &same)
	record(same, err)
	if ctx.Err() != nil {
		return
	}
	delayed := base
	delayed.Mode = "delayed-only"
	err = c.delayedCTO(ctx, prior, previous, next, mutation, &delayed)
	record(delayed, err)
}

// The failed open can itself refresh metadata. Warm the previous version on
// a new file, publish the same change, then leave client2 idle until expiry.
func (c *CaseContext) delayedCTO(ctx context.Context, prior string, previous, next []byte, mutation *executor.FileMutation, r *report.CTOExpiryControl) (err error) {
	name := "cto-expiry-control"
	if name == c.paramString("filename", "payload") {
		name += "-2"
	}
	op, err := c.Client.WriteFile(ctx, name, previous)
	if err = operation("control warm write", op, err); err != nil {
		return err
	}
	defer func() {
		op, e := c.Client.Remove(ctx, name)
		err = errors.Join(err, operation("control cleanup", op, e))
	}()
	if op.Bytes != int64(len(previous)) {
		return fmt.Errorf("short control warm write")
	}
	published, mtime, err := c.prepareDelayedCTO(ctx, name, r.Phase, prior, previous, next, mutation)
	if err != nil {
		return err
	}
	r.Published, r.ExpectedMtime = published.UnixNano(), mtime
	return c.readExpiredCTO(ctx, name, published, prior, int64(len(previous)), r)
}

func (c *CaseContext) prepareDelayedCTO(ctx context.Context, name, phase, prior string, previous, next []byte, mutation *executor.FileMutation) (time.Time, int64, error) {
	var zero time.Time
	var op executor.OpResult
	got, n, read, err := c.ReaderCTO.DigestFirstOpen(ctx, name)
	if err = operation("control warm read", read, err); err != nil {
		return zero, 0, err
	}
	if got != prior || n != int64(len(previous)) {
		return zero, 0, fmt.Errorf("control warm version mismatch")
	}
	expected := int64(len(next))
	switch {
	case mutation != nil:
		expected = int64(len(mutation.Data))
		op, err = c.WriterCTOMutation.PublishMutation(ctx, name, *mutation)
	case phase == "v3":
		op, err = c.WriterSync.WriteFileSyncOpen(ctx, name, next)
		if err = operation("control sync", op, err); err != nil {
			return zero, 0, err
		}
		closeOp, e := c.WriterSync.ReleaseFile(ctx)
		err = operation("control close", closeOp, e)
	default:
		op, err = c.Client.WriteFile(ctx, name, next)
	}
	published := time.Now()
	if err = operation("control publish", op, err); err != nil {
		return zero, 0, err
	}
	if op.Bytes != expected {
		return zero, 0, fmt.Errorf("short control publication")
	}
	meta, stat, err := c.WriterMetadata.Stat(ctx, name)
	if err = operation("control writer stat", stat, err); err != nil {
		return zero, 0, err
	}
	if meta.Size != int64(len(next)) || meta.ModTimeUnixNano <= 0 {
		return zero, 0, fmt.Errorf("invalid control writer attributes")
	}
	return published, meta.ModTimeUnixNano, nil
}

func (c *CaseContext) readExpiredCTO(ctx context.Context, name string, published time.Time, prior string, priorSize int64, r *report.CTOExpiryControl) error {
	if err := waitFinalBoundary(ctx, published, time.Duration(r.WindowS)*time.Second); err != nil {
		return err
	}
	ctx = executor.WithOperationTrace(ctx, r.Phase+"-"+r.Mode, 1, published)
	r.Started = time.Since(published)
	got, n, op, err := c.ReaderCTO.DigestFirstOpen(ctx, name)
	if err = operation("control digest", op, err); err != nil {
		return err
	}
	r.Digest, r.Length = got, n
	switch {
	case got == r.ExpectedDigest && n == r.ExpectedSize:
		r.Version = "current"
	case got == prior && n == priorSize:
		r.Version = "previous"
	default:
		r.Version = "other"
	}
	meta, stat, err := c.ReaderMetadata.Stat(ctx, name)
	if err = operation("control reader stat", stat, err); err != nil {
		return err
	}
	r.MetadataSize, r.Mtime = meta.Size, meta.ModTimeUnixNano
	// DigestFirstOpen reads to EOF. The metadata query follows, never prewarms.
	r.Status = report.Pass
	if r.Version != "current" || meta.IsDir || meta.Size != r.ExpectedSize || r.Mtime != r.ExpectedMtime {
		r.Status = report.Fail
		r.Detail = fmt.Sprintf("content=%s size=%d/%d stat=%d mtime_match=%t", r.Version, n, r.ExpectedSize, meta.Size, r.Mtime == r.ExpectedMtime)
	}
	return nil
}
