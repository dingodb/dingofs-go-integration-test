package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"time"
)

// CloseToOpenOverwriteVisibility warms each prior version before checking the
// first reader open after close-only and fsync+close publication on the same path.
func CloseToOpenOverwriteVisibility(ctx context.Context, c *CaseContext) (err error) {
	return closeToOpenOverwriteVisibilityPhases(ctx, c, directDataPhases(ctx))
}

func closeToOpenOverwriteVisibilityPhases(ctx context.Context, c *CaseContext, begin workflowBegin) (err error) {
	var phaseErr error
	ctx, phaseErr = begin("写入并预热原版本")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterSync == nil || c.WriterMetadata == nil || c.ReaderMetadata == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, sync and metadata clients and checks required")
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("close-to-open overwrite requires the close-to-open contract")
	}
	window, err := c.observationWindow("")
	if err != nil {
		return err
	}
	open := false
	defer func() {
		if open {
			result, e := c.WriterSync.ReleaseFile(ctx)
			err = errors.Join(err, operation("writer release", result, e))
		}
	}()
	var previous []byte
	for generation := uint64(1); generation <= 3; generation++ {
		if generation == 2 {
			ctx, phaseErr = begin("关闭文件后核对覆盖版本")
			if phaseErr != nil {
				return phaseErr
			}
		}
		if generation == 3 {
			ctx, phaseErr = begin("同步关闭后核对覆盖版本")
			if phaseErr != nil {
				return phaseErr
			}
		}
		data, e := check.Payload(c.Seed, "cto-overwrite", generation, 0, c.paramSize("version_size", 1<<20))
		if e != nil {
			return e
		}
		phase := fmt.Sprintf("v%d", generation)
		var written executor.OpResult
		if generation == 3 {
			open = true
			written, e = c.WriterSync.WriteFileSyncOpen(ctx, c.paramString("filename", "payload"), data)
		} else {
			written, e = c.Client.WriteFile(ctx, c.paramString("filename", "payload"), data)
		}
		if e = operation("writer publish "+phase, written, e); e != nil {
			return e
		}
		if open {
			released, e := c.WriterSync.ReleaseFile(ctx)
			if e = operation("writer close "+phase, released, e); e != nil {
				return e
			}
			open = false
		}
		published := time.Now()
		if e = c.Checks.Length("write-complete/"+phase, int64(len(data)), written.Bytes); e != nil {
			return e
		}
		var source executor.FileMetadata
		var matches func(executor.FileMetadata) bool
		if !c.SameMountCTO {
			source, e = c.ctoWriterStat(ctx, "writer-size/"+phase, int64(len(data)))
			if e != nil {
				return e
			}
			matches = func(meta executor.FileMetadata) bool { return meta.ModTimeUnixNano == source.ModTimeUnixNano }
		}
		if e = c.waitForUpdate(ctx, phase, published); e != nil {
			return e
		}
		round, elapsed, e := waitFileObservation(ctx, c.Reader, c.ReaderMetadata, c.paramString("filename", "payload"), data, checkVisibleWriteContent, matches, window, published, c.ConsistencyContract, phase, c.Observations, previous)
		if e != nil {
			return e
		}
		if c.SameMountCTO {
			source, e = c.ctoWriterStat(ctx, "writer-size/"+phase, int64(len(data)))
			if e != nil {
				return e
			}
		}
		if e = errors.Join(
			c.checkBoundary("reader-converged/"+phase, window, elapsed, fileObservationPresent(round) && bytes.Equal(round.data, data) && round.meta.Size == int64(len(data)) && round.meta.ModTimeUnixNano == source.ModTimeUnixNano),
			c.Checks.Length("reader-length/"+phase, int64(len(data)), int64(len(round.data))),
			c.Checks.Content("reader-content/"+phase, data, round.data),
			c.Checks.Length("reader-size/"+phase, int64(len(data)), round.meta.Size),
			c.Checks.Bool("reader-mtime/"+phase, true, fileObservationPresent(round) && round.meta.ModTimeUnixNano == source.ModTimeUnixNano),
		); e != nil {
			if generation > 1 && c.CTOExpiryControls != nil {
				c.checkCTOExpiry(ctx, phase, published, source.ModTimeUnixNano, previous, data, nil)
			}
			return fmt.Errorf("first reader open after %s publication: %w", phase, e)
		}
		previous = data
	}
	return nil
}
