package posix

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"syscall"
	"time"
)

const (
	RandomHot    = "io.random_reopen_hot"
	RandomCold   = "io.random_reopen_cold"
	RandomQuiet  = "io.random_reopen_quiet"
	MixedFiles   = "io.mixed_files_direct"
	MixedRanges  = "io.mixed_partitions"
	RotateDirect = "io.rotate_direct"
	mib          = 1 << 20
)

func IsRandomReopen(id string) bool {
	return id == RandomHot || id == RandomCold || id == RandomQuiet
}
func IsTripleIO(id string) bool {
	return id == MixedFiles || id == MixedRanges || id == RotateDirect || id == RequestSizesTriple || id == LargeRequestsTriple || id == ParallelFilesTriple
}

// Paths and write permissions come only from the registered case, phase and
// authenticated actor. Peers cannot submit an arbitrary pathname or range.
type ClientIORequest struct {
	Stage       string
	Round       int
	Seed, Inode uint64
}

type ClientIOEvidence struct {
	Mapping          *MappingEvidence   `json:",omitempty"`
	Range            *RangeOperation    `json:",omitempty"`
	Aligned4096      bool               `json:",omitempty"`
	FileSize         int64              `json:",omitempty"`
	FailedCall       string             `json:",omitempty"`
	Workers          []ClientIOEvidence `json:",omitempty"`
	Started          time.Duration      `json:",omitempty"`
	Completed        time.Duration      `json:",omitempty"`
	Transfers        []RequestTransfer  `json:",omitempty"`
	MD5              string             `json:",omitempty"`
	Inode            uint64
	Flags            int
	Writes, Reads    []int
	Versions         string
	Bytes            int64
	EOF, Synced      bool
	Digest, Mismatch string
}

type clientIOPlan struct {
	patternIndex                                           int
	requestSeed                                            uint64
	name                                                   string
	block, blocks                                          int
	write, create, sync, direct, shuffle, partition, adopt bool
}

func clientActor(role string) int {
	switch role {
	case "client1":
		return 0
	case "client2":
		return 1
	case "client3":
		return 2
	default:
		return -1
	}
}

func ClientIOName(id, role string, q ClientIORequest) (string, error) {
	p, err := clientPlan(id, clientActor(role), q)
	return p.name, err
}

func clientPlan(id string, actor int, q ClientIORequest) (clientIOPlan, error) {
	p := clientIOPlan{block: mib, blocks: 64}
	n := q.Round
	if actor < 0 || actor > 2 || n < 0 {
		return p, fmt.Errorf("invalid I/O role or round")
	}
	switch {
	case IsMappedIO(id):
		return mappedPlan(id, actor, q)
	case IsRangeIO(id):
		return rangePlan(id, actor, q)
	case IsFilePattern(id):
		return filePatternPlan(id, actor, q)
	case RequestSizes(id) != nil:
		return sizePlan(id, actor, q)
	case IsRandomReopen(id) && n < 4:
		p.name, p.block, p.blocks = fmt.Sprintf("reopen-%d", n), basicBlock, basicBlocks
		switch {
		case actor == 0 && q.Stage == "baseline":
			p.write, p.create, p.sync = true, true, true
		case actor == 0 && q.Stage == "publish":
			p.write, p.shuffle, p.sync = true, n%2 == 1, n >= 2
		case actor == 1 && (q.Stage == "final" || q.Stage == "warm" && id != RandomCold || q.Stage == "first" && id != RandomQuiet):
			p.shuffle = true
		default:
			return p, errors.New("invalid reopen phase")
		}
	case id == MixedFiles && n < 3:
		p.name, p.blocks, p.direct = fmt.Sprintf("mixed-%d", n), 8, true
		switch {
		case actor == n && (n < 2 && q.Stage == "prepare" || n == 2 && q.Stage == "concurrent"):
			p.write, p.create, p.sync = true, true, true
		case actor == n && n < 2 && q.Stage == "concurrent":
			// Concurrent readers use their own existing files.
		case q.Stage == "verify" && (actor == 0 || actor == 2 && n == 2):
			p.adopt = actor == 0 && n != 0
		default:
			return p, errors.New("invalid mixed files phase")
		}
	case id == MixedRanges && n == 0:
		p.name = "partitions"
		switch {
		case actor == 0 && q.Stage == "prepare":
			p.write, p.create, p.sync = true, true, true
		case q.Stage == "concurrent":
			p.partition, p.write, p.sync = true, true, true
		case q.Stage == "verify":
			return p, nil
		default:
			return p, errors.New("invalid partition phase")
		}
	case id == RotateDirect && n < 6:
		p.name, p.direct = fmt.Sprintf("rotate-%d", min(n, 3)), true
		switch {
		case actor == n%3 && q.Stage == "publish":
			p.write, p.create, p.sync = true, n <= 3, true
		case actor != n%3 && q.Stage == "verify":
			p.adopt = actor == 0 && n < 3
		default:
			return p, fmt.Errorf("invalid rotating role")
		}
	default:
		return p, fmt.Errorf("invalid client I/O request %q actor=%d stage=%s round=%d", id, actor, q.Stage, n)
	}
	return p, nil
}

