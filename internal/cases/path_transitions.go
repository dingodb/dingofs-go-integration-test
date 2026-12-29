package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"syscall"

	"dingofs-test/internal/executor"
)

// Track identity independently of content: a copy can have all the right
// bytes and still be the wrong object after a rename.
type expectedBinding struct{ inode, links uint64 }

func (t *transitionRun) recordPair(ctx context.Context) (uint64, uint64, error) {
	var ids [2]uint64
	for i, f := range t.files[:2] {
		m, op, e := t.a.Stat(ctx, f.name)
		if e = operation("stat "+f.name, op, e); e != nil {
			return 0, 0, e
		}
		if m.Inode == 0 || m.Nlink != 1 || m.IsDir || m.IsSymlink {
			return 0, 0, fmt.Errorf("invalid baseline %s: %+v", f.name, m)
		}
		ids[i] = m.Inode
		if e = checkLinkedPath(ctx, t.b, f.name, m.Inode, 1); e != nil {
			return 0, 0, e
		}
	}
	if ids[0] == ids[1] || bytes.Equal(t.files[0].want, t.files[1].want) {
		return 0, 0, errors.New("need distinct baseline inodes and payloads")
	}
	return ids[0], ids[1], nil
}

func replaceLinkedPair(ctx context.Context, t *transitionRun) error {
	w, ok := t.a.(interface {
		LinkClient
		RenameReplaceClient
	})
	if !ok {
		return errors.New("missing link or rename-replace capability")
	}
	src, dst := t.files[0], t.files[1]
	s, d, e := t.recordPair(ctx)
	if e != nil {
		return e
	}
	const left, right = "source-link", "target-link"
	for _, x := range []struct {
		file  transitionFile
		alias string
	}{{src, left}, {dst, right}} {
		op, err := w.Link(ctx, x.file.name, x.alias)
		if err = operation("link "+x.alias, op, err); err != nil {
			return err
		}
		t.files = append(t.files, transitionFile{x.alias, x.file.want})
	}
	t.bindings = map[string]expectedBinding{src.name: {s, 2}, left: {s, 2}, dst.name: {d, 2}, right: {d, 2}}
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "linked-pair"); e != nil {
		return e
	}
	if e = t.verify(ctx, t.b); e != nil {
		return fmt.Errorf("before replace: %w", e)
	}
	op, e := w.RenameReplace(ctx, src.name, dst.name)
	if e = operation("replace linked target", op, e); e != nil {
		return e
	}
	t.files = []transitionFile{{dst.name, src.want}, {left, src.want}, {right, dst.want}}
	t.bindings = map[string]expectedBinding{dst.name: {s, 2}, left: {s, 2}, right: {d, 1}}
	t.absentPath = src.name
	return nil
}

func rotatePair(ctx context.Context, t *transitionRun) error {
	w, ok := t.a.(MetadataClient)
	if !ok {
		return errors.New("missing rename capability")
	}
	left, right := t.files[0].name, t.files[1].name
	a, b, e := t.recordPair(ctx)
	if e != nil {
		return e
	}
	const tmp = "swap-temp"
	for _, move := range [][2]string{{left, tmp}, {right, left}, {tmp, right}} {
		op, err := w.Rename(ctx, move[0], move[1])
		if err = operation("rename "+move[0]+" to "+move[1], op, err); err != nil {
			return err
		}
	}
	t.files[0].want, t.files[1].want = t.files[1].want, t.files[0].want
	t.bindings = map[string]expectedBinding{left: {b, 1}, right: {a, 1}}
	t.absentPath = tmp
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "rotated"); e != nil {
		return e
	}
	if e = t.verify(ctx, t.b); e != nil {
		return fmt.Errorf("after rotation: %w", e)
	}
	return nil
}
func rotateThenPatch(ctx context.Context, t *transitionRun) error {
	if e := rotatePair(ctx, t); e != nil {
		return e
	}
	left := t.files[0].name
	const off = 3967
	patch := bytes.Repeat([]byte{0x8e}, 259)
	op, e := t.a.WriteAtSync(ctx, left, off, patch)
	if e = exactTransfer(left, op, e, len(patch)); e != nil {
		return e
	}
	copy(t.files[0].want[off:], patch)
	return nil
}

func samePageWrites(ctx context.Context, t *transitionRun) error {
	w, ok := t.b.(sharedPositionedWriter)
	if !ok {
		return errors.New("missing shared writer")
	}
	overlap := false
	for i, f := range t.files {
		// Leave a one-byte guard between two non-aligned writes in the same page.
		const left, right = 127, 1665
		a := bytes.Repeat([]byte{byte(0x31 + i)}, 1537)
		b := bytes.Repeat([]byte{byte(0xc1 + i)}, 1791)
		x, y, hit, e := compete(func() (executor.OpResult, error) { return t.a.WriteAtSync(ctx, f.name, left, a) }, func() (executor.OpResult, error) { return w.WriteSharedAtSync(ctx, f.name, right, b) })
		if e != nil {
			return e
		}
		if e = errors.Join(exactTransfer(f.name+" A", x, nil, len(a)), exactTransfer(f.name+" B", y, nil, len(b))); e != nil {
			return e
		}
		overlap = overlap || hit
		copy(f.want[left:], a)
		copy(f.want[right:], b)
	}
	if !overlap {
		return &InconclusiveError{Reason: "no overlapping write request intervals"}
	}
	return nil
}

func (t *transitionRun) verifyAbsent(ctx context.Context, peer transitionClient) error {
	if t.absentPath == "" {
		return nil
	}
	_, op, e := peer.Stat(ctx, t.absentPath)
	if e != nil {
		return e
	}
	if op.Errno != int(syscall.ENOENT) {
		return fmt.Errorf("%s expected ENOENT, got errno=%d", t.absentPath, op.Errno)
	}
	return nil
}
