package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
)

// B replaces the tail of A's version. A must preserve that tail when it
// writes across the old EOF, including bytes that were never in A's cache.
func mixedTailHandoff(ctx context.Context, t *transitionRun) error {
	b, ok := t.b.(sharedPositionedWriter)
	if !ok {
		return errors.New("missing peer writer")
	}
	f := &t.files[0]
	if e := t.verify(ctx, t.c); e != nil {
		return e
	}
	patch := bytes.Repeat([]byte{0x93}, 769)
	op, e := b.WriteSharedAtSync(ctx, f.name, 7935, patch)
	if e = exactTransfer(f.name, op, e, len(patch)); e != nil {
		return e
	}
	f.want = append(f.want[:7935], patch...)
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "peer-extend"); e != nil {
		return e
	}
	if e = errors.Join(t.verify(ctx, t.a), t.verify(ctx, t.c)); e != nil {
		return fmt.Errorf("peer extension: %w", e)
	}
	patch = bytes.Repeat([]byte{0x64}, 257)
	op, e = t.a.WriteAtSync(ctx, f.name, 8063, patch)
	if e = exactTransfer(f.name, op, e, len(patch)); e != nil {
		return e
	}
	copy(f.want[8063:], patch)
	return nil
}

func syncRenameClose(ctx context.Context, t *transitionRun) (result error) {
	a, ok := t.a.(interface {
		SyncClient
		MetadataClient
	})
	if !ok {
		return errors.New("missing sync/rename client")
	}
	const tmp = "pending"
	data := bytes.Repeat([]byte{0x71}, 4097)
	op, e := a.WriteFileSyncOpen(ctx, tmp, data)
	if e = operation("sync open", op, e); e != nil {
		return e
	}
	closeFile := func() error { r, err := a.ReleaseFile(ctx); return operation("close synced file", r, err) }
	open := true
	defer func() {
		if open {
			result = errors.Join(result, closeFile())
		}
	}()
	if e = exactTransfer(tmp, op, nil, len(data)); e != nil {
		return e
	}
	t.files = append(t.files, transitionFile{tmp, data})
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "synced-open"); e != nil {
		return e
	}
	if e = t.verify(ctx, t.b); e != nil {
		return fmt.Errorf("before close: %w", e)
	}
	m, op, e := t.b.Stat(ctx, tmp)
	if e = operation("stat pending", op, e); e != nil {
		return e
	}
	if m.Inode == 0 {
		return errors.New("missing synced inode")
	}
	open = false
	if e = closeFile(); e != nil {
		return e
	}
	op, e = a.Rename(ctx, tmp, "published")
	if e = operation("publish synced file", op, e); e != nil {
		return e
	}
	t.files[1].name = "published"
	t.absentPath = tmp
	t.verifyAttrs = func(ctx context.Context, p transitionClient) error {
		return checkLinkedPath(ctx, p, "published", m.Inode, 1)
	}
	return nil
}

// Generate the expected sparse image locally. Only digests and bounded
// guard reads cross the executor protocol, even for the 64 MiB seam.
func sparseDoubleSeam(ctx context.Context, t *transitionRun) error {
	const block, chunk = 4 << 20, 64 << 20
	f := t.files[0]
	want := make([]byte, chunk+258)
	copy(want, f.want)
	for i, seam := range []int{chunk, block} {
		patch := bytes.Repeat([]byte{byte(0x51 + i)}, 513)
		off := seam - 255
		op, e := t.a.WriteAtSync(ctx, f.name, int64(off), patch)
		if e = exactTransfer(f.name, op, e, len(patch)); e != nil {
			return e
		}
		copy(want[off:], patch)
	}
	t.expectSparseImage(f.name, want, block-256, chunk-256)
	return nil
}

func (t *transitionRun) expectSparseImage(name string, want []byte, guards ...int) {
	digest := fmt.Sprintf("%x", sha256.Sum256(want))
	t.files = nil
	t.verifyAttrs = func(ctx context.Context, p transitionClient) error {
		hash, n, op, e := p.DigestFile(ctx, name)
		if e = operation("digest", op, e); e != nil {
			return e
		}
		if hash != digest || n != int64(len(want)) {
			return fmt.Errorf("sparse digest or length mismatch: %s/%d", hash, n)
		}
		m, op, e := p.Stat(ctx, name)
		if e = operation("stat sparse", op, e); e != nil {
			return e
		}
		if m.Size != n {
			return fmt.Errorf("stat size %d expected %d", m.Size, n)
		}
		for _, off := range append(guards, len(want)) {
			expected := want[off:min(off+515, len(want))]
			got, r, e := p.ReadAt(ctx, name, int64(off), 515)
			if e = exactTransfer("guard", r, e, len(expected)); e != nil {
				return e
			}
			if e = transitionDiff(fmt.Sprintf("guard at %d", off), expected, got); e != nil {
				return e
			}
		}
		return nil
	}
}

