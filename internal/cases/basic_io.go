package cases

import (
	"context"
	"errors"
	"slices"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
)

var basicIOCases = []string{posix.SequentialWriteRandomRead, posix.RandomWriteRandomRead, posix.SequentialMixed, posix.RandomMixed}

func IsBasicIO(id string) bool { return slices.Contains(basicIOCases, id) }

func init() {
	for _, id := range basicIOCases {
		registerConsistencyCase(id, func(_ context.Context, c *CaseContext, begin workflowBegin) error {
			return runBasicIO(c, begin, id)
		}, singleRegistration, []string{"filesystem", "data"}, []workflowStep{
			{Operation: "逐次核验读写", Checks: []string{"writes", "reads"}},
			{Operation: "重开核对整文件", Checks: []string{"final"}},
		})
	}
}

type basicIOClient interface {
	ProbeBasicIO(context.Context, string, uint64) (posix.BasicIOEvidence, executor.OpResult, error)
	DigestFile(context.Context, string) (string, int64, executor.OpResult, error)
}

const (
	ioBlockSize = 4096
	ioBlocks    = 256
	ioSize      = ioBlockSize * ioBlocks
)

// Check coverage separately from the helper's byte comparisons. A correct
// final digest cannot prove that a read happened at the required offset.
func basicBlockOrder(offsets []int, random bool) bool {
	if len(offsets) != ioBlocks {
		return false
	}
	var seen [ioBlocks]bool
	ordered := true
	for i, off := range offsets {
		if off < 0 || off >= ioSize || off%ioBlockSize != 0 || seen[off/ioBlockSize] {
			return false
		}
		seen[off/ioBlockSize] = true
		ordered = ordered && off == i*ioBlockSize
	}
	return ordered != random
}

func basicCoverage(id string, v posix.BasicIOEvidence) (bool, bool) {
	w, r := v.Writes, v.Reads
	if len(w) < ioBlocks || !basicBlockOrder(w[:ioBlocks], id == posix.RandomWriteRandomRead) {
		return false, false
	}
	eof := len(r) >= 3 && slices.Equal(r[len(r)-3:], []int{ioSize - 17, ioSize, ioSize + 1})
	if eof && (id == posix.RandomWriteRandomRead || id == posix.RandomMixed) {
		r = r[:len(r)-3]
	}
	switch id {
	case posix.SequentialWriteRandomRead:
		return len(w) == ioBlocks, len(r) == 2*ioBlocks+2 && basicBlockOrder(r[:ioBlocks], true) &&
			basicBlockOrder(r[ioBlocks:2*ioBlocks], true) && !slices.Equal(r[:ioBlocks], r[ioBlocks:2*ioBlocks]) &&
			slices.Equal(r[2*ioBlocks:], []int{0, ioSize - ioBlockSize})
	case posix.RandomWriteRandomRead:
		return len(w) == ioBlocks, eof && basicBlockOrder(r, true) && !slices.Equal(w, r)
	case posix.SequentialMixed:
		written := basicBlockOrder(w[ioBlocks:], false)
		if v.Positions != ioBlocks || len(r) != 2*ioBlocks-1 {
			return written, false
		}
		for i, off := range r {
			if off != ((i+1)/2)*ioBlockSize {
				return written, false
			}
		}
		return written, true
	case posix.RandomMixed:
		w = w[ioBlocks:]
		if len(w) != 128 || len(r) != 128 {
			return false, false
		}
		written, read, varied := true, eof, false
		for i, off := range w {
			varied = varied || off != 0
			written = written && off >= 0 && off < ioSize-ioBlockSize && off%ioBlockSize == 0 && (i%8 != 0 || off == 0)
			switch i % 4 {
			case 0, 1:
				read = read && r[i] == off
			case 2:
				read = read && r[i] == ioSize-ioBlockSize
			case 3:
				read = read && r[i] > 0 && r[i] < ioSize-ioBlockSize && r[i]%ioBlockSize != 0
			}
		}
		return written && varied, read
	}
	return false, false
}

func runBasicIO(c *CaseContext, begin workflowBegin, id string) error {
	ctx, err := begin("逐次核验读写")
	if err != nil {
		return err
	}
	client, ok := c.Client.(basicIOClient)
	if !ok {
		return errors.New("basic I/O probe unavailable")
	}
	v, op, err := client.ProbeBasicIO(ctx, id, c.Seed)
	if err = operation("basic I/O probe", op, err); err != nil {
		return err
	}
	if v.Mismatch != "" {
		check := "reads"
		if v.WriteMismatch {
			check = "writes"
		}
		return errors.Join(errors.New(v.Mismatch), c.Checks.Bool(check, true, false))
	}
	writes, reads := basicCoverage(id, v)
	if err = errors.Join(c.Checks.Bool("writes", true, writes), c.Checks.Bool("reads", true, reads)); err != nil {
		return err
	}
	ctx, err = begin("重开核对整文件")
	if err != nil {
		return err
	}
	digest, n, op, err := client.DigestFile(ctx, posix.BasicIOFile)
	if err = operation("digest after close", op, err); err != nil {
		return err
	}
	return c.Checks.Digest("final", v.ExpectedSHA256, digest, ioSize, n)
}
