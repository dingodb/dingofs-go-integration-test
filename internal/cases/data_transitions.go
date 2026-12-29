package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
)

type transitionClient interface {
	Client
	BoundaryClient
	Stat(context.Context, string) (executor.FileMetadata, executor.OpResult, error)
}
type transitionFile struct {
	name string
	want []byte
}
type transitionRun struct {
	*CaseContext
	a, b, c     transitionClient
	files       []transitionFile
	bindings    map[string]expectedBinding
	absentPath  string
	verifyAttrs func(context.Context, transitionClient) error
}
type transitionAction func(context.Context, *transitionRun) error

func transitionWorkflow(action transitionAction, rounds, size int, syncOpen bool, recheckOwner ...bool) func(context.Context, *CaseContext, workflowBegin) error {
	return func(_ context.Context, c *CaseContext, begin workflowBegin) (result error) {
		t := &transitionRun{CaseContext: c}
		for i, target := range []*transitionClient{&t.a, &t.b, &t.c} {
			peer, ok := c.Clients[fmt.Sprintf("client%d", i+1)].(transitionClient)
			if !ok {
				return fmt.Errorf("client%d requires positioned IO and stat", i+1)
			}
			*target = peer
		}
		ctx, e := begin("建立基线并预读")
		if e != nil {
			return e
		}
		for i := 0; i < rounds; i++ {
			name := fmt.Sprintf("object-%d", i)
			data, e := check.Payload(c.Seed, name, 1, 0, size)
			if e != nil {
				return e
			}
			var op executor.OpResult
			if syncOpen {
				w, ok := t.a.(SyncClient)
				if !ok {
					return errors.New("missing sync writer")
				}
				op, e = w.WriteFileSyncOpen(ctx, name, data)
				if e == nil && op.Errno == 0 {
					defer func() {
						r, err := w.ReleaseFile(ctx)
						result = errors.Join(result, operation("release synced file", r, err))
					}()
				}
			} else {
				op, e = t.a.WriteFile(ctx, name, data)
			}
			if e = exactTransfer(name, op, e, size); e != nil {
				return e
			}
			t.files = append(t.files, transitionFile{name, data})
		}
		if e = finalConsistencyBarrier(ctx, c, "initial"); e != nil {
			return e
		}
		if e = mutationCheck(c, "baseline", t.verify(ctx, t.b)); e != nil {
			return e
		}
		ctx, e = begin("执行变更并检查操作结果")
		if e != nil {
			return e
		}
		actionErr := action(ctx, t)
		if _, incomplete := actionErr.(*InconclusiveError); incomplete {
			return actionErr
		}
		if e = mutationCheck(c, "mutation", actionErr); e != nil {
			return e
		}
		ctx, e = begin("跨端重新打开并比对完整内容")
		if e != nil {
			return e
		}
		if c.caseID == "data.shrink_read_race" {
			published := time.Now()
			if e = mutationCheck(c, "observer", t.verify(ctx, t.c)); e != nil {
				return e
			}
			if e = finalConsistencyBarrierAt(ctx, c, "final", published); e != nil {
				return e
			}
			return mutationCheck(c, "participant", t.verify(ctx, t.b))
		}
		if e = finalConsistencyBarrier(ctx, c, "final"); e != nil {
			return e
		}
		participant := t.verify(ctx, t.b)
		if len(recheckOwner) > 0 && recheckOwner[0] {
			participant = errors.Join(participant, t.verify(ctx, t.a))
		}
		return errors.Join(mutationCheck(c, "participant", participant), mutationCheck(c, "observer", t.verify(ctx, t.c)))
	}
}

func exactTransfer(name string, r executor.OpResult, e error, n int) error {
	if err := operation(name, r, e); err != nil {
		return err
	}
	if r.Bytes != int64(n) {
		return fmt.Errorf("%s expected %d bytes, got %d", name, n, r.Bytes)
	}
	return nil
}
func transitionDiff(name string, want, got []byte) error {
	if len(got) != len(want) {
		return fmt.Errorf("%s expected length %d, got %d", name, len(want), len(got))
	}
	for i, b := range want {
		if got[i] != b {
			return fmt.Errorf("%s offset %d expected %02x, got %02x", name, i, b, got[i])
		}
	}
	return nil
}
func (t *transitionRun) verify(ctx context.Context, peer transitionClient) error {
	for _, f := range t.files {
		got, op, e := peer.ReadFile(ctx, f.name)
		if e = exactTransfer(f.name, op, e, len(got)); e != nil {
			return e
		}
		if e = transitionDiff(f.name, f.want, got); e != nil {
			return e
		}
		m, op, e := peer.Stat(ctx, f.name)
		if e = operation("stat "+f.name, op, e); e != nil {
			return e
		}
		if t.bindings != nil {
			expected, ok := t.bindings[f.name]
			if !ok || m.Inode != expected.inode || m.Nlink != expected.links || m.IsDir || m.IsSymlink {
				return fmt.Errorf("%s inode/links got %d/%d want %d/%d", f.name, m.Inode, m.Nlink, expected.inode, expected.links)
			}
		}
		if m.Size != int64(len(f.want)) {
			return fmt.Errorf("%s stat size %d expected %d", f.name, m.Size, len(f.want))
		}
	}
	if t.verifyAttrs != nil {
		if e := t.verifyAttrs(ctx, peer); e != nil {
			return e
		}
	}
	return t.verifyAbsent(ctx, peer)
}

