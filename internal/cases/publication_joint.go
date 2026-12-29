package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"syscall"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type jointTree struct {
	publicationTree
	root, sub uint64
	files     []expectedLeaf
}

func jointInode(ctx context.Context, r publicationClient, p string, dir bool) (uint64, error) {
	m, op, e := r.Stat(ctx, p)
	if e = operation("stat "+p, op, e); e != nil {
		return 0, e
	}
	if m.Inode == 0 || m.IsDir != dir || m.IsSymlink {
		return 0, fmt.Errorf("%s invalid identity %+v", p, m)
	}
	return m.Inode, nil
}
func captureTree(ctx context.Context, w publicationClient, p string, t publicationTree) (jointTree, error) {
	x := jointTree{publicationTree: t}
	var e error
	if x.root, e = jointInode(ctx, w, p, true); e != nil {
		return x, e
	}
	if x.sub, e = jointInode(ctx, w, p+"/files", true); e != nil {
		return x, e
	}
	for i, n := range t.names {
		ino, e := jointInode(ctx, w, p+"/files/"+n, false)
		if e != nil {
			return x, e
		}
		x.files = append(x.files, expectedLeaf{ino, t.contents[i]})
	}
	return x, nil
}
func (t jointTree) check(ctx context.Context, r publicationClient, p string) error {
	for _, d := range []struct {
		name  string
		ino   uint64
		names []string
	}{{p, t.root, []string{"files"}}, {p + "/files", t.sub, t.names}} {
		ino, e := jointInode(ctx, r, d.name, true)
		if e != nil {
			return e
		}
		if ino != d.ino {
			return fmt.Errorf("%s expected inode %d got %d", d.name, d.ino, ino)
		}
		if e = verifyNamespaceNames(ctx, r, d.name, d.names...); e != nil {
			return e
		}
	}
	for i, n := range t.names {
		if e := t.files[i].verify(ctx, r, p+"/files/"+n); e != nil {
			return e
		}
	}
	return nil
}
func observeJoint(c *CaseContext, start time.Time, phase string, n int, before time.Duration, op executor.OpResult, b []byte) {
	if c.Observations == nil {
		return
	}
	v := report.VisibilityObservation{Phase: phase, Attempt: n, PhaseStartedUnixNano: start.UnixNano(), Elapsed: time.Since(start), RoundStartedElapsed: before, Errno: op.Errno, Length: len(b)}
	if b != nil {
		v.Digest = fmt.Sprintf("%x", sha256.Sum256(b))
	}
	*c.Observations = append(*c.Observations, v)
}
func jointRoots(ctx context.Context, c *CaseContext, r publicationClient, start time.Time, mode string, ino uint64) error {
	paths := []string{"staged", "current"}
	if mode == "first" {
		slices.Reverse(paths)
	}
	warm := mode == "positive" || mode == "negative"
	deadline := time.Now().Add(time.Second)
	for round := 1; ; round++ {
		ok := true
		for i, p := range paths {
			before := time.Since(start)
			m, op, e := r.Stat(ctx, p)
			if e != nil {
				return e
			}
			observeJoint(c, start, "roots/"+p, round, before, op, nil)
			if op.Errno != 0 && op.Errno != int(syscall.ENOENT) {
				return operation("stat "+p, op, nil)
			}
			valid := op.Errno == int(syscall.ENOENT)
			if p == "current" {
				valid = op.Errno == 0 && m.IsDir && m.Inode == ino
			}
			if !warm && i == 0 && !valid {
				return fmt.Errorf("first lookup %s errno=%d inode=%d", p, op.Errno, m.Inode)
			}
			ok = ok && valid
		}
		if !warm {
			return nil
		}
		if time.Now().After(deadline) {
			return errors.New("publication roots did not converge within 1s")
		}
		if ok {
			return nil
		}
		if e := pauseForVisibility(ctx, 50*time.Millisecond); e != nil {
			return e
		}
	}
}
func publishJoint(mode string) func(context.Context, *CaseContext, workflowBegin) error {
	return func(_ context.Context, c *CaseContext, begin workflowBegin) error {
		a, ok := c.Client.(publicationClient)
		b, bok := c.Reader.(publicationClient)
		peer, pok := c.Reader.(sharedPositionedWriter)
		if !ok || !bok || !pok {
			return errors.New("missing publication clients")
		}
		r := b
		if mode != "positive" && mode != "negative" {
			r, ok = c.Clients["client3"].(publicationClient)
			if !ok {
				return errors.New("missing cold client")
			}
		}
		ctx, e := begin("准备目录并跨端修改")
		if e != nil {
			return e
		}
		t, e := preparePublication(ctx, a, c.Seed, "staged", 1, 3)
		if e != nil {
			return e
		}
		x, e := captureTree(ctx, a, "staged", t)
		if e != nil {
			return e
		}
		if e = finalConsistencyBarrier(ctx, c, "baseline"); e != nil {
			return e
		}
		if e = x.check(ctx, b, "staged"); e != nil {
			return e
		}
		if mode == "negative" {
			if e = missingName(ctx, b, "current/files/"+x.names[0]); e != nil {
				return e
			}
		}
		const dir = "staged/files/"
		data := bytes.Repeat([]byte{0x76}, 4096)
		offset := int64(0)
		if mode == "edit" {
			offset = 1
		}
		op, e := peer.WriteSharedAtSync(ctx, dir+x.names[0], offset, data)
		if e = exactTransfer("peer update", op, e, len(data)); e != nil {
			return e
		}
		if offset > 0 {
			data = append(x.files[0].data[:1:1], data...)
		}
		x.files[0].data = data
		if e = x.files[0].verify(ctx, b, dir+x.names[0]); e != nil {
			return e
		}
		switch mode {
		case "peer":
			if e = peerChanges(ctx, c, a, b, &x, data[:123]); e != nil {
				return e
			}
		case "add":
			const name = "item-0003.bin"
			if e = writeTestFile(ctx, a, dir+name, data[:123]); e != nil {
				return e
			}
			ino, e := jointInode(ctx, a, dir+name, false)
			if e != nil {
				return e
			}
			x.names = append(x.names, name)
			x.files = append(x.files, expectedLeaf{ino, data[:123]})
		case "delete":
			op, e = a.Remove(ctx, dir+x.names[2])
			if e = operation("remove staged leaf", op, e); e != nil {
				return e
			}
			x.names = x.names[:2]
			x.files = x.files[:2]
		}
		if e = c.Checks.Bool("prepared", true, true); e != nil {
			return e
		}
		ctx, e = begin("改名并记录首查")
		if e != nil {
			return e
		}
		op, e = a.Rename(ctx, "staged", "current")
		start := time.Now()
		if e = operation("publish staged", op, e); e != nil {
			return e
		}
		early := jointRoots(ctx, c, r, start, mode, x.root)
		if e = c.Checks.Bool("published", true, true); e != nil {
			return e
		}
		ctx, e = begin("判定时限并复查目录树")
		if e != nil {
			return e
		}
		if e = finalConsistencyBarrierAt(ctx, c, "publish", start); e != nil {
			return e
		}
		_, op, e = r.Stat(ctx, "staged")
		if e != nil {
			return e
		}
		if op.Errno != int(syscall.ENOENT) {
			e = fmt.Errorf("old root errno %d", op.Errno)
		}
		if mode == "delete" || mode == "peer" {
			e = errors.Join(e, missingName(ctx, r, "current/files/item-0002.bin"))
		}
		final := errors.Join(e, missingName(ctx, r, dir+x.names[0]), verifyNamespaceNames(ctx, r, "", "current"), x.check(ctx, r, "current"))
		return errors.Join(mutationCheck(c, "early", early), mutationCheck(c, "final", final), mutationCheck(c, "repeat", x.check(ctx, r, "current")))
	}
}
func serialOverlap(ctx context.Context, t *transitionRun) error {
	if e := overlapRanges(ctx, t); e != nil {
		return e
	}
	for _, f := range t.files {
		for j, v := range f.want[2048:4096] {
			if v != f.want[2048] {
				return fmt.Errorf("%s mixed overlap at %d", f.name, 2048+j)
			}
		}
	}
	return t.verify(ctx, t.a)
}

