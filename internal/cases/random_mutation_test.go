package cases

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type randomReaderFixture struct {
	*boundaryIOFixture
	samples int
}

func (f *randomReaderFixture) ReadAt(ctx context.Context, name string, off int64, size int) ([]byte, executor.OpResult, error) {
	b, op, e := f.boundaryIOFixture.ReadAt(ctx, name, off, size)
	if len(b) > 0 {
		f.samples++
		if f.fault == "sample" && name == "chunk" {
			b[0] ^= 1
		}
	} else if f.fault == "extra EOF" && name == "block" {
		b = []byte{1}
		op.Bytes = 1
	}
	return b, op, e
}

func (f *randomReaderFixture) DigestFirstOpen(ctx context.Context, name string) (string, int64, executor.OpResult, error) {
	if name != "payload" && f.samples != 24 {
		return "", 0, executor.OpResult{}, errors.New("full read before all samples")
	}
	h, n, op, e := f.boundaryIOFixture.DigestFirstOpen(ctx, name)
	if f.fault == "discarded patch" && f.reads == 12 || f.fault == "middle" && f.reads == 5 || f.fault == "unsampled" && name == "chunk" {
		h = "stale"
	}
	return h, n, op, e
}

func randomMutationContext(t *testing.T, l *check.Ledger) *CaseContext {
	c := boundaryIOContext(t, l)
	c.Reader = &randomReaderFixture{boundaryIOFixture: c.Reader.(*boundaryIOFixture)}
	fresh := &randomReaderFixture{boundaryIOFixture: c.Clients["client3"].(*boundaryIOFixture)}
	c.Clients["client3"] = fresh
	prepared := false
	c.PrepareRecovery = func(context.Context) error { prepared = true; return nil }
	c.RemountFiles = func(ctx context.Context, claims []ExpectedFile) (Client, bool, error) {
		if !prepared || len(claims) != 2 || claims[0].Size != 4<<20+1 || claims[1].Size != 64<<20+1 || c.Reader.(*randomReaderFixture).reads != 0 {
			return nil, false, errors.New("incorrect remount preparation")
		}
		for _, claim := range claims {
			sum, n, e := c.Client.(*boundaryIOFixture).root.DigestFile(claim.Name)
			if e != nil || n != claim.Size || sum != claim.SHA256 {
				return nil, false, errors.New("bad precomputed file claim")
			}
		}
		return fresh, fresh.fault != "no restart", nil
	}
	return c
}

func TestRandomMutationRejectsFalsePass(t *testing.T) {
	for _, tt := range []struct{ id, fault string }{
		{SeededTruncateMix, "middle"}, {SeededTruncateMix, "discarded patch"},
		{RandomOverwriteRemount, "sample"}, {RandomOverwriteRemount, "no restart"},
		{RandomOverwriteDrained, "unsampled"}, {RandomOverwriteDrained, "extra EOF"},
	} {
		t.Run(tt.id+"/"+tt.fault, func(t *testing.T) {
			tc, _ := Lookup(tt.id)
			l, _ := check.New(tc.Spec)
			c := randomMutationContext(t, l)
			reader := c.Clients["client3"]
			if tt.id == SeededTruncateMix {
				reader = c.Reader
			}
			reader.(*randomReaderFixture).fault = tt.fault
			err := tc.Run(t.Context(), c)
			if tt.fault == "no restart" {
				var inc *InconclusiveError
				if !errors.As(err, &inc) || l.Finish().Status != report.Inconclusive {
					t.Fatalf("missing restart evidence accepted: %v", err)
				}
			} else if err == nil || l.Finish().Status != report.Fail {
				t.Fatalf("expected data failure: %v", err)
			}
		})
	}
}

func TestRandomMutationPlan(t *testing.T) {
	const size = 64 << 10
	if reflect.DeepEqual(mixedChanges(1, size), mixedChanges(2, size)) {
		t.Fatal("seed ignored")
	}
	for seed := range uint64(100) {
		plan := mixedChanges(seed, size)
		if len(plan) != 8 || !reflect.DeepEqual(plan, mixedChanges(seed, size)) {
			t.Fatalf("not reproducible: %d", seed)
		}
		n := int64(size)
		for i := 0; i < 8; i += 4 {
			seen := map[string]bool{}
			for _, m := range plan[i : i+4] {
				switch {
				case m.Kind == "truncate" && m.Size < n:
					seen["cut"] = true
					n = m.Size
				case m.Kind == "truncate" && m.Size > n:
					seen["grow"] = true
					n = m.Size
				case m.Kind == "pwrite" && m.Offset > n:
					seen["hole"] = true
					n = m.Offset + int64(len(m.Data))
				case m.Kind == "pwrite" && m.Offset+int64(len(m.Data)) <= n:
					seen["overwrite"] = true
				}
			}
			if len(seen) != 4 {
				t.Fatalf("seed %d round %d: %v", seed, i/4, seen)
			}
		}
	}
}