func raceTransfer(ctx context.Context, t *transitionRun, mode string) error {
	overlap := false
	for i := range t.files {
		f := &t.files[i]
		var got []byte
		a := bytes.Repeat([]byte{0x31}, 4096)
		b := bytes.Repeat([]byte{0x92}, 4096)
		first := func() (executor.OpResult, error) {
			if mode == "shrink" {
				return t.a.TruncateSync(ctx, f.name, 1057)
			}
			return t.a.WriteAtSync(ctx, f.name, 0, a)
		}
		second := func() (executor.OpResult, error) {
			if mode == "overlap" {
				w, ok := t.b.(sharedPositionedWriter)
				if !ok {
					return executor.OpResult{}, errors.New("missing shared writer")
				}
				return w.WriteSharedAtSync(ctx, f.name, 2048, b)
			}
			var r executor.OpResult
			var err error
			got, r, err = t.b.ReadAt(ctx, f.name, 0, 4096)
			return r, err
		}
		left, right, hit, e := compete(first, second)
		if e != nil {
			return e
		}
		overlap = overlap || hit
		if mode == "shrink" {
			if e = operation("truncate", left, nil); e != nil {
				return e
			}
			a = f.want[:1057]
		} else if e = exactTransfer(f.name, left, nil, len(a)); e != nil {
			return e
		}
		if mode == "overlap" {
			if e = exactTransfer(f.name, right, nil, len(b)); e != nil {
				return e
			}
			copy(f.want, a)
			copy(f.want[4096:], b[2048:])
			continue
		}
		if e = exactTransfer(f.name, right, nil, len(got)); e != nil {
			return e
		}
		if !bytes.Equal(got, f.want) && !bytes.Equal(got, a) {
			return fmt.Errorf("%s illegal race read length %d, neither complete version", f.name, len(got))
		}
		f.want = a
	}
	if !overlap {
		return &InconclusiveError{Reason: "no overlapping client requests in eight rounds"}
	}
	if mode == "overlap" {
		if e := finalConsistencyBarrier(ctx, t.CaseContext, "resolve"); e != nil {
			return e
		}
		// Only the overlap may come from either writer. Never derive guard bytes from a read.
		for _, f := range t.files {
			got, op, e := t.a.ReadAt(ctx, f.name, 2048, 2048)
			if e = exactTransfer(f.name, op, e, 2048); e != nil {
				return e
			}
			if len(got) != 2048 {
				return fmt.Errorf("%s overlap length %d", f.name, len(got))
			}
			for j, v := range got {
				if v != 0x31 && v != 0x92 {
					return fmt.Errorf("%s offset %d unknown byte %02x", f.name, j+2048, v)
				}
				f.want[2048+j] = v
			}
		}
	}
	return nil
}
func overlapRanges(ctx context.Context, t *transitionRun) error {
	return raceTransfer(ctx, t, "overlap")
}
func shrinkRead(ctx context.Context, t *transitionRun) error { return raceTransfer(ctx, t, "shrink") }
func overwriteRead(ctx context.Context, t *transitionRun) error {
	return raceTransfer(ctx, t, "overwrite")
}

func cycleWriters(ctx context.Context, t *transitionRun) error {
	w, ok := t.b.(sharedPositionedWriter)
	if !ok {
		return errors.New("missing shared writer")
	}
	f := t.files[0]
	for i, write := range []func(context.Context, string, int64, []byte) (executor.OpResult, error){t.a.WriteAtSync, w.WriteSharedAtSync, t.a.WriteAtSync} {
		data := bytes.Repeat([]byte{byte(0x41 + i)}, 4096)
		op, e := write(ctx, f.name, 1024, data)
		if e = exactTransfer(f.name, op, e, len(data)); e != nil {
			return e
		}
		copy(f.want[1024:], data)
		if e = finalConsistencyBarrier(ctx, t.CaseContext, fmt.Sprintf("generation-%d", i+1)); e != nil {
			return e
		}
		if e = t.verify(ctx, t.c); e != nil {
			return fmt.Errorf("generation %d: %w", i+1, e)
		}
	}
	return nil
}
func shrinkRegrow(ctx context.Context, t *transitionRun) error {
	f := &t.files[0]
	for _, cut := range []int{4097, 4095, 0} {
		op, e := t.a.TruncateSync(ctx, f.name, int64(cut))
		if e = operation("shrink", op, e); e != nil {
			return e
		}
		op, e = t.a.TruncateSync(ctx, f.name, int64(len(f.want)))
		if e = operation("extend", op, e); e != nil {
			return e
		}
		clear(f.want[cut:])
		if e = finalConsistencyBarrier(ctx, t.CaseContext, fmt.Sprintf("regrow-%d", cut)); e != nil {
			return e
		}
		if e = t.verify(ctx, t.b); e != nil {
			return e
		}
	}
	return nil
}
func randomBoundary(ctx context.Context, t *transitionRun) error {
	f := t.files[0]
	rng := rand.New(rand.NewSource(int64(t.Seed)))
	for i := 0; i < 24; i++ {
		center := (1 + rng.Intn(15)) * 4096
		if i%3 == 0 {
			center = 4 << 20
		}
		off := center - 1 - rng.Intn(2047)
		patch, e := check.Payload(t.Seed, f.name, uint64(i+2), uint64(off), center-off+1+rng.Intn(2047))
		if e != nil {
			return e
		}
		op, e := t.a.WriteAtSync(ctx, f.name, int64(off), patch)
		if e = exactTransfer(fmt.Sprintf("patch %d offset %d", i, off), op, e, len(patch)); e != nil {
			return e
		}
		copy(f.want[off:], patch)
	}
	return nil
}
func syncedReaders(ctx context.Context, t *transitionRun) error {
	// Writer remains open through both observers' independent reopens.
	if e := t.verify(ctx, t.c); e != nil {
		return e
	}
	return t.verify(ctx, t.b)
}

