package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/metrics"
	"errors"
	"fmt"
	"time"
)

// LocalStageRemoteFillFalseWritebackRead proves a local first read and, after
// API eviction of the owned client cache, a remote second read.
func LocalStageRemoteFillFalseWritebackRead(ctx context.Context, c *CaseContext) error {
	return localStageRemoteWritebackRead(ctx, c, false)
}

// LocalStageRemoteFillTrueWritebackRead checks two local reads before eviction
// and a remote read after eviction.
func LocalStageRemoteFillTrueWritebackRead(ctx context.Context, c *CaseContext) error {
	return localStageRemoteWritebackRead(ctx, c, true)
}

func localStageRemoteWritebackRead(ctx context.Context, c *CaseContext, twoLocalReads bool) error {
	steps := []string{"写入并验证缓存路径", "测量首次直接读取"}
	if twoLocalReads {
		steps = append(steps, "测量第二次本地读取", "等待暂存清空并清理本地缓存", "测量清理后的远程读取")
	} else {
		steps = append(steps, "等待暂存清空并清理本地缓存", "测量第二次直接读取")
	}
	return runCacheActions(ctx, localStageRemoteWritebackReadWorkflow(c, twoLocalReads), append(steps, "删除缓存用例文件")...)
}

func localStageRemoteWritebackReadWorkflow(c *CaseContext, twoLocalReads bool) workflowRun {
	var data []byte
	var epoch string
	return func(ctx context.Context, step StepDefinition) error {
		if c == nil || c.Client == nil || c.Cache == nil || c.Checks == nil || c.LocalWriteEvidence == nil || c.BaselineLocalEvidence == nil || c.CacheEvidence == nil || c.ClearLocalCache == nil || c.ClearEvidence == nil {
			return fmt.Errorf("cache client, checks, clear API and evidence slots are required")
		}
		if twoLocalReads && c.LocalEvidence == nil {
			return fmt.Errorf("second local read evidence slot is required")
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
		waitPeriod := func() error {
			timer := time.NewTimer(period)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
				return nil
			}
		}
		localSnapshot := func() (cachepath.LocalSnapshot, error) {
			raw, e := readStats()
			if e != nil {
				return cachepath.LocalSnapshot{}, e
			}
			return cachepath.ParseLocal(raw, epoch)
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
			beforeWrite, err := cachepath.ParseLocalWrite(beforeRaw)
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
			afterWrite, err := cachepath.ParseLocalWrite(afterRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			*c.LocalWriteEvidence = cachepath.EvaluateLocalWrite(beforeWrite, afterWrite)
			if c.LocalWriteEvidence.Status == cachepath.Inconclusive {
				return &InconclusiveError{Reason: c.LocalWriteEvidence.Reason}
			}
			if err = errors.Join(c.Checks.Bool("write-local-stage", true, c.LocalWriteEvidence.StageBytes > 0), c.Checks.Length("write-no-remote-cache", int64(beforeWrite.RemoteCacheBytes), int64(afterWrite.RemoteCacheBytes)), c.Checks.Length("write-no-remote-stage", int64(beforeWrite.RemotePutBytes), int64(afterWrite.RemotePutBytes))); err != nil {
				return err
			}
			return nil
		case "测量首次直接读取":
			id := c.Cache.Identity()
			epoch = fmt.Sprintf("%s/%d/%s/%s", id.HostID, id.MountID, id.Source, id.Root)
			qb, err := localSnapshot()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			if err = waitPeriod(); err != nil {
				return err
			}
			qa, err := localSnapshot()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			for attempt := 1; attempt < 10 && qb.Epoch == qa.Epoch && qb.Version == qa.Version && qb.Counters != qa.Counters; attempt++ {
				qb = qa
				if err = waitPeriod(); err != nil {
					return err
				}
				qa, err = localSnapshot()
				if err != nil {
					return &InconclusiveError{Reason: err.Error()}
				}
			}
			if qb.Counters != qa.Counters {
				reason := "background local cache traffic did not settle before first read"
				*c.BaselineLocalEvidence = cachepath.LocalEvidence{Status: cachepath.Inconclusive, Reason: reason, QuietBefore: qb, QuietAfter: qa}
				return &InconclusiveError{Reason: reason}
			}
			first, op, err := c.Cache.ReadFileDirect(ctx, c.paramString("filename", "payload"))
			if err == nil && directUnsupported(op) {
				return &InconclusiveError{Reason: "direct read unsupported"}
			}
			if err = operation("first direct read", op, err); err != nil {
				return err
			}
			if err = errors.Join(c.Checks.Length("first-length", int64(len(data)), int64(len(first))), c.Checks.Content("first-content", data, first)); err != nil {
				return err
			}
			afterFirst, err := localSnapshot()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			*c.BaselineLocalEvidence = cachepath.EvaluateLocalRead(qb, qa, qa, afterFirst, len(data))
			if c.BaselineLocalEvidence.Status == cachepath.Inconclusive {
				return &InconclusiveError{Reason: c.BaselineLocalEvidence.Reason}
			}
			if err = c.Checks.Bool("first-cache-path", true, c.BaselineLocalEvidence.Status == cachepath.Pass); err != nil {
				return err
			}
			return nil
		case "测量第二次本地读取":

			secondBefore, e := localSnapshot()
			if e != nil {
				return &InconclusiveError{Reason: e.Error()}
			}
			if e = waitPeriod(); e != nil {
				return e
			}
			secondQuiet, e := localSnapshot()
			if e != nil {
				return &InconclusiveError{Reason: e.Error()}
			}
			second, op, e := c.Cache.ReadFileDirect(ctx, c.paramString("filename", "payload"))
			if e == nil && directUnsupported(op) {
				return &InconclusiveError{Reason: "direct read unsupported"}
			}
			if e = operation("second direct read", op, e); e != nil {
				return e
			}
			if e = errors.Join(c.Checks.Length("second-local-length", int64(len(data)), int64(len(second))), c.Checks.Content("second-local-content", data, second)); e != nil {
				return e
			}
			secondAfter, e := localSnapshot()
			if e != nil {
				return &InconclusiveError{Reason: e.Error()}
			}
			*c.LocalEvidence = cachepath.EvaluateLocalRead(secondBefore, secondQuiet, secondQuiet, secondAfter, len(data))
			if c.LocalEvidence.Status == cachepath.Inconclusive {
				return &InconclusiveError{Reason: c.LocalEvidence.Reason}
			}
			if e = c.Checks.Bool("second-local-cache-path", true, c.LocalEvidence.Status == cachepath.Pass); e != nil {
				return e
			}
			return nil
		case "等待暂存清空并清理本地缓存":
			return clearDrainedLocalCache(ctx, c, period)
		case "测量第二次直接读取", "测量清理后的远程读取":
			remoteSnapshot := func() (cachepath.Snapshot, error) {
				raw, e := readStats()
				if e != nil {
					return cachepath.Snapshot{}, e
				}
				return cachepath.Parse(raw, epoch)
			}
			rqb, err := remoteSnapshot()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			if err = waitPeriod(); err != nil {
				return err
			}
			rqa, err := remoteSnapshot()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			second, op, err := c.Cache.ReadFileDirect(ctx, c.paramString("filename", "payload"))
			if err == nil && directUnsupported(op) {
				return &InconclusiveError{Reason: "direct read unsupported"}
			}
			if err = operation("second direct read", op, err); err != nil {
				return err
			}
			if err = errors.Join(c.Checks.Length("second-length", int64(len(data)), int64(len(second))), c.Checks.Content("second-content", data, second)); err != nil {
				return err
			}
			ra, err := remoteSnapshot()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			*c.CacheEvidence = cachepath.Evaluate(rqb, rqa, rqa, ra, len(data))
			if c.CacheEvidence.Status == cachepath.Inconclusive {
				return &InconclusiveError{Reason: c.CacheEvidence.Reason}
			}
			if err = c.Checks.Bool("second-cache-path", true, c.CacheEvidence.Status == cachepath.Pass); err != nil {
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

func parseStageBlocks(raw []byte) (uint64, error) { return metrics.ParseStageBlocks(raw) }

func clearDrainedLocalCache(ctx context.Context, c *CaseContext, period time.Duration) error {
	var err error
	// Upload must finish before expiration can safely remove the staged file.
	drainCtx, cancel := context.WithTimeout(ctx, c.paramDuration("stage_wait", 2*time.Minute))
	defer cancel()
	zeroCount := 0
	for zeroCount < 2 {
		raw, op, e := c.Cache.CacheStats(drainCtx)
		if e == nil && op.Errno != 0 {
			e = fmt.Errorf("cache stats errno=%d", op.Errno)
		}
		if e != nil {
			return &InconclusiveError{Reason: e.Error()}
		}
		blocks, e := parseStageBlocks(raw)
		if e != nil {
			return &InconclusiveError{Reason: e.Error()}
		}
		if blocks == 0 {
			zeroCount++
		} else {
			zeroCount = 0
		}
		if zeroCount == 2 {
			break
		}
		timer := time.NewTimer(period)
		select {
		case <-drainCtx.Done():
			timer.Stop()
			return &InconclusiveError{Reason: "stage blocks did not drain before local cache clear"}
		case <-timer.C:
		}
	}
	clearCtx, clearCancel := context.WithTimeout(ctx, c.paramDuration("cache_clear_wait", time.Minute))
	*c.ClearEvidence, err = c.ClearLocalCache(clearCtx)
	clearCancel()
	if err != nil {
		return &InconclusiveError{Reason: fmt.Sprintf("local cache API clear failed: %v", err)}
	}
	if err = c.Checks.Bool("local-cache-cleared", true, c.ClearEvidence.BeforeBytes > 0 && c.ClearEvidence.AfterBytes == 0 && c.ClearEvidence.FlagsRestored); err != nil {
		return err
	}
	return nil
}
