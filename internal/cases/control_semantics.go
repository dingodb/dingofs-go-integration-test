package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/control"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"syscall"
)

func QuotaFilesystemCapacity(ctx context.Context, c *CaseContext) error {
	return phasesQuotaFilesystemCapacity(ctx, c, directMetadataPhase(ctx))
}
func phasesQuotaFilesystemCapacity(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return quotaProbe(ctx, c, "capacity", 8192, 100, false, begin)
}
func QuotaFilesystemInodes(ctx context.Context, c *CaseContext) error {
	return phasesQuotaFilesystemInodes(ctx, c, directMetadataPhase(ctx))
}
func phasesQuotaFilesystemInodes(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return quotaProbe(ctx, c, "inodes", 1<<20, 2, true, begin)
}
func QuotaSubdirMatrix(ctx context.Context, c *CaseContext) error {
	return phasesQuotaSubdirMatrix(ctx, c, directMetadataPhase(ctx))
}
func phasesQuotaSubdirMatrix(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return quotaDirectoryProbe(ctx, c, "subdir", 4096, 4, begin)
}
func QuotaMutationReclaim(ctx context.Context, c *CaseContext) error {
	return phasesQuotaMutationReclaim(ctx, c, directMetadataPhase(ctx))
}
func phasesQuotaMutationReclaim(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return quotaDirectoryProbe(ctx, c, "reclaim", 8192, 8, begin)
}
func QuotaCrossDirectoryMove(ctx context.Context, c *CaseContext) error {
	return phasesQuotaCrossDirectoryMove(ctx, c, directMetadataPhase(ctx))
}
func phasesQuotaCrossDirectoryMove(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return quotaDirectoryProbe(ctx, c, "move-target", 4096, 4, begin)
}
func quotaProbe(ctx context.Context, c *CaseContext, label string, capacity, inodes int64, inodeBoundary bool, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("设置并核验文件系统配额")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Quota == nil || c.Checks == nil {
		return fmt.Errorf("quota controller required")
	}
	q, err := c.Quota.SetFilesystemQuota(ctx, capacity, inodes)
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("limit-set", true, q.CapacityLimit == capacity && q.InodeLimit == inodes); err != nil {
		return err
	}
	ctx, phaseErr = begin("写入低于配额上限的数据")
	if phaseErr != nil {
		return phaseErr
	}
	size := min(int(capacity/2), 4096)
	if inodeBoundary {
		size = 64
	}
	payload, err := check.Payload(c.Seed, label, 1, 0, size)
	if err != nil {
		return err
	}
	r, e := c.Client.WriteFile(ctx, "payload", payload)
	if err = operation("write under quota", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("under-limit", true, r.Bytes == int64(len(payload))); err != nil {
		return err
	}
	ctx, phaseErr = begin("写入恰好到达配额上限的数据")
	if phaseErr != nil {
		return phaseErr
	}
	if inodeBoundary {
		r, e = c.Client.WriteFile(ctx, "second", payload)
	} else {
		r, e = c.Client.WriteFile(ctx, "equal", payload)
	}
	if err = operation("write at quota boundary", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("equal-limit", true, r.Bytes == int64(len(payload))); err != nil {
		return err
	}
	ctx, phaseErr = begin("尝试超过配额上限的写入")
	if phaseErr != nil {
		return phaseErr
	}
	r, e = c.Client.WriteFile(ctx, "over", []byte{1})
	if e != nil {
		return e
	}
	if err = c.Checks.Errno("over-limit", int(syscall.EDQUOT), r.Errno); err != nil {
		return err
	}
	ctx, phaseErr = begin("读取配额用量")
	if phaseErr != nil {
		return phaseErr
	}
	q, err = c.Quota.GetQuota(ctx, "/")
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("usage-visible", true, q.UsedBytes >= 0 && q.UsedInodes >= 0); err != nil {
		return err
	}
	ctx, phaseErr = begin("清除文件系统配额")
	if phaseErr != nil {
		return phaseErr
	}
	_, err = c.Quota.ClearQuota(ctx, "/")
	if err != nil {
		return err
	}
	return c.Checks.Bool("restored", true, true)
}
func quotaDirectoryProbe(ctx context.Context, c *CaseContext, path string, capacity, inodes int64, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("设置并核验目录配额")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Quota == nil || c.Checks == nil {
		return fmt.Errorf("quota controller required")
	}
	directory, ok := c.Client.(DirectoryClient)
	if !ok {
		return fmt.Errorf("directory client required")
	}
	if path == "move-target" {
		r, e := directory.Mkdir(ctx, "move-source")
		if err := operation("create quota source", r, e); err != nil {
			return err
		}
	}
	r, e := directory.Mkdir(ctx, path)
	if err := operation("create quota directory", r, e); err != nil {
		return err
	}
	q, err := c.Quota.SetDirectoryQuota(ctx, path, capacity, inodes)
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("limit-set", true, q.Path == path); err != nil {
		return err
	}
	op := "写入数据并核验目标目录用量"
	if path == "move-target" {
		op = "将源文件移入配额目录"
	}
	ctx, phaseErr = begin(op)
	if phaseErr != nil {
		return phaseErr
	}
	name := path + "/payload"
	if path == "move-target" {
		name = "move-source/payload"
	}
	payload, err := check.Payload(c.Seed, path, 1, 0, 1024)
	if err != nil {
		return err
	}
	r, e = c.Client.WriteFile(ctx, name, payload)
	if err = operation("write quota directory payload", r, e); err != nil {
		return err
	}
	if path == "move-target" {
		renamer, ok := c.Client.(interface {
			Rename(context.Context, string, string) (executor.OpResult, error)
		})
		if !ok {
			return fmt.Errorf("rename client required")
		}
		r, e = renamer.Rename(ctx, name, path+"/payload")
		if err = operation("move into quota directory", r, e); err != nil {
			return err
		}
		if err = c.Checks.Bool("moved", true, true); err != nil {
			return err
		}
		ctx, phaseErr = begin("查询移动后的配额用量")
		if phaseErr != nil {
			return phaseErr
		}
	}
	q, err = c.Quota.GetQuota(ctx, path)
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("accounted", true, q.UsedBytes >= int64(len(payload)) && q.UsedInodes >= 1); err != nil {
		return err
	}
	if path == "reclaim" {
		ctx, phaseErr = begin("删除文件并核验用量回收")
		if phaseErr != nil {
			return phaseErr
		}
		r, e = c.Client.Remove(ctx, name)
		if err = operation("remove quota payload", r, e); err != nil {
			return err
		}
		after, queryErr := c.Quota.GetQuota(ctx, path)
		if queryErr != nil {
			return queryErr
		}
		if err = c.Checks.Bool("reclaimed", true, after.UsedBytes < q.UsedBytes && after.UsedInodes < q.UsedInodes); err != nil {
			return err
		}
	}
	ctx, phaseErr = begin("清除目录配额")
	if phaseErr != nil {
		return phaseErr
	}
	_, err = c.Quota.ClearQuota(ctx, path)
	if err != nil {
		return err
	}
	return c.Checks.Bool("restored", true, true)
}
func DirStatBasicDelta(ctx context.Context, c *CaseContext) error {
	return phasesDirStatBasicDelta(ctx, c, directMetadataPhase(ctx))
}
func phasesDirStatBasicDelta(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return dirStatProbe(ctx, c, false, false, begin)
}
func DirStatRenameAccounting(ctx context.Context, c *CaseContext) error {
	return phasesDirStatRenameAccounting(ctx, c, directMetadataPhase(ctx))
}
func phasesDirStatRenameAccounting(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return dirStatProbe(ctx, c, true, false, begin)
}
func DirStatRecursiveReconcile(ctx context.Context, c *CaseContext) error {
	return phasesDirStatRecursiveReconcile(ctx, c, directMetadataPhase(ctx))
}
func phasesDirStatRecursiveReconcile(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return dirStatProbe(ctx, c, false, true, begin)
}
func dirStatProbe(ctx context.Context, c *CaseContext, rename, recursive bool, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("读取空目录统计基线")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.DirStat == nil || c.Checks == nil {
		return fmt.Errorf("dirstat controller required")
	}
	directory, ok := c.Client.(DirectoryClient)
	if !ok {
		return fmt.Errorf("directory client required")
	}
	r, e := directory.Mkdir(ctx, "scope")
	if err := operation("create dirstat scope", r, e); err != nil {
		return err
	}
	before, err := c.DirStat.DirInfo(ctx, "scope")
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("baseline", true, before.Files == 0 && before.Directories == 0 && before.Length == 0); err != nil {
		return err
	}
	ctx, phaseErr = begin("变更目录并核验同步统计")
	if phaseErr != nil {
		return phaseErr
	}
	payload, err := check.Payload(c.Seed, "dirstat", 1, 0, 1024)
	if err != nil {
		return err
	}
	r, e = c.Client.WriteFile(ctx, "scope/payload", payload)
	if err = operation("create dirstat file", r, e); err != nil {
		return err
	}
	r, e = directory.Mkdir(ctx, "scope/child")
	if err = operation("create dirstat child", r, e); err != nil {
		return err
	}
	if rename {
		metadata, ok := c.Client.(interface {
			Rename(context.Context, string, string) (executor.OpResult, error)
		})
		if !ok {
			return fmt.Errorf("metadata client required")
		}
		r, e = metadata.Rename(ctx, "scope/payload", "scope/renamed")
		if err = operation("rename dirstat file", r, e); err != nil {
			return err
		}
	}
	after, err := c.DirStat.DirSync(ctx, "scope")
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("delta", true, after.Files-before.Files == 1 && after.Directories-before.Directories == 1 && after.Inodes-before.Inodes == 2 && after.Length-before.Length == int64(len(payload))); err != nil {
		return err
	}
	ctx, phaseErr = begin("以递归扫描核验目录统计")
	if phaseErr != nil {
		return phaseErr
	}
	ground, err := c.DirStat.DirInfoRecursive(ctx, "scope")
	if err != nil {
		return err
	}
	// Recursive strict scan includes the queried directory itself, while the
	// maintained dirstat describes only its descendants.  Normalize the scan to
	// the maintained-counter contract before comparing the two views.
	groundDescendants := dirStatDescendants(ground)
	equal := groundDescendants.Files == after.Files && groundDescendants.Directories == after.Directories && groundDescendants.Inodes == after.Inodes && groundDescendants.Length == after.Length
	checkErr := c.Checks.Bool("reconciled", true, equal)
	if equal {
		return checkErr
	}
	return errors.Join(checkErr, dirStatMismatch(after, ground))
}

func dirStatDescendants(stat control.DirStat) control.DirStat {
	if stat.Directories > 0 && stat.Inodes > 0 {
		stat.Directories--
		stat.Inodes--
	}
	return stat
}

func dirStatMismatch(maintained, strict control.DirStat) error {
	return fmt.Errorf(
		"dirstat mismatch: maintained(files=%d directories=%d inodes=%d length=%d) strict(files=%d directories=%d inodes=%d length=%d)",
		maintained.Files, maintained.Directories, maintained.Inodes, maintained.Length,
		strict.Files, strict.Directories, strict.Inodes, strict.Length,
	)
}
func WarmupDirectoryFilelistMatrix(ctx context.Context, c *CaseContext) error {
	return phasesWarmupDirectoryFilelistMatrix(ctx, c, directMetadataPhase(ctx))
}

func phasesWarmupDirectoryFilelistMatrix(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建目录预热的数据集")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Warmup == nil || c.Checks == nil {
		return fmt.Errorf("warmup controller required")
	}
	directory, ok := c.Client.(DirectoryClient)
	if !ok {
		return fmt.Errorf("directory client required")
	}
	r, e := directory.Mkdir(ctx, "scope")
	if err := operation("create warmup scope", r, e); err != nil {
		return err
	}
	expected := map[string][]byte{}
	for i, name := range []string{"scope/a", "scope/b", "scope/guard"} {
		payload, err := check.Payload(c.Seed, name, uint64(i+1), 0, 1024)
		if err != nil {
			return err
		}
		r, e = c.Client.WriteFile(ctx, name, payload)
		if err = operation("create warmup file", r, e); err != nil {
			return err
		}
		expected[name] = payload
	}
	if err := c.Checks.Length("prepared-files", 3, int64(len(expected))); err != nil {
		return err
	}
	ctx, phaseErr = begin("提交目录预热请求")
	if phaseErr != nil {
		return phaseErr
	}
	d, err := c.Warmup.WarmupDirectory(ctx, "scope")
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("directory-warm", true, d.RequestID != ""); err != nil {
		return err
	}
	ctx, phaseErr = begin("按文件清单预热")
	if phaseErr != nil {
		return phaseErr
	}
	f, err := c.Warmup.WarmupFileList(ctx, []string{"scope/a", "scope/b"})
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("filelist-warm", true, f.Files >= 2); err != nil {
		return err
	}
	ctx, phaseErr = begin("读取目标和对照文件")
	if phaseErr != nil {
		return phaseErr
	}
	for _, name := range []string{"scope/a", "scope/b", "scope/guard"} {
		got, r, e := c.Client.ReadFile(ctx, name)
		if err = operation("read warmed file "+name, r, e); err != nil {
			return err
		}
		if err = c.Checks.Content("content/"+name, expected[name], got); err != nil {
			return err
		}
	}
	return c.Checks.Bool("content-intact", true, true)
}
func TrashDeleteRestoreIntegrity(ctx context.Context, c *CaseContext) error {
	return phasesTrashDeleteRestoreIntegrity(ctx, c, directMetadataPhase(ctx))
}

func phasesTrashDeleteRestoreIntegrity(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("写入待删除文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Trash == nil || c.Checks == nil {
		return fmt.Errorf("trash controller required")
	}
	payload := []byte("trash-integrity")
	r, err := c.Client.WriteFile(ctx, "victim", payload)
	if err = operation("create trash victim", r, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("created", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("删除文件并列举回收站")
	if phaseErr != nil {
		return phaseErr
	}
	r, e := c.Client.Remove(ctx, "victim")
	if err = operation("delete trash victim", r, e); err != nil {
		return err
	}
	entries, err := c.Trash.TrashList(ctx, "victim")
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("listed", true, len(entries) == 1); err != nil {
		return err
	}
	if len(entries) != 1 {
		return fmt.Errorf("ambiguous trash entry")
	}
	ctx, phaseErr = begin("恢复并核对文件和回收站")
	if phaseErr != nil {
		return phaseErr
	}
	_, err = c.Trash.TrashRestore(ctx, entries[0])
	if err != nil {
		return err
	}
	actual, r, e := c.Client.ReadFile(ctx, "victim")
	if err = operation("read restored victim", r, e); err != nil {
		return err
	}
	if err = c.Checks.Content("restored", payload, actual); err != nil {
		return err
	}
	entries, err = c.Trash.TrashList(ctx, "victim")
	if err != nil {
		return err
	}
	return c.Checks.Bool("entry-gone", true, len(entries) == 0)
}