// Newly created peer files remain in the isolated instance until the owner
// verifies the exact inode, full contents and EOF and accepts cleanup below.
func (r *Root) openClientIO(p clientIOPlan, q ClientIORequest) (*os.File, error) {
	flags := syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if p.direct {
		flags |= syscall.O_DIRECT
	}
	if p.write {
		flags |= os.O_RDWR
	}
	if p.create {
		flags |= os.O_CREATE | os.O_EXCL
	}
	mode := r.fileMode
	if mode == 0 {
		mode = 0600
	}
	if p.create != (q.Inode == 0) {
		return nil, errors.New("missing or unexpected client I/O inode")
	}
	f, err := r.root.OpenFile(p.name, flags, mode)
	if err != nil {
		return nil, err
	}
	// Never stat a reader's leaf before the first positioned read.
	if p.write {
		info, e := f.Stat()
		if e != nil || !info.Mode().IsRegular() || !p.create && !matchesPublication(info, q.Inode, false) {
			f.Close()
			return nil, fmt.Errorf("unexpected write target %s: %v", p.name, e)
		}
		if p.create && r.ownInstance {
			r.owned[p.name] = info
		}
	}
	return f, nil
}

func clientBlockSeed(id string, q ClientIORequest, block int) uint64 {
	generation := 1 + 2*q.Round
	switch {
	case IsRandomReopen(id):
		if q.Stage != "warm" && q.Stage != "baseline" {
			generation++
		}
	case id == MixedRanges:
		if q.Stage != "prepare" && block < 48 {
			generation = 2 + block%3
		}
	}
	return q.Seed ^ uint64(generation)*0x9e3779b97f4a7c15
}

