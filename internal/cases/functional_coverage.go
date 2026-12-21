package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"syscall"
	"time"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func init() {
	registerConsistencyCase("fs.open_offsets_eof", openOffsets, singleRegistration, []string{"filesystem", "held-fd"}, []workflowStep{
		{Operation: "建立双句柄测试文件", Checks: []string{"created"}},
		{Operation: "核验打开模式和偏移", Checks: []string{"readonly", "zero", "pread", "sequence", "eof", "independent", "truncated"}},
	})
	registerConsistencyCase("data.rename_held_write", renameHeldWrite, pairRegistration, []string{"multi-client", "held-fd", "rename"}, []workflowStep{
		{Operation: "打开并改名", Checks: []string{"original", "renamed"}},
		{Operation: "经原句柄定位写并同步", Checks: []string{"written", "synced", "identity", "held"}},
		{Operation: "从第二端核对新旧路径", Checks: []string{"absent", "published"}},
	})
	for _, mode := range []string{"sample", "quiet"} {
		checks := []string{"published"}
		if mode == "sample" {
			checks = append(checks, "sampled")
		}
		registerConsistencyCase("data.reopen_"+mode, reopenWindow(mode == "sample"), pairRegistration, []string{"multi-client", "data", "close-to-open"}, []workflowStep{
			{Operation: "预热并关闭旧版", Checks: []string{"baseline"}},
			{Operation: "覆盖关闭并按策略采样", Checks: checks},
			{Operation: "到期独立重开", Checks: []string{"final"}},
		})
	}
	registerConsistencyCase("meta.publish_peer_changes", publishJoint("peer"), peerAndCold, []string{"multi-client", "metadata", "joint-publication", "rename"}, []workflowStep{
		{Operation: "准备目录并跨端修改", Checks: []string{"peer-added", "peer-removed", "prepared"}},
		{Operation: "改名并记录首查", Checks: []string{"published"}},
		{Operation: "判定时限并复查目录树", Checks: []string{"early", "final", "repeat"}},
	})
}

type offsetClient interface {
	ProbeOffsets(context.Context) (posix.OffsetProbe, executor.OpResult, error)
}

func openOffsets(_ context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, e := begin("建立双句柄测试文件")
	if e != nil {
		return e
	}
	p, ok := c.Client.(offsetClient)
	if !ok {
		return errors.New("offset probe unavailable")
	}
	if e = mutationCheck(c, "created", writeTestFile(ctx, c.Client, "offsets", []byte("abcdefgh"))); e != nil {
		return e
	}
	ctx, e = begin("核验打开模式和偏移")
	if e != nil {
		return e
	}
	v, op, e := p.ProbeOffsets(ctx)
	if e = operation("offset probe", op, e); e != nil {
		return e
	}
	return errors.Join(
		c.Checks.Errno("readonly", int(syscall.EBADF), v.WriteErrno),
		c.Checks.Bool("zero", true, v.WriteCount == -1 && v.ZeroRead == 0 && v.ZeroWrite == 0 && v.Seek == 2 && v.AfterZero == 2),
		c.Checks.Bool("pread", true, string(v.Pread) == "ef" && v.AfterPread == 2),
		c.Checks.Content("sequence", []byte("cdefgh"), v.Sequential),
		c.Checks.Length("eof", 0, int64(v.EOF)),
		c.Checks.Bool("independent", true, v.ReadOnlyOffset == 0 && string(v.ReadOnly) == "abcdefgh"),
		c.Checks.Bool("truncated", true, v.SameInode && v.TruncatedSize == 0))
}

type heldSyncer interface {
	HeldFileClient
	SyncHeld(context.Context) (executor.OpResult, error)
}

func renameHeldWrite(_ context.Context, c *CaseContext, begin workflowBegin) (result error) {
	ctx, e := begin("打开并改名")
	if e != nil {
		return e
	}
	h, ok := c.Client.(heldSyncer)
	b, bok := c.Reader.(publicationClient)
	if !ok || !bok || c.WriterMetadata == nil {
		return errors.New("missing writable descriptor or reader")
	}
	data := []byte("prefix-0000-suffix")
	if e = writeTestFile(ctx, c.Client, "source", data); e != nil {
		return e
	}
	op, e := h.OpenHeld(ctx, "source", true)
	if e = operation("open original", op, e); e != nil {
		return e
	}
	defer func() {
		op, e := h.CloseHeld(context.WithoutCancel(ctx))
		result = errors.Join(result, operation("close original", op, e))
	}()
	original, op, e := h.StatHeld(ctx)
	if e = operation("stat original", op, e); e != nil {
		return e
	}
	if e = c.Checks.Bool("original", true, original.Inode != 0 && original.Size == int64(len(data))); e != nil {
		return e
	}
	op, e = c.WriterMetadata.Rename(ctx, "source", "moved")
	if e = mutationCheck(c, "renamed", operation("rename", op, e)); e != nil {
		return e
	}
	ctx, e = begin("经原句柄定位写并同步")
	if e != nil {
		return e
	}
	op, e = h.WriteHeldAt(ctx, 7, []byte("1234"))
	if e = mutationCheck(c, "written", exactTransfer("pwrite original", op, e, 4)); e != nil {
		return e
	}
	op, e = h.SyncHeld(ctx)
	synced := time.Now()
	if e = mutationCheck(c, "synced", operation("fsync original", op, e)); e != nil {
		return e
	}
	after, op, e := h.StatHeld(ctx)
	if e = operation("stat after sync", op, e); e != nil {
		return e
	}
	if e = c.Checks.Bool("identity", true, after.Inode == original.Inode && after.Size == original.Size); e != nil {
		return e
	}
	want := []byte("prefix-1234-suffix")
	got, e := readWholeHeld(ctx, h, len(want)+1)
	if e != nil {
		return e
	}
	if e = c.Checks.Content("held", want, got); e != nil {
		return e
	}
	ctx, e = begin("从第二端核对新旧路径")
	if e != nil {
		return e
	}
	if e = finalConsistencyBarrierAt(ctx, c, "held-write", synced); e != nil {
		return e
	}
	return errors.Join(mutationCheck(c, "absent", missingName(ctx, b, "source")),
		mutationCheck(c, "published", expectedLeaf{original.Inode, want}.verify(ctx, b, "moved")))
}

