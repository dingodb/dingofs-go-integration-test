package cases

import (
	"context"
	"strings"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type faultyBasicIO struct {
	ownedFixture
	damage func(*posix.BasicIOEvidence)
}

func (f faultyBasicIO) ProbeBasicIO(ctx context.Context, id string, seed uint64) (posix.BasicIOEvidence, executor.OpResult, error) {
	v, op, err := f.ownedFixture.ProbeBasicIO(ctx, id, seed)
	if err == nil {
		f.damage(&v)
	}
	return v, op, err
}

func TestBasicIORejectsFalsePass(t *testing.T) {
	for _, tc := range []struct {
		id, fault string
		damage    func(*posix.BasicIOEvidence)
	}{
		{posix.SequentialWriteRandomRead, "duplicate block", func(v *posix.BasicIOEvidence) { v.Reads[0] = v.Reads[1] }},
		{posix.SequentialWriteRandomRead, "replayed permutation", func(v *posix.BasicIOEvidence) { copy(v.Reads[256:], v.Reads[:256]) }},
		{posix.RandomWriteRandomRead, "missing EOF", func(v *posix.BasicIOEvidence) { v.Reads = v.Reads[:len(v.Reads)-1] }},
		{posix.RandomWriteRandomRead, "same read and write order", func(v *posix.BasicIOEvidence) { copy(v.Reads, v.Writes) }},
		{posix.SequentialMixed, "missing position", func(v *posix.BasicIOEvidence) { v.Positions-- }},
		{posix.SequentialMixed, "skipped neighbour", func(v *posix.BasicIOEvidence) { v.Reads[1] = 0 }},
		{posix.RandomMixed, "overwritten guard", func(v *posix.BasicIOEvidence) { v.Writes[257] = ioSize - ioBlockSize }},
		{posix.RandomMixed, "missed guard read", func(v *posix.BasicIOEvidence) { v.Reads[2] = 0 }},
		{posix.RandomMixed, "transient read error", func(v *posix.BasicIOEvidence) { v.Mismatch = "seed=1 step=2 offset 17: got 01, want 00" }},
		{posix.RandomWriteRandomRead, "short write", func(v *posix.BasicIOEvidence) { v.Mismatch = "short write"; v.WriteMismatch = true }},
		{posix.RandomMixed, "wrong final image", func(v *posix.BasicIOEvidence) { v.ExpectedSHA256 = strings.Repeat("0", 64) }},
	} {
		t.Run(tc.id+"/"+tc.fault, func(t *testing.T) {
			test, _ := Lookup(tc.id)
			l, err := check.New(test.Spec)
			if err != nil {
				t.Fatal(err)
			}
			c := functionalContext(t, l, tc.id)
			c.Client = faultyBasicIO{c.Client.(ownedFixture), tc.damage}
			if err := test.Run(t.Context(), c); err == nil || l.Finish().Status != report.Fail {
				t.Fatalf("accepted %s: %v", tc.fault, err)
			}
		})
	}
}
