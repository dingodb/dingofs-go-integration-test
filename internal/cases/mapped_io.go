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

func init() {
	var sizes []workflowStep
	for _, k := range []int{4, 8, 16, 32} {
		sizes = append(sizes, workflowStep{Operation: fmt.Sprintf("%d KiB 共享映射同步", k), Checks: []string{fmt.Sprintf("sync/%d", k), fmt.Sprintf("read/%d", k), fmt.Sprintf("map/%d", k)}})
	}
	tags := []string{"multi-client", "data", "mmap", "close-to-open"}
	registerConsistencyCase(posix.MappedSync, func(_ context.Context, c *CaseContext, begin workflowBegin) error {
		for n, step := range sizes {
			ctx, err := begin(step.Operation)
			if err != nil {
				return err
			}
			r := mappedRound{c: c, id: posix.MappedSync, n: n}
			peer := 1 - n%2
			if err = r.call(ctx, 0, "baseline", ""); err != nil {
				return err
			}
			if err = r.call(ctx, peer, "warm", ""); err != nil {
				return err
			}
			if err = r.call(ctx, n%2, "msync", step.Checks[0]); err != nil {
				return err
			}
			if err = r.call(ctx, peer, "read", step.Checks[1]); err != nil {
				return err
			}
			if err = r.call(ctx, peer, "map-read", step.Checks[2]); err != nil {
				return err
			}
		}
		return nil
	}, peerWriter, tags, sizes)
	registerConsistencyCase(posix.MappedTruncate, mappedTruncate, peerWriter, tags, []workflowStep{
		{Operation: "两端持有同一文件", Checks: []string{"baseline", "map-ready", "truncate-ready"}},
		{Operation: "并发修改保留区和截短", Checks: []string{"changes", "unmap", "close"}},
		{Operation: "双端重新读取截短文件", Checks: []string{"a/read", "a/map", "b/read", "b/map"}},
	})
}

type mappedRound struct {
	c     *CaseContext
	id    string
	n     int
	inode uint64
}

func (r *mappedRound) call(ctx context.Context, role int, stage, key string) error {
	v := runClientTask(ctx, r.c, r.id, stage, clientTask{role, r.n, r.inode}, time.Now())
	if v.err != nil {
		return v.err
	}
	r.inode = v.Inode
	if key == "" {
		return nil
	}
	return r.c.Checks.Bool(key, true, true)
}

func mappedTruncate(_ context.Context, c *CaseContext, begin workflowBegin) error {
	r := mappedRound{c: c, id: posix.MappedTruncate}
	ctx, err := begin("两端持有同一文件")
	if err != nil {
		return err
	}
	if err = r.call(ctx, 0, "baseline", ""); err != nil {
		return err
	}
	if err = r.call(ctx, 1, "warm", "baseline"); err != nil {
		return err
	}
	if err = r.call(ctx, 0, "hold", "map-ready"); err != nil {
		return err
	}
	if err = r.call(ctx, 1, "hold", "truncate-ready"); err != nil {
		return err
	}
	ctx, err = begin("并发修改保留区和截短")
	if err != nil {
		return err
	}
	// Both handles remain live across BOTH calls. The ready/release protocol
	// proves mapping lifetime even if one syscall completes before the other.
	_, _, err = concurrentIO(ctx, c, r.id, "race", []clientTask{{0, 0, r.inode}, {1, 0, r.inode}})
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("changes", true, true); err != nil {
		return err
	}
	if err = r.call(ctx, 0, "release", "unmap"); err != nil {
		return err
	}
	if err = r.call(ctx, 1, "release", "close"); err != nil {
		return err
	}
	ctx, err = begin("双端重新读取截短文件")
	if err != nil {
		return err
	}
	for role, key := range []string{"a", "b"} {
		if err = r.call(ctx, role, "read", key+"/read"); err != nil {
			return err
		}
		if err = r.call(ctx, role, "map-read", key+"/map"); err != nil {
			return err
		}
	}
	return nil
}

func validateMappedIO(id, stage string, t clientTask, v posix.ClientIOEvidence, seed uint64) string {
	if v.Mismatch != "" {
		return v.Mismatch
	}
	if v.Inode == 0 || t.inode != 0 && v.Inode != t.inode || v.FailedCall != "" || v.Flags&syscall.O_DIRECT != 0 {
		return "wrong mmap file identity, flags or operation"
	}
	size := 32768
	if id == posix.MappedSync {
		size = 4096 << t.round
	}
	name := fmt.Sprintf("range-%d", t.round)
	base, err := check.Payload(seed, name, 1, 0, size)
	if err != nil {
		return err.Error()
	}
	prefix := size
	if id == posix.MappedTruncate {
		prefix = 4096
	}
	next, err := check.Payload(seed, name, 2, 0, prefix)
	if err != nil {
		return err.Error()
	}
	var data []byte
	var proof *posix.MappingEvidence
	var transfers []posix.RequestTransfer
	var eof, sync bool
	length, access := int64(size), syscall.O_RDONLY
	switch stage {
	case "baseline", "warm", "read", "map-read":
		data = base
		if stage == "read" || stage == "map-read" {
			copy(data, next)
			if id == posix.MappedTruncate {
				data = data[:16384]
				length = 16384
			}
		}
		if stage == "map-read" {
			proof = &posix.MappingEvidence{Length: len(data), Flags: syscall.MAP_SHARED, Protection: syscall.PROT_READ, Released: true}
		} else {
			transfers = []posix.RequestTransfer{{Offset: 0, Requested: len(data), Returned: len(data)}}
			if stage == "baseline" {
				access = syscall.O_RDWR
				sync = true
			} else {
				eof = true
				transfers = append(transfers, posix.RequestTransfer{Offset: len(data), Requested: 4096, Returned: 0})
			}
		}
	case "msync", "hold", "race", "release":
		proof = &posix.MappingEvidence{Released: stage == "msync" || stage == "release"}
		if stage == "race" || stage == "release" {
			length = 0
		} else {
			access = syscall.O_RDWR
		}
		if stage == "msync" || t.role == 0 {
			proof.Length, proof.Flags, proof.Protection = size, syscall.MAP_SHARED, syscall.PROT_READ|syscall.PROT_WRITE
			if stage != "hold" {
				proof.SyncBytes, proof.SyncFlags = prefix, syscall.MS_SYNC
			}
			if stage == "msync" || stage == "race" {
				data = next
			}
		} else if stage != "hold" {
			proof.TruncateTo = 16384
			sync = stage == "race"
		}
	default:
		return "unknown mapping stage"
	}
	if (proof == nil) != (v.Mapping == nil) || proof != nil && *proof != *v.Mapping {
		return fmt.Sprintf("mapping evidence %+v want %+v", v.Mapping, proof)
	}
	if v.Flags&syscall.O_ACCMODE != access || v.FileSize != length || v.Synced != sync || v.EOF != eof || v.Bytes != int64(len(data)) || !slices.Equal(v.Transfers, transfers) {
		return "wrong access, sync, transfer, length or EOF"
	}
	digest := ""
	if data != nil {
		digest = fmt.Sprintf("%x", sha256.Sum256(data))
	}
	if v.Digest != digest {
		return fmt.Sprintf("SHA-256 %s want %s", v.Digest, digest)
	}
	return ""
}
