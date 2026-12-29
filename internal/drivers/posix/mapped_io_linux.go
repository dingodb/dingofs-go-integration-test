package posix

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"

	"dingofs-test/internal/payload"
)

const (
	MappedSync     = "io.mmap_msync"
	MappedTruncate = "io.mmap_truncate"
)

func IsMappedIO(id string) bool { return id == MappedSync || id == MappedTruncate }

type MappingEvidence struct {
	Length, Protection, Flags int
	SyncBytes, SyncFlags      int
	TruncateTo                int64
	Released                  bool
}

// A single case-bound descriptor per helper. The controller releases both
// participants only after the mapping and the truncating FD are ready.
type mappedHandle struct {
	f           *os.File
	data        []byte
	proof       MappingEvidence
	inode, seed uint64
	actor       int
	applied     bool
}

func (h *mappedHandle) close() error {
	var err error
	if h.data != nil {
		err = syscall.Munmap(h.data)
		h.data = nil
	}
	return errors.Join(err, h.f.Close())
}

func mappedPlan(id string, actor int, q ClientIORequest) (clientIOPlan, error) {
	p := clientIOPlan{name: fmt.Sprintf("range-%d", q.Round), block: 32768, blocks: 1}
	if actor > 1 || q.Round < 0 || id == MappedSync && q.Round >= 4 || id == MappedTruncate && q.Round != 0 {
		return p, errors.New("invalid mmap actor or round")
	}
	writer := q.Round % 2
	if id == MappedSync {
		p.block = 4096 << q.Round
	}
	switch {
	case q.Stage == "baseline" && actor == 0:
		p.create, p.write, p.sync = true, true, true
	case q.Stage == "warm" && actor != writer:
	case id == MappedSync && q.Stage == "msync" && actor == writer:
		p.write = true
	case id == MappedTruncate && (q.Stage == "hold" || q.Stage == "race" || q.Stage == "release"):
		p.write = true
	case q.Stage == "read" || q.Stage == "map-read":
		if id == MappedTruncate {
			p.block = 16384
		} else if actor == writer {
			return p, errors.New("writer cannot verify its own msync")
		}
	default:
		return p, errors.New("invalid mmap phase")
	}
	return p, nil
}

func (h *mappedHandle) mapFile(size, prot int) error {
	h.proof = MappingEvidence{Length: size, Protection: prot, Flags: syscall.MAP_SHARED}
	b, e := syscall.Mmap(int(h.f.Fd()), 0, size, prot, h.proof.Flags)
	if e == nil {
		h.data = b
	}
	return e
}

func (h *mappedHandle) publish(name string, n int, v *ClientIOEvidence) error {
	// Never touch a potentially truncated page, even to hash its old contents.
	buf := h.data[:n]
	payload.Fill(buf, h.seed, name, 2, 0)
	h.proof.SyncBytes, h.proof.SyncFlags = n, syscall.MS_SYNC
	_, _, errno := syscall.Syscall(syscall.SYS_MSYNC, uintptr(unsafe.Pointer(&buf[0])), uintptr(n), uintptr(h.proof.SyncFlags))
	runtime.KeepAlive(buf)
	if errno != 0 {
		v.FailedCall = "msync"
		return errno
	}
	v.Bytes = int64(n)
	v.Digest = fmt.Sprintf("%x", sha256.Sum256(buf))
	return nil
}

func (r *Root) mappedIO(id string, actor int, q ClientIORequest, p clientIOPlan) (v ClientIOEvidence, err error) {
	if q.Stage == "race" || q.Stage == "release" {
		h := r.mapped
		if h == nil || h.inode != q.Inode || h.seed != q.Seed || h.actor != actor || h.applied != (q.Stage == "release") {
			return v, errors.New("missing or mismatched held mmap operation")
		}
		v.Inode, v.Mapping = h.inode, &h.proof
		if q.Stage == "release" {
			r.mapped = nil
			err = h.close()
			h.proof.Released = err == nil
			return v, err
		}
		h.applied = true
		if actor == 0 {
			err = h.publish(p.name, 4096, &v)
		} else {
			h.proof.TruncateTo = 16384
			if err = h.f.Truncate(h.proof.TruncateTo); err == nil {
				err = h.f.Sync()
				v.Synced = err == nil
			}
		}
		return v, err
	}
	if r.mapped != nil {
		return v, errors.New("another mapping is active")
	}
	f, err := r.openClientIO(p, q)
	if err != nil {
		return v, err
	}
	if q.Stage == "baseline" || q.Stage == "warm" || q.Stage == "read" {
		return runRangeIO(id, q, p, f)
	}
	h := &mappedHandle{f: f, inode: q.Inode, seed: q.Seed, actor: actor}
	defer func() {
		if r.mapped != h {
			e := h.close()
			h.proof.Released = e == nil
			err = errors.Join(err, e)
		}
	}()
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, f.Fd(), syscall.F_GETFL, 0)
	if errno != 0 {
		return v, errno
	}
	v.Flags = int(flags)
	info, e := f.Stat()
	if e != nil {
		return v, e
	}
	v.Inode = info.Sys().(*syscall.Stat_t).Ino
	v.FileSize = info.Size()
	if !matchesPublication(info, q.Inode, false) || info.Size() != int64(p.block) || v.Flags&syscall.O_DIRECT != 0 {
		v.Mismatch = fmt.Sprintf("unexpected mmap target inode=%d size=%d flags=%d", v.Inode, v.FileSize, v.Flags)
		return v, nil
	}
	v.Mapping = &h.proof
	if q.Stage != "hold" || actor == 0 {
		prot := syscall.PROT_READ
		if p.write {
			prot |= syscall.PROT_WRITE
		}
		if err = h.mapFile(p.block, prot); err != nil {
			v.FailedCall = "mmap"
			return v, err
		}
	}
	switch q.Stage {
	case "hold":
		r.mapped = h
	case "msync":
		err = h.publish(p.name, p.block, &v)
	case "map-read":
		v.Digest = fmt.Sprintf("%x", sha256.Sum256(h.data))
		v.Bytes = int64(len(h.data))
	}
	return v, err
}
