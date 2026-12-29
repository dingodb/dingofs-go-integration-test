package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"syscall"
	"time"
)

type directVisibilityReader struct {
	Client
	CacheClient
}

func (r directVisibilityReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	data, result, err := r.CacheClient.ReadFileDirect(ctx, path)
	if err == nil && directUnsupported(result) {
		return nil, result, &InconclusiveError{Reason: fmt.Sprintf("direct read unsupported (errno=%d)", result.Errno)}
	}
	return data, result, err
}

// RemoteCacheOverwriteVisibility 实现 data.remote_cache_overwrite_visibility，
// 验证双客户端覆盖写可见性及读端远程缓存路径。
// 步骤：写端依次发布 64 KiB 的 v1、v2；读端各自直接读取至内容收敛；
// 等待静默窗口并采样计数器，测量读端再次直接读取 v2 的缓存指标；
// 最后检查删除对读端可见。
// 判定：两版内容和删除均在各自窗口内收敛，且测量窗口远程字节和命中增加、
// miss 与本地加载不增加；内容错误为 FAIL，路径证据不足为 INCONCLUSIVE。
func RemoteCacheOverwriteVisibility(ctx context.Context, c *CaseContext) error {
	return remoteCacheOverwriteVisibility(ctx, c, false)
}

// RemoteSharedOverwriteVisibility 实现 data.remote_shared_cache_overwrite_visibility。
// 目标：验证两端共用远程缓存组时，覆盖写不会让读端持续返回旧版。
// 步骤：读端先直接读并测量 v1 的远程缓存路径；写端覆盖为 v2 后，
// 读端在窗口内读到新版并再次测量路径；最后检查删除可见性。
// 判定：两版内容和删除收敛，且两次测量都显示远程命中、无 miss 和本地加载；
// 内容持续陈旧为 FAIL，路径证据不足为 INCONCLUSIVE。
func RemoteSharedOverwriteVisibility(ctx context.Context, c *CaseContext) error {
	return remoteCacheOverwriteVisibility(ctx, c, true)
}

func remoteCacheOverwriteVisibility(ctx context.Context, c *CaseContext, baseline bool) error {
	return remoteCacheOverwriteVisibilityPhases(ctx, c, baseline, directDataPhases(ctx))
}