func (r *Root) RunClientIO(id, role string, q ClientIORequest) (v ClientIOEvidence, err error) {
	actor := clientActor(role)
	if actor < 0 || r.unsafeMutation || r.ownInstance != (actor == 0) || r.readOnly != (actor != 0) {
		return v, errors.New("invalid client I/O root")
	}
	p, err := clientPlan(id, actor, q)
	if err != nil {
		return v, err
	}
	if IsMappedIO(id) {
		return r.mappedIO(id, actor, q, p)
	}
	if id == ParallelFilesSingle {
		return r.parallelFiles(id, q, p)
	}
	f, err := r.openClientIO(p, q)
	if err != nil {
		if id == DirectBuffered && p.direct {
			v.FailedCall = "open"
		}
		return v, err
	}
	if IsRangeIO(id) {
		return runRangeIO(id, q, p, f)
	}
	return r.runOpenedClientIO(id, actor, q, p, f, time.Time{})
}
func (r *Root) runOpenedClientIO(id string, actor int, q ClientIORequest, p clientIOPlan, f *os.File, origin time.Time) (v ClientIOEvidence, err error) {
	defer func() { err = errors.Join(err, f.Close()) }()
	pattern := IsFilePattern(id)
	if pattern {
		q.Seed = PatternSeed(q.Seed, p.patternIndex)
	}
	fd := int(f.Fd())
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, f.Fd(), syscall.F_GETFL, 0)
	if errno != 0 {
		return v, errno
	}
	v.Flags = int(flags)
	if p.direct && v.Flags&syscall.O_DIRECT == 0 {
		return v, errors.New("O_DIRECT missing")
	}
	sizeMatrix := p.requestSeed != 0
	bufferSize := p.block
	if sizeMatrix {
		q.Seed ^= p.requestSeed
		bufferSize = max(bufferSize, 8192)
	}
	mapping, err := syscall.Mmap(-1, 0, bufferSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		return v, err
	}
	defer func() { err = errors.Join(err, syscall.Munmap(mapping)) }()
	buf := mapping[:p.block]
	var want []byte
	if !p.write || p.partition {
		want = make([]byte, min(p.block, 1<<20))
	}
	hash := sha256.New()
	// Supplement the byte model with the legacy workload's checksum.
	legacy := md5.New()
	// Reassemble the small random workload in logical order. A read-order
	// hash cannot be compared with a separately shuffled write stream.
	var image []byte
	if IsRandomReopen(id) || pattern {
		image = make([]byte, p.block*p.blocks)
	}
	remember := func(off int, data []byte) {
		if image != nil {
			copy(image[off:], data)
		} else if !p.partition {
			hash.Write(data)
			if sizeMatrix {
				legacy.Write(data)
			}
		}
	}
	write := func(block int) error {
		off := block * p.block
		fillDeterministic(buf, clientBlockSeed(id, q, block), int64(off))
		n, e := syscall.Pwrite(fd, buf, int64(off))
		if sizeMatrix {
			v.Transfers = append(v.Transfers, RequestTransfer{off, len(buf), n})
		}
		if e != nil {
			return fmt.Errorf("pwrite offset %d: %w", off, e)
		}
		if n != p.block {
			v.Mismatch = fmt.Sprintf("short write offset %d got %d want %d", off, n, p.block)
			return nil
		}
		remember(off, buf)
		if !sizeMatrix {
			v.Writes = append(v.Writes, off)
		}
		v.Bytes += int64(n)
		return nil
	}
	read := func(block int) error {
		off := block * p.block
		clear(buf)
		n, e := syscall.Pread(fd, buf, int64(off))
		if sizeMatrix {
			v.Transfers = append(v.Transfers, RequestTransfer{off, len(buf), n})
		}
		if e != nil {
			return fmt.Errorf("pread offset %d: %w", off, e)
		}
		if !sizeMatrix {
			v.Reads = append(v.Reads, off)
		}
		v.Bytes += int64(n)
		remember(off, buf[:n])
		if sizeMatrix {
			// Verify in bounded slices only after the single full-sized pread.
			if n != p.block {
				v.Mismatch = fmt.Sprintf("short read offset %d got %d want %d", off, n, p.block)
				return nil
			}
			for i := 0; i < n; i += len(want) {
				fillDeterministic(want, clientBlockSeed(id, q, block), int64(off+i))
				if !bytes.Equal(buf[i:i+len(want)], want) {
					for j, b := range want {
						if buf[i+j] != b {
							v.Mismatch = fmt.Sprintf("offset %d got %02x want %02x", off+i+j, buf[i+j], b)
							return nil
						}
					}
				}
			}
			return nil
		}
		fillDeterministic(want, clientBlockSeed(id, q, block), int64(off))
		version := "N"
		if q.Stage == "warm" {
			version = "O"
		}
		if !bytes.Equal(buf[:n], want) {
			if v.Mismatch == "" {
				i := 0
				for i < n && buf[i] == want[i] {
					i++
				}
				v.Mismatch = fmt.Sprintf("read offset %d length %d want %d first difference %d", off, n, p.block, off+i)
			}
			version = "X"
			if q.Stage == "first" {
				old := q
				old.Stage = "warm"
				fillDeterministic(want, clientBlockSeed(id, old, block), int64(off))
				if bytes.Equal(buf[:n], want) {
					version = "O"
				}
			}
		}
		if IsRandomReopen(id) {
			v.Versions += version
		}
		return nil
	}
	stream := int64(q.Seed) + int64(q.Round)*7
	if !p.write {
		stream++
	}
	if p.partition {
		stream += int64(actor)
	}
	order := rand.New(rand.NewSource(stream))
	switch {
	case p.partition:
		for _, i := range order.Perm(16) {
			if err = write(3*i + actor); err != nil || v.Mismatch != "" {
				return v, err
			}
			if err = read(48 + i); err != nil || v.Mismatch != "" {
				return v, err
			}
		}
	default:
		var blocks []int
		if p.shuffle {
			blocks = order.Perm(p.blocks)
		}
		if !origin.IsZero() {
			v.Started = time.Since(origin)
		}
		for i := range p.blocks {
			block := i
			if p.shuffle {
				block = blocks[i]
			}
			if p.write {
				err = write(block)
			} else {
				err = read(block)
			}
			if err != nil || v.Mismatch != "" && q.Stage != "first" {
				return v, err
			}
		}
	}
	if !origin.IsZero() {
		v.Completed = time.Since(origin)
	}
	if p.sync {
		if err = f.Sync(); err != nil {
			return v, err
		}
		v.Synced = true
	}
	if sizeMatrix {
		v.MD5 = fmt.Sprintf("%x", legacy.Sum(nil))
		if !p.write {
			if err = checkRequestTail(fd, p, clientBlockSeed(id, q, 0), mapping, &v); err != nil || v.Mismatch != "" {
				return v, err
			}
		}
	} else if !p.write {
		n, e := syscall.Pread(fd, buf, int64(p.block*p.blocks))
		if e != nil {
			return v, e
		}
		v.EOF = n == 0
	}
	if image != nil && v.Bytes == int64(len(image)) {
		v.Digest = fmt.Sprintf("%x", sha256.Sum256(image))
		if pattern {
			v.MD5 = fmt.Sprintf("%x", md5.Sum(image))
		}
	} else if image == nil && !p.partition {
		v.Digest = fmt.Sprintf("%x", hash.Sum(nil))
	}
	info, err := f.Stat()
	if err != nil {
		return v, err
	}
	v.Inode = info.Sys().(*syscall.Stat_t).Ino
	if v.Mismatch == "" && (!matchesPublication(info, v.Inode, false) || !p.create && v.Inode != q.Inode || info.Size() != int64(p.block*p.blocks)) {
		v.Mismatch = fmt.Sprintf("unexpected inode=%d size=%d for %s", v.Inode, info.Size(), p.name)
	}
	if p.adopt && v.Mismatch == "" && v.EOF {
		now, e := r.root.Lstat(p.name)
		if e != nil || !os.SameFile(info, now) || r.owned[p.name] != nil {
			return v, fmt.Errorf("cannot accept peer file %s: %v", p.name, e)
		}
		r.owned[p.name] = info
	}
	return v, nil
}