func oldHandle(ctx context.Context, t *transitionRun, rename bool) (result error) {
	f := &t.files[0]
	h, ok := t.a.(HeldFileClient)
	if !ok {
		return errors.New("missing held writer")
	}
	op, e := h.OpenHeld(ctx, f.name, true)
	if e = operation("hold original", op, e); e != nil {
		return e
	}
	defer func() { r, e := h.CloseHeld(ctx); result = errors.Join(result, operation("close original", r, e)) }()
	old, op, e := h.StatHeld(ctx)
	if e = operation("stat original", op, e); e != nil {
		return e
	}
	next, e := check.Payload(t.Seed, f.name, 2, 0, len(f.want))
	if e != nil {
		return e
	}
	if rename {
		w, ok := t.a.(interface {
			RenameReplace(context.Context, string, string) (executor.OpResult, error)
		})
		if !ok {
			return errors.New("missing replace")
		}
		op, e = t.a.WriteFile(ctx, "stage", next)
		if e = exactTransfer("stage", op, e, len(next)); e != nil {
			return e
		}
		replace, _, hit, err := compete(func() (executor.OpResult, error) { return w.RenameReplace(ctx, "stage", f.name) }, func() (executor.OpResult, error) {
			for i := 0; i < 16; i++ {
				b, r, e := t.b.ReadFile(ctx, f.name)
				if e = exactTransfer(f.name, r, e, len(next)); e != nil {
					return r, e
				}
				if !bytes.Equal(b, f.want) && !bytes.Equal(b, next) {
					return r, fmt.Errorf("open %d returned neither version", i)
				}
			}
			return executor.OpResult{}, nil
		})
		if err = operation("replace", replace, err); err != nil {
			return err
		}
		if !hit {
			return &InconclusiveError{Reason: "no overlap with reopen loop"}
		}
	} else {
		op, e = t.a.Remove(ctx, f.name)
		if e = operation("unlink", op, e); e != nil {
			return e
		}
		op, e = t.a.WriteFile(ctx, f.name, next)
		if e = exactTransfer(f.name, op, e, len(next)); e != nil {
			return e
		}
	}
	fresh, op, e := t.a.Stat(ctx, f.name)
	if e = operation("stat new generation", op, e); e != nil {
		return e
	}
	if old.Inode == 0 || fresh.Inode == 0 || old.Inode == fresh.Inode {
		return fmt.Errorf("old inode %d new inode %d", old.Inode, fresh.Inode)
	}
	for i := 0; i < 4; i++ {
		patch := bytes.Repeat([]byte{byte(0x71 + i)}, 513)
		offset := 1024 * i
		op, e = h.WriteHeldAt(ctx, int64(offset), patch)
		if e = exactTransfer("write old handle", op, e, len(patch)); e != nil {
			return e
		}
		copy(f.want[offset:], patch)
		got, r, e := h.ReadHeldAt(ctx, 0, len(f.want)+1)
		if e = exactTransfer("read old handle", r, e, len(got)); e != nil {
			return e
		}
		if e = transitionDiff("old handle", f.want, got); e != nil {
			return e
		}
		b, r, e := t.a.ReadFile(ctx, f.name)
		if e = exactTransfer("new path", r, e, len(b)); e != nil {
			return e
		}
		if e = transitionDiff("new path", next, b); e != nil {
			return e
		}
	}
	f.want = next
	return nil
}
func replacedHandle(ctx context.Context, t *transitionRun) error  { return oldHandle(ctx, t, true) }
func recreatedHandle(ctx context.Context, t *transitionRun) error { return oldHandle(ctx, t, false) }