func remoteCacheOverwriteVisibilityPhases(ctx context.Context, c *CaseContext, baseline bool, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("写入并验证第一版")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Cache == nil || c.Checks == nil || c.CacheEvidence == nil {
		return fmt.Errorf("writer, reader, cache observer, checks and evidence are required")
	}
	if baseline && c.BaselineCacheEvidence == nil {
		return fmt.Errorf("baseline cache evidence is required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	directReader := directVisibilityReader{Client: c.Reader, CacheClient: c.Cache}
	var firstVersion, latest []byte
	for _, generation := range []uint64{1, 2} {
		if generation == 2 {
			ctx, phaseErr = begin("覆盖并验证第二版")
			if phaseErr != nil {
				return phaseErr
			}
		}
		data, err := check.Payload(c.Seed, c.paramString("filename", "payload"), generation, 0, c.paramSize("version_size", 65536))
		if err != nil {
			return err
		}
		if generation == 1 {
			firstVersion = data
		}
		latest = data
		written, err := c.Client.WriteFile(ctx, c.paramString("filename", "payload"), data)
		mutationDone := time.Now()
		if err = operation("writer write", written, err); err != nil {
			return err
		}
		version := fmt.Sprintf("v%d", generation)
		if err = c.Checks.Length("write-complete/"+version, int64(len(data)), written.Bytes); err != nil {
			return err
		}
		actual, read, elapsed, err := waitContent(ctx, directReader, c.paramString("filename", "payload"), data, window, mutationDone, c.ConsistencyContract, version, c.Observations, firstVersion, nil)
		if err != nil {
			var incomplete *InconclusiveError
			if errors.As(err, &incomplete) {
				evidence := c.CacheEvidence
				if baseline && generation == 1 {
					evidence = c.BaselineCacheEvidence
				}
				return incompleteCachePath(evidence, err.Error())
			}
			return err
		}
		if read.Errno == int(syscall.ENOENT) {
			actual = nil
		}
		err = errors.Join(
			c.Checks.Duration("reader-converged/"+version, window, elapsed),
			c.Checks.Length("reader-length/"+version, int64(len(data)), int64(len(actual))),
			c.Checks.Content("reader-content/"+version, data, actual),
		)
		if err != nil {
			if generation == 2 && bytes.Equal(actual, firstVersion) {
				return fmt.Errorf("reader observed stale version 1 beyond %s (elapsed %s): %w", window, elapsed, err)
			}
			return fmt.Errorf("reader did not converge within %s (elapsed %s, errno=%d, expected=%x actual=%x): %w", window, elapsed, read.Errno, sha256.Sum256(data), sha256.Sum256(actual), err)
		}
		if baseline && generation == 1 {
			if err := measureVisibilityCacheRead(ctx, c, c.paramString("filename", "payload"), data, "cache-read-length/v1", "cache-read-content/v1", "cache-path/v1", c.BaselineCacheEvidence); err != nil {
				return err
			}
		}
	}
	if !baseline {
		ctx, phaseErr = begin("测量第二版直接读取的远程缓存指标")
		if phaseErr != nil {
			return phaseErr
		}
	}
	if err := measureVisibilityCacheRead(ctx, c, c.paramString("filename", "payload"), latest, "cache-read-length", "cache-read-content", "cache-path", c.CacheEvidence); err != nil {
		return err
	}
	ctx, phaseErr = begin("删除并确认路径消失")
	if phaseErr != nil {
		return phaseErr
	}
	removed, err := c.Client.Remove(ctx, c.paramString("filename", "payload"))
	mutationDone := time.Now()
	if err = operation("writer remove", removed, err); err != nil {
		return err
	}
	exists, elapsed, err := waitDeleted(ctx, c.Reader, c.paramString("filename", "payload"), window, mutationDone, c.ConsistencyContract, "delete", c.Observations)
	if err != nil {
		return err
	}
	if err = errors.Join(c.Checks.Duration("reader-delete-converged", window, elapsed), c.Checks.Bool("reader-deleted", false, exists)); err != nil {
		return fmt.Errorf("reader deletion did not converge within %s (elapsed %s): %w", window, elapsed, err)
	}
	return nil
}

func measureVisibilityCacheRead(ctx context.Context, c *CaseContext, path string, expected []byte, lengthKey, contentKey, pathKey string, evidence *cachepath.Evidence) error {
	err := sampleRemoteRead(ctx, c.Cache, c.CacheQuietPeriod, len(expected), evidence, func() error {
		actual, read, err := c.Cache.ReadFileDirect(ctx, path)
		if err == nil && directUnsupported(read) {
			return incompleteCachePath(evidence, fmt.Sprintf("direct read unsupported (errno=%d)", read.Errno))
		}
		if err = operation("measured direct read", read, err); err != nil {
			return err
		}
		if err = errors.Join(c.Checks.Length(lengthKey, int64(len(expected)), int64(len(actual))), c.Checks.Content(contentKey, expected, actual)); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	return checkRemotePath(c.Checks, pathKey, evidence)
}

func sampleRemoteRead(ctx context.Context, cache CacheClient, quietPeriod time.Duration, size int, evidence *cachepath.Evidence, read func() error) error {
	snapshot := func() (cachepath.Snapshot, error) {
		id := cache.Identity()
		epoch := fmt.Sprintf("%s/%d/%s/%s", id.HostID, id.MountID, id.Source, id.Root)
		raw, result, err := cache.CacheStats(ctx)
		if err != nil {
			return cachepath.Snapshot{}, fmt.Errorf("cache stats unavailable: %w", err)
		}
		if result.Errno != 0 {
			return cachepath.Snapshot{}, fmt.Errorf("cache stats unavailable (errno=%d)", result.Errno)
		}
		return cachepath.Parse(raw, epoch)
	}
	quietBefore, err := snapshot()
	if err != nil {
		return incompleteCachePath(evidence, err.Error())
	}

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
		return incompleteCachePath(evidence, err.Error())
	}
	if err = read(); err != nil {
		return err
	}
	after, err := snapshot()
	if err != nil {
		return incompleteCachePath(evidence, err.Error())
	}
	*evidence = cachepath.Evaluate(quietBefore, quietAfter, quietAfter, after, size)
	return nil
}

func checkRemotePath(checks Checks, pathKey string, evidence *cachepath.Evidence) error {
	switch evidence.Status {
	case cachepath.Inconclusive:
		return &InconclusiveError{Reason: evidence.Reason}
	case cachepath.Fail:
		return checks.Bool(pathKey, true, false)
	case cachepath.Pass:
		return checks.Bool(pathKey, true, true)
	default:
		return incompleteCachePath(evidence, "unknown cache path verdict")
	}
}

func incompleteCachePath(evidence *cachepath.Evidence, reason string) error {
	*evidence = cachepath.Evidence{Status: cachepath.Inconclusive, Reason: reason}
	return &InconclusiveError{Reason: reason}
}
