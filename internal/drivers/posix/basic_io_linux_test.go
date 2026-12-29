package posix

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

// Each Root operation reopens the file. Check every result against a model
// that is updated from successful writes, never from observed data.
func checkPositionedRead(read func(string, int64, int) ([]byte, error), model []byte, off, size int) error {
	got, err := read("payload", int64(off), size)
	if err != nil {
		return err
	}
	return verifyBasicRead(model, got, off, size)
}

func TestBasicIORandomReadsAndMixedWrites(t *testing.T) {
	const block, blocks, seed = 4096, 256, 20261229
	r, _ := newLinkXattrRoot(t)
	model := make([]byte, blocks*block)
	fillDeterministic(model, seed, 0)
	writeOwnedFile(t, r, "payload", model)
	read := func(step, off int) {
		t.Helper()
		if err := checkPositionedRead(r.ReadAt, model, off, block); err != nil {
			t.Fatalf("seed %d step %d: %v", seed, step, err)
		}
	}
	write := func(step, off int) {
		t.Helper()
		data := make([]byte, block)
		fillDeterministic(data, uint64(seed+step), int64(off))
		if err := r.PwriteSync("payload", int64(off), data); err != nil {
			t.Fatalf("seed %d step %d offset %d: %v", seed, step, off, err)
		}
		copy(model[off:], data)
	}

	reads := rand.New(rand.NewSource(seed))
	writes := rand.New(rand.NewSource(seed + 1))
	for round := 0; round < 2; round++ {
		for i, index := range reads.Perm(blocks) {
			read(round*blocks+i, index*block)
		}
	}
	for i, index := range writes.Perm(blocks) {
		write(2*blocks+i, index*block)
	}
	for i, index := range reads.Perm(blocks) {
		read(3*blocks+i, index*block)
	}
	// Keep the last block untouched in the mixed phase. Deliberately revisit
	// block zero and check both new data and unrelated, unmodified offsets.
	for i := 0; i < 128; i++ {
		step := 4*blocks + 2*i
		index := writes.Intn(blocks - 1)
		if i%8 == 0 {
			index = 0
		}
		write(step, index*block)
		switch i % 4 {
		case 0, 1:
			read(step+1, index*block)
		case 2:
			read(step+1, (blocks-1)*block)
		case 3:
			read(step+1, reads.Intn(len(model)-block+1))
		}
	}
	for i, off := range []int{len(model) - 17, len(model), len(model) + 1} {
		read(5*blocks+i, off)
	}
	got, size, err := r.DigestFile("payload")
	if err != nil || size != int64(len(model)) || got != fmt.Sprintf("%x", sha256.Sum256(model)) {
		t.Fatalf("seed %d final size=%d digest=%s err=%v", seed, size, got, err)
	}
}

func TestBasicIOSequentialMixedHeldFD(t *testing.T) {
	const block = 4096
	r, _ := newLinkXattrRoot(t)
	model := make([]byte, 16*block)
	fillDeterministic(model, 17, 0)
	writeOwnedFile(t, r, "payload", model)
	f, err := r.openBoundaryFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for off := 0; off < len(model); off += block {
		patch := model[off : off+block]
		fillDeterministic(patch, 23, int64(off))
		if n, err := f.Write(patch); err != nil || n != block {
			t.Fatalf("write at %d: n=%d err=%v", off, n, err)
		}
		// Include the next, untouched block in the positioned read.
		want := model[off:min(off+2*block, len(model))]
		got := make([]byte, len(want))
		if n, err := f.ReadAt(got, int64(off)); err != nil || n != len(want) || !bytes.Equal(got, want) {
			t.Fatalf("read at %d: n=%d err=%v content mismatch", off, n, err)
		}
		if pos, err := f.Seek(0, io.SeekCurrent); err != nil || pos != int64(off+block) {
			t.Fatalf("sequential offset after ReadAt: got %d want %d err=%v", pos, off+block, err)
		}
	}
}

func TestBasicIORejectsTransientReadFaults(t *testing.T) {
	r, _ := newLinkXattrRoot(t)
	model := bytes.Repeat([]byte{0x35}, 4096)
	writeOwnedFile(t, r, "payload", model)
	for _, fault := range []string{"wrong byte", "short read"} {
		t.Run(fault, func(t *testing.T) {
			faulty := func(name string, off int64, size int) ([]byte, error) {
				b, err := r.ReadAt(name, off, size)
				if err != nil || len(b) != size {
					t.Fatalf("baseline: got %d bytes, err=%v", len(b), err)
				}
				if fault == "short read" {
					return b[:size-1], nil
				}
				b[size-1] ^= 1
				return b, nil
			}
			if err := checkPositionedRead(faulty, model, 0, len(model)); err == nil {
				t.Fatal("transient error went undetected")
			}
			if err := checkPositionedRead(r.ReadAt, model, 0, len(model)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestBasicIOSeedReplay(t *testing.T) {
	run := func(seed uint64) BasicIOEvidence {
		t.Helper()
		r, _ := newLinkXattrRoot(t)
		v, err := r.ProbeBasicIO(RandomMixed, seed)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	const seed = 20261229
	a, b, c := run(seed), run(seed), run(seed+1)
	if !reflect.DeepEqual(a, b) || reflect.DeepEqual(a.Reads, c.Reads) || reflect.DeepEqual(a.Writes, c.Writes) || a.ExpectedSHA256 == c.ExpectedSHA256 {
		t.Fatal("seed did not control both the operation sequence and file contents")
	}
}

func TestBasicIOFirstErrorAndEOF(t *testing.T) {
	model := make([]byte, basicBlock)
	fillDeterministic(model, 12, 0)
	got := append([]byte(nil), model[len(model)-17:]...)
	got[5] ^= 1
	if err := verifyBasicRead(model, got, basicBlock-17, basicBlock); err == nil || !strings.Contains(err.Error(), "offset 4084:") {
		t.Fatalf("lost first mismatch: %v", err)
	}
	for _, off := range []int{basicBlock, basicBlock + 1} {
		if err := verifyBasicRead(model, []byte{0}, off, basicBlock); err == nil {
			t.Fatal("accepted a byte past EOF")
		}
	}
}

func TestBasicIOStopsAtFirstBadBlock(t *testing.T) {
	r, _ := newLinkXattrRoot(t)
	b := basicIO{model: make([]byte, basicBlock*basicBlocks), seed: 17}
	fillDeterministic(b.model, b.seed, 0)
	broken := bytes.Clone(b.model)
	broken[basicBlock+7] ^= 1
	writeOwnedFile(t, r, BasicIOFile, broken)
	f, err := r.openBoundaryFile(BasicIOFile, true)
	if err != nil {
		t.Fatal(err)
	}
	// One good block, then a damaged neighbour that the next write would repair.
	b.Writes = make([]int, basicBlocks)
	err = b.exercise(f, SequentialMixed, nil, nil)
	var mismatch basicMismatch
	if !errors.As(err, &mismatch) || mismatch.write || !strings.Contains(err.Error(), "offset 4103:") ||
		len(b.Writes) != basicBlocks+1 || len(b.Reads) != 1 {
		t.Fatalf("writes=%d reads=%d error=%v", len(b.Writes), len(b.Reads), err)
	}
}
