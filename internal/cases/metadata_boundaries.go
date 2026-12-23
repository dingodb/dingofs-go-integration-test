package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"syscall"

	"dingofs-test/internal/executor"
)

func nameByteBoundary(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(interface {
		publicationClient
		NameLimit(context.Context) (int64, executor.OpResult, error)
	})
	if !ok {
		return errors.New("missing name limit probe")
	}
	ctx, e := begin("按挂载上限创建边界名称")
	if e != nil {
		return e
	}
	limit, op, e := w.NameLimit(ctx)
	if e = operation("fstatfs", op, e); e != nil {
		return e
	}
	const prefix = "b 中文 "
	if e = c.Checks.Bool("limit", true, limit >= int64(len(prefix)) && limit <= 4095); e != nil {
		return fmt.Errorf("reported name limit %d: %w", limit, e)
	}
	n := int(limit)
	names := []string{strings.Repeat("a", n-1), prefix + strings.Repeat("x", n-len(prefix))}
	var leaves [2]expectedLeaf
	for i, name := range names {
		b, m, e := p0File(ctx, c, w, name)
		if e != nil {
			return e
		}
		leaves[i] = expectedLeaf{m.Inode, b}
	}
	verify := func(ctx context.Context) error {
		if leaves[0].ino == leaves[1].ino {
			return errors.New("distinct names alias one inode")
		}
		return errors.Join(verifyNamespaceNames(ctx, w, "", names...), leaves[0].verify(ctx, w, names[0]), leaves[1].verify(ctx, w, names[1]))
	}
	if e = mutationCheck(c, "names", verify(ctx)); e != nil {
		return e
	}
	ctx, e = begin("拒绝超长名称并复核原文件")
	if e != nil {
		return e
	}
	op, e = w.WriteFile(ctx, strings.Repeat("z", n+1), []byte("unexpected"))
	if e != nil {
		return e
	}
	return errors.Join(c.Checks.Errno("errno", int(syscall.ENAMETOOLONG), op.Errno), mutationCheck(c, "unchanged", verify(ctx)))
}

func symlinkFailureLifecycle(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(interface {
		publicationClient
		SymlinkClient
		UnlinkSymlink(context.Context, string) (executor.OpResult, error)
	})
	if !ok {
		return errors.New("missing symlink client")
	}
	ctx, e := begin("删除链接目标并核对断链")
	if e != nil {
		return e
	}
	data, control, e := p0File(ctx, c, w, "control")
	if e != nil {
		return e
	}
	_, target, e := p0File(ctx, c, w, "target")
	if e != nil {
		return e
	}
	op, e := w.Symlink(ctx, "target", "ref")
	if e = operation("symlink ref", op, e); e != nil {
		return e
	}
	link, op, e := w.Lstat(ctx, "ref")
	if e = operation("lstat ref", op, e); e != nil {
		return e
	}
	initial, op, e := w.StatFollow(ctx, "ref")
	if e = operation("follow ref", op, e); e != nil {
		return e
	}
	op, e = w.Remove(ctx, "target")
	if e = operation("unlink target", op, e); e != nil {
		return e
	}
	after, op, e := w.Lstat(ctx, "ref")
	if e = operation("lstat dangling", op, e); e != nil {
		return e
	}
	text, op, e := w.Readlink(ctx, "ref")
	if e = operation("readlink dangling", op, e); e != nil {
		return e
	}
	_, op, e = w.StatFollow(ctx, "ref")
	if e != nil {
		return e
	}
	if e = errors.Join(c.Checks.Bool("dangling", true, initial.Inode == target.Inode && link.IsSymlink && link.Inode != 0 && after.IsSymlink && after.Inode == link.Inode && text == "target"), c.Checks.Errno("missing", int(syscall.ENOENT), op.Errno)); e != nil {
		return e
	}
	ctx, e = begin("检查双向循环及安全删除")
	if e != nil {
		return e
	}
	for _, pair := range [][2]string{{"second", "first"}, {"first", "second"}} {
		op, e = w.Symlink(ctx, pair[0], pair[1])
		if e = operation("symlink "+pair[1], op, e); e != nil {
			return e
		}
	}
	var checks error
	for i, name := range []string{"first", "second"} {
		_, op, e = w.StatFollow(ctx, name)
		if e != nil {
			return e
		}
		checks = errors.Join(checks, c.Checks.Errno([]string{"forward", "backward"}[i], int(syscall.ELOOP), op.Errno))
	}
	for _, name := range []string{"first", "second", "ref"} {
		op, e = w.UnlinkSymlink(ctx, name)
		if e = operation("unlink link "+name, op, e); e != nil {
			return errors.Join(checks, e)
		}
	}
	return errors.Join(checks, mutationCheck(c, "isolated", errors.Join(verifyNamespaceNames(ctx, w, "", "control"), (expectedLeaf{control.Inode, data}).verify(ctx, w, "control"))))
}

