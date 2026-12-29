package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"syscall"
	"time"
)

type InconclusiveError struct{ Reason string }

func (e *InconclusiveError) Error() string { return e.Reason }

// RemoteCacheRead 实现 cache.remote_read，验证单客户端的远程缓存读取路径。
// 步骤：写入 64 KiB 数据，直接读回并预热；等待静默窗口并采样计数器，
// 再次直接读取并采集前后指标，最后删除文件。
// 判定：内容正确，测量窗口的远程字节和命中增加、miss 与本地加载不增加；
// 指标缺失或背景流量使路径结论为 INCONCLUSIVE。各指标见本目录 README.md。
func RemoteCacheRead(ctx context.Context, c *CaseContext) error {
	return runCacheActions(ctx, remoteCacheReadWorkflow(c), "写入并预热远程缓存", "测量远程缓存读取", "删除缓存用例文件")
}

func remoteCacheReadWorkflow(c *CaseContext) workflowRun {
	var data []byte
	return func(ctx context.Context, step StepDefinition) error {

		switch step.Operation {
		case "写入并预热远程缓存":
			var err error

			if c == nil || c.Client == nil || c.Cache == nil || c.Checks == nil || c.CacheEvidence == nil {
				return fmt.Errorf("cache client, checks and evidence are required")
			}
			data, err = check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 65536))
			if err != nil {
				return err
			}
			written, err := c.Client.WriteFile(ctx, c.paramString("filename", "payload"), data)
			if err = operation("write", written, err); err != nil {
				return err
			}
			if err = c.Checks.Length("write-complete", int64(len(data)), written.Bytes); err != nil {
				return err
			}
			warm, r, err := c.Cache.ReadFileDirect(ctx, c.paramString("filename", "payload"))
			if err == nil && directUnsupported(r) {
				return incomplete(c, fmt.Sprintf("direct read unsupported (errno=%d)", r.Errno))
			}
			if err = operation("direct warm read", r, err); err != nil {
				return err
			}
			if err = errors.Join(c.Checks.Length("warm-length", int64(len(data)), int64(len(warm))), c.Checks.Content("warm-content", data, warm)); err != nil {
				return err
			}
			return nil
		case "测量远程缓存读取":
			epoch := fmt.Sprintf("%s/%d/%s/%s", c.Cache.Identity().HostID, c.Cache.Identity().MountID, c.Cache.Identity().Source, c.Cache.Identity().Root)
			snapshot := func() (cachepath.Snapshot, error) {
				raw, op, e := c.Cache.CacheStats(ctx)
				if e != nil {
					return cachepath.Snapshot{}, fmt.Errorf("cache stats unavailable: %w", e)
				}
				if op.Errno != 0 {
					return cachepath.Snapshot{}, fmt.Errorf("cache stats unavailable (errno=%d)", op.Errno)
				}
				return cachepath.Parse(raw, epoch)
			}
			quietBefore, err := snapshot()
			if err != nil {
				return incomplete(c, err.Error())
			}
			quietPeriod := c.CacheQuietPeriod
			if quietPeriod <= 0 {
				quietPeriod = time.Second
			}
			timer := time.NewTimer(quietPeriod)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
			}
			quietAfter, err := snapshot()
			if err != nil {
				return incomplete(c, err.Error())
			}
			actual, r, err := c.Cache.ReadFileDirect(ctx, c.paramString("filename", "payload"))
			if err == nil && directUnsupported(r) {
				return incomplete(c, fmt.Sprintf("direct read unsupported (errno=%d)", r.Errno))
			}
			if err = operation("measured direct read", r, err); err != nil {
				return err
			}
			if err = errors.Join(c.Checks.Length("read-length", int64(len(data)), int64(len(actual))), c.Checks.Content("read-content", data, actual)); err != nil {
				return err
			}
			after, err := snapshot()
			if err != nil {
				return incomplete(c, err.Error())
			}
			*c.CacheEvidence = cachepath.Evaluate(quietBefore, quietAfter, quietAfter, after, len(data))
			switch c.CacheEvidence.Status {
			case cachepath.Inconclusive:
				return &InconclusiveError{Reason: c.CacheEvidence.Reason}
			case cachepath.Fail:
				return c.Checks.Bool("cache-path", true, false)
			case cachepath.Pass:
				if err = c.Checks.Bool("cache-path", true, true); err != nil {
					return err
				}
			default:
				return incomplete(c, "unknown cache path verdict")
			}
			return nil
		case "删除缓存用例文件":
			return remove(ctx, c)
		default:
			return fmt.Errorf("unsupported cache operation %q", step.Operation)
		}
	}
}

func directUnsupported(r executor.OpResult) bool {
	return r.Errno == int(syscall.EINVAL) || r.Errno == int(syscall.EOPNOTSUPP)
}

func incomplete(c *CaseContext, reason string) error {
	*c.CacheEvidence = cachepath.Evidence{Status: cachepath.Inconclusive, Reason: reason}
	return &InconclusiveError{Reason: reason}
}
