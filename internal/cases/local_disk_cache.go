package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"time"
)

type localFillScheduleKey struct{}

// WithLocalFillBackoff spreads the same five metric probes over the time
// needed by a cold object store. No file operation is retried.
func WithLocalFillBackoff(ctx context.Context) context.Context {
	return context.WithValue(ctx, localFillScheduleKey{}, true)
}

func localFillDelay(ctx context.Context, poll int) time.Duration {
	delay := 50 * time.Millisecond
	if enabled, _ := ctx.Value(localFillScheduleKey{}).(bool); enabled {
		delay <<= poll
	}
	return delay
}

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
	return runCacheActions(ctx, localDiskReadWorkflow(c, writeback), "写入并验证缓存路径", "测量首次直接读取", "测量第二次直接读取", "删除缓存用例文件")
}

func localDiskReadWorkflow(c *CaseContext, writeback bool) workflowRun {
	var data []byte

	return func(ctx context.Context, step StepDefinition) error {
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

		switch step.Operation {
		case "写入并验证缓存路径":
			var err error

			if c == nil || c.Client == nil || c.Cache == nil || c.Checks == nil || c.LocalEvidence == nil || c.BaselineLocalEvidence == nil {
				return fmt.Errorf("cache client, checks and both local evidence slots are required")
			}
			if writeback && c.LocalWriteEvidence == nil {
				return fmt.Errorf("local write evidence slot is required")
			}
			data, err = check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 65536))
			if err != nil {
				return err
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
			return nil
		case "测量首次直接读取", "测量第二次直接读取":
			snapshot := func() (cachepath.LocalSnapshot, error) {
				raw, e := readStats()
				if e != nil {
					return cachepath.LocalSnapshot{}, e
				}
				id := c.Cache.Identity()
				epoch := fmt.Sprintf("%s/%d/%s/%s", id.HostID, id.MountID, id.Source, id.Root)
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
					*evidence = cachepath.EvaluateLocalRead(qb, qa, qa, a, len(data))
				} else {
					*evidence = cachepath.EvaluateLocal(qb, qa, qa, a, first, len(data))
					// A miss may return the block before asynchronous disk fill finishes.
					// Keep the original baseline and never repeat the direct read.
					for poll := 0; first && poll < 5 && evidence.Status == cachepath.Fail && a.Counters == qa.Counters; poll++ {
						if err := jointPause(ctx, localFillDelay(ctx, poll)); err != nil {
							return err
						}
						a, e = snapshot()
						if e != nil {
							*evidence = cachepath.LocalEvidence{Status: cachepath.Inconclusive, Reason: e.Error(), QuietBefore: qb, QuietAfter: qa, Before: qa}
							return &InconclusiveError{Reason: e.Error()}
						}
						*evidence = cachepath.EvaluateLocal(qb, qa, qa, a, first, len(data))
					}
				}
				if evidence.Status == cachepath.Inconclusive {
					return &InconclusiveError{Reason: evidence.Reason}
				}
				return c.Checks.Bool(prefix+"-cache-path", true, evidence.Status == cachepath.Pass)
			}
			first := step.Operation == "测量首次直接读取"
			if first {
				return measure(true, c.BaselineLocalEvidence)
			}
			return measure(false, c.LocalEvidence)
		case "删除缓存用例文件":
			return remove(ctx, c)
		default:
			return fmt.Errorf("unsupported cache operation %q", step.Operation)
		}
	}
}
