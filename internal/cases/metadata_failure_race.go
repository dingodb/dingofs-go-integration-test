package cases

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"time"

	"dingofs-test/internal/executor"
)

func init() {
	registerConsistencyCase("fs.hardlink_failure_integrity", hardlinkFailure, singleRegistration, []string{"metadata", "meta-integrity", "exception", "hardlink"}, []workflowStep{
		{Operation: "创建两个独立文件", Checks: []string{"baseline"}},
		{Operation: "尝试链接至已存在的目标", Checks: []string{"exists/errno", "exists/state"}},
		{Operation: "尝试链接不存在的源", Checks: []string{"missing/errno", "missing/state"}},
	})
	registerConsistencyCase("meta.rmdir_create_race", rmdirCreateRace, peerAndCold, []string{"metadata", "meta-concurrency", "multi-client", "concurrency"}, []workflowStep{
		{Operation: "创建空目录并固定父目录句柄", Checks: []string{"ready"}},
		{Operation: "并发删除空目录与独占创建子项", Checks: []string{"legal", "overlap"}},
		{Operation: "核对冷热端目录与子项", Checks: []string{"cold", "owner", "peer"}},
	})
}

func hardlinkFailure(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(mutationActor)
	if !ok {
		return errors.New("missing link probe")
	}
	ctx, err := begin("创建两个独立文件")
	if err != nil {
		return err
	}
	names := []string{"source", "target"}
	var before [2]executor.FileMetadata
	var content [2][]byte
	for i, name := range names {
		content[i], before[i], err = p0File(ctx, c, w, name)
		if err != nil {
			return err
		}
	}
	verify := func() error {
		var result error
		result = errors.Join(verifyNamespaceNames(ctx, w, "", names...), missingName(ctx, w, "missing"), missingName(ctx, w, "new"))
		for i, name := range names {
			now, op, e := w.Stat(ctx, name)
			if e = operation("stat "+name, op, e); e != nil {
				result = errors.Join(result, e)
				continue
			}
			if before[i] != now {
				result = errors.Join(result, fmt.Errorf("%s metadata changed: %+v -> %+v", name, before[i], now))
			}
			result = errors.Join(result, (expectedLeaf{before[i].Inode, content[i]}).verify(ctx, w, name))
		}
		return result
	}
	if before[0].Inode == before[1].Inode {
		return mutationCheck(c, "baseline", errors.New("fixtures share inode"))
	}
	if err = mutationCheck(c, "baseline", verify()); err != nil {
		return err
	}
	for _, p := range []struct {
		key, title string
		errno      syscall.Errno
	}{
		{"exists", "尝试链接至已存在的目标", syscall.EEXIST}, {"missing", "尝试链接不存在的源", syscall.ENOENT},
	} {
		ctx, err = begin(p.title)
		if err != nil {
			return err
		}
		op, e := w.MetadataProbe(ctx, "link_"+p.key, "source", "", before[0].Inode)
		if e != nil {
			return e
		}
		if err = errors.Join(c.Checks.Errno(p.key+"/errno", int(p.errno), op.Errno), mutationCheck(c, p.key+"/state", verify())); err != nil {
			return err
		}
	}
	return nil
}

type directoryOutcome struct {
	name       string
	dir, child uint64
}

// A successful create leaves a nonempty directory. A successful rmdir
// unlinks the pinned parent, so openat must fail with ENOENT.
func (d directoryOutcome) verify(ctx context.Context, r publicationClient) error {
	m, op, err := r.Stat(ctx, d.name)
	if err != nil {
		return err
	}
	if d.child == 0 {
		if op.Errno != int(syscall.ENOENT) {
			return fmt.Errorf("%s: expected ENOENT, got %d", d.name, op.Errno)
		}
		return nil
	}
	if op.Errno != 0 || !m.IsDir || m.IsSymlink || m.Inode != d.dir {
		return fmt.Errorf("%s: directory changed: %+v errno=%d", d.name, m, op.Errno)
	}
	return errors.Join(verifyNamespaceNames(ctx, r, d.name, "item"), (expectedLeaf{d.child, []byte(d.name)}).verify(ctx, r, d.name+"/item"))
}

