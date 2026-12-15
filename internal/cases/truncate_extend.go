package cases

import (
	"context"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"syscall"
	"time"
)

const truncateExtendInitialSize = 1 << 20
const truncateExtendFinalSize = 8 << 20

// TruncateExtendZeroFill 验证双客户端对文件扩展后原内容、零填充、大小和 EOF 的观察。
// 步骤：写端建立 1 MiB 文件，读端核对基线；写端 truncate 至 8 MiB，
// 读端按契约重新打开并检查原前缀不变、新增 7 MiB 全零、stat 大小和读取长度；
// 最后删除文件并检查读端不可见。
// 判定：任何必需观察超出窗口仍错误为 FAIL；执行或传输错误为 ERROR。
func TruncateExtendZeroFill(ctx context.Context, c *CaseContext) error {
	return truncateExtendZeroFillPhases(ctx, c, directDataPhases(ctx))
}

func truncateExtendZeroFillPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("写入并核对原文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterMutation == nil || c.ReaderMetadata == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, truncate client, metadata client and checks are required")
	}
	initialSize := c.paramSize("initial_size", truncateExtendInitialSize)
	finalSize := c.paramSize("extended_size", truncateExtendFinalSize)
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	initial, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, initialSize)
	if err != nil {
		return err
	}
	written, err := c.Client.WriteFile(ctx, c.paramString("filename", "payload"), initial)
	mutationDone := time.Now()
	if err = operation("writer write", written, err); err != nil {
		return err
	}
	if err = c.Checks.Length("write-complete", int64(initialSize), written.Bytes); err != nil {
		return err
	}
	actual, read, elapsed, err := waitContent(ctx, c.Reader, c.paramString("filename", "payload"), initial, window, mutationDone, c.ConsistencyContract, "baseline", c.Observations)
	if err != nil {
		return err
	}
	if read.Errno == int(syscall.ENOENT) {
		actual = nil
	}
	if err = errors.Join(c.Checks.Duration("reader-baseline-converged", window, elapsed), c.Checks.Length("reader-baseline-length", int64(initialSize), int64(len(actual))), c.Checks.Content("reader-baseline-content", initial, actual)); err != nil {
		return err
	}

	ctx, phaseErr = begin("扩展文件并验证零填充")
	if phaseErr != nil {
		return phaseErr
	}
	truncated, err := c.WriterMutation.Truncate(ctx, c.paramString("filename", "payload"), int64(finalSize))
	mutationDone = time.Now()
	if err = operation("writer extend", truncated, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("extend-complete", 0, truncated.Errno); err != nil {
		return err
	}
	expected := make([]byte, finalSize)
	copy(expected, initial)
	round, elapsed, err := waitFileObservation(ctx, c.Reader, c.ReaderMetadata, c.paramString("filename", "payload"), expected, checkVisibleContent, nil, window, mutationDone, c.ConsistencyContract, "extend", c.Observations, initial)
	if err != nil {
		var violation *ConsistencyError
		if errors.As(err, &violation) {
			prefix := round.data[:min(len(round.data), initialSize)]
			var tail []byte
			if len(round.data) > initialSize {
				tail = round.data[initialSize:]
			}
			return errors.Join(err, c.Checks.Content("reader-extended-prefix", initial, prefix), c.Checks.Content("reader-extended-zero-fill", expected[initialSize:], tail))
		}
		return err
	}
	actual = round.data
	prefix := actual[:min(len(actual), initialSize)]
	var tail []byte
	if len(actual) > initialSize {
		tail = actual[initialSize:]
	}
	if err = errors.Join(
		c.Checks.Duration("reader-extend-converged", window, elapsed),
		c.Checks.Bool("reader-extended-exists", true, fileObservationPresent(round)),
		c.Checks.Length("reader-extended-size", int64(finalSize), round.meta.Size),
		c.Checks.Length("reader-extended-length", int64(finalSize), int64(len(actual))),
		c.Checks.Content("reader-extended-prefix", initial, prefix),
		c.Checks.Content("reader-extended-zero-fill", expected[initialSize:], tail),
	); err != nil {
		return fmt.Errorf("reader extension did not converge: %w", err)
	}
	ctx, phaseErr = begin("删除并验证读端路径消失")
	if phaseErr != nil {
		return phaseErr
	}
	removed, err := c.Client.Remove(ctx, c.paramString("filename", "payload"))
	mutationDone = time.Now()
	if err = operation("writer remove", removed, err); err != nil {
		return err
	}
	exists, elapsed, err := waitDeleted(ctx, c.Reader, c.paramString("filename", "payload"), window, mutationDone, c.ConsistencyContract, "delete", c.Observations)
	if err != nil {
		return err
	}
	return errors.Join(c.Checks.Duration("reader-delete-converged", window, elapsed), c.Checks.Bool("reader-deleted", false, exists))
}
