package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/executor"
	"fmt"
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

func XattrRenamePreservation(ctx context.Context, c *CaseContext) error {
	before, err := createInodeXattr(ctx, c, "source")
	if err != nil {
		return err
	}
	r, err := c.WriterMetadata.Rename(ctx, "source", "target")
	if err = operation("rename", r, err); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "xattr_inode_semantics"); barrierErr != nil {
		return barrierErr
	}
	inode, value, err := verifyInodeXattr(ctx, c, "target", before)
	if err != nil {
		return err
	}
	return errorsJoin(c.Checks.Bool("inode-preserved", true, inode), c.Checks.Bool("xattr-preserved", true, value))
}
func XattrCrossDirectoryMovePreservation(ctx context.Context, c *CaseContext) error {
	if c.WriterDirectory == nil {
		return fmt.Errorf("directory capability required")
	}
	for _, d := range []string{"left", "right"} {
		r, e := c.WriterDirectory.Mkdir(ctx, d)
		if e = operation("mkdir", r, e); e != nil {
			return e
		}
	}
	before, err := createInodeXattr(ctx, c, "left/source")
	if err != nil {
		return err
	}
	r, err := c.WriterMetadata.Rename(ctx, "left/source", "right/target")
	if err = operation("move", r, err); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "xattr_inode_semantics"); barrierErr != nil {
		return barrierErr
	}
	inode, value, err := verifyInodeXattr(ctx, c, "right/target", before)
	if err != nil {
		return err
	}
	return errorsJoin(c.Checks.Bool("inode-preserved", true, inode), c.Checks.Bool("xattr-preserved", true, value))
}
func XattrTruncatePreservation(ctx context.Context, c *CaseContext) error {
	before, err := createInodeXattr(ctx, c, "payload")
	if err != nil {
		return err
	}
	r, err := c.WriterMutation.Truncate(ctx, "payload", 3)
	if err = operation("truncate", r, err); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "xattr_inode_semantics"); barrierErr != nil {
		return barrierErr
	}
	inode, value, err := verifyInodeXattr(ctx, c, "payload", before)
	if err != nil {
		return err
	}
	_, m, _ := xattrMetadata(c.Reader)
	after, r, err := m.Lstat(ctx, "payload")
	if err = operation("lstat size", r, err); err != nil {
		return err
	}
	return errorsJoin(c.Checks.Bool("inode-preserved", true, inode), c.Checks.Bool("xattr-preserved", true, value), c.Checks.Length("size-truncated", 3, after.Size))
}
func XattrHardlinkInodeSharing(ctx context.Context, c *CaseContext) error {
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
	if err = checkXattrValue(ctx, c.Checks, x, "source", inodeXattrKey, "source-xattr", inodeXattrValue); err != nil {
		return err
	}
	if err = checkXattrValue(ctx, c.Checks, x, "alias", inodeXattrKey, "alias-xattr", inodeXattrValue); err != nil {
		return err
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
