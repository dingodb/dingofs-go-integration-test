package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"fmt"
	"time"
)

// SerialStrictMatrix verifies five completed publication boundaries with a
// fresh first-open digest on an independent client at every generation.
func SerialStrictMatrix(ctx context.Context, c *CaseContext) error {
	return serialStrictMatrixPhases(ctx, c, directDataPhases(ctx))
}

func serialStrictMatrixPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布初始版本并验证")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterSync == nil || c.WriterBoundary == nil || c.WriterMetadata == nil || c.ReaderCTO == nil || c.ReaderMetadata == nil || c.ReaderBoundary == nil || c.Checks == nil {
		return fmt.Errorf("strict serial matrix requires writer, reader, sync, metadata and boundary operations")
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("strict serial matrix requires close-to-open contract")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	name := c.paramString("filename", "payload")
	size := c.paramSize("version_size", 4096)
	if size < 2 {
		return fmt.Errorf("version_size must exceed one byte")
	}
	v1, err := check.Payload(c.Seed, name, 1, 0, size)
	if err != nil {
		return err
	}
	v2, err := check.Payload(c.Seed, name, 2, 0, size)
	if err != nil {
		return err
	}
	v5, err := check.Payload(c.Seed, name, 3, 0, size)
	if err != nil {
		return err
	}
	verify := func(phase, path string, want []byte) error {
		sum := sha256.Sum256(want)
		copyContext := *c
		copyContext.parameters = cloneMap(c.parameters)
		copyContext.parameters["filename"] = path
		return observeStrictCTO(ctx, &copyContext, phase, fmt.Sprintf("%x", sum), int64(len(want)), -1, time.Now(), window)
	}
	if err = writeStageVersion(ctx, c.WriterSync, name, v1); err != nil {
		return err
	}
	if err = c.Checks.Bool("publish/v1", true, true); err != nil {
		return err
	}
	if err = verify("v1", name, v1); err != nil {
		return err
	}
	ctx, phaseErr = begin("覆盖并验证")
	if phaseErr != nil {
		return phaseErr
	}
	if err = writeStageVersion(ctx, c.WriterSync, name, v2); err != nil {
		return err
	}
	if err = c.Checks.Bool("publish/v2", true, true); err != nil {
		return err
	}
	if err = verify("v2", name, v2); err != nil {
		return err
	}
	ctx, phaseErr = begin("缩短并验证")
	if phaseErr != nil {
		return phaseErr
	}
	shrink := int64(size / 2)
	r, e := c.WriterBoundary.TruncateSync(ctx, name, shrink)
	if err = operation("writer shrink and sync", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("publish/v3", true, true); err != nil {
		return err
	}
	v3 := v2[:shrink]
	if err = verify("v3", name, v3); err != nil {
		return err
	}
	ctx, phaseErr = begin("改名并核对旧路径")
	if phaseErr != nil {
		return phaseErr
	}
	moved := name + "-moved"
	r, e = c.WriterMetadata.Rename(ctx, name, moved)
	if err = operation("writer rename", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("publish/v4", true, true); err != nil {
		return err
	}
	if err = verify("v4", moved, v3); err != nil {
		return err
	}
	exists, probe, e := c.Reader.Exists(ctx, name)
	if err = operation("old path after rename", probe, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("old-path-absent", false, exists); err != nil {
		return err
	}
	ctx, phaseErr = begin("删除重建并核对新版本")
	if phaseErr != nil {
		return phaseErr
	}
	r, e = c.Client.Remove(ctx, moved)
	if err = operation("writer remove moved path", r, e); err != nil {
		return err
	}
	if err := finalConsistencyBarrier(ctx, c, "serial-unlink"); err != nil {
		return err
	}
	exists, probe, e = c.Reader.Exists(ctx, moved)
	if err = operation("deleted path before recreate", probe, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("deleted-path-absent", false, exists); err != nil {
		return err
	}
	if err = writeStageVersion(ctx, c.WriterSync, moved, v5); err != nil {
		return err
	}
	if err = c.Checks.Bool("publish/v5", true, true); err != nil {
		return err
	}
	return verify("v5", moved, v5)
}
