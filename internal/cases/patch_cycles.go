package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
)

// The second shrink discards the entire first patch. Extending to the same
// length must not resurrect the original tail or the first patch.
func truncatePatchCycles(ctx context.Context, t *transitionRun) error {
	f := &t.files[0]
	for i, r := range []struct {
		cut, off int
		value    byte
	}{{4097, 3967, 0xb1}, {2047, 6143, 0xc2}} {
		for _, size := range []int{r.cut, len(f.want)} {
			op, e := t.a.TruncateSync(ctx, f.name, int64(size))
			if e = operation(fmt.Sprintf("truncate to %d", size), op, e); e != nil {
				return e
			}
		}
		clear(f.want[r.cut:])
		patch := bytes.Repeat([]byte{r.value}, 259)
		op, e := t.a.WriteAtSync(ctx, f.name, int64(r.off), patch)
		if e = exactTransfer(f.name, op, e, len(patch)); e != nil {
			return e
		}
		copy(f.want[r.off:], patch)
		if i == 0 {
			if e = finalConsistencyBarrier(ctx, t.CaseContext, "first-regrowth"); e != nil {
				return e
			}
			if e = t.verify(ctx, t.b); e != nil {
				return fmt.Errorf("first regrowth: %w", e)
			}
		}
	}
	return nil
}

func aliasPatchRefresh(ctx context.Context, t *transitionRun) error {
	l, ok := t.a.(LinkClient)
	if !ok {
		return errors.New("missing link client")
	}
	f := t.files[0]
	original, op, e := t.a.Stat(ctx, f.name)
	if e = operation("original stat", op, e); e != nil {
		return e
	}
	const alias = "patch-link"
	op, e = l.Link(ctx, f.name, alias)
	if e = operation("link "+alias, op, e); e != nil {
		return e
	}
	// Both names intentionally share the expected bytes of one inode.
	t.files = append(t.files, transitionFile{alias, f.want})
	t.bindings = map[string]expectedBinding{f.name: {original.Inode, 2}, alias: {original.Inode, 2}}
	for i, name := range []string{alias, f.name} {
		if e = finalConsistencyBarrier(ctx, t.CaseContext, "before-patch-"+name); e != nil {
			return e
		}
		if e = t.verify(ctx, t.b); e != nil {
			return fmt.Errorf("before patch via %s: %w", name, e)
		}
		offset := 3840 + i*128
		patch := bytes.Repeat([]byte{byte(0x91 + i)}, 512)
		op, e = t.a.WriteAtSync(ctx, name, int64(offset), patch)
		if e = exactTransfer(name, op, e, len(patch)); e != nil {
			return e
		}
		copy(f.want[offset:], patch)
	}
	return nil
}