func rmdirCreateRace(_ context.Context, c *CaseContext, begin workflowBegin) error {
	a, ok := c.Client.(publicationClient)
	b, bok := c.Reader.(mutationActor)
	cold, cok := c.Clients["client3"].(publicationClient)
	if !ok || !bok || !cok {
		return errors.New("need owner, creator and independent observer")
	}
	ctx, err := begin("创建空目录并固定父目录句柄")
	if err != nil {
		return err
	}
	var outcomes [8]directoryOutcome
	for i := range outcomes {
		d := &outcomes[i]
		d.name = fmt.Sprintf("dir-%d", i)
		if err = createTestDirectory(ctx, a, d.name); err != nil {
			return err
		}
		m, op, e := a.Stat(ctx, d.name)
		if e = operation("stat empty directory", op, e); e != nil {
			return e
		}
		if !m.IsDir || m.IsSymlink || m.Inode == 0 {
			return mutationCheck(c, "ready", fmt.Errorf("unexpected directory: %+v", m))
		}
		d.dir = m.Inode
	}
	for _, d := range outcomes {
		for _, r := range []publicationClient{a, b} {
			if e := verifyNamespaceNames(ctx, r, d.name); e != nil {
				return mutationCheck(c, "ready", e)
			}
		}
		op, e := b.MetadataProbe(ctx, "pin_child", d.name, "item", d.dir)
		if e = operation("pin "+d.name, op, e); e != nil {
			return mutationCheck(c, "ready", e)
		}
	}
	if err = c.Checks.Bool("ready", true, true); err != nil {
		return err
	}
	ctx, err = begin("并发删除空目录与独占创建子项")
	if err != nil {
		return err
	}
	var live []string
	var overlap bool
	for i := range outcomes {
		d := &outcomes[i]
		rm, create, hit, e := compete(func() (executor.OpResult, error) { return a.Rmdir(ctx, d.name) }, func() (executor.OpResult, error) { return b.MetadataProbe(ctx, "race_child", d.name, "item", d.dir) })
		if e != nil {
			return e
		}
		overlap = overlap || hit
		switch {
		case rm.Errno == 0 && create.Errno == int(syscall.ENOENT):
		case rm.Errno == int(syscall.ENOTEMPTY) && create.Errno == 0:
			child, op, e := b.Stat(ctx, d.name+"/item")
			if e = operation("stat created child", op, e); e != nil {
				return mutationCheck(c, "legal", e)
			}
			if child.Inode == 0 {
				return mutationCheck(c, "legal", errors.New("missing child inode"))
			}
			d.child = child.Inode
			live = append(live, d.name)
		default:
			return mutationCheck(c, "legal", fmt.Errorf("%s inode=%d rmdir=%d create=%d overlap=%t", d.name, d.dir, rm.Errno, create.Errno, hit))
		}
	}
	if err = c.Checks.Bool("legal", true, true); err != nil {
		return err
	}
	if err = requireOverlap(c, "overlap", overlap); err != nil {
		return err
	}
	published := time.Now()
	ctx, err = begin("核对冷热端目录与子项")
	if err != nil {
		return err
	}
	verify := func(r publicationClient) error {
		result := verifyNamespaceNames(ctx, r, "", live...)
		for _, d := range outcomes {
			result = errors.Join(result, d.verify(ctx, r))
		}
		return result
	}
	coldErr := mutationCheck(c, "cold", verify(cold))
	if err = finalConsistencyBarrierAt(ctx, c, "final", published); err != nil {
		return errors.Join(coldErr, err)
	}
	return errors.Join(coldErr, mutationCheck(c, "owner", verify(a)), mutationCheck(c, "peer", verify(b)))
}
