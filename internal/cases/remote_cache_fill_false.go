package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"time"
)

// RemoteCacheFillFalseRead verifies no client write fill and two remote reads.
// Client-side hits do not distinguish a cache-node hit from its internal fetch.
func RemoteCacheFillFalseRead(ctx context.Context, c *CaseContext) error {
	return remoteCacheFillFalseRead(ctx, c, false, false, false)
}

// LocalStageRemoteFillFalseCTORead additionally proves that CTO writes did
// not stage or cache data locally before the two remote reads.
func LocalStageRemoteFillFalseCTORead(ctx context.Context, c *CaseContext) error {
	return remoteCacheFillFalseRead(ctx, c, true, false, false)
}

// LocalStageRemoteFillTrueCTORead verifies write fill and two remote reads.
func LocalStageRemoteFillTrueCTORead(ctx context.Context, c *CaseContext) error {
	return remoteCacheFillFalseRead(ctx, c, true, true, false)
}

// RemoteWritebackRead checks remote stage placement and two direct remote reads.
// fill_group_cache does not change the expected writeback placement.
func RemoteWritebackRead(ctx context.Context, c *CaseContext) error {
	return remoteCacheFillFalseRead(ctx, c, false, false, true)
}

func remoteCacheFillFalseRead(ctx context.Context, c *CaseContext, localStage, fill, writeback bool) error {
	return runCacheActions(ctx, remoteCacheFillFalseReadWorkflow(c, localStage, fill, writeback), "写入并验证缓存路径", "测量首次直接读取", "测量第二次直接读取", "删除缓存用例文件")
}

