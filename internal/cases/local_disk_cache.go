package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"time"
)

// LocalDiskCacheRead verifies that the first direct read populates disk cache
// and the second direct read loads it without remote cache traffic.
func LocalDiskCacheRead(ctx context.Context, c *CaseContext) error {
	return localDiskRead(ctx, c, false)
}

// LocalDiskWritebackRead expects the write to stage locally and both direct
// reads to load from the local disk cache.
func LocalDiskWritebackRead(ctx context.Context, c *CaseContext) error {
	return localDiskRead(ctx, c, true)
}

func localDiskRead(ctx context.Context, c *CaseContext, writeback bool) error {
	if c == nil || c.Client == nil || c.Cache == nil || c.Checks == nil || c.LocalEvidence == nil || c.BaselineLocalEvidence == nil {
		return fmt.Errorf("cache client, checks and both local evidence slots are required")
	}
	if writeback && c.LocalWriteEvidence == nil {
		return fmt.Errorf("local write evidence slot is required")
	}
	data, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 65536))
	if err != nil {
		return err
	}
	readStats := func() ([]byte, error) {
		raw, op, e := c.Cache.CacheStats(ctx)
		if e != nil {
			return nil, e
		}
		if op.Errno != 0 {
			return nil, fmt.Errorf("cache stats errno=%d", op.Errno)
		}
		return raw, nil
	}
	beforeRaw, err := readStats()
	if err != nil {
		return &InconclusiveError{Reason: err.Error()}
	}
	var beforeWrite cachepath.WriteFillCounters
	var beforeLocalWrite cachepath.LocalWriteSnapshot
	if writeback {
		beforeLocalWrite, err = cachepath.ParseLocalWrite(beforeRaw)
	} else {
		beforeWrite, err = cachepath.ParseWriteFillCounters(beforeRaw)
	}
	if err != nil {
		return &InconclusiveError{Reason: err.Error()}
	}
	written, err := c.Client.WriteFile(ctx, c.paramString("filename", "payload"), data)
	if err = operation("write", written, err); err != nil {
		return err
	}
	if err = c.Checks.Length("write-complete", int64(len(data)), written.Bytes); err != nil {
		return err
	}
	afterRaw, err := readStats()
	if err != nil {
		return &InconclusiveError{Reason: err.Error()}
	}
	if writeback {
		afterLocalWrite, e := cachepath.ParseLocalWrite(afterRaw)
		if e != nil {
			return &InconclusiveError{Reason: e.Error()}
		}
		*c.LocalWriteEvidence = cachepath.EvaluateLocalWrite(beforeLocalWrite, afterLocalWrite)
		if c.LocalWriteEvidence.Status == cachepath.Inconclusive {
			return &InconclusiveError{Reason: c.LocalWriteEvidence.Reason}
		}
		if err = errors.Join(c.Checks.Bool("write-local-stage", true, c.LocalWriteEvidence.StageBytes > 0), c.Checks.Length("write-no-remote-cache", int64(beforeLocalWrite.RemoteCacheBytes), int64(afterLocalWrite.RemoteCacheBytes)), c.Checks.Length("write-no-remote-stage", int64(beforeLocalWrite.RemotePutBytes), int64(afterLocalWrite.RemotePutBytes))); err != nil {
			return err
		}
	} else {
		afterWrite, e := cachepath.ParseWriteFillCounters(afterRaw)
		if e != nil {
			return &InconclusiveError{Reason: e.Error()}
		}
		if afterWrite.Version != beforeWrite.Version || afterWrite.CacheBytes < beforeWrite.CacheBytes || afterWrite.PutBytes < beforeWrite.PutBytes {
			return &InconclusiveError{Reason: "write fill metric identity changed or counter reset"}
		}
		if err = errors.Join(c.Checks.Length("write-no-remote-cache", int64(beforeWrite.CacheBytes), int64(afterWrite.CacheBytes)), c.Checks.Length("write-no-remote-stage", int64(beforeWrite.PutBytes), int64(afterWrite.PutBytes))); err != nil {
			return err
		}
	}
	epoch := fmt.Sprintf("%s/%d/%s/%s", c.Cache.Identity().HostID, c.Cache.Identity().MountID, c.Cache.Identity().Source, c.Cache.Identity().Root)
	snapshot := func() (cachepath.LocalSnapshot, error) {
		raw, e := readStats()
		if e != nil {
			return cachepath.LocalSnapshot{}, e
		}
		return cachepath.ParseLocal(raw, epoch)
	}
	measure := func(first bool, evidence *cachepath.LocalEvidence) error {
		qb, e := snapshot()
		if e != nil {
			*evidence = cachepath.LocalEvidence{Status: cachepath.Inconclusive, Reason: e.Error()}
			return &InconclusiveError{Reason: e.Error()}
		}
		period := c.CacheQuietPeriod
		if period <= 0 {
			period = time.Second
		}
		timer := time.NewTimer(period)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
		qa, e := snapshot()
		if e != nil {
			*evidence = cachepath.LocalEvidence{Status: cachepath.Inconclusive, Reason: e.Error()}
			return &InconclusiveError{Reason: e.Error()}
		}
		if writeback {
			for attempt := 1; attempt < 10 && qb.Epoch == qa.Epoch && qb.Version == qa.Version && qb.Counters != qa.Counters; attempt++ {
				qb = qa
				timer := time.NewTimer(period)
				select {
				case <-ctx.Done():
					timer.Stop()
					return ctx.Err()
				case <-timer.C:
				}
				qa, e = snapshot()
				if e != nil {
					*evidence = cachepath.LocalEvidence{Status: cachepath.Inconclusive, Reason: e.Error()}
					return &InconclusiveError{Reason: e.Error()}
				}
			}
			if qb.Counters != qa.Counters {
				reason := "background cache traffic did not settle before measured read"
				*evidence = cachepath.LocalEvidence{Status: cachepath.Inconclusive, Reason: reason, QuietBefore: qb, QuietAfter: qa}
				return &InconclusiveError{Reason: reason}
			}
		}
		actual, op, e := c.Cache.ReadFileDirect(ctx, c.paramString("filename", "payload"))
		if e == nil && directUnsupported(op) {
			reason := fmt.Sprintf("direct read unsupported (errno=%d)", op.Errno)
			*evidence = cachepath.LocalEvidence{Status: cachepath.Inconclusive, Reason: reason}
			return &InconclusiveError{Reason: reason}
		}
		if e = operation("direct read", op, e); e != nil {
			return e
		}
		prefix := "second"
		if first {
			prefix = "first"
		}
		if e = errors.Join(c.Checks.Length(prefix+"-length", int64(len(data)), int64(len(actual))), c.Checks.Content(prefix+"-content", data, actual)); e != nil {
			return e
		}
		a, e := snapshot()
		if e != nil {
			*evidence = cachepath.LocalEvidence{Status: cachepath.Inconclusive, Reason: e.Error()}
			return &InconclusiveError{Reason: e.Error()}
		}
		if writeback {
			*evidence = cachepath.EvaluateLocalRead(qb, qa, qa, a)
		} else {
			*evidence = cachepath.EvaluateLocal(qb, qa, qa, a, first)
		}
		if evidence.Status == cachepath.Inconclusive {
			return &InconclusiveError{Reason: evidence.Reason}
		}
		return c.Checks.Bool(prefix+"-cache-path", true, evidence.Status == cachepath.Pass)
	}
	if err = measure(true, c.BaselineLocalEvidence); err != nil {
		return err
	}
	if err = measure(false, c.LocalEvidence); err != nil {
		return err
	}
	removed, err := c.Client.Remove(ctx, c.paramString("filename", "payload"))
	if err = operation("remove", removed, err); err != nil {
		return err
	}
	exists, op, err := c.Client.Exists(ctx, c.paramString("filename", "payload"))
	if err = operation("exists", op, err); err != nil {
		return err
	}
	return c.Checks.Bool("deleted", false, exists)
}
