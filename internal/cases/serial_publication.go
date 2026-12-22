package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
)

// Only client1 writes. Each append opens, writes and closes before the next
// operation. A retained alias must follow the new EOF after truncation.
func aliasAppendAfterCut(ctx context.Context, t *transitionRun) error {
	a, ok := t.a.(interface {
		AppendClient
		LinkClient
	})
	if !ok {
		return errors.New("missing append or hard link capability")
	}
	f := &t.files[0]
	const alias = "append-link"
	m, r, e := t.a.Stat(ctx, f.name)
	if e = operation("stat source", r, e); e != nil {
		return e
	}
	if m.Inode == 0 || m.Nlink != 1 {
		return fmt.Errorf("unexpected source identity %+v", m)
	}
	r, e = a.Link(ctx, f.name, alias)
	if e = operation("link", r, e); e != nil {
		return e
	}
	t.bindings = map[string]expectedBinding{f.name: {m.Inode, 2}, alias: {m.Inode, 2}}
	r, e = t.a.TruncateSync(ctx, f.name, 4095)
	if e = operation("truncate", r, e); e != nil {
		return e
	}
	f.want = f.want[:4095]
	for i, name := range []string{alias, f.name, alias} {
		record := bytes.Repeat([]byte{byte(0xa1 + i)}, []int{3, 4097, 257}[i])
		r, e = a.AppendFile(ctx, name, record)
		if e = exactTransfer("append "+name, r, e, len(record)); e != nil {
			return e
		}
		f.want = append(f.want, record...)
		info, op, err := t.a.Stat(ctx, f.name)
		if err = operation("stat append", op, err); err != nil {
			return err
		}
		if info.Size != int64(len(f.want)) {
			return fmt.Errorf("append %d EOF %d expected %d", i+1, info.Size, len(f.want))
		}
	}
	t.files = append(t.files, transitionFile{alias, f.want})
	return nil
}

// The writer's streaming descriptor must be released before the writer
// starts any namespace operation. B records the inode while it is open.
func dataSyncReplace(ctx context.Context, t *transitionRun) (result error) {
	a, ok := t.a.(interface {
		DataSyncClient
		SyncClient
		RenameReplaceClient
	})
	if !ok {
		return errors.New("missing fdatasync or atomic replacement")
	}
	const tmp = "pending-sync"
	original := t.files[0]
	next := bytes.Repeat([]byte{0x6e}, 4097)
	r, e := a.WriteFileDataSyncOpen(ctx, tmp, next)
	if e = operation("fdatasync", r, e); e != nil {
		return e
	}
	closeSync := func() error { op, err := a.ReleaseFile(ctx); return operation("release fdatasync", op, err) }
	open := true
	defer func() {
		if open {
			result = errors.Join(result, closeSync())
		}
	}()
	if e = exactTransfer(tmp, r, nil, len(next)); e != nil {
		return e
	}
	t.files = append(t.files, transitionFile{tmp, next})
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "fdatasync-open"); e != nil {
		return e
	}
	if e = t.verify(ctx, t.b); e != nil {
		return fmt.Errorf("while open: %w", e)
	}
	old, r, e := t.b.Stat(ctx, original.name)
	if e = operation("stat old", r, e); e != nil {
		return e
	}
	fresh, r, e := t.b.Stat(ctx, tmp)
	if e = operation("stat synced", r, e); e != nil {
		return e
	}
	if old.Inode == 0 || fresh.Inode == 0 || old.Inode == fresh.Inode {
		return fmt.Errorf("invalid old/new inode %d/%d", old.Inode, fresh.Inode)
	}
	open = false
	if e = closeSync(); e != nil {
		return e
	}
	r, e = a.RenameReplace(ctx, tmp, original.name)
	if e = operation("replace after close", r, e); e != nil {
		return e
	}
	t.files = []transitionFile{{original.name, next}}
	t.absentPath = tmp
	t.bindings = map[string]expectedBinding{original.name: {fresh.Inode, 1}}
	return nil
}

func chunkCutRegrow(ctx context.Context, t *transitionRun) error {
	const chunk = 64 << 20
	const off = chunk - 513
	const cut = chunk - 1
	const end = chunk + 1025
	f := t.files[0]
	marker := bytes.Repeat([]byte{0xbd}, end-off)
	op, e := t.a.WriteAtSync(ctx, f.name, off, marker)
	if e = exactTransfer("chunk marker", op, e, len(marker)); e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "marker"); e != nil {
		return e
	}
	for _, reader := range []transitionClient{t.b, t.c} {
		b, r, err := reader.ReadAt(ctx, f.name, off, len(marker))
		if err = exactTransfer("preheat", r, err, len(marker)); err != nil {
			return err
		}
		if err = transitionDiff("preheat", marker, b); err != nil {
			return err
		}
	}
	for _, n := range []int64{cut, end} {
		op, e = t.a.TruncateSync(ctx, f.name, n)
		if e = operation("resize", op, e); e != nil {
			return e
		}
		info, r, err := t.a.Stat(ctx, f.name)
		if err = operation("stat resized", r, err); err != nil {
			return err
		}
		if info.Size != n {
			return fmt.Errorf("resize returned size %d expected %d", info.Size, n)
		}
	}
	want := make([]byte, end)
	copy(want, f.want)
	copy(want[off:cut], marker)
	t.expectSparseImage(f.name, want, off-1, cut-1, end-1)
	return nil
}