func negativeAliasPublish(ctx context.Context, t *transitionRun) error {
	a, ok := t.a.(interface {
		MetadataClient
		LinkClient
		ModeClient
	})
	if !ok {
		return errors.New("missing alias publisher")
	}
	const alias = "published"
	f := t.files[0]
	op, e := a.Chmod(ctx, f.name, 0664)
	if e = operation("set baseline mode", op, e); e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "initial-mode"); e != nil {
		return e
	}
	t.absentPath = alias
	if e := t.verifyAbsent(ctx, t.b); e != nil {
		return e
	}
	list := func(ctx context.Context, p transitionClient, names ...string) error {
		client, ok := p.(MetadataClient)
		if !ok {
			return errors.New("missing readdir")
		}
		got, r, e := client.ReadDir(ctx)
		if e = operation("readdir", r, e); e != nil {
			return e
		}
		slices.Sort(got)
		if !slices.Equal(got, names) {
			return fmt.Errorf("directory got %v expected %v", got, names)
		}
		return nil
	}
	if e := list(ctx, t.b, f.name); e != nil {
		return e
	}
	m, r, e := a.Stat(ctx, f.name)
	if e = operation("stat original", r, e); e != nil {
		return e
	}
	if e = checkLinkedPath(ctx, t.b, f.name, m.Inode, 1); e != nil {
		return e
	}
	before, r, e := t.b.Stat(ctx, f.name)
	if e = operation("stat original mode", r, e); e != nil {
		return e
	}
	if before.Mode&0777 != 0664 {
		return fmt.Errorf("initial mode %o", before.Mode)
	}
	r, e = a.Link(ctx, f.name, alias)
	if e = operation("publish alias", r, e); e != nil {
		return e
	}
	r, e = a.Chmod(ctx, alias, 0644)
	if e = operation("chmod alias", r, e); e != nil {
		return e
	}
	t.absentPath = ""
	t.files = append(t.files, transitionFile{alias, f.want})
	t.bindings = map[string]expectedBinding{alias: {m.Inode, 2}, f.name: {m.Inode, 2}}
	t.verifyAttrs = func(ctx context.Context, p transitionClient) error {
		if e := list(ctx, p, f.name, alias); e != nil {
			return e
		}
		for _, name := range []string{f.name, alias} {
			attr, r, e := p.Stat(ctx, name)
			if e = operation("stat "+name, r, e); e != nil {
				return e
			}
			if attr.Mode&0777 != 0644 {
				return fmt.Errorf("%s mode %o", name, attr.Mode)
			}
		}
		return nil
	}
	return nil
}

func heldAliasRename(ctx context.Context, t *transitionRun) (result error) {
	a, ok := t.a.(interface {
		MetadataClient
		LinkClient
		HeldFileClient
	})
	if !ok {
		return errors.New("missing held link operations")
	}
	f := &t.files[0]
	op, e := a.OpenHeld(ctx, f.name, true)
	if e = operation("open", op, e); e != nil {
		return e
	}
	defer func() { r, e := a.CloseHeld(ctx); result = errors.Join(result, operation("close held", r, e)) }()
	m, op, e := a.StatHeld(ctx)
	if e = operation("stat held", op, e); e != nil {
		return e
	}
	if m.Inode == 0 || m.Nlink != 1 {
		return fmt.Errorf("bad original inode/links %d/%d", m.Inode, m.Nlink)
	}
	op, e = a.Link(ctx, f.name, "alias")
	if e = operation("link", op, e); e != nil {
		return e
	}
	if e = checkLinkedPath(ctx, t.a, "alias", m.Inode, 2); e != nil {
		return e
	}
	op, e = t.a.Remove(ctx, f.name)
	if e = operation("unlink", op, e); e != nil {
		return e
	}
	op, e = a.Rename(ctx, "alias", "survivor")
	if e = operation("rename alias", op, e); e != nil {
		return e
	}
	patch := bytes.Repeat([]byte{0x3a}, 513)
	op, e = a.WriteHeldAt(ctx, 3840, patch)
	if e = exactTransfer("held update", op, e, len(patch)); e != nil {
		return e
	}
	copy(f.want[3840:], patch)
	t.absentPath = f.name
	f.name = "survivor"
	t.bindings = map[string]expectedBinding{f.name: {m.Inode, 1}}
	t.verifyAttrs = func(ctx context.Context, p transitionClient) error {
		return (&transitionRun{absentPath: "alias"}).verifyAbsent(ctx, p)
	}
	return nil
}