func reopenWindow(sample bool) func(context.Context, *CaseContext, workflowBegin) error {
	return func(_ context.Context, c *CaseContext, begin workflowBegin) error {
		ctx, e := begin("预热并关闭旧版")
		if e != nil {
			return e
		}
		if c.ReaderCTO == nil || c.Observations == nil {
			return errors.New("missing first-open evidence sink")
		}
		v1, v2 := bytes.Repeat([]byte{0x31}, 4096), bytes.Repeat([]byte{0x72}, 4096)
		if e = writeTestFile(ctx, c.Client, "payload", v1); e != nil {
			return e
		}
		if e = finalConsistencyBarrier(ctx, c, "warm"); e != nil {
			return e
		}
		hash, n, op, e := c.ReaderCTO.DigestFirstOpen(ctx, "payload")
		if e = operation("warm v1", op, e); e != nil {
			return e
		}
		if e = c.Checks.Digest("baseline", fmt.Sprintf("%x", sha256.Sum256(v1)), hash, int64(len(v1)), n); e != nil {
			return e
		}
		ctx, e = begin("覆盖关闭并按策略采样")
		if e != nil {
			return e
		}
		op, e = c.Client.WriteFile(ctx, "payload", v2)
		start := time.Now()
		if e = exactTransfer("publish v2", op, e, len(v2)); e != nil {
			return e
		}
		read := func(ctx context.Context, phase string) (string, int64, executor.OpResult, error) {
			before := time.Since(start)
			hash, n, op, e := c.ReaderCTO.DigestFirstOpen(executor.WithOperationTrace(ctx, phase, 1, start), "payload")
			*c.Observations = append(*c.Observations, report.VisibilityObservation{
				Phase: phase, Attempt: 1, PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: before,
				Elapsed: time.Since(start), Errno: op.Errno, Length: int(n), Digest: hash})
			return hash, n, op, e
		}
		if sample {
			// No target stat, polling, metadata repair or step switch before first open.
			_, _, _, e = read(ctx, "reopen/first")
			if e != nil {
				return e
			}
		}
		if e = c.Checks.Length("published", int64(len(v2)), op.Bytes); e != nil {
			return e
		}
		if sample {
			first := (*c.Observations)[len(*c.Observations)-1]
			window, err := visibilityWindow(c.ConsistencyWindow)
			if err != nil {
				return err
			}
			if first.RoundStartedElapsed >= window {
				return &InconclusiveError{Reason: "first reopen missed the consistency window"}
			}
			if e = c.Checks.Bool("sampled", true, first.Phase == "reopen/first" && (first.Errno != 0 || len(first.Digest) == 64)); e != nil {
				return e
			}
		}
		ctx, e = begin("到期独立重开")
		if e != nil {
			return e
		}
		if e = finalConsistencyBarrierAt(ctx, c, "reopen", start); e != nil {
			return e
		}
		hash, n, op, e = read(ctx, "reopen/final")
		if e = operation("reopen final", op, e); e != nil {
			return e
		}
		return c.Checks.Digest("final", fmt.Sprintf("%x", sha256.Sum256(v2)), hash, int64(len(v2)), n)
	}
}

type peerChangeClient interface {
	ChangePublication(context.Context, posix.PublicationChange, []byte) (uint64, executor.OpResult, error)
}
type publicationOwner interface {
	AcceptPublication(context.Context, posix.PublicationChange) (executor.OpResult, error)
}

func peerChanges(ctx context.Context, c *CaseContext, a, b publicationClient, x *jointTree, data []byte) error {
	peer, ok := b.(peerChangeClient)
	owner, owns := a.(publicationOwner)
	if !ok || !owns {
		return errors.New("missing publication transfer capability")
	}
	change := posix.PublicationChange{Tree: x.root, Parent: x.sub, Removed: x.files[2].ino}
	ino, op, e := peer.ChangePublication(ctx, change, data)
	if e = operation("peer change staged", op, e); e != nil {
		return e
	}
	change.Added = ino
	const name = "item-0003.bin"
	added := expectedLeaf{ino, data}
	if e = mutationCheck(c, "peer-added", added.verify(ctx, b, "staged/files/"+name)); e != nil {
		return e
	}
	if e = mutationCheck(c, "peer-removed", missingName(ctx, b, "staged/files/"+x.names[2])); e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "peer-changes"); e != nil {
		return e
	}
	op, e = owner.AcceptPublication(ctx, change)
	if e = operation("accept peer changes", op, e); e != nil {
		return e
	}
	x.names[2], x.files[2] = name, added
	return x.check(ctx, a, "staged")
}
