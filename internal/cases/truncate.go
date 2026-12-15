package cases

import (
	"context"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"syscall"
	"time"
)

const truncateInitialSize = 4 << 20
const truncateFinalSize = (1 << 20) + 1

// TruncateVisibility 验证双客户端对 4 MiB 文件截断后的大小、内容和 EOF。
// 步骤：写端发布完整文件，读端核对；写端截断至 1 MiB + 1 字节，
// 读端按契约重新打开并校验保留字节和尾部 EOF；删除后检查不可见。
// 判定：内容、大小或删除超过窗口仍错误为 FAIL；操作或传输异常为 ERROR。
func TruncateVisibility(ctx context.Context, c *CaseContext) error {
	for _, phase := range []string{"baseline", "truncate", "cleanup"} {
		if err := truncateVisibilityPhase(ctx, c, phase); err != nil {
			return err
		}
	}
	return nil
}

func truncateVisibilityPhase(ctx context.Context, c *CaseContext, phase string) error {
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterMutation == nil || c.ReaderMetadata == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, truncate client, metadata client and checks are required")
	}
	initialSize := c.paramSize("initial_size", truncateInitialSize)
	finalSize := c.paramSize("truncated_size", truncateFinalSize)
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	data, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, initialSize)
	if err != nil {
		return err
	}
	switch phase {
	case "baseline":
		written, err := c.Client.WriteFile(ctx, c.paramString("filename", "payload"), data)
		mutationDone := time.Now()
		if err = operation("writer write", written, err); err != nil {
			return err
		}
		if err = c.Checks.Length("write-complete", int64(initialSize), written.Bytes); err != nil {
			return err
		}
		actual, read, elapsed, err := waitContent(ctx, c.Reader, c.paramString("filename", "payload"), data, window, mutationDone, baselineObservation(c.ConsistencyContract), "baseline", c.Observations)
		if err != nil {
			return err
		}
		if read.Errno == int(syscall.ENOENT) {
			actual = nil
		}
		if err = errors.Join(c.Checks.Duration("reader-baseline-converged", window, elapsed), c.Checks.Length("reader-baseline-length", int64(initialSize), int64(len(actual))), c.Checks.Content("reader-baseline-content", data, actual)); err != nil {
			return err
		}
		return nil
	case "truncate":
		truncated, err := c.WriterMutation.Truncate(ctx, c.paramString("filename", "payload"), int64(finalSize))
		mutationDone := time.Now()
		if err = operation("writer truncate", truncated, err); err != nil {
			return err
		}
		if err = c.Checks.Errno("truncate-complete", 0, truncated.Errno); err != nil {
			return err
		}
		expected := data[:finalSize]
		round, elapsed, err := waitFileObservation(ctx, c.Reader, c.ReaderMetadata, c.paramString("filename", "payload"), expected, checkVisibleContent, nil, window, mutationDone, c.ConsistencyContract, "truncate", c.Observations, data)
		if err != nil {
			return err
		}
		actual := round.data
		if err = errors.Join(
			c.Checks.Duration("reader-truncate-converged", window, elapsed),
			c.Checks.Length("reader-truncated-size", int64(finalSize), round.meta.Size),
			c.Checks.Length("reader-truncated-length", int64(finalSize), int64(len(actual))),
			c.Checks.Content("reader-truncated-content", expected, actual),
		); err != nil {
			return fmt.Errorf("reader truncate did not converge: %w", err)
		}
		if !fileObservationPresent(round) {
			return &ConsistencyError{Reason: "truncated file stat/open did not identify a regular file"}
		}
		return nil
	case "cleanup":
		removed, err := c.Client.Remove(ctx, c.paramString("filename", "payload"))
		mutationDone := time.Now()
		if err = operation("writer remove", removed, err); err != nil {
			return err
		}
		exists, elapsed, err := waitDeleted(ctx, c.Reader, c.paramString("filename", "payload"), window, mutationDone, c.ConsistencyContract, "delete", c.Observations)
		if err != nil {
			return err
		}
		return errors.Join(c.Checks.Duration("reader-delete-converged", window, elapsed), c.Checks.Bool("reader-deleted", false, exists))
	default:
		return fmt.Errorf("unknown truncate phase %q", phase)
	}
}
