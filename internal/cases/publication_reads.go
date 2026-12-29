package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"dingofs-test/internal/executor"
)

const (
	HeldReopenFirst = "data.held_reopen_first"
	FsyncOpenSample = "data.fsync_open_sample"
	prefixSize      = 64 << 10
)

type firstFileReader interface {
	ReadFirstFile(context.Context) ([]byte, executor.OpResult, error)
}

func init() {
	registerConsistencyCase(HeldReopenFirst, heldFirst, pairRegistration, []string{"multi-client", "data", "held-fd", "close-to-open"}, []workflowStep{
		{Operation: "预读并保留旧句柄", Checks: []string{"prefix"}},
		{Operation: "覆盖关闭后立即重开", Checks: []string{"written", "first"}},
	})
	registerConsistencyCase(FsyncOpenSample, fsyncOpenSample, pairRegistration, []string{"multi-client", "data", "held-fd"}, []workflowStep{
		{Operation: "同步旧版并预读", Checks: []string{"baseline"}},
		{Operation: "同步新版并立即采样", Checks: []string{"synced", "first"}},
		{Operation: "保持写端打开并到期复查", Checks: []string{"final", "closed"}},
	})
}

func publishBaseline(ctx context.Context, a Client, b []byte) error {
	s, ok := a.(SyncClient)
	if !ok {
		return errors.New("missing synchronous writer")
	}
	op, err := s.WriteFileSyncOpen(ctx, "payload", b)
	if err = operation("sync baseline", op, err); err != nil {
		return err
	}
	closeOp, e := s.ReleaseFile(context.WithoutCancel(ctx))
	return errors.Join(exactTransfer("baseline", op, nil, len(b)), operation("close baseline", closeOp, e))
}

func readPublication(ctx context.Context, c *CaseContext, phase string, start time.Time, old, next []byte) ([]byte, error) {
	r, ok := c.Reader.(firstFileReader)
	if !ok || c.Observations == nil {
		return nil, errors.New("missing first-open reader or observation sink")
	}
	begin := time.Now()
	data, op, err := r.ReadFirstFile(executor.WithOperationTrace(ctx, phase, 1, start))
	recordHeldDiagnostic(c, phase, start, begin, data, old, next)
	o := &(*c.Observations)[len(*c.Observations)-1]
	o.Errno = op.Errno
	o.ActorID = "client2"
	split := min(prefixSize, len(data))
	o.BlockSHA256 = []string{fmt.Sprintf("%x", sha256.Sum256(data[:split])), fmt.Sprintf("%x", sha256.Sum256(data[split:]))}
	if err = exactTransfer(phase, op, err, len(data)); err != nil {
		return nil, err
	}
	return data, nil
}

func checkFirstWindow(c *CaseContext) error {
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	first := (*c.Observations)[len(*c.Observations)-1]
	if first.RoundStartedElapsed >= window {
		return &InconclusiveError{Reason: first.Phase + ": first open missed publication window"}
	}
	return nil
}

func heldFirst(_ context.Context, c *CaseContext, begin workflowBegin) (result error) {
	ctx, err := begin("预读并保留旧句柄")
	if err != nil {
		return err
	}
	old, next := bytes.Repeat([]byte{0x35}, 4<<20), bytes.Repeat([]byte{0xca}, 4<<20)
	if err = writeTestFile(ctx, c.Client, "payload", old); err != nil {
		return err
	}
	if err = finalConsistencyBarrier(ctx, c, "held-baseline"); err != nil {
		return err
	}
	h, err := heldClient(c.Reader)
	if err != nil {
		return err
	}
	op, err := h.OpenHeld(ctx, "payload", false)
	if err = operation("open old", op, err); err != nil {
		return err
	}
	opened := true
	defer func() {
		if opened {
			r, e := h.CloseHeld(context.WithoutCancel(ctx))
			result = errors.Join(result, operation("release old", r, e))
		}
	}()
	prefix, op, err := h.ReadHeldAt(ctx, 0, prefixSize)
	if err = exactTransfer("old prefix", op, err, len(prefix)); err != nil {
		return err
	}
	if err = c.Checks.Content("prefix", old[:prefixSize], prefix); err != nil {
		return err
	}
	ctx, err = begin("覆盖关闭后立即重开")
	if err != nil {
		return err
	}
	written, err := c.Client.WriteFile(ctx, "payload", next)
	start := time.Now()
	if err = operation("overwrite and close", written, err); err != nil {
		return err
	}
	op, err = h.CloseHeld(ctx)
	opened = false
	if err = operation("release old", op, err); err != nil {
		return err
	}
	got, err := readPublication(ctx, c, "held/first", start, old, next)
	if err != nil {
		return err
	}
	if err = errors.Join(c.Checks.Length("written", int64(len(next)), written.Bytes), c.Checks.Content("first", next, got)); err != nil {
		return err
	}
	return checkFirstWindow(c)
}

func fsyncOpenSample(_ context.Context, c *CaseContext, begin workflowBegin) (result error) {
	ctx, err := begin("同步旧版并预读")
	if err != nil {
		return err
	}
	old, next := bytes.Repeat([]byte{'A'}, 4<<20), bytes.Repeat([]byte{'B'}, 4<<20)
	if err = publishBaseline(ctx, c.Client, old); err != nil {
		return err
	}
	baseline := time.Now()
	if err = finalConsistencyBarrierAt(ctx, c, "sync-baseline", baseline); err != nil {
		return err
	}
	got, err := readPublication(ctx, c, "sync/baseline", baseline, old, next)
	if err != nil {
		return err
	}
	if err = c.Checks.Content("baseline", old, got); err != nil {
		return err
	}
	ctx, err = begin("同步新版并立即采样")
	if err != nil {
		return err
	}
	h, ok := c.Client.(heldSyncer)
	if !ok {
		return errors.New("missing held writer")
	}
	op, err := h.OpenHeld(ctx, "payload", true)
	if err = operation("open without truncating", op, err); err != nil {
		return err
	}
	opened := true
	defer func() {
		if opened {
			r, e := h.CloseHeld(context.WithoutCancel(ctx))
			result = errors.Join(result, operation("release writer", r, e))
		}
	}()
	var written int64
	for off := 0; off < len(next); off += prefixSize {
		op, err = h.WriteHeldAt(ctx, int64(off), next[off:off+prefixSize])
		if err = exactTransfer("overwrite", op, err, prefixSize); err != nil {
			return err
		}
		written += op.Bytes
	}
	op, err = h.SyncHeld(ctx)
	start := time.Now()
	if err = operation("fsync while open", op, err); err != nil {
		return err
	}
	got, err = readPublication(ctx, c, "sync/first", start, old, next)
	if err != nil {
		return err
	}
	if err = c.Checks.Length("synced", int64(len(next)), written); err != nil {
		return err
	}
	if err = c.Checks.Bool("first", true, bytes.Equal(got, old) || bytes.Equal(got, next)); err != nil {
		return err
	}
	gap := checkFirstWindow(c)
	ctx, err = begin("保持写端打开并到期复查")
	if err != nil {
		return err
	}
	if err = finalConsistencyBarrierAt(ctx, c, "sync", start); err != nil {
		return err
	}
	got, err = readPublication(ctx, c, "sync/final", start, old, next)
	if err != nil {
		return err
	}
	if err = c.Checks.Content("final", next, got); err != nil {
		return err
	}
	op, err = h.CloseHeld(ctx)
	opened = false
	if err = operation("close after final read", op, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("closed", 0, op.Errno); err != nil {
		return err
	}
	return gap
}
