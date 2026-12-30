package cases

import (
	"context"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"os"
	"time"
)

func metadataPair(c *CaseContext) (MetadataClient, MetadataClient, error) {
	if c.WriterMetadata == nil || c.ReaderMetadata == nil {
		return nil, nil, fmt.Errorf("writer and reader metadata required")
	}
	return c.WriterMetadata, c.ReaderMetadata, nil
}

func CTimeCrossClient(ctx context.Context, c *CaseContext) error {
	return phasesCTimeCrossClient(ctx, c, directMetadataPhase(ctx))
}

func phasesCTimeCrossClient(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, phaseErr := begin("记录权限修改前的文件属性")
	if phaseErr != nil {
		return phaseErr
	}
	_, r, err := metadataPair(c)
	if err != nil {
		return err
	}
	if c.WriterMode == nil {
		return fmt.Errorf("chmod capability required")
	}
	name := "payload"
	op, err := c.Client.WriteFile(ctx, name, []byte("data"))
	if err = operation("create", op, err); err != nil {
		return err
	}
	created := time.Now()
	if barrierErr := finalConsistencyBarrier(ctx, c, "inode_metadata_semantics"); barrierErr != nil {
		return barrierErr
	}
	before, op, err := r.Stat(ctx, name)
	if err = operation("reader stat before", op, err); err != nil {
		return err
	}
	if err := c.Checks.Bool("baseline", true, !before.IsDir); err != nil {
		return err
	}
	ctx, phaseErr = begin("切换文件执行权限")
	if phaseErr != nil {
		return phaseErr
	}
	// Separate the mutations even on mounts with second-resolution timestamps.
	// The baseline observation may already have consumed this interval.
	if err := waitFinalBoundary(ctx, created, time.Second); err != nil {
		return err
	}
	mode := osFileMode(before.Mode) ^ 0100
	op, err = c.WriterMode.Chmod(ctx, name, mode)
	if err = operation("chmod", op, err); err != nil {
		return err
	}
	published := time.Now()
	if err := c.Checks.Errno("mutation", 0, op.Errno); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验读端 ctime 和权限")
	if phaseErr != nil {
		return phaseErr
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "inode_metadata_semantics", published); barrierErr != nil {
		return barrierErr
	}
	after, op, err := r.Stat(ctx, name)
	if err = operation("reader stat after", op, err); err != nil {
		return err
	}
	return errorsJoin(c.Checks.Bool("same-inode", true, before.Inode == after.Inode), c.Checks.Bool("ctime-forward", true, after.CTimeUnixNano > before.CTimeUnixNano), c.Checks.Bool("mode-visible", true, after.Mode == uint32(mode)))
}

type osFileMode = os.FileMode

func MTimeCrossClient(ctx context.Context, c *CaseContext) error {
	return runMTimeCrossClient(ctx, c, directMetadataPhase(ctx), c.ConsistencyContract != "final-consistency")
}

func phasesMTimeCrossClient(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return runMTimeCrossClient(ctx, c, begin, false)
}

