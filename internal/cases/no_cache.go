package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"time"
)

// NoCacheRead verifies object transfers and zero local/remote cache traffic.
func NoCacheRead(ctx context.Context, c *CaseContext) error {
	return runCacheActions(ctx, noCacheReadWorkflow(c), "写入并验证缓存路径", "直接读取并验证路径", "删除缓存用例文件")
}

func noCacheReadWorkflow(c *CaseContext) workflowRun {
	var data []byte
	return func(ctx context.Context, step StepDefinition) error {
		if c == nil || c.Client == nil || c.Cache == nil || c.Checks == nil || c.LocalWriteEvidence == nil || c.CacheEvidence == nil || c.ObjectWriteEvidence == nil || c.ObjectReadEvidence == nil {
			return fmt.Errorf("cache client, checks and cache/object evidence slots are required")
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
		period := c.CacheQuietPeriod
		if period <= 0 {
			period = time.Second
		}
		waitQuiet := func() error {
			timer := time.NewTimer(period)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
				return nil
			}
		}

		switch step.Operation {
		case "写入并验证缓存路径":
			var err error

			data, err = check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 65536))
			if err != nil {
				return err
			}
			beforeRaw, err := readStats()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			quietObjectBefore, err := cachepath.ParseObjectCounters(beforeRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			quietCacheBefore, err := cachepath.ParseLocalWrite(beforeRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			if err = waitQuiet(); err != nil {
				return err
			}
			beforeRaw, err = readStats()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			beforeWrite, err := cachepath.ParseLocalWrite(beforeRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			beforeObject, err := cachepath.ParseObjectCounters(beforeRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			if quietObjectBefore != beforeObject || quietCacheBefore != beforeWrite {
				reason := "background cache or object transfer before measured write"
				*c.ObjectWriteEvidence = cachepath.ObjectEvidence{Status: cachepath.Inconclusive, Reason: reason, QuietBefore: &quietObjectBefore, QuietAfter: &beforeObject, Before: quietObjectBefore, After: beforeObject}
				return &InconclusiveError{Reason: reason}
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
			afterWrite, err := cachepath.ParseLocalWrite(afterRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			afterObjectWrite, err := cachepath.ParseObjectCounters(afterRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			*c.ObjectWriteEvidence = cachepath.EvaluateObjectTransfer(beforeObject, afterObjectWrite, false, true)
			c.ObjectWriteEvidence.QuietBefore, c.ObjectWriteEvidence.QuietAfter = &quietObjectBefore, &beforeObject
			if c.ObjectWriteEvidence.Status == cachepath.Inconclusive {
				return &InconclusiveError{Reason: c.ObjectWriteEvidence.Reason}
			}
			if err = c.Checks.Bool("write-object-put", true, c.ObjectWriteEvidence.Status == cachepath.Pass); err != nil {
				return err
			}
			*c.LocalWriteEvidence = cachepath.EvaluateNoLocalWrite(beforeWrite, afterWrite)
			if c.LocalWriteEvidence.Status == cachepath.Inconclusive {
				return &InconclusiveError{Reason: c.LocalWriteEvidence.Reason}
			}
			if err = errors.Join(
				c.Checks.Length("write-no-local-stage", int64(beforeWrite.StageBytes), int64(afterWrite.StageBytes)),
				c.Checks.Length("write-no-local-cache", int64(beforeWrite.CacheBytes), int64(afterWrite.CacheBytes)),
				c.Checks.Length("write-no-remote-cache", int64(beforeWrite.RemoteCacheBytes), int64(afterWrite.RemoteCacheBytes)),
				c.Checks.Length("write-no-remote-stage", int64(beforeWrite.RemotePutBytes), int64(afterWrite.RemotePutBytes)),
			); err != nil {
				return err
			}
			return nil
		case "直接读取并验证路径":
			epoch := fmt.Sprintf("%s/%d/%s/%s", c.Cache.Identity().HostID, c.Cache.Identity().MountID, c.Cache.Identity().Source, c.Cache.Identity().Root)
			qbRaw, err := readStats()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			qb, err := cachepath.Parse(qbRaw, epoch)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			if err = waitQuiet(); err != nil {
				return err
			}
			qaRaw, err := readStats()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			qa, err := cachepath.Parse(qaRaw, epoch)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			beforeObjectRead, err := cachepath.ParseObjectCounters(qaRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			quietObjectReadBefore, err := cachepath.ParseObjectCounters(qbRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			if quietObjectReadBefore != beforeObjectRead {
				reason := "background object transfer before measured read"
				*c.ObjectReadEvidence = cachepath.ObjectEvidence{Status: cachepath.Inconclusive, Reason: reason, QuietBefore: &quietObjectReadBefore, QuietAfter: &beforeObjectRead, Before: quietObjectReadBefore, After: beforeObjectRead}
				return &InconclusiveError{Reason: reason}
			}
			actual, op, err := c.Cache.ReadFileDirect(ctx, c.paramString("filename", "payload"))
			if err == nil && directUnsupported(op) {
				return &InconclusiveError{Reason: "direct read unsupported"}
			}
			if err = operation("direct read", op, err); err != nil {
				return err
			}
			if err = errors.Join(c.Checks.Length("read-length", int64(len(data)), int64(len(actual))), c.Checks.Content("read-content", data, actual)); err != nil {
				return err
			}
			afterReadRaw, err := readStats()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			after, err := cachepath.Parse(afterReadRaw, epoch)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			afterObjectRead, err := cachepath.ParseObjectCounters(afterReadRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			*c.ObjectReadEvidence = cachepath.EvaluateObjectTransfer(beforeObjectRead, afterObjectRead, true, false)
			c.ObjectReadEvidence.QuietBefore, c.ObjectReadEvidence.QuietAfter = &quietObjectReadBefore, &beforeObjectRead
			if c.ObjectReadEvidence.Status == cachepath.Inconclusive {
				return &InconclusiveError{Reason: c.ObjectReadEvidence.Reason}
			}
			if err = c.Checks.Bool("read-object-get", true, c.ObjectReadEvidence.Status == cachepath.Pass); err != nil {
				return err
			}
			*c.CacheEvidence = cachepath.EvaluateNoCacheRead(qb, qa, qa, after)
			if c.CacheEvidence.Status == cachepath.Inconclusive {
				return &InconclusiveError{Reason: c.CacheEvidence.Reason}
			}
			if err = c.Checks.Bool("read-no-cache-path", true, c.CacheEvidence.Status == cachepath.Pass); err != nil {
				return err
			}
			return nil
		case "删除缓存用例文件":
			return remove(ctx, c)
		default:
			return fmt.Errorf("unsupported cache operation %q", step.Operation)
		}
	}
}
