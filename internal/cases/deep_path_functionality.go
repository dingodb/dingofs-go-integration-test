package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"
)

// DeepPathFunctionality covers a 100-component directory path on two mounts.
func DeepPathFunctionality(ctx context.Context, c *CaseContext) error {
	return deepPathFunctionality(ctx, c, c.paramInt("depth", 100))
}

func deepPathFunctionality(ctx context.Context, c *CaseContext, depth int) error {
	return phasesDeepPathFunctionality(ctx, c, depth, directMetadataPhase(ctx))
}

func phasesDeepPathFunctionality(ctx context.Context, c *CaseContext, depth int, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建深目录和叶文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterMetadata == nil || c.ReaderMetadata == nil || c.WriterDirectory == nil || c.ReaderDirectory == nil || c.WriterAppend == nil || c.Checks == nil || depth < 1 || depth > 100 {
		return fmt.Errorf("deep path requires two clients, metadata, directory and append operations, and depth 1..100")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	parts := make([]string, depth)
	for i := range parts {
		parts[i] = fmt.Sprintf("d%03d", i)
	}
	path := func(root string) string {
		return root + "/" + strings.Join(parts, "/") + "/" + c.paramString("leaf", "leaf.txt")
	}
	makeTree := func(root string) error {
		p := root
		if res, e := c.WriterDirectory.Mkdir(ctx, p); e != nil || res.Errno != 0 {
			return operation("mkdir "+p, res, e)
		}
		for _, part := range parts {
			p += "/" + part
			res, e := c.WriterDirectory.Mkdir(ctx, p)
			if e = operation("mkdir "+p, res, e); e != nil {
				return e
			}
		}
		return nil
	}
	initial := []byte(fmt.Sprintf("deep path functionality leaf depth=%d\n", depth))
	if err := makeTree(c.paramString("source", "tree")); err != nil {
		return err
	}
	if err := c.Checks.Length("initial/depth", int64(depth), int64(len(parts))); err != nil {
		return err
	}
	leaf := path(c.paramString("source", "tree"))
	res, err := c.Client.WriteFile(ctx, leaf, initial)
	if err = operation("write initial leaf", res, err); err != nil {
		return err
	}
	meta, res, err := c.WriterMetadata.Stat(ctx, leaf)
	if err = operation("stat initial leaf", res, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("initial/stat", true, !meta.IsDir && meta.Size == int64(len(initial))); err != nil {
		return err
	}
	got, res, err := c.Client.ReadFile(ctx, leaf)
	if err = operation("read initial leaf", res, err); err != nil {
		return err
	}
	if err = c.Checks.Content("initial/content", initial, got); err != nil {
		return err
	}
	ctx, phaseErr = begin("改名目录并追加叶文件")
	if phaseErr != nil {
		return phaseErr
	}
	res, err = c.WriterMetadata.Rename(ctx, c.paramString("source", "tree"), c.paramString("renamed", "tree_renamed"))
	if err = operation("rename deep tree", res, err); err != nil {
		return err
	}
	old, oldResult, err := c.WriterMetadata.Stat(ctx, leaf)
	_ = old
	if err != nil {
		return fmt.Errorf("stat old leaf: %w", err)
	}
	if oldResult.Errno != 0 && oldResult.Errno != int(syscall.ENOENT) {
		return &TargetError{Op: "stat old leaf", Errno: oldResult.Errno}
	}
	if err = c.Checks.Bool("renamed/old-absent", true, oldResult.Errno == int(syscall.ENOENT)); err != nil {
		return err
	}
	renamedLeaf := path(c.paramString("renamed", "tree_renamed"))
	got, res, err = c.Client.ReadFile(ctx, renamedLeaf)
	if err = operation("read renamed leaf", res, err); err != nil {
		return err
	}
	if err = c.Checks.Content("renamed/content", initial, got); err != nil {
		return err
	}
	tail := []byte("after rename\n")
	res, err = c.WriterAppend.AppendFile(ctx, renamedLeaf, tail)
	if err = operation("append renamed leaf", res, err); err != nil {
		return err
	}
	appended := append(bytes.Clone(initial), tail...)
	got, res, err = c.Client.ReadFile(ctx, renamedLeaf)
	if err = operation("read appended leaf", res, err); err != nil {
		return err
	}
	if err = c.Checks.Content("renamed/appended", appended, got); err != nil {
		return err
	}
	ctx, phaseErr = begin("逐层删除深目录")
	if phaseErr != nil {
		return phaseErr
	}
	res, err = c.Client.Remove(ctx, renamedLeaf)
	if err = operation("remove renamed leaf", res, err); err != nil {
		return err
	}
	p := c.paramString("renamed", "tree_renamed") + "/" + strings.Join(parts, "/")
	for i := depth - 1; i >= 0; i-- {
		res, e := c.WriterDirectory.Rmdir(ctx, p)
		if e = operation("rmdir "+p, res, e); e != nil {
			return e
		}
		p = strings.TrimSuffix(p, "/"+parts[i])
	}
	res, err = c.WriterDirectory.Rmdir(ctx, c.paramString("renamed", "tree_renamed"))
	if err = operation("rmdir tree_renamed", res, err); err != nil {
		return err
	}
	_, oldResult, err = c.WriterMetadata.Stat(ctx, c.paramString("renamed", "tree_renamed"))
	if err != nil {
		return fmt.Errorf("stat removed tree: %w", err)
	}
	if oldResult.Errno != 0 && oldResult.Errno != int(syscall.ENOENT) {
		return &TargetError{Op: "stat removed tree", Errno: oldResult.Errno}
	}
	if err = c.Checks.Bool("removed/absent", true, oldResult.Errno == int(syscall.ENOENT)); err != nil {
		return err
	}
	ctx, phaseErr = begin("重建深目录并核验内容")
	if phaseErr != nil {
		return phaseErr
	}
	if err = makeTree(c.paramString("final", "final_tree")); err != nil {
		return err
	}
	final := []byte(fmt.Sprintf("deep path functionality final depth=%d\n", depth))
	res, err = c.Client.WriteFile(ctx, path(c.paramString("final", "final_tree")), final)
	started := time.Now()
	if err = operation("write final leaf", res, err); err != nil {
		return err
	}
	actual, read, elapsed, err := waitContent(ctx, c.Reader, path(c.paramString("final", "final_tree")), final, window, started, c.ConsistencyContract, "final", c.Observations)
	if err != nil {
		return err
	}
	if read.Errno == int(syscall.ENOENT) {
		actual = nil
	}
	return errors.Join(c.Checks.Duration("final/converged", window, elapsed), c.Checks.Content("final/content", final, actual))
}