func remoteCacheFillFalseReadWorkflow(c *CaseContext, localStage, fill, writeback bool) workflowRun {
	var data []byte
	var epoch string
	var afterObjectWrite cachepath.ObjectSnapshot
	return func(ctx context.Context, step StepDefinition) error {
		readStats := func() ([]byte, error) {
			raw, op, e := c.Cache.CacheStats(ctx)
			if e != nil {
				return nil, fmt.Errorf("cache stats unavailable: %w", e)
			}
			if op.Errno != 0 {
				return nil, fmt.Errorf("cache stats unavailable (errno=%d)", op.Errno)
			}
			return raw, nil
		}

		switch step.Operation {
		case "写入并验证缓存路径":
			var err error

			if c == nil || c.Client == nil || c.Cache == nil || c.Checks == nil || c.CacheEvidence == nil || c.BaselineCacheEvidence == nil {
				return fmt.Errorf("cache client, checks and both evidence slots are required")
			}
			if (localStage || writeback) && c.LocalWriteEvidence == nil {
				return fmt.Errorf("write placement evidence slot is required")
			}
			if writeback && (c.ObjectWriteEvidence == nil || c.ObjectReadEvidence == nil) {
				return fmt.Errorf("writeback object evidence slots are required")
			}
			data, err = check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 65536))
			if err != nil {
				return err
			}
			beforeRaw, err := readStats()
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			beforeWrite, err := cachepath.ParseWriteFillCounters(beforeRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			var beforeObject cachepath.ObjectSnapshot
			if writeback {
				beforeObject, err = cachepath.ParseObjectCounters(beforeRaw)
				if err != nil {
					return &InconclusiveError{Reason: err.Error()}
				}
			}
			var beforePlacement cachepath.LocalWriteSnapshot
			if localStage || writeback {
				beforePlacement, err = cachepath.ParseLocalWrite(beforeRaw)
				if err != nil {
					return &InconclusiveError{Reason: err.Error()}
				}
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
			afterWrite, err := cachepath.ParseWriteFillCounters(afterRaw)
			if err != nil {
				return &InconclusiveError{Reason: err.Error()}
			}
			if writeback {
				afterObjectWrite, err = cachepath.ParseObjectCounters(afterRaw)
				if err != nil {
					return &InconclusiveError{Reason: err.Error()}
				}
				*c.ObjectWriteEvidence = cachepath.EvaluateObjectBypass(beforeObject, afterObjectWrite)
				if c.ObjectWriteEvidence.Status == cachepath.Inconclusive {
					return &InconclusiveError{Reason: c.ObjectWriteEvidence.Reason}
				}
				if err = c.Checks.Bool("write-no-client-object", true, c.ObjectWriteEvidence.Status == cachepath.Pass); err != nil {
					return err
				}
			}
			if localStage || writeback {
				afterPlacement, e := cachepath.ParseLocalWrite(afterRaw)
				if e != nil {
					return &InconclusiveError{Reason: e.Error()}
				}
				if writeback {
					*c.LocalWriteEvidence = cachepath.EvaluateRemoteStageWrite(beforePlacement, afterPlacement)
				} else if fill {
					*c.LocalWriteEvidence = cachepath.EvaluateRemoteFillWrite(beforePlacement, afterPlacement)
				} else {
					*c.LocalWriteEvidence = cachepath.EvaluateNoLocalWrite(beforePlacement, afterPlacement)
				}
				if c.LocalWriteEvidence.Status == cachepath.Inconclusive {
					return &InconclusiveError{Reason: c.LocalWriteEvidence.Reason}
				}
				if err = errors.Join(c.Checks.Length("write-no-local-stage", int64(beforePlacement.StageBytes), int64(afterPlacement.StageBytes)), c.Checks.Length("write-no-local-cache", int64(beforePlacement.CacheBytes), int64(afterPlacement.CacheBytes))); err != nil {
					return err
				}
				if writeback {
					if err = c.Checks.Bool("write-remote-stage", true, c.LocalWriteEvidence.RemotePutBytes > 0); err != nil {
						return err
					}
				}
			}
			if !writeback {
				if afterWrite.Version != beforeWrite.Version || afterWrite.CacheBytes < beforeWrite.CacheBytes || afterWrite.PutBytes < beforeWrite.PutBytes {
					return &InconclusiveError{Reason: "write fill metric identity changed or counter reset"}
				}
				if fill {
					if err = c.Checks.Bool("write-remote-fill", true, afterWrite.CacheBytes > beforeWrite.CacheBytes && afterWrite.PutBytes == beforeWrite.PutBytes); err != nil {
						return err
					}
				} else {
					if err = errors.Join(c.Checks.Length("write-no-remote-cache", int64(beforeWrite.CacheBytes), int64(afterWrite.CacheBytes)), c.Checks.Length("write-no-remote-stage", int64(beforeWrite.PutBytes), int64(afterWrite.PutBytes))); err != nil {
						return err
					}
				}
			}
			return nil
		case "测量首次直接读取", "测量第二次直接读取":
			if step.Operation == "测量首次直接读取" {
				id := c.Cache.Identity()
				epoch = fmt.Sprintf("%s/%d/%s/%s", id.HostID, id.MountID, id.Source, id.Root)
			}
			snapshot := func() (cachepath.Snapshot, error) {
				raw, e := readStats()
				if e != nil {
					return cachepath.Snapshot{}, e
				}
				return cachepath.Parse(raw, epoch)
			}
			quiet := func() (cachepath.Snapshot, cachepath.Snapshot, error) {
				before, e := snapshot()
				if e != nil {
					return before, before, e
				}
				period := c.CacheQuietPeriod
				if period <= 0 {
					period = time.Second
				}
				timer := time.NewTimer(period)
				defer timer.Stop()
				select {
				case <-ctx.Done():
					return before, before, ctx.Err()
				case <-timer.C:
				}
				after, e := snapshot()
				return before, after, e
			}
			measure := func(length, content, path string, evidence *cachepath.Evidence) error {
				quietBefore, quietAfter, e := quiet()
				if e != nil {
					*evidence = cachepath.Evidence{Status: cachepath.Inconclusive, Reason: e.Error()}
					return &InconclusiveError{Reason: e.Error()}
				}
				actual, op, e := c.Cache.ReadFileDirect(ctx, c.paramString("filename", "payload"))
				if e == nil && directUnsupported(op) {
					reason := fmt.Sprintf("direct read unsupported (errno=%d)", op.Errno)
					*evidence = cachepath.Evidence{Status: cachepath.Inconclusive, Reason: reason}
					return &InconclusiveError{Reason: reason}
				}
				if e = operation("direct read", op, e); e != nil {
					return e
				}
				if e = errors.Join(c.Checks.Length(length, int64(len(data)), int64(len(actual))), c.Checks.Content(content, data, actual)); e != nil {
					return e
				}
				after, e := snapshot()
				if e != nil {
					*evidence = cachepath.Evidence{Status: cachepath.Inconclusive, Reason: e.Error()}
					return &InconclusiveError{Reason: e.Error()}
				}
				*evidence = cachepath.Evaluate(quietBefore, quietAfter, quietAfter, after, len(data))
				switch evidence.Status {
				case cachepath.Inconclusive:
					return &InconclusiveError{Reason: evidence.Reason}
				case cachepath.Fail:
					return c.Checks.Bool(path, true, false)
				case cachepath.Pass:
					return c.Checks.Bool(path, true, true)
				default:
					return &InconclusiveError{Reason: "unknown cache path verdict"}
				}
			}
			if step.Operation == "测量首次直接读取" {
				return measure("first-length", "first-content", "first-cache-path", c.BaselineCacheEvidence)
			}
			if err := measure("second-length", "second-content", "second-cache-path", c.CacheEvidence); err != nil {
				return err
			}
			if writeback {
				raw, e := readStats()
				if e != nil {
					return &InconclusiveError{Reason: e.Error()}
				}
				afterObjectRead, e := cachepath.ParseObjectCounters(raw)
				if e != nil {
					return &InconclusiveError{Reason: e.Error()}
				}
				*c.ObjectReadEvidence = cachepath.EvaluateObjectBypass(afterObjectWrite, afterObjectRead)
				if c.ObjectReadEvidence.Status == cachepath.Inconclusive {
					return &InconclusiveError{Reason: c.ObjectReadEvidence.Reason}
				}
				if err := c.Checks.Bool("read-no-client-object", true, c.ObjectReadEvidence.Status == cachepath.Pass); err != nil {
					return err
				}
			}
			return nil
		case "删除缓存用例文件":
			return remove(ctx, c)
		default:
			return fmt.Errorf("unsupported cache operation %q", step.Operation)
		}
	}
}
