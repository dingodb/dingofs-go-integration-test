package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
)

// The patch ends before the new EOF, so both possible operation orders
// produce the same bytes and length.
func shrinkPrefixRace(ctx context.Context, t *transitionRun) error {
	w, ok := t.b.(sharedPositionedWriter)
	if !ok {
		return errors.New("missing shared writer")
	}
	const cut, offset = 4097, 3583
	overlap := false
	for i := range t.files {
		f := &t.files[i]
		data := bytes.Repeat([]byte{byte(0xa1 + i)}, 513)
		x, y, hit, e := compete(func() (executor.OpResult, error) { return t.a.TruncateSync(ctx, f.name, cut) }, func() (executor.OpResult, error) { return w.WriteSharedAtSync(ctx, f.name, offset, data) })
		if e != nil {
			return e
		}
		if e = errors.Join(operation("truncate "+f.name, x, nil), exactTransfer("patch "+f.name, y, nil, len(data))); e != nil {
			return e
		}
		overlap = overlap || hit
		f.want = f.want[:cut]
		copy(f.want[offset:], data)
	}
	if !overlap {
		return &InconclusiveError{Reason: "no overlap between shrink and prefix write"}
	}
	return nil
}

// The alias remains bound to the displaced inode even if the write opens
// after rename. This avoids relying on a specific order at the MDS.
func replaceAliasRace(ctx context.Context, t *transitionRun) error {
	a, ok := t.a.(interface {
		LinkClient
		RenameReplaceClient
	})
	b, bok := t.b.(sharedPositionedWriter)
	if !ok || !bok {
		return errors.New("missing link, replacement or shared writer")
	}
	src, dst := t.files[0], t.files[1]
	s, d, e := t.recordPair(ctx)
	if e != nil {
		return e
	}
	const alias = "displaced"
	op, e := a.Link(ctx, dst.name, alias)
	if e = operation("link target", op, e); e != nil {
		return e
	}
	t.files = append(t.files, transitionFile{alias, dst.want})
	t.bindings = map[string]expectedBinding{src.name: {s, 1}, dst.name: {d, 2}, alias: {d, 2}}
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "alias"); e != nil {
		return e
	}
	if e = t.verify(ctx, t.b); e != nil {
		return fmt.Errorf("before replace: %w", e)
	}
	patch := bytes.Repeat([]byte{0x73}, 513)
	x, y, hit, e := compete(func() (executor.OpResult, error) { return a.RenameReplace(ctx, src.name, dst.name) }, func() (executor.OpResult, error) { return b.WriteSharedAtSync(ctx, alias, 3840, patch) })
	if e != nil {
		return e
	}
	if e = errors.Join(operation("rename replace", x, nil), exactTransfer(alias, y, nil, len(patch))); e != nil {
		return e
	}
	if !hit {
		return &InconclusiveError{Reason: "no overlap between replace and alias write"}
	}
	copy(dst.want[3840:], patch)
	t.files = []transitionFile{{dst.name, src.want}, {alias, dst.want}}
	t.bindings = map[string]expectedBinding{dst.name: {s, 1}, alias: {d, 1}}
	t.absentPath = src.name
	return nil
}

func recreateDualWrite(ctx context.Context, t *transitionRun) (result error) {
	h, ok := t.a.(HeldFileClient)
	w, bok := t.b.(sharedPositionedWriter)
	if !ok || !bok {
		return errors.New("missing held or shared writer")
	}
	f := &t.files[0]
	op, e := h.OpenHeld(ctx, f.name, true)
	if e = operation("open old", op, e); e != nil {
		return e
	}
	defer func() { op, e := h.CloseHeld(ctx); result = errors.Join(result, operation("close old", op, e)) }()
	old, op, e := h.StatHeld(ctx)
	if e = operation("stat old", op, e); e != nil {
		return e
	}
	prior := f.want
	next, e := check.Payload(t.Seed, f.name, 2, 0, len(prior))
	if e != nil {
		return e
	}
	op, e = t.a.Remove(ctx, f.name)
	if e = operation("unlink old", op, e); e != nil {
		return e
	}
	op, e = t.a.WriteFile(ctx, f.name, next)
	if e = exactTransfer("recreate", op, e, len(next)); e != nil {
		return e
	}
	fresh, op, e := t.a.Stat(ctx, f.name)
	if e = operation("stat recreated", op, e); e != nil {
		return e
	}
	if old.Inode == 0 || fresh.Inode == 0 || old.Inode == fresh.Inode {
		return fmt.Errorf("old/new inode %d/%d", old.Inode, fresh.Inode)
	}
	f.want = next
	t.bindings = map[string]expectedBinding{f.name: {fresh.Inode, 1}}
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "recreated"); e != nil {
		return e
	}
	if e = t.verify(ctx, t.b); e != nil {
		return fmt.Errorf("before peer write: %w", e)
	}
	overlap := false
	for i := 0; i < 4; i++ {
		off := int64(1024*i + 511)
		left := bytes.Repeat([]byte{byte(0x31 + i)}, 513)
		right := bytes.Repeat([]byte{byte(0xc1 + i)}, 513)
		x, y, hit, e := compete(func() (executor.OpResult, error) { return h.WriteHeldAt(ctx, off, left) }, func() (executor.OpResult, error) { return w.WriteSharedAtSync(ctx, f.name, off, right) })
		if e != nil {
			return e
		}
		if e = errors.Join(exactTransfer("old fd", x, nil, len(left)), exactTransfer("new path", y, nil, len(right))); e != nil {
			return e
		}
		overlap = overlap || hit
		copy(prior[off:], left)
		copy(next[off:], right)
		got, r, e := h.ReadHeldAt(ctx, 0, len(prior)+1)
		if e = exactTransfer("read old fd", r, e, len(got)); e != nil {
			return e
		}
		if e = transitionDiff("old fd", prior, got); e != nil {
			return e
		}
		if e = t.verify(ctx, t.b); e != nil {
			return fmt.Errorf("new path round %d: %w", i+1, e)
		}
	}
	if !overlap {
		return &InconclusiveError{Reason: "no overlap between held and new writes"}
	}
	return nil
}

// Each handoff overwrites part of the last patch while preserving the
// remainder. Read back on the next writer as well as the independent observer.
func slidingHandoff(ctx context.Context, t *transitionRun) error {
	w, ok := t.b.(sharedPositionedWriter)
	if !ok {
		return errors.New("missing shared writer")
	}
	f := t.files[0]
	for i := 0; i < 4; i++ {
		off := int64(3583 + i*257)
		data := bytes.Repeat([]byte{byte(0x53 + i)}, 769)
		write, reader := t.a.WriteAtSync, t.b
		if i%2 != 0 {
			write, reader = w.WriteSharedAtSync, t.a
		}
		op, e := write(ctx, f.name, off, data)
		if e = exactTransfer("patch", op, e, len(data)); e != nil {
			return e
		}
		copy(f.want[off:], data)
		if i == 3 {
			break
		}
		if e = finalConsistencyBarrier(ctx, t.CaseContext, fmt.Sprintf("handoff-%d", i+1)); e != nil {
			return e
		}
		if e = errors.Join(t.verify(ctx, reader), t.verify(ctx, t.c)); e != nil {
			return fmt.Errorf("handoff %d: %w", i+1, e)
		}
	}
	return nil
}