func replaceOpenSnapshot(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(interface {
		publicationClient
		RenameReplaceClient
	})
	r, rok := c.Reader.(publicationClient)
	if !ok || !rok {
		return errors.New("missing replace or reader")
	}
	ctx, e := begin("建立八组独立的新旧版本")
	if e != nil {
		return e
	}
	var old, fresh [8]expectedLeaf
	var names, sources []string
	for i := range old {
		dst, src := fmt.Sprintf("current-%d", i), fmt.Sprintf("new-%d", i)
		names = append(names, dst)
		sources = append(sources, src)
		for _, file := range []struct {
			path string
			out  *expectedLeaf
		}{{dst, &old[i]}, {src, &fresh[i]}} {
			b, m, e := p0File(ctx, c, w, file.path)
			if e != nil {
				return e
			}
			*file.out = expectedLeaf{m.Inode, b}
		}
		if bytes.Equal(old[i].data, fresh[i].data) || old[i].ino == fresh[i].ino {
			return fmt.Errorf("indistinguishable generations %d", i)
		}
	}
	if e = finalConsistencyBarrier(ctx, c, "warm"); e != nil {
		return e
	}
	var warm error
	for i, name := range names {
		warm = errors.Join(warm, old[i].verify(ctx, r, name))
	}
	if e = mutationCheck(c, "warm", warm); e != nil {
		return e
	}
	ctx, e = begin("并发覆盖并逐次校验打开结果")
	if e != nil {
		return e
	}
	overlap := false
	var invalid error
	for i, name := range names {
		var got []byte
		replace, read, hit, e := compete(func() (executor.OpResult, error) { return w.RenameReplace(ctx, sources[i], name) }, func() (executor.OpResult, error) {
			b, op, e := r.ReadFile(ctx, name)
			got = b
			return op, e
		})
		if e != nil {
			return e
		}
		overlap = overlap || hit
		if replace.Errno != 0 || read.Errno != 0 || read.Bytes != int64(len(got)) || (!bytes.Equal(got, old[i].data) && !bytes.Equal(got, fresh[i].data)) {
			invalid = errors.Join(invalid, fmt.Errorf("%s replace errno=%d read errno=%d bytes=%d, expected complete old or new version", name, replace.Errno, read.Errno, read.Bytes))
		}
	}
	if e = errors.Join(c.Checks.Bool("overlap", true, overlap), mutationCheck(c, "atomic", invalid)); e != nil {
		return e
	}
	ctx, e = begin("核对替换后的目标集合和身份")
	if e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "publish"); e != nil {
		return e
	}
	verify := func(peer publicationClient) error {
		err := verifyNamespaceNames(ctx, peer, "", names...)
		for i, name := range names {
			err = errors.Join(err, fresh[i].verify(ctx, peer, name), missingName(ctx, peer, sources[i]))
		}
		return err
	}
	return errors.Join(mutationCheck(c, "writer", verify(w)), mutationCheck(c, "reader", verify(r)))
}

func directoryAccessCycle(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(interface {
		identityClient
		ModeClient
	})
	r, rok := c.Reader.(identityClient)
	if !ok || !rok {
		return errors.New("missing identities or chmod")
	}
	ctx, e := begin("确认非属主能遍历并读取")
	if e != nil {
		return e
	}
	const dir, path = "gate", "gate/item"
	if e = createTestDirectory(ctx, w, dir); e != nil {
		return e
	}
	data, file, e := p0File(ctx, c, w, path)
	if e != nil {
		return e
	}
	op, e := w.Chmod(ctx, path, 0644)
	if e = operation("chmod item", op, e); e != nil {
		return e
	}
	owner, op, e := w.Stat(ctx, dir)
	if e = operation("stat gate", op, e); e != nil {
		return e
	}
	leaf := expectedLeaf{file.Inode, data}
	for _, stage := range []struct {
		title, key string
		mode       uint32
	}{{"", "grant", 0755}, {"撤销目录访问并验证拒绝", "deny", 0700}, {"恢复目录访问并校验对象", "restored", 0755}} {
		if stage.title != "" {
			ctx, e = begin(stage.title)
			if e != nil {
				return e
			}
		}
		op, e = w.Chmod(ctx, dir, os.FileMode(stage.mode))
		if e = operation("chmod gate", op, e); e != nil {
			return e
		}
		if e = finalConsistencyBarrier(ctx, c, stage.key); e != nil {
			return e
		}
		m, op, e := r.Stat(ctx, dir)
		if e = operation("reader stat gate", op, e); e != nil {
			return e
		}
		a, b := w.ProcessIdentity(), r.ProcessIdentity()
		valid := owner.IsDir && m.IsDir && m.Inode == owner.Inode && m.Inode != 0 && m.Mode == stage.mode && a.UID > 0 && b.UID > 0 && a.UID != b.UID && a.GID != b.GID && int(owner.UID) == a.UID && int(m.UID) != b.UID && int(m.GID) != b.GID && !slices.Contains(b.Groups, int(m.GID))
		if stage.key == "grant" {
			if owner.IsDir && m.IsDir && m.Mode == stage.mode {
				if err := mappedPermissionOwner(a, b, owner, m); err != nil {
					return err
				}
			}
			if e = c.Checks.Bool("other", true, valid); e != nil {
				return e
			}
		}
		if !valid {
			return mutationCheck(c, map[string]string{"deny": "private", "restored": "restored"}[stage.key], fmt.Errorf("unexpected directory identity or mode %+v", m))
		}
		if stage.key != "deny" {
			if e = mutationCheck(c, stage.key, errors.Join(verifyNamespaceNames(ctx, r, dir, "item"), leaf.verify(ctx, r, path))); e != nil {
				return e
			}
			continue
		}
		names, list, e := r.ReadDirAt(ctx, dir)
		if e != nil {
			return e
		}
		got, read, e := r.ReadFile(ctx, path)
		if e != nil {
			return e
		}
		if e = errors.Join(c.Checks.Errno("listing", int(syscall.EACCES), list.Errno), c.Checks.Errno("open", int(syscall.EACCES), read.Errno), c.Checks.Bool("private", true, len(names) == 0 && len(got) == 0 && read.Bytes == 0), leaf.verify(ctx, w, path)); e != nil {
			return e
		}
	}
	return nil
}
