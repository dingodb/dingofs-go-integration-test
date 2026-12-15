package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/executor"
	"fmt"
	"time"
)

const inodeXattrKey = "user.dingofs-test-inode"

var inodeXattrValue = []byte("inode-coupled-value")

func xattrMetadata(c Client) (XattrClient, lstatClient, error) {
	x, ok := c.(XattrClient)
	m, mok := c.(lstatClient)
	if !ok || !mok {
		return nil, nil, fmt.Errorf("xattr and lstat capabilities required")
	}
	return x, m, nil
}
func createInodeXattr(ctx context.Context, c *CaseContext, path string) (executor.FileMetadata, error) {
	x, m, err := xattrMetadata(c.Client)
	if err != nil {
		return executor.FileMetadata{}, err
	}
	r, err := c.Client.WriteFile(ctx, path, []byte("abcdefgh"))
	if err = operation("create", r, err); err != nil {
		return executor.FileMetadata{}, err
	}
	r, err = x.SetXattr(ctx, path, inodeXattrKey, inodeXattrValue, 0)
	if err = operation("setxattr", r, err); err != nil {
		return executor.FileMetadata{}, err
	}
	meta, r, err := m.Lstat(ctx, path)
	err = operation("lstat before", r, err)
	return meta, err
}
func verifyInodeXattr(ctx context.Context, c *CaseContext, path string, before executor.FileMetadata) (bool, bool, error) {
	x, m, err := xattrMetadata(c.Reader)
	if err != nil {
		return false, false, err
	}
	after, r, err := m.Lstat(ctx, path)
	if err = operation("lstat after", r, err); err != nil {
		return false, false, err
	}
	value, r, err := x.GetXattr(ctx, path, inodeXattrKey)
	if err = operation("getxattr", r, err); err != nil {
		return false, false, err
	}
	return before.Inode != 0 && before.Inode == after.Inode, bytes.Equal(value, inodeXattrValue), nil
}

type inodeChange struct {
	source, target string
	before         executor.FileMetadata
	published      time.Time
}

var inodePaths = map[string][2]string{
	"改名文件": {"source", "target"}, "跨目录移动文件": {"left/source", "right/target"}, "截短至三字节": {"payload", "payload"},
}

func (state *inodeChange) run(ctx context.Context, c *CaseContext, step StepDefinition) error {
	switch step.Operation {
	case "准备文件并设置属性":
		if state.source == "left/source" {
			if c.WriterDirectory == nil {
				return fmt.Errorf("directory capability required")
			}
			for _, dir := range []string{"left", "right"} {
				res, err := c.WriterDirectory.Mkdir(ctx, dir)
				if err = operation("mkdir", res, err); err != nil {
					return err
				}
			}
		}
		before, err := createInodeXattr(ctx, c, state.source)
		if err != nil {
			return err
		}
		state.before = before
		return c.Checks.Bool("source-inode", true, before.Inode != 0)
	case "改名文件", "跨目录移动文件", "截短至三字节":
		var res executor.OpResult
		var err error
		if step.Operation == "截短至三字节" {
			res, err = c.WriterMutation.Truncate(ctx, state.source, 3)
		} else {
			res, err = c.WriterMetadata.Rename(ctx, state.source, state.target)
		}
		state.published = time.Now()
		if err = operation(step.Operation, res, err); err != nil {
			return err
		}
		return c.Checks.Errno("mutation-complete", 0, res.Errno)
	case "核验文件身份和属性", "核验文件身份、属性和长度":
		if err := finalConsistencyBarrierAt(ctx, c, "xattr_inode_semantics", state.published); err != nil {
			return err
		}
		inode, value, err := verifyInodeXattr(ctx, c, state.target, state.before)
		if err != nil {
			return err
		}
		var size int64
		if step.Operation == "核验文件身份、属性和长度" {
			_, m, _ := xattrMetadata(c.Reader)
			after, res, err := m.Lstat(ctx, state.target)
			if err = operation("lstat size", res, err); err != nil {
				return err
			}
			size = after.Size
		}
		result := errorsJoin(c.Checks.Bool("inode-preserved", true, inode), c.Checks.Bool("xattr-preserved", true, value))
		if step.Operation == "核验文件身份、属性和长度" {
			return errorsJoin(result, c.Checks.Length("size-truncated", 3, size))
		}
		return result
	}
	return fmt.Errorf("unknown inode operation %q", step.Operation)
}

func XattrHardlinkInodeSharing(ctx context.Context, c *CaseContext) error {
	return phasesXattrHardlinkInodeSharing(ctx, c, directMetadataPhase(ctx))
}

func phasesXattrHardlinkInodeSharing(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("建立硬链接并核验 inode")
	if phaseErr != nil {
		return phaseErr
	}
	before, err := createInodeXattr(ctx, c, "source")
	if err != nil {
		return err
	}
	link, ok := c.Client.(LinkClient)
	if !ok {
		return fmt.Errorf("hardlink capability required")
	}
	r, err := link.Link(ctx, "source", "alias")
	if err = operation("hardlink", r, err); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "xattr_inode_semantics"); barrierErr != nil {
		return barrierErr
	}
	x, m, err := xattrMetadata(c.Reader)
	if err != nil {
		return err
	}
	source, r, err := m.Lstat(ctx, "source")
	if err = operation("source lstat", r, err); err != nil {
		return err
	}
	alias, r, err := m.Lstat(ctx, "alias")
	if err = operation("alias lstat", r, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("shared-inode", true, before.Inode != 0 && source.Inode == before.Inode && alias.Inode == before.Inode); err != nil {
		return err
	}
	ctx, phaseErr = begin("读取两个名称的初始属性")
	if phaseErr != nil {
		return phaseErr
	}
	if err = checkXattrValue(ctx, c.Checks, x, "source", inodeXattrKey, "source-xattr", inodeXattrValue); err != nil {
		return err
	}
	if err = checkXattrValue(ctx, c.Checks, x, "alias", inodeXattrKey, "alias-xattr", inodeXattrValue); err != nil {
		return err
	}
	ctx, phaseErr = begin("从源路径替换属性并通过别名核验")
	if phaseErr != nil {
		return phaseErr
	}
	writer, err := xattrClient(c)
	if err != nil {
		return err
	}
	updated := []byte("updated-through-source")
	r, err = writer.SetXattr(ctx, "source", inodeXattrKey, updated, xattrReplace)
	if err = operation("replace source xattr", r, err); err != nil {
		return err
	}
	if err = finalConsistencyBarrier(ctx, c, "hardlink-xattr-replaced"); err != nil {
		return err
	}
	return checkXattrValue(ctx, c.Checks, x, "alias", inodeXattrKey, "alias-updated", updated)
}