func runMTimeCrossClient(ctx context.Context, c *CaseContext, begin workflowBegin, retryLegacyWrites bool) error {
	ctx, phaseErr := begin("记录覆盖前的文件属性")
	if phaseErr != nil {
		return phaseErr
	}
	_, r, err := metadataPair(c)
	if err != nil {
		return err
	}
	name := "payload"
	op, err := c.Client.WriteFile(ctx, name, []byte("v1"))
	if err = operation("create", op, err); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "inode_metadata_semantics"); barrierErr != nil {
		return barrierErr
	}
	before, op, err := r.Stat(ctx, name)
	if err = operation("stat before", op, err); err != nil {
		return err
	}
	if err := c.Checks.Length("baseline", 2, before.Size); err != nil {
		return err
	}
	ctx, phaseErr = begin("覆盖写入新内容")
	if phaseErr != nil {
		return phaseErr
	}
	var after executor.FileMetadata
	for i := 0; i < 20; i++ {
		op, err = c.Client.WriteFile(ctx, name, []byte("version-two"))
		if err = operation("rewrite", op, err); err != nil {
			return err
		}
		published := time.Now()
		if i == 0 {
			if err := c.Checks.Length("mutation", 11, op.Bytes); err != nil {
				return err
			}
			ctx, phaseErr = begin("核验覆盖后的 mtime 和长度")
			if phaseErr != nil {
				return phaseErr
			}
		}
		if barrierErr := finalConsistencyBarrierAt(ctx, c, "inode_metadata_semantics", published); barrierErr != nil {
			return barrierErr
		}
		after, op, err = r.Stat(ctx, name)
		if err = operation("stat after", op, err); err != nil {
			return err
		}
		if !retryLegacyWrites || after.ModTimeUnixNano > before.ModTimeUnixNano {
			break
		}
		time.Sleep(time.Millisecond)
	}
	return errorsJoin(c.Checks.Bool("same-inode", true, before.Inode == after.Inode), c.Checks.Bool("mtime-forward", true, after.ModTimeUnixNano > before.ModTimeUnixNano), c.Checks.Length("size-visible", 11, after.Size))
}

func DirectoryAttrRoundtrip(ctx context.Context, c *CaseContext) error {
	return phasesDirectoryAttrRoundtrip(ctx, c, directMetadataPhase(ctx))
}

func phasesDirectoryAttrRoundtrip(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, phaseErr := begin("记录目录初始属性")
	if phaseErr != nil {
		return phaseErr
	}
	if c.WriterDirectory == nil || c.WriterMode == nil || c.ReaderMetadata == nil {
		return fmt.Errorf("directory mode capabilities required")
	}
	op, err := c.WriterDirectory.Mkdir(ctx, "dir")
	if err = operation("mkdir", op, err); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "inode_metadata_semantics"); barrierErr != nil {
		return barrierErr
	}
	before, op, err := c.ReaderMetadata.Stat(ctx, "dir")
	if err = operation("stat dir", op, err); err != nil {
		return err
	}
	if err := c.Checks.Bool("baseline", true, before.IsDir); err != nil {
		return err
	}
	ctx, phaseErr = begin("设置目录权限")
	if phaseErr != nil {
		return phaseErr
	}
	op, err = c.WriterMode.Chmod(ctx, "dir", 0750)
	if err = operation("chmod dir", op, err); err != nil {
		return err
	}
	published := time.Now()
	if err := c.Checks.Errno("mutation", 0, op.Errno); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验目录身份和权限")
	if phaseErr != nil {
		return phaseErr
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "inode_metadata_semantics", published); barrierErr != nil {
		return barrierErr
	}
	after, op, err := c.ReaderMetadata.Stat(ctx, "dir")
	if err = operation("stat dir after", op, err); err != nil {
		return err
	}
	return errorsJoin(c.Checks.Bool("directory", true, after.IsDir), c.Checks.Bool("same-inode", true, before.Inode == after.Inode), c.Checks.Bool("mode-visible", true, after.Mode == 0750))
}

func RenameOverwriteIdentity(ctx context.Context, c *CaseContext) error {
	return phasesRenameOverwriteIdentity(ctx, c, directMetadataPhase(ctx))
}

