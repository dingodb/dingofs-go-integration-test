package cases

import (
	"bytes"
	"context"
	"fmt"
	"syscall"
	"time"
)

func NestedSubdirMapping(ctx context.Context, c *CaseContext) error {
	return phasesNestedSubdirMapping(ctx, c, directMetadataPhase(ctx))
}

func phasesNestedSubdirMapping(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("通过完整挂载写入正向文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c.Client == nil || c.Reader == nil {
		return fmt.Errorf("full and nested subdir clients required")
	}
	prefix := c.paramString("subdir", "nested/scope") + "/"
	a := []byte("from-full-mount")
	b := []byte("from-subdir-mount")
	r, e := c.Client.WriteFile(ctx, prefix+"forward", a)
	if e = operation("full write", r, e); e != nil {
		return e
	}
	published := time.Now()
	if e = c.Checks.Length("full-write", int64(len(a)), r.Bytes); e != nil {
		return e
	}
	ctx, phaseErr = begin("通过子目录挂载核验正向文件")
	if phaseErr != nil {
		return phaseErr
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "subdir_nested", published); barrierErr != nil {
		return barrierErr
	}
	got, r, e := c.Reader.ReadFile(ctx, "forward")
	if e = operation("subdir read", r, e); e != nil {
		return e
	}
	if e = c.Checks.Content("sub-read", a, got); e != nil {
		return e
	}
	ctx, phaseErr = begin("通过子目录挂载写入反向文件")
	if phaseErr != nil {
		return phaseErr
	}
	r, e = c.Reader.WriteFile(ctx, "reverse", b)
	if e = operation("subdir write", r, e); e != nil {
		return e
	}
	published = time.Now()
	if e = c.Checks.Length("sub-write", int64(len(b)), r.Bytes); e != nil {
		return e
	}
	ctx, phaseErr = begin("通过完整挂载核验反向文件")
	if phaseErr != nil {
		return phaseErr
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "subdir_nested", published); barrierErr != nil {
		return barrierErr
	}
	got, r, e = c.Client.ReadFile(ctx, prefix+"reverse")
	if e = operation("full read", r, e); e != nil {
		return e
	}
	if e = c.Checks.Content("full-read", b, got); e != nil {
		return e
	}
	return c.Checks.Bool("mapping-exact", true, bytes.Equal(got, b))
}

func SubdirRenameBoundaryVisibility(ctx context.Context, c *CaseContext) error {
	return phasesSubdirRenameBoundaryVisibility(ctx, c, directMetadataPhase(ctx))
}

func phasesSubdirRenameBoundaryVisibility(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("将文件移入子目录并核验")
	if phaseErr != nil {
		return phaseErr
	}
	if c.WriterMetadata == nil {
		return fmt.Errorf("writer rename capability required")
	}
	prefix := c.paramString("subdir", "nested/scope") + "/"
	payload := []byte("boundary-content")
	r, e := c.Client.WriteFile(ctx, "outside", payload)
	if e = operation("create outside", r, e); e != nil {
		return e
	}
	r, e = c.WriterMetadata.Rename(ctx, "outside", prefix+"inside")
	if e = operation("rename in", r, e); e != nil {
		return e
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "subdir_nested"); barrierErr != nil {
		return barrierErr
	}
	got, r, e := c.Reader.ReadFile(ctx, "inside")
	if e = operation("subdir read after rename in", r, e); e != nil {
		return e
	}
	if e = c.Checks.Content("rename-in-visible", payload, got); e != nil {
		return e
	}
	ctx, phaseErr = begin("将文件移出子目录并核验")
	if phaseErr != nil {
		return phaseErr
	}
	r, e = c.WriterMetadata.Rename(ctx, prefix+"inside", "outside-again")
	if e = operation("rename out", r, e); e != nil {
		return e
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "subdir_nested"); barrierErr != nil {
		return barrierErr
	}
	_, r, e = c.Reader.ReadFile(ctx, "inside")
	if e != nil {
		return e
	}
	if e = c.Checks.Errno("rename-out-absent", int(syscall.ENOENT), r.Errno); e != nil {
		return e
	}
	got, r, e = c.Client.ReadFile(ctx, "outside-again")
	if e = operation("full read after rename out", r, e); e != nil {
		return e
	}
	return c.Checks.Content("rename-out-full", payload, got)
}
