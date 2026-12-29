package posix

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"syscall"
)

const (
	SequentialWriteRandomRead = "io.sequential_write_random_read"
	RandomWriteRandomRead     = "io.random_write_random_read"
	SequentialMixed           = "io.sequential_mixed"
	RandomMixed               = "io.random_mixed"
	BasicIOFile               = "payload"
	basicBlock                = 4096
	basicBlocks               = 256
)

// The helpers return only checked offsets and the model digest, never payloads.
// The first 256 writes establish the initial image. Mixed cases then interleave
// writes and reads on one descriptor.
type BasicIOEvidence struct {
	Writes, Reads  []int
	Positions      int
	ExpectedSHA256 string
	Mismatch       string `json:",omitempty"`
	WriteMismatch  bool   `json:",omitempty"`
}

// A wrong value is a completed observation. Keep it distinct from a helper
// or transport error so the runner can fail the corresponding assertion.
type basicMismatch struct {
	error
	write bool
}

func verifyBasicRead(model, got []byte, off, size int) error {
	want := model[min(off, len(model)):min(off+size, len(model))]
	if len(got) != len(want) {
		return fmt.Errorf("offset %d: got %d bytes, want %d", off, len(got), len(want))
	}
	for i, b := range got {
		if b != want[i] {
			return fmt.Errorf("offset %d: got %02x, want %02x", off+i, b, want[i])
		}
	}
	return nil
}

type basicIO struct {
	BasicIOEvidence
	model []byte
	buf   [basicBlock]byte
	seed  uint64
}

// Use a single syscall per request. A retrying ReadAt or WriteAt can hide a
// short result. Advance the model only after a complete successful write.
func (b *basicIO) write(f *os.File, off int, positioned bool) error {
	generation := b.seed
	if len(b.Writes) >= basicBlocks {
		generation += uint64(len(b.Writes) - basicBlocks + 1)
	}
	fillDeterministic(b.buf[:], generation, int64(off))
	var n int
	var err error
	if positioned {
		n, err = syscall.Pwrite(int(f.Fd()), b.buf[:], int64(off))
	} else {
		n, err = syscall.Write(int(f.Fd()), b.buf[:])
	}
	if err != nil {
		return fmt.Errorf("write offset %d: %w", off, err)
	}
	if n != basicBlock {
		return basicMismatch{fmt.Errorf("write offset %d: got %d, want %d: %w", off, n, basicBlock, io.ErrShortWrite), true}
	}
	copy(b.model[off:], b.buf[:])
	b.Writes = append(b.Writes, off)
	return nil
}

func (b *basicIO) read(f *os.File, off int) error {
	// A preceding write may have left the exact expected bytes in buf.
	clear(b.buf[:])
	n, err := syscall.Pread(int(f.Fd()), b.buf[:], int64(off))
	if err != nil {
		return fmt.Errorf("pread offset %d: %w", off, err)
	}
	if err := verifyBasicRead(b.model, b.buf[:n], off, basicBlock); err != nil {
		return basicMismatch{err, false}
	}
	b.Reads = append(b.Reads, off)
	return nil
}

func (b *basicIO) prepare(f *os.File, random bool, writes *rand.Rand) (err error) {
	defer func() { err = errors.Join(err, f.Close()) }()
	var order []int
	if random {
		order = writes.Perm(basicBlocks)
	}
	for i := range basicBlocks {
		index := i
		if random {
			index = order[i]
		}
		if err := b.write(f, index*basicBlock, random); err != nil {
			return err
		}
	}
	return f.Sync()
}

func (b *basicIO) exercise(f *os.File, id string, writes, reads *rand.Rand) (err error) {
	defer func() { err = errors.Join(err, f.Close()) }()
	switch id {
	case SequentialWriteRandomRead, RandomWriteRandomRead:
		rounds := 1
		if id == SequentialWriteRandomRead {
			rounds = 2
		}
		for range rounds {
			for _, i := range reads.Perm(basicBlocks) {
				if err := b.read(f, i*basicBlock); err != nil {
					return err
				}
			}
		}
		if id == SequentialWriteRandomRead {
			for _, off := range []int{0, len(b.model) - basicBlock} {
				if err := b.read(f, off); err != nil {
					return err
				}
			}
		}
	case SequentialMixed:
		for off := 0; off < len(b.model); off += basicBlock {
			if err := b.write(f, off, false); err != nil {
				return err
			}
			for p := off; p < min(off+2*basicBlock, len(b.model)); p += basicBlock {
				if err := b.read(f, p); err != nil {
					return err
				}
			}
			pos, err := f.Seek(0, io.SeekCurrent)
			if err != nil {
				return err
			}
			if pos != int64(off+basicBlock) {
				return basicMismatch{fmt.Errorf("position after pread: got %d, want %d", pos, off+basicBlock), false}
			}
			b.Positions++
		}
		return f.Sync()
	case RandomMixed:
		for i := range 128 {
			off := writes.Intn(basicBlocks-1) * basicBlock
			if i%8 == 0 {
				off = 0
			}
			if err := b.write(f, off, true); err != nil {
				return err
			}
			switch i % 4 {
			case 2:
				off = len(b.model) - basicBlock
			case 3:
				off = reads.Intn(len(b.model)-basicBlock) + 1
				if off%basicBlock == 0 {
					off--
				}
			}
			if err := b.read(f, off); err != nil {
				return err
			}
		}
		return f.Sync()
	}
	return nil
}

func (b *basicIO) run(r *Root, id string) (err error) {
	writes := rand.New(rand.NewSource(int64(b.seed + 1)))
	reads := rand.New(rand.NewSource(int64(b.seed)))
	f, err := r.OpenFile(BasicIOFile, true)
	if err != nil {
		return err
	}
	if err := b.prepare(f, id == RandomWriteRandomRead, writes); err != nil {
		return err
	}
	f, err = r.openBoundaryFile(BasicIOFile, id == SequentialMixed || id == RandomMixed)
	if err != nil {
		return err
	}
	if err := b.exercise(f, id, writes, reads); err != nil {
		return err
	}
	if id != RandomWriteRandomRead && id != RandomMixed {
		return nil
	}
	f, err = r.openBoundaryFile(BasicIOFile, false)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	for _, off := range []int{len(b.model) - 17, len(b.model), len(b.model) + 1} {
		if err := b.read(f, off); err != nil {
			return err
		}
	}
	return nil
}

func (r *Root) ProbeBasicIO(id string, seed uint64) (BasicIOEvidence, error) {
	switch id {
	case SequentialWriteRandomRead, RandomWriteRandomRead, SequentialMixed, RandomMixed:
	default:
		return BasicIOEvidence{}, fmt.Errorf("unknown basic I/O case %q", id)
	}
	b := basicIO{model: make([]byte, basicBlock*basicBlocks), seed: seed}
	if err := b.run(r, id); err != nil {
		err = fmt.Errorf("%s seed=%d step=%d: %w", id, seed, len(b.Writes)+len(b.Reads)+1, err)
		var mismatch basicMismatch
		if errors.As(err, &mismatch) {
			b.Mismatch, b.WriteMismatch = err.Error(), mismatch.write
			return b.BasicIOEvidence, nil
		}
		return b.BasicIOEvidence, err
	}
	b.ExpectedSHA256 = fmt.Sprintf("%x", sha256.Sum256(b.model))
	return b.BasicIOEvidence, nil
}