// A transient miss or a complete old generation can be observed before the
// deadline. A mixed generation or a regression after seeing new is terminal.
func sampleGenerations(ctx context.Context, c *CaseContext, r publicationClient, start time.Time, limit time.Duration, paths []string, old, next [][]byte) error {
	seen := make([]bool, len(paths))
	for round := 1; ; round++ {
		all := true
		for i, p := range paths {
			before := time.Since(start)
			b, op, e := r.ReadFile(ctx, p)
			if e != nil {
				return e
			}
			observeJoint(c, start, "reopen/"+p, round, before, op, b)
			if time.Since(start) > limit {
				return fmt.Errorf("read %s exceeded %s", p, limit)
			}
			if op.Bytes != int64(len(b)) {
				return fmt.Errorf("%s invalid read length %d/%d", p, op.Bytes, len(b))
			}
			if op.Errno == 0 && bytes.Equal(b, next[i]) {
				seen[i] = true
				continue
			}
			if seen[i] || !(op.Errno == 0 && bytes.Equal(b, old[i]) || op.Errno == int(syscall.ENOENT) && len(b) == 0) {
				return fmt.Errorf("%s attempt %d unexpected generation or regression errno=%d length=%d", p, round, op.Errno, len(b))
			}
			all = false
		}
		if all {
			return nil
		}
		if e := pauseForVisibility(ctx, 50*time.Millisecond); e != nil {
			return e
		}
	}
}
func swapJoint(mode string) func(context.Context, *CaseContext, workflowBegin) error {
	return func(_ context.Context, c *CaseContext, begin workflowBegin) error {
		a, ok := c.Client.(publicationClient)
		b, bok := c.Reader.(publicationClient)
		if !ok || !bok {
			return errors.New("missing tree clients")
		}
		ctx, e := begin("预热第一代目录树")
		if e != nil {
			return e
		}
		var trees [2]jointTree
		for i, p := range []string{"current", "staged"} {
			t, e := preparePublication(ctx, a, c.Seed, p, uint64(i+1), 48)
			if e != nil {
				return e
			}
			trees[i], e = captureTree(ctx, a, p, t)
			if e != nil {
				return e
			}
		}
		old, next := trees[0], trees[1]
		if e = finalConsistencyBarrier(ctx, c, "warm"); e != nil {
			return e
		}
		var paths []string
		for _, n := range old.names {
			paths = append(paths, "current/files/"+n)
		}
		if mode != "plain" {
			if c.Cache == nil || c.JointPhases == nil {
				return errors.New("missing cache evidence")
			}
			path, first := cachepath.JointLocalCTO, cachepath.JointOriginRead
			if mode == "layered" {
				path, first = cachepath.JointLayeredCTO, cachepath.JointHitRead
			}
			for i, phase := range []cachepath.JointPhase{first, cachepath.JointLocalRead} {
				key := []string{"warm/first", "warm/repeat"}[i]
				e = (invalidationPlan{}).measure(ctx, c, key, paths[0], path, phase, old.contents[0], func() error {
					data, op, e := c.Cache.ReadFileDirect(ctx, paths[0])
					if e == nil && directUnsupported(op) {
						return &InconclusiveError{Reason: "direct read unsupported"}
					}
					if e = exactTransfer(paths[0], op, e, len(old.contents[0])); e != nil {
						return e
					}
					return transitionDiff(paths[0], old.contents[0], data)
				})
				if e != nil {
					return e
				}
			}
		}
		if e = mutationCheck(c, "prepared", old.check(ctx, b, "current")); e != nil {
			return e
		}
		ctx, e = begin("切换两棵目录树")
		if e != nil {
			return e
		}
		op, e := a.Rename(ctx, "current", "previous")
		if e = operation("move old tree", op, e); e != nil {
			return e
		}
		op, e = a.Rename(ctx, "staged", "current")
		start := time.Now()
		if e = mutationCheck(c, "published", operation("publish new tree", op, e)); e != nil {
			return e
		}
		ctx, e = begin("核对替换可见性与稳定性")
		if e != nil {
			return e
		}
		early := sampleGenerations(ctx, c, b, start, 240*time.Second, paths, old.contents, next.contents)
		if e = finalConsistencyBarrierAt(ctx, c, "swap", start); e != nil {
			return e
		}
		final := errors.Join(verifyNamespaceNames(ctx, b, "", "current", "previous"), next.check(ctx, b, "current"), old.check(ctx, b, "previous"))
		return errors.Join(mutationCheck(c, "early", early), mutationCheck(c, "final", final), mutationCheck(c, "repeat", next.check(ctx, b, "current")))
	}
}
