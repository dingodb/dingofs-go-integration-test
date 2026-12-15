package cases

import (
	"context"
	"dingofs-test/internal/check"
	"fmt"
	"time"
)

// TruncateAppendVisibility checks that rewriting a truncated file discards
// its old tail before a later O_APPEND becomes visible to an independent reader.
func TruncateAppendVisibility(ctx context.Context, c *CaseContext) error {
	return truncateAppendVisibility(ctx, c, false)
}

const activeFinalObservation = "active-final"

func TruncateAppendContinuousVisibility(ctx context.Context, c *CaseContext) error {
	return truncateAppendVisibility(ctx, c, true)
}

func truncateAppendVisibility(ctx context.Context, c *CaseContext, activeReader bool) error {
	return truncateAppendVisibilityPhases(ctx, c, activeReader, directDataPhases(ctx))
}

func truncateAppendVisibilityPhases(ctx context.Context, c *CaseContext, activeReader bool, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("写入并观察初始文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.ReaderMetadata == nil || c.WriterMutation == nil || c.WriterAppend == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, metadata, truncate, append and checks required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	baseline, err := check.Payload(c.Seed, c.paramString("filename", appendPath), 1, 0, c.paramSize("initial_size", 65536))
	if err != nil {
		return err
	}
	rewrite, err := check.Payload(c.Seed, c.paramString("filename", appendPath), 2, 0, c.paramSize("rewrite_size", 32768))
	if err != nil {
		return err
	}
	tail, err := check.Payload(c.Seed, c.paramString("filename", appendPath), 3, 0, c.paramSize("append_size", 16384))
	if err != nil {
		return err
	}
	result, err := c.Client.WriteFile(ctx, c.paramString("filename", appendPath), baseline)
	start := time.Now()
	if err = operation("writer baseline write", result, err); err != nil {
		return err
	}
	if err = c.Checks.Length("baseline/write-complete", int64(len(baseline)), result.Bytes); err != nil {
		return err
	}
	if err = observeAppend(ctx, c, "baseline", baseline, nil, nil, window, start); err != nil {
		return err
	}
	ctx, phaseErr = begin("截断并验证空文件")
	if phaseErr != nil {
		return phaseErr
	}
	result, err = c.WriterMutation.Truncate(ctx, c.paramString("filename", appendPath), 0)
	start = time.Now()
	if err = operation("writer truncate", result, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("truncate/complete", 0, result.Errno); err != nil {
		return err
	}
	if err = observeAppend(ctx, c, "truncate", []byte{}, nil, nil, window, start, baseline); err != nil {
		return err
	}
	ctx, phaseErr = begin("重写并核对文件")
	if phaseErr != nil {
		return phaseErr
	}
	result, err = c.Client.WriteFile(ctx, c.paramString("filename", appendPath), rewrite)
	start = time.Now()
	if err = operation("writer rewrite", result, err); err != nil {
		return err
	}
	if err = c.Checks.Length("rewrite/write-complete", int64(len(rewrite)), result.Bytes); err != nil {
		return err
	}
	rewriteContext := *c
	if activeReader {
		rewriteContext.ConsistencyContract = activeFinalObservation
	}
	if err = observeAppend(ctx, &rewriteContext, "rewrite", rewrite, nil, nil, window, start); err != nil {
		return err
	}
	ctx, phaseErr = begin("追加并核对前缀和尾部")
	if phaseErr != nil {
		return phaseErr
	}
	result, err = c.WriterAppend.AppendFile(ctx, c.paramString("filename", appendPath), tail)
	start = time.Now()
	if err = operation("writer append", result, err); err != nil {
		return err
	}
	if err = c.Checks.Length("append/write-complete", int64(len(tail)), result.Bytes); err != nil {
		return err
	}
	final := append(append([]byte(nil), rewrite...), tail...)
	if err = observeAppend(ctx, c, "append", final, rewrite, tail, window, start); err != nil {
		return err
	}
	ctx, phaseErr = begin("删除并核对路径消失")
	if phaseErr != nil {
		return phaseErr
	}
	result, err = c.Client.Remove(ctx, c.paramString("filename", appendPath))
	start = time.Now()
	if err = operation("writer remove", result, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("cleanup/remove-complete", 0, result.Errno); err != nil {
		return err
	}
	return observeAppend(ctx, c, "cleanup", nil, nil, nil, window, start, final)
}
