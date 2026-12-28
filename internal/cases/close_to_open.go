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

// CloseToOpenVisibility checks a full reader open and stat after writer fsync and close.
func CloseToOpenVisibility(ctx context.Context, c *CaseContext) (err error) {
	return closeToOpenVisibilityPhases(ctx, c, directDataPhases(ctx))
}

func closeToOpenVisibilityPhases(ctx context.Context, c *CaseContext, begin workflowBegin) (err error) {
	var phaseErr error
	ctx, phaseErr = begin("写入同步并关闭")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterSync == nil || c.WriterMetadata == nil || c.ReaderMetadata == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, sync and metadata clients and checks required")
	}
	window, err := c.observationWindow("")
	if err != nil {
		return err
	}
	data, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 16<<20))
	if err != nil {
		return err
	}
	written, e := c.WriterSync.WriteFileSyncOpen(ctx, c.paramString("filename", "payload"), data)
	if err = operation("writer fsync", written, e); err != nil {
		return err
	}
	closed := false
	defer func() {
		if !closed {
			r, e := c.WriterSync.ReleaseFile(ctx)
			if e != nil || r.Errno != 0 {
				err = errors.Join(err, operation("writer release", r, e))
			}
		}
	}()
	if err = c.Checks.Length("write-complete", int64(len(data)), written.Bytes); err != nil {
		return err
	}
	// On a shared mount even a writer path lookup can refresh the reader.
	// Capture the synced file's metadata before closing the writer FD.
	var source executor.FileMetadata
	if c.SameMountCTO {
		source, err = c.ctoWriterStat(ctx, "writer-size", int64(len(data)))
		if err != nil {
			return err
		}
	}
	released, e := c.WriterSync.ReleaseFile(ctx)
	if err = operation("writer close", released, e); err != nil {
		return err
	}
	closed = true
	start := time.Now()
	if !c.SameMountCTO {
		source, err = c.ctoWriterStat(ctx, "writer-size", int64(len(data)))
		if err != nil {
			return err
		}
	}
	ctx, phaseErr = begin("重新打开并核对属性与内容")
	if phaseErr != nil {
		return phaseErr
	}
	round, elapsed, err := waitFileObservation(ctx, c.Reader, c.ReaderMetadata, c.paramString("filename", "payload"), data, checkVisibleWriteContent, func(meta executor.FileMetadata) bool {
		return meta.ModTimeUnixNano == source.ModTimeUnixNano
	}, window, start, c.ConsistencyContract, "after-close", c.Observations)
	if err != nil {
		return err
	}
	return errors.Join(c.checkBoundary("reader-converged", window, elapsed, fileObservationPresent(round) && bytes.Equal(round.data, data) && round.meta.Size == int64(len(data)) && round.meta.ModTimeUnixNano == source.ModTimeUnixNano), c.Checks.Length("reader-length", int64(len(data)), int64(len(round.data))), c.Checks.Content("reader-content", data, round.data), c.Checks.Length("reader-size", int64(len(data)), round.meta.Size), c.Checks.Bool("reader-mtime", true, fileObservationPresent(round) && round.meta.ModTimeUnixNano == source.ModTimeUnixNano))
}

func (c *CaseContext) ctoWriterStat(ctx context.Context, key string, size int64) (executor.FileMetadata, error) {
	source, statResult, err := c.WriterMetadata.Stat(ctx, c.paramString("filename", "payload"))
	if err = operation("writer stat "+key, statResult, err); err != nil {
		return source, err
	}
	if err = c.Checks.Length(key, size, source.Size); err != nil {
		return source, err
	}
	if source.ModTimeUnixNano <= 0 {
		return source, fmt.Errorf("writer mtime unavailable for %s", key)
	}
	return source, nil
}
