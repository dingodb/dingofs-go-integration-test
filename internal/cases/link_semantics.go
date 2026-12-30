package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"fmt"
	"syscall"
)

type lstatClient interface {
	Lstat(context.Context, string) (executor.FileMetadata, executor.OpResult, error)
}

func HardlinkInodeCoherence(ctx context.Context, c *CaseContext) error {
	return hardlinkInodeCoherencePhases(ctx, c, directDataPhases(ctx))
}

func hardlinkInodeCoherencePhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布文件并建立硬链接")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader and checks required")
	}
	linker, ok := c.Client.(LinkClient)
	if !ok {
		return fmt.Errorf("writer lacks hardlink capability")
	}
	writerMeta, ok := c.Client.(lstatClient)
	if !ok {
		return fmt.Errorf("writer lacks lstat capability")
	}
	readerMeta, ok := c.Reader.(lstatClient)
	if !ok {
		return fmt.Errorf("reader lacks lstat capability")
	}
	payload, err := check.Payload(c.Seed, "hardlink", 1, 0, c.paramSize("version_size", 4096))
	if err != nil {
		return err
	}
	written, e := c.Client.WriteFile(ctx, "source", payload)
	if err = operation("publish hardlink source", written, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("source-published", true, written.Bytes == int64(len(payload))); err != nil {
		return err
	}
	original, result, e := writerMeta.Lstat(ctx, "source")
	if err = operation("writer lstat source", result, e); err != nil {
		return err
	}
	linked, e := linker.Link(ctx, "source", "alias")
	if err = operation("create hardlink", linked, e); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "link_semantics"); barrierErr != nil {
		return barrierErr
	}
	if err = c.Checks.Bool("link-created", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("核对两个路径的 inode 和内容")
	if phaseErr != nil {
		return phaseErr
	}
	source, sourceResult, e := readerMeta.Lstat(ctx, "source")
	if err = operation("reader lstat source", sourceResult, e); err != nil {
		return err
	}
	alias, aliasResult, e := readerMeta.Lstat(ctx, "alias")
	if err = operation("reader lstat alias", aliasResult, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("same-inode", true, original.Inode != 0 && source.Inode == original.Inode && alias.Inode == original.Inode); err != nil {
		return err
	}
	if err = c.Checks.Bool("nlink-two", true, source.Nlink == 2 && alias.Nlink == 2); err != nil {
		return err
	}
	actual, read, e := c.Reader.ReadFile(ctx, "alias")
	if err = operation("read hardlink alias", read, e); err != nil {
		return err
	}
	if err = c.Checks.Content("alias-content", payload, actual); err != nil {
		return err
	}
	ctx, phaseErr = begin("同一对象的两个硬链接之间改名")
	if phaseErr != nil {
		return phaseErr
	}
	replacer, ok := c.Client.(RenameReplaceClient)
	if !ok {
		return fmt.Errorf("writer lacks rename replacement capability")
	}
	renamed, e := replacer.RenameReplace(ctx, "source", "alias")
	if err = operation("rename hardlink onto alias", renamed, e); err != nil {
		return err
	}
	for _, name := range []string{"source", "alias"} {
		m, op, e := writerMeta.Lstat(ctx, name)
		if err = operation("lstat after rename "+name, op, e); err != nil {
			return err
		}
		if err = c.Checks.Bool("preserved/"+name, true, m.Inode == original.Inode && m.Nlink == 2); err != nil {
			return err
		}
	}
	ctx, phaseErr = begin("删除原路径并核对剩余链接")
	if phaseErr != nil {
		return phaseErr
	}
	removed, e := c.Client.Remove(ctx, "source")
	if err = operation("remove original link", removed, e); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "link_semantics"); barrierErr != nil {
		return barrierErr
	}
	_, result, e = readerMeta.Lstat(ctx, "source")
	if e != nil {
		return e
	}
	if err = c.Checks.Errno("source-absent", int(syscall.ENOENT), result.Errno); err != nil {
		return err
	}
	remaining, result, e := readerMeta.Lstat(ctx, "alias")
	if err = operation("lstat remaining alias", result, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("remaining-inode", true, remaining.Inode == original.Inode); err != nil {
		return err
	}
	if err = c.Checks.Length("remaining-nlink", 1, int64(remaining.Nlink)); err != nil {
		return err
	}
	actual, read, e = c.Reader.ReadFile(ctx, "alias")
	if err = operation("read remaining link", read, e); err != nil {
		return err
	}
	return c.Checks.Content("remaining-link", payload, actual)
}

func SymlinkSemantics(ctx context.Context, c *CaseContext) error {
	return symlinkSemanticsPhases(ctx, c, directDataPhases(ctx))
}

func symlinkSemanticsPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建文件和符号链接")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader and checks required")
	}
	writer, ok := c.Client.(SymlinkClient)
	if !ok {
		return fmt.Errorf("writer lacks symlink capability")
	}
	reader, ok := c.Reader.(SymlinkClient)
	if !ok {
		return fmt.Errorf("reader lacks symlink capability")
	}
	payload := []byte("symlink-payload")
	result, err := c.Client.WriteFile(ctx, "target", payload)
	if err = operation("create symlink target", result, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("target-created", true, true); err != nil {
		return err
	}
	result, e := writer.Symlink(ctx, "target", "symbolic")
	if err = operation("create symlink", result, e); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "link_semantics"); barrierErr != nil {
		return barrierErr
	}
	if err = c.Checks.Bool("link-created", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("核对链接及其目标")
	if phaseErr != nil {
		return phaseErr
	}
	target, result, e := reader.Readlink(ctx, "symbolic")
	if err = operation("read symlink", result, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("readlink-target", true, target == "target"); err != nil {
		return err
	}
	link, result, e := reader.Lstat(ctx, "symbolic")
	if err = operation("lstat symlink", result, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("lstat-link", true, link.IsSymlink); err != nil {
		return err
	}
	followed, result, e := reader.StatFollow(ctx, "symbolic")
	if err = operation("stat symlink target", result, e); err != nil {
		return err
	}
	direct, result, e := reader.Lstat(ctx, "target")
	if err = operation("lstat direct target", result, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("stat-target", true, !followed.IsSymlink && !followed.IsDir &&
		!direct.IsSymlink && !direct.IsDir && followed.Inode != 0 &&
		followed.Inode == direct.Inode && link.Inode != direct.Inode); err != nil {
		return err
	}
	actual, result, e := c.Reader.ReadFile(ctx, "symbolic")
	if err = operation("read through symlink", result, e); err != nil {
		return err
	}
	return c.Checks.Content("content-through-link", payload, actual)
}