func phasesRenameOverwriteIdentity(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, phaseErr := begin("记录源文件和目标文件身份")
	if phaseErr != nil {
		return phaseErr
	}
	if c.WriterRenameReplace == nil || c.ReaderMetadata == nil {
		return fmt.Errorf("rename replacement metadata required")
	}
	for _, p := range []string{"source", "target"} {
		op, e := c.Client.WriteFile(ctx, p, []byte(p))
		if e = operation("create "+p, op, e); e != nil {
			return e
		}
	}
	source, op, err := c.WriterMetadata.Stat(ctx, "source")
	if err = operation("source stat", op, err); err != nil {
		return err
	}
	old, op, err := c.WriterMetadata.Stat(ctx, "target")
	if err = operation("target stat", op, err); err != nil {
		return err
	}
	if err := c.Checks.Bool("baseline", true, source.Inode != old.Inode); err != nil {
		return err
	}
	ctx, phaseErr = begin("改名覆盖目标文件")
	if phaseErr != nil {
		return phaseErr
	}
	op, err = c.WriterRenameReplace.RenameReplace(ctx, "source", "target")
	if err = operation("rename replace", op, err); err != nil {
		return err
	}
	published := time.Now()
	if err := c.Checks.Errno("mutation", 0, op.Errno); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验覆盖后的目标 inode")
	if phaseErr != nil {
		return phaseErr
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "inode_metadata_semantics", published); barrierErr != nil {
		return barrierErr
	}
	after, op, err := c.ReaderMetadata.Stat(ctx, "target")
	if err = operation("reader stat", op, err); err != nil {
		return err
	}
	return errorsJoin(c.Checks.Bool("source-identity", true, after.Inode == source.Inode), c.Checks.Bool("old-target-gone", true, after.Inode != old.Inode))
}

func UnlinkRecreateIdentity(ctx context.Context, c *CaseContext) error {
	return phasesUnlinkRecreateIdentity(ctx, c, directMetadataPhase(ctx))
}

func phasesUnlinkRecreateIdentity(ctx context.Context, c *CaseContext, begin workflowBegin) (result error) {
	ctx, phaseErr := begin("记录并持有旧 inode")
	if phaseErr != nil {
		return phaseErr
	}
	if c.ReaderMetadata == nil {
		return fmt.Errorf("reader metadata required")
	}
	held, err := heldClient(c.Reader)
	if err != nil {
		return err
	}
	op, err := c.Client.WriteFile(ctx, "payload", []byte("old"))
	if err = operation("create old", op, err); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "inode_metadata_semantics"); barrierErr != nil {
		return barrierErr
	}
	before, op, err := c.ReaderMetadata.Stat(ctx, "payload")
	if err = operation("stat old", op, err); err != nil {
		return err
	}
	op, err = held.OpenHeld(ctx, "payload", false)
	if err = operation("hold old inode", op, err); err != nil {
		return err
	}
	open := true
	defer func() {
		if open {
			closed, closeErr := held.CloseHeld(context.WithoutCancel(ctx))
			result = errors.Join(result, operation("release old inode", closed, closeErr))
		}
	}()
	if err := c.Checks.Length("baseline", 3, before.Size); err != nil {
		return err
	}
	ctx, phaseErr = begin("删除旧路径")
	if phaseErr != nil {
		return phaseErr
	}
	op, err = c.Client.Remove(ctx, "payload")
	if err = operation("unlink", op, err); err != nil {
		return err
	}
	if err := c.Checks.Errno("mutation", 0, op.Errno); err != nil {
		return err
	}
	ctx, phaseErr = begin("同名重建文件")
	if phaseErr != nil {
		return phaseErr
	}
	op, err = c.Client.WriteFile(ctx, "payload", []byte("new-value"))
	if err = operation("create new", op, err); err != nil {
		return err
	}
	published := time.Now()
	if err := c.Checks.Length("recreated-length", 9, op.Bytes); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验同名新文件身份")
	if phaseErr != nil {
		return phaseErr
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "inode_metadata_semantics", published); barrierErr != nil {
		return barrierErr
	}
	after, op, err := c.ReaderMetadata.Stat(ctx, "payload")
	if err = operation("stat new", op, err); err != nil {
		return err
	}
	if err := errorsJoin(c.Checks.Bool("new-inode", true, after.Inode != before.Inode), c.Checks.Length("new-size", 9, after.Size)); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验并释放旧文件句柄")
	if phaseErr != nil {
		return phaseErr
	}
	old, op, err := held.StatHeld(ctx)
	if err = operation("stat held old inode", op, err); err != nil {
		return err
	}
	if err := c.Checks.Bool("held-old-inode", true, old.Inode == before.Inode); err != nil {
		return err
	}
	op, err = held.CloseHeld(ctx)
	open = false
	if err != nil {
		return err
	}
	return c.Checks.Errno("released", 0, op.Errno)
}
