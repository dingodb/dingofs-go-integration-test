package cases

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"
	"syscall"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
)

// An unsupported syscall is distinct from a successful operation returning
// stale data. Keep the errno and the failed call in the case result.
type UnsupportedIOError struct {
	Call  string
	Errno int
}

func (e *UnsupportedIOError) Error() string {
	return fmt.Sprintf("%s unsupported: %s (errno=%d)", e.Call, syscall.Errno(e.Errno), e.Errno)
}

func init() {
	for _, id := range []string{posix.DirectBuffered, posix.Allocate, posix.KeepSize, posix.PunchHole, posix.ZeroRange, posix.ZeroKeep} {
		steps := []workflowStep{
			{Operation: "A 操作后 B 重开", Checks: []string{"forward/base", "forward/change", "forward/read"}},
			{Operation: "B 操作后 A 重开", Checks: []string{"reverse/base", "reverse/change", "reverse/read"}},
		}
		if id == posix.ZeroRange {
			steps = append(steps, workflowStep{Operation: "跨文件尾部置零并扩展", Checks: []string{"extend/base", "extend/change", "extend/read"}})
		}
		if id == posix.DirectBuffered {
			steps = nil
			for _, k := range []int{4, 8, 16, 32} {
				steps = append(steps, workflowStep{Operation: fmt.Sprintf("%d KiB 双向交接", k), Checks: []string{fmt.Sprintf("direct/%d", k), fmt.Sprintf("buffered/%d", k)}})
			}
		}
		registerConsistencyCase(id, func(_ context.Context, c *CaseContext, begin workflowBegin) error {
			for n, step := range steps {
				ctx, err := begin(step.Operation)
				if err != nil {
					return err
				}
				if err = rangeRound(ctx, c, id, n, step.Checks); err != nil {
					return err
				}
			}
			return nil
		}, peerWriter, []string{"multi-client", "data", "close-to-open"}, steps)
	}
}

func rangeRound(ctx context.Context, c *CaseContext, id string, n int, keys []string) error {
	var inode uint64
	call := func(role int, stage string) error {
		r := runClientTask(ctx, c, id, stage, clientTask{role, n, inode}, time.Now())
		if r.err != nil {
			return r.err
		}
		inode = r.Inode
		return nil
	}
	pair := func(writer int, write, read, key string) error {
		if err := call(writer, write); err != nil {
			return err
		}
		if err := call(1-writer, read); err != nil {
			return err
		}
		return c.Checks.Bool(key, true, true)
	}
	if id == posix.DirectBuffered {
		if err := pair(0, "direct-write", "buffered-read", keys[0]); err != nil {
			return err
		}
		return pair(1, "buffered-write", "direct-read", keys[1])
	}
	if err := pair(0, "baseline", "warm", keys[0]); err != nil {
		return err
	}
	if err := call(n%2, "allocate"); err != nil {
		return err
	}
	if err := c.Checks.Bool(keys[1], true, true); err != nil {
		return err
	}
	if err := call(1-n%2, "verify"); err != nil {
		return err
	}
	return c.Checks.Bool(keys[2], true, true)
}

// Derive the expected image from the catalog and seed. Never use the
// helper's returned offset, flags, length or digest to update the model.
func validateRangeIO(id, stage string, t clientTask, v posix.ClientIOEvidence, seed uint64) string {
	if v.Mismatch != "" {
		return v.Mismatch
	}
	if v.FailedCall != "" || v.Inode == 0 || t.inode != 0 && t.inode != v.Inode {
		return "missing or changed inode or failed operation"
	}
	direct := id == posix.DirectBuffered && t.role == 0
	write := stage == "baseline" || stage == "allocate" || stage == "direct-write" || stage == "buffered-write"
	if (v.Flags&syscall.O_DIRECT != 0) != direct || direct && !v.Aligned4096 || v.Synced != write || (v.Flags&syscall.O_ACCMODE != syscall.O_RDONLY) != write {
		return "wrong I/O path, alignment, access or sync boundary"
	}
	size := 64 << 10
	generation := uint64(1)
	if id == posix.DirectBuffered {
		size = 4096 << t.round
		if stage == "buffered-write" || stage == "direct-read" {
			generation = 2
		}
	}
	model, err := check.Payload(seed, fmt.Sprintf("range-%d", t.round), generation, 0, size)
	if err != nil {
		return err.Error()
	}
	if stage == "allocate" || stage == "verify" {
		op := posix.RangeOperation{Length: 16384}
		switch id {
		case posix.Allocate:
			op.Offset = 65536
			model = append(model, make([]byte, 16384)...)
		case posix.KeepSize:
			op.Mode, op.Offset = 1, 65536
		case posix.PunchHole:
			op.Mode, op.Offset = 3, 32768
			clear(model[32768:49152])
		case posix.ZeroRange:
			op.Mode, op.Offset = 16, 16384
			if t.round == 2 {
				op.Offset = 57344
				model = append(model[:57344], make([]byte, 16384)...)
			} else {
				clear(model[16384:32768])
			}
		case posix.ZeroKeep:
			op.Mode, op.Offset = 17, 57344
			clear(model[57344:])
		}
		if stage == "allocate" {
			if v.Range == nil || *v.Range != op || v.FileSize != int64(len(model)) || v.Bytes != 0 || len(v.Transfers) != 0 {
				return fmt.Sprintf("wrong fallocate evidence or size, expected %+v size=%d", op, len(model))
			}
			return ""
		}
	}
	size = len(model)
	want := []posix.RequestTransfer{{Offset: 0, Requested: size, Returned: size}}
	if !write {
		want = append(want, posix.RequestTransfer{Offset: size, Requested: 4096, Returned: 0})
	}
	if v.Range != nil || v.FileSize != int64(size) || v.Bytes != int64(size) || v.EOF != !write || !slices.Equal(v.Transfers, want) {
		return fmt.Sprintf("wrong transfer, size or EOF, expected %d bytes", size)
	}
	if digest := fmt.Sprintf("%x", sha256.Sum256(model)); v.Digest != digest {
		return fmt.Sprintf("content SHA-256 %s want %s", v.Digest, digest)
	}
	return ""
}
