package cases

import (
	"context"
	"errors"
	"fmt"
	"time"

	"dingofs-test/internal/executor"
)

type hotPublisher interface {
	publicationClient
	SyncClient
	RenameReplaceClient
	SyncInstanceDir(context.Context) (executor.OpResult, error)
}

func writebackPair(h Handler, _ ...string) Registration {
	r := pairRegistration(h)
	for _, role := range []string{"client1", "client2"} {
		r = withRoleCache(r, role, "local-read-writeback")
	}
	return r
}

func hotJoint(hold bool) func(context.Context, *CaseContext, workflowBegin) error {
	return func(_ context.Context, c *CaseContext, begin workflowBegin) (result error) {
		a, ok := c.Client.(hotPublisher)
		b, bok := c.Reader.(publicationClient)
		if !ok || !bok {
			return errors.New("missing writeback publication clients")
		}
		ctx, e := begin("预热单字节文件")
		if e != nil {
			return e
		}
		old, next := []byte{'A'}, []byte{'B'}
		if e = writeStageVersion(ctx, a, "hot", old); e != nil {
			return e
		}
		ino, e := jointInode(ctx, a, "hot", false)
		if e != nil {
			return e
		}
		if e = finalConsistencyBarrier(ctx, c, "hot"); e != nil {
			return e
		}
		var until time.Time
		for i := 1; ; i++ {
			if e = verifyNamespaceNames(ctx, b, "", "hot"); e != nil {
				return e
			}
			if e = (expectedLeaf{ino, old}).verify(ctx, b, "hot"); e != nil {
				return e
			}
			if i == 16 {
				until = time.Now().Add(time.Second)
			}
			if i > 16 && time.Now().After(until) {
				break
			}
			if i >= 16 {
				if e = pauseForVisibility(ctx, 40*time.Millisecond); e != nil {
					return e
				}
			}
		}
		h, ok := b.(HeldFileClient)
		if hold {
			if !ok {
				return errors.New("missing held reader")
			}
			op, e := h.OpenHeld(ctx, "hot", false)
			if e = operation("hold old", op, e); e != nil {
				return e
			}
			defer func() {
				op, e := h.CloseHeld(context.WithoutCancel(ctx))
				result = errors.Join(result, operation("close held", op, e))
			}()
		}
		if e = c.Checks.Bool("prepared", true, true); e != nil {
			return e
		}
		ctx, e = begin("同步并原子替换")
		if e != nil {
			return e
		}
		if e = writeStageVersion(ctx, a, "temp", next); e != nil {
			return e
		}
		fresh, e := jointInode(ctx, a, "temp", false)
		if e != nil {
			return e
		}
		if fresh == ino {
			return errors.New("temporary file aliases destination")
		}
		op, e := a.RenameReplace(ctx, "temp", "hot")
		if e = operation("replace hot", op, e); e != nil {
			return e
		}
		op, e = a.SyncInstanceDir(ctx)
		start := time.Now()
		if e = mutationCheck(c, "published", operation("fsync parent", op, e)); e != nil {
			return e
		}
		ctx, e = begin("核对首次访问及后续版本")
		if e != nil {
			return e
		}
		early := sampleGenerations(ctx, c, b, start, 10*time.Second, []string{"hot"}, [][]byte{old}, [][]byte{next})
		if e = finalConsistencyBarrierAt(ctx, c, "hot-replaced", start); e != nil {
			return e
		}
		leaf := expectedLeaf{fresh, next}
		final := errors.Join(leaf.verify(ctx, b, "hot"), missingName(ctx, b, "temp"), verifyNamespaceNames(ctx, b, "", "hot"))
		verdict := errors.Join(mutationCheck(c, "early", early), mutationCheck(c, "final", final), mutationCheck(c, "repeat", leaf.verify(ctx, b, "hot")))
		if !hold {
			return verdict
		}
		m, op, e := h.StatHeld(ctx)
		if e = operation("stat held", op, e); e == nil && (m.Inode != ino || m.Size != 1) {
			e = fmt.Errorf("held inode expected %d size 1 got %+v", ino, m)
		}
		data, op, readErr := h.ReadHeldAt(ctx, 0, 2)
		return errors.Join(verdict, mutationCheck(c, "held", errors.Join(e, exactTransfer("read old", op, readErr, 1), transitionDiff("old FD", old, data))))
	}
}
