package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"os"
)

func deepTreeMove(ctx context.Context, t *transitionRun) error {
	w, ok := t.a.(interface {
		MetadataClient
		ModeClient
		Mkdir(context.Context, string) (executor.OpResult, error)
	})
	if !ok {
		return errors.New("missing directory, rename or chmod capability")
	}
	const src, dst = "stage/tree", "archive/yyyy/mm/tree"
	for _, p := range []string{"stage", src, src + "/sub", "archive", "archive/yyyy", "archive/yyyy/mm"} {
		op, e := w.Mkdir(ctx, p)
		if e = operation("mkdir "+p, op, e); e != nil {
			return e
		}
	}
	f := &t.files[0]
	file, op, e := t.a.Stat(ctx, f.name)
	if e = operation("stat original", op, e); e != nil {
		return e
	}
	op, e = w.Rename(ctx, f.name, src+"/sub/file")
	if e = operation("move file", op, e); e != nil {
		return e
	}
	t.absentPath = f.name
	tree := src
	f.name = tree + "/sub/file"
	type attr struct {
		suffix string
		mode   os.FileMode
		inode  uint64
	}
	attrs := []attr{{"", 0751, 0}, {"/sub", 0755, 0}, {"/sub/file", 0644, file.Inode}}
	for i, a := range attrs {
		path := tree + a.suffix
		op, e = w.Chmod(ctx, path, a.mode)
		if e = operation("chmod "+path, op, e); e != nil {
			return e
		}
		if i < 2 {
			m, op, e := t.a.Stat(ctx, path)
			if e = operation("stat "+path, op, e); e != nil {
				return e
			}
			attrs[i].inode = m.Inode
		}
	}
	t.verifyAttrs = func(ctx context.Context, p transitionClient) error {
		for i, a := range attrs {
			path := tree + a.suffix
			m, op, e := p.Stat(ctx, path)
			if e = operation("stat "+path, op, e); e != nil {
				return e
			}
			if a.inode == 0 || m.Inode != a.inode || m.IsDir != (i < 2) || m.IsSymlink || m.Mode&0777 != uint32(a.mode) {
				return fmt.Errorf("%s expected inode %d mode %o, got %+v", path, a.inode, a.mode, m)
			}
		}
		return nil
	}
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "nested"); e != nil {
		return e
	}
	if e = t.verify(ctx, t.b); e != nil {
		return e
	}
	op, e = w.Rename(ctx, src, dst)
	if e = operation("move subtree", op, e); e != nil {
		return e
	}
	tree = dst
	t.absentPath = src
	f.name = tree + "/sub/file"
	return nil
}

func mixedSeamSwap(ctx context.Context, t *transitionRun) error {
	small := transitionFile{"small", bytes.Repeat([]byte{0x6a}, 257)}
	op, e := t.a.WriteFile(ctx, small.name, small.want)
	if e = exactTransfer(small.name, op, e, len(small.want)); e != nil {
		return e
	}
	t.files = append(t.files, small)
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "pair"); e != nil {
		return e
	}
	if e = t.verify(ctx, t.b); e != nil {
		return e
	}
	if e = rotatePair(ctx, t); e != nil {
		return e
	}
	for i, off := range []int{256, (4 << 20) - 255} {
		f := &t.files[i]
		patch := []byte{0xa5}
		if i == 1 {
			patch = bytes.Repeat([]byte{0x91}, 513)
		}
		op, e = t.a.WriteAtSync(ctx, f.name, int64(off), patch)
		if e = exactTransfer(f.name, op, e, len(patch)); e != nil {
			return e
		}
		copy(f.want[off:], patch)
	}
	return nil
}
