package cases

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"time"
)

// Use three distinct names. The cold reader has no prior lookup of any
// name, even for the removal and immediate reuse checks.
func directoryReuse(_ context.Context, c *CaseContext, begin workflowBegin) error {
	a, ok := c.Client.(publicationClient)
	b, pok := c.Reader.(publicationClient)
	cold, cok := c.Clients["client3"].(publicationClient)
	if !ok || !pok || !cok {
		return errors.New("need writer, warm reader and cold reader")
	}
	ctx, e := begin("预热不存在和已存在目录")
	if e != nil {
		return e
	}
	empty := func(r publicationClient, name string, ino uint64) error {
		m, err := singleStat(ctx, r, name)
		if err != nil {
			return err
		}
		if !m.IsDir || m.IsSymlink || ino == 0 || m.Inode != ino {
			return fmt.Errorf("directory %s expected inode=%d got %+v", name, ino, m)
		}
		return verifyNamespaceNames(ctx, r, name)
	}
	missing := func(r publicationClient, name string) error {
		_, st, err := r.Stat(ctx, name)
		if err != nil {
			return err
		}
		names, list, err := r.ReadDirAt(ctx, name)
		if err != nil {
			return err
		}
		if st.Errno != int(syscall.ENOENT) || list.Errno != int(syscall.ENOENT) || len(names) != 0 {
			return fmt.Errorf("expected absent %s stat=%d list=%d names=%v", name, st.Errno, list.Errno, names)
		}
		return nil
	}
	for _, name := range []string{"gone", "reuse"} {
		if e = createTestDirectory(ctx, a, name); e != nil {
			return e
		}
		m, err := singleStat(ctx, a, name)
		if err != nil {
			return err
		}
		if e = empty(b, name, m.Inode); e != nil {
			return mutationCheck(c, "warm", e)
		}
	}
	if e = mutationCheck(c, "warm", errors.Join(missing(b, "created"), verifyNamespaceNames(ctx, b, "", "gone", "reuse"))); e != nil {
		return e
	}
	ctx, e = begin("新建删除并立即同名重建")
	if e != nil {
		return e
	}
	if e = createTestDirectory(ctx, a, "created"); e != nil {
		return e
	}
	for _, name := range []string{"gone", "reuse"} {
		op, err := a.Rmdir(ctx, name)
		if e = operation("rmdir "+name, op, err); e != nil {
			return e
		}
	}
	if e = createTestDirectory(ctx, a, "reuse"); e != nil {
		return e
	}
	// A new marker distinguishes generations even on inode recycling.
	data, m, e := p0File(ctx, c, a, "reuse/marker")
	if e != nil {
		return e
	}
	published := time.Now()
	created, e := singleStat(ctx, a, "created")
	if e != nil {
		return e
	}
	reused, e := singleStat(ctx, a, "reuse")
	if e != nil {
		return e
	}
	verify := func(r publicationClient) error {
		res := errors.Join(empty(r, "created", created.Inode), missing(r, "gone"))
		d, err := singleStat(ctx, r, "reuse")
		if err != nil {
			return errors.Join(res, err)
		}
		if !d.IsDir || d.IsSymlink || d.Inode == 0 || d.Inode != reused.Inode || d.Inode == created.Inode {
			return errors.Join(res, fmt.Errorf("bad reuse directory %+v", d))
		}
		return errors.Join(res, verifyNamespaceNames(ctx, r, "reuse", "marker"), (expectedLeaf{m.Inode, data}).verify(ctx, r, "reuse/marker"), verifyNamespaceNames(ctx, r, "", "created", "reuse"))
	}
	if e = mutationCheck(c, "writer", verify(a)); e != nil {
		return e
	}
	ctx, e = begin("独立端首查与预热端到期复核")
	if e != nil {
		return e
	}
	first := mutationCheck(c, "cold", verify(cold))
	if e = finalConsistencyBarrierAt(ctx, c, "final", published); e != nil {
		return errors.Join(first, e)
	}
	return errors.Join(first, mutationCheck(c, "hot", verify(b)))
}
