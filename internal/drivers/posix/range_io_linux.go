package posix

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"dingofs-test/internal/payload"
)

const (
	DirectBuffered = "io.direct_buffered"
	Allocate       = "io.fallocate_extend"
	KeepSize       = "io.fallocate_keep_size"
	PunchHole      = "io.punch_hole"
	ZeroRange      = "io.zero_range"
	ZeroKeep       = "io.zero_range_keep_size"
)

// Keep all paths, flag combinations and offsets local to the helper. A peer
// can only change an existing single-link inode in this case's directory.
type RangeOperation struct {
	Mode           uint32
	Offset, Length int64
}

func rangeOperation(id string, round int) (RangeOperation, bool) {
	const keep, punch, zero = 0x01, 0x02, 0x10
	op := RangeOperation{Length: 16 << 10}
	switch id {
	case Allocate:
		op.Offset = 64 << 10
	case KeepSize:
		op.Mode, op.Offset = keep, 64<<10
	case PunchHole:
		op.Mode, op.Offset = punch|keep, 32<<10
	case ZeroRange:
		op.Mode, op.Offset = zero, 16<<10
		if round == 2 {
			op.Offset = 56 << 10
		}
	case ZeroKeep:
		op.Mode, op.Offset = zero|keep, 56<<10
	default:
		return op, false
	}
	return op, true
}

func IsRangeIO(id string) bool {
	_, ok := rangeOperation(id, 0)
	return id == DirectBuffered || IsMappedIO(id) || ok
}

func rangePlan(id string, actor int, q ClientIORequest) (clientIOPlan, error) {
	n := q.Round
	p := clientIOPlan{name: fmt.Sprintf("range-%d", n), block: 64 << 10, blocks: 1}
	if id == DirectBuffered && n < 4 {
		p.block = 4096 << n
		p.direct = actor == 0
		switch {
		case actor == 0 && q.Stage == "direct-write":
			p.write, p.create, p.sync = true, true, true
		case actor == 1 && q.Stage == "buffered-write":
			p.write, p.sync = true, true
		case actor == 1 && q.Stage == "buffered-read", actor == 0 && q.Stage == "direct-read":
		default:
			return p, errors.New("invalid direct/buffered phase")
		}
	} else if _, ok := rangeOperation(id, n); ok && (n < 2 || n == 2 && id == ZeroRange) {
		switch {
		case actor == 0 && q.Stage == "baseline":
			p.write, p.create, p.sync = true, true, true
		case actor == 1 && q.Stage == "warm":
		case actor == n%2 && q.Stage == "allocate":
			p.write, p.sync = true, true
		case actor == 1-n%2 && q.Stage == "verify":
			if id == Allocate {
				p.block = 80 << 10
			}
			if id == ZeroRange && n == 2 {
				p.block = 72 << 10
			}
		default:
			return p, errors.New("invalid fallocate phase")
		}
	} else {
		return p, errors.New("invalid range I/O round")
	}
	return p, nil
}

func runRangeIO(id string, q ClientIORequest, p clientIOPlan, f *os.File) (v ClientIOEvidence, err error) {
	defer func() { err = errors.Join(err, f.Close()) }()
	fd := int(f.Fd())
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, f.Fd(), syscall.F_GETFL, 0)
	if errno != 0 {
		return v, errno
	}
	v.Flags = int(flags)
	if (v.Flags&syscall.O_DIRECT != 0) != p.direct {
		v.Mismatch = "unexpected O_DIRECT flag"
		return v, nil
	}
	if q.Stage == "allocate" {
		op, _ := rangeOperation(id, q.Round)
		v.Range = &op
		if err = syscall.Fallocate(fd, op.Mode, op.Offset, op.Length); err != nil {
			v.FailedCall = "fallocate"
			return v, err
		}
	} else {
		buf, e := syscall.Mmap(-1, 0, p.block, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
		if e != nil {
			return v, e
		}
		defer func() { err = errors.Join(err, syscall.Munmap(buf)) }()
		v.Aligned4096 = uintptr(unsafe.Pointer(&buf[0]))%4096 == 0 && len(buf)%4096 == 0
		if p.direct && !v.Aligned4096 {
			return v, errors.New("unaligned O_DIRECT buffer")
		}
		var n int
		if p.write {
			generation := uint64(1)
			if q.Stage == "buffered-write" {
				generation = 2
			}
			payload.Fill(buf, q.Seed, p.name, generation, 0)
			n, err = syscall.Pwrite(fd, buf, 0)
			if err != nil {
				v.FailedCall = "pwrite"
			}
		} else {
			n, err = syscall.Pread(fd, buf, 0)
			if err != nil {
				v.FailedCall = "pread"
			}
		}
		v.Transfers = []RequestTransfer{{0, len(buf), n}}
		if err != nil {
			return v, err
		}
		v.Bytes = int64(n)
		if n != len(buf) {
			v.Mismatch = fmt.Sprintf("short transfer %d/%d", n, len(buf))
			return v, nil
		}
		v.Digest = fmt.Sprintf("%x", sha256.Sum256(buf))
		if !p.write {
			n, err = syscall.Pread(fd, buf[:4096], int64(p.block))
			v.Transfers = append(v.Transfers, RequestTransfer{p.block, 4096, n})
			if err != nil {
				v.FailedCall = "pread"
				return v, err
			}
			v.EOF = n == 0
		}
	}
	if p.sync {
		if err = f.Sync(); err != nil {
			return v, err
		}
		v.Synced = true
	}
	info, e := f.Stat()
	if e != nil {
		return v, e
	}
	v.Inode = info.Sys().(*syscall.Stat_t).Ino
	v.FileSize = info.Size()
	if !matchesPublication(info, v.Inode, false) {
		v.Mismatch = "invalid range file"
	}
	return v, nil
}
