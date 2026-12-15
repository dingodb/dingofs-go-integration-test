package cases

import (
	"context"
	"dingofs-test/internal/check"
	"fmt"
	"syscall"
)

func SubdirBidirectionalVisibility(ctx context.Context, c *CaseContext) error {
	return phasesSubdirBidirectionalVisibility(ctx, c, directMetadataPhase(ctx))
}

func phasesSubdirBidirectionalVisibility(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("从全量挂载写入并在子目录读取")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil {
		return fmt.Errorf("full mount, subdir mount and checks required")
	}
	prefix := c.paramString("subdir", "scope") + "/"
	first, err := check.Payload(c.Seed, "subdir-forward", 1, 0, c.paramSize("version_size", 4096))
	if err != nil {
		return err
	}
	r, e := c.Client.WriteFile(ctx, prefix+"forward", first)
	if err = operation("write from full mount", r, e); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "subdir_mount"); barrierErr != nil {
		return barrierErr
	}
	if err = c.Checks.Bool("full-created", true, true); err != nil {
		return err
	}
	actual, r, e := c.Reader.ReadFile(ctx, "forward")
	if err = operation("read from subdir mount", r, e); err != nil {
		return err
	}
	if err = c.Checks.Content("sub-read", first, actual); err != nil {
		return err
	}
	ctx, phaseErr = begin("从子目录写入并在全量挂载读取")
	if phaseErr != nil {
		return phaseErr
	}
	second, err := check.Payload(c.Seed, "subdir-reverse", 2, 0, len(first))
	if err != nil {
		return err
	}
	r, e = c.Reader.WriteFile(ctx, "reverse", second)
	if err = operation("write from subdir mount", r, e); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "subdir_mount"); barrierErr != nil {
		return barrierErr
	}
	if err = c.Checks.Bool("sub-created", true, true); err != nil {
		return err
	}
	actual, r, e = c.Client.ReadFile(ctx, prefix+"reverse")
	if err = operation("read from full mount", r, e); err != nil {
		return err
	}
	if err = c.Checks.Content("full-read", second, actual); err != nil {
		return err
	}
	ctx, phaseErr = begin("从全量挂载覆盖并在子目录读取")
	if phaseErr != nil {
		return phaseErr
	}
	updated := append([]byte("updated:"), first...)
	r, e = c.Client.WriteFile(ctx, prefix+"forward", updated)
	if err = operation("overwrite from full mount", r, e); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "subdir_mount"); barrierErr != nil {
		return barrierErr
	}
	if err = c.Checks.Bool("full-overwrite", true, true); err != nil {
		return err
	}
	actual, r, e = c.Reader.ReadFile(ctx, "forward")
	if err = operation("read overwrite from subdir mount", r, e); err != nil {
		return err
	}
	if err = c.Checks.Content("sub-overwrite-read", updated, actual); err != nil {
		return err
	}
	ctx, phaseErr = begin("从子目录删除并在全量挂载确认")
	if phaseErr != nil {
		return phaseErr
	}
	r, e = c.Reader.Remove(ctx, "reverse")
	if err = operation("remove from subdir mount", r, e); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "subdir_mount"); barrierErr != nil {
		return barrierErr
	}
	if err = c.Checks.Bool("sub-removed", true, true); err != nil {
		return err
	}
	_, r, e = c.Client.ReadFile(ctx, prefix+"reverse")
	if e != nil {
		return e
	}
	return c.Checks.Errno("full-absent", int(syscall.ENOENT), r.Errno)
}

func SubdirRemountPersistence(ctx context.Context, c *CaseContext) error {
	return phasesSubdirRemountPersistence(ctx, c, directMetadataPhase(ctx))
}

func phasesSubdirRemountPersistence(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布待重挂验证的文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil || c.Remount == nil {
		return fmt.Errorf("subdir restart capability required")
	}
	prefix := c.paramString("subdir", "scope") + "/"
	payload, err := check.Payload(c.Seed, "subdir-remount", 1, 0, c.paramSize("version_size", 4096))
	if err != nil {
		return err
	}
	r, e := c.Client.WriteFile(ctx, prefix+"persistent", payload)
	if err = operation("publish persistent file", r, e); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "subdir_mount"); barrierErr != nil {
		return barrierErr
	}
	if err = c.Checks.Bool("published", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("从子目录挂载核验初始内容")
	if phaseErr != nil {
		return phaseErr
	}
	actual, r, e := c.Reader.ReadFile(ctx, "persistent")
	if err = operation("read before subdir remount", r, e); err != nil {
		return err
	}
	if err = c.Checks.Content("before-remount", payload, actual); err != nil {
		return err
	}
	ctx, phaseErr = begin("重新挂载子目录")
	if phaseErr != nil {
		return phaseErr
	}
	restarted, safe, err := c.Remount(ctx, payload)
	if err != nil {
		return err
	}
	if restarted == nil || !safe {
		return fmt.Errorf("restart returned nil reader")
	}
	if err = c.Checks.Bool("remounted", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("通过新挂载核验持久内容")
	if phaseErr != nil {
		return phaseErr
	}
	actual, r, e = restarted.ReadFile(ctx, "persistent")
	if err = operation("read after subdir remount", r, e); err != nil {
		return err
	}
	return c.Checks.Content("after-remount", payload, actual)
}
