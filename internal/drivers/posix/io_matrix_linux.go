package posix

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
)

const ioMatrixBlock = 128 << 10

func deterministicByte(seed uint64, pos int64) byte {
	x := seed + uint64(pos/8)*0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	x ^= x >> 31
	return byte(x >> uint((pos&7)*8))
}
func fillDeterministic(dst []byte, seed uint64, offset int64) {
	for i := range dst {
		dst[i] = deterministicByte(seed, offset+int64(i))
	}
}
func writeAllAt(w io.WriterAt, b []byte, off int64) error {
	for len(b) > 0 {
		n, e := w.WriteAt(b, off)
		off += int64(n)
		b = b[n:]
		if e != nil {
			return e
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

// WriteIOPattern writes a bounded deterministic file and returns the digest of
// the exact expected final state. Write order may vary; overlap deliberately
// replaces intersecting ranges with a second deterministic generation.
func (r *Root) WriteIOPattern(name string, size int64, seed uint64, pattern string) (string, int64, error) {
	if size <= 0 || size > 64<<20 {
		return "", 0, fmt.Errorf("invalid io matrix size")
	}
	if pattern != "sequential" && pattern != "reverse" && pattern != "random" && pattern != "overlap" {
		return "", 0, fmt.Errorf("invalid io pattern")
	}
	expected := make([]byte, int(size))
	fillDeterministic(expected, seed, 0)
	f, err := r.OpenFile(name, true)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	blocks := int((size + ioMatrixBlock - 1) / ioMatrixBlock)
	order := make([]int, blocks)
	for i := range order {
		order[i] = i
	}
	if pattern == "reverse" {
		for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
			order[i], order[j] = order[j], order[i]
		}
	}
	if pattern == "random" {
		x := seed
		for i := len(order) - 1; i > 0; i-- {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			j := int(x % uint64(i+1))
			order[i], order[j] = order[j], order[i]
		}
	}
	for _, block := range order {
		off := int64(block * ioMatrixBlock)
		n := min(ioMatrixBlock, int(size-off))
		if err = writeAllAt(f, expected[off:off+int64(n)], off); err != nil {
			return "", 0, err
		}
	}
	if pattern == "overlap" {
		patch := make([]byte, 64<<10)
		for off := int64(32 << 10); off < size; off += 96 << 10 {
			n := min(len(patch), int(size-off))
			fillDeterministic(patch[:n], seed^0xa5a5a5a5a5a5a5a5, off)
			copy(expected[off:off+int64(n)], patch[:n])
			if err = writeAllAt(f, patch[:n], off); err != nil {
				return "", 0, err
			}
		}
	}
	if err = f.Sync(); err != nil {
		return "", 0, err
	}
	sum := sha256.Sum256(expected)
	return hex.EncodeToString(sum[:]), size, nil
}
