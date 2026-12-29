package cases

import (
	"context"
	"errors"
	"strings"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type clientIOFixture struct {
	*publicationFixture
	role string
}

func (f clientIOFixture) RunClientIO(_ context.Context, id string, q posix.ClientIORequest, origin time.Time) (posix.ClientIOEvidence, *executor.OperationTiming, executor.OpResult, error) {
	start := time.Since(origin)
	v, e := f.root.RunClientIO(id, f.role, q)
	end := time.Since(origin)
	timing := &executor.OperationTiming{PhaseOriginUnixNano: origin.UnixNano(), StartedElapsed: start, CompletedElapsed: end, Duration: end - start, Helper: &executor.HelperTiming{OperationExecuted: true, OperationDuration: end - start}}
	return v, timing, executor.OpResult{Bytes: v.Bytes}, e
}
func clientIOContext(t *testing.T, l *check.Ledger) *CaseContext {
	c := publicationContext(t, l)
	for role, cl := range c.Clients {
		c.Clients[role] = clientIOFixture{cl.(*publicationFixture), role}
	}
	c.Client, c.Reader = c.Clients["client1"], c.Clients["client2"]
	c.Observations = &[]report.VisibilityObservation{}
	c.ConsistencyWindow = 40 * time.Millisecond
	return c
}

type alteredIO struct {
	clientIOFixture
	change func(posix.ClientIORequest, *posix.ClientIOEvidence, *executor.OperationTiming)
}

func (f alteredIO) RunClientIO(ctx context.Context, id string, q posix.ClientIORequest, origin time.Time) (posix.ClientIOEvidence, *executor.OperationTiming, executor.OpResult, error) {
	v, timing, op, err := f.clientIOFixture.RunClientIO(ctx, id, q, origin)
	if err == nil {
		f.change(q, &v, timing)
	}
	return v, timing, op, err
}

func TestClientIORejectsFalsePass(t *testing.T) {
	for _, test := range []struct {
		id, role, stage, fault string
		change                 func(*posix.ClientIOEvidence)
	}{
		{posix.RandomHot, "client2", "final", "stale block", func(v *posix.ClientIOEvidence) { v.Versions = "O" + v.Versions[1:] }},
		{posix.RandomCold, "client2", "final", "missing EOF", func(v *posix.ClientIOEvidence) { v.EOF = false }},
		{posix.RandomQuiet, "client1", "publish", "unexpected sync", func(v *posix.ClientIOEvidence) { v.Synced = true }},
		{posix.MixedFiles, "client3", "concurrent", "buffered fallback", func(v *posix.ClientIOEvidence) { v.Flags &^= syscall.O_DIRECT }},
		{posix.MixedFiles, "client1", "verify", "different inode", func(v *posix.ClientIOEvidence) { v.Inode++ }},
		{posix.MixedRanges, "client2", "concurrent", "different partition", func(v *posix.ClientIOEvidence) { v.Writes[0] -= 1 << 20 }},
		{posix.MixedRanges, "client3", "concurrent", "missed guard", func(v *posix.ClientIOEvidence) { v.Reads[0] = 0 }},
		{posix.RotateDirect, "client2", "verify", "stale second reader", func(v *posix.ClientIOEvidence) { v.Digest = strings.Repeat("a", 64) }},
	} {
		t.Run(test.id+"/"+test.fault, func(t *testing.T) {
			tc, _ := Lookup(test.id)
			l, _ := check.New(tc.Spec)
			c := clientIOContext(t, l)
			c.Clients[test.role] = alteredIO{c.Clients[test.role].(clientIOFixture), func(q posix.ClientIORequest, v *posix.ClientIOEvidence, _ *executor.OperationTiming) {
				if q.Stage == test.stage {
					test.change(v)
				}
			}}
			err := tc.Run(t.Context(), c)
			var mismatch *ConsistencyError
			if err == nil || (!errors.As(err, &mismatch) && l.Finish().Status != report.Fail) {
				t.Fatalf("expected invariant failure, got %v", err)
			}
		})
	}
}

func TestClientIOFirstObservationAndQuietControl(t *testing.T) {
	for _, id := range []string{posix.RandomHot, posix.RandomCold, posix.RandomQuiet} {
		t.Run(id, func(t *testing.T) {
			tc, _ := Lookup(id)
			l, _ := check.New(tc.Spec)
			c := clientIOContext(t, l)
			reads := map[string]int{}
			c.Clients["client2"] = alteredIO{c.Clients["client2"].(clientIOFixture), func(q posix.ClientIORequest, v *posix.ClientIOEvidence, _ *executor.OperationTiming) {
				reads[q.Stage]++
				if q.Stage == "first" {
					v.Mismatch = "stale early image"
					v.Versions = strings.Repeat("O", 256)
				}
			}}
			if err := tc.Run(t.Context(), c); err != nil || l.Finish().Status != report.Pass {
				t.Fatalf("unexpected result: %v", err)
			}
			warm, first := 4, 4
			if id == posix.RandomQuiet {
				first = 0
			}
			if id == posix.RandomCold {
				warm = 0
			}
			if !tc.Definition.FreshClientSession || reads["warm"] != warm || reads["first"] != first || reads["final"] != 4 {
				t.Fatal(reads)
			}
			observed := 0
			for _, o := range *c.Observations {
				if strings.HasSuffix(o.Phase, "/first") && len(o.PathMismatches) > 0 {
					observed++
				}
				if strings.HasSuffix(o.Phase, "/final") && o.RoundStartedElapsed < c.ConsistencyWindow {
					t.Fatal("early final verification")
				}
			}
			if observed != first {
				t.Fatal("early observations not retained")
			}
		})
	}
}

func TestClientIOOverlapRequiresCommonWindow(t *testing.T) {
	start := time.Now()
	window := func(a, b time.Duration) clientResult {
		return clientResult{timing: &executor.OperationTiming{PhaseOriginUnixNano: start.UnixNano(), StartedElapsed: a, CompletedElapsed: b, Duration: b - a, Helper: &executor.HelperTiming{OperationExecuted: true, OperationDuration: 1}}}
	}
	v := []clientResult{window(0, 5), window(1, 8), window(4, 10)}
	if !commonInterval(start, v) {
		t.Fatal("missed common window")
	}
	v[2] = window(5, 10)
	if commonInterval(start, v) {
		t.Fatal("touching endpoints cannot prove overlap")
	}
	v[2] = window(4, 10)
	v[2].timing.PhaseOriginUnixNano++
	if commonInterval(start, v) {
		t.Fatal("mixed clocks")
	}
	for _, corrupt := range []bool{false, true} {
		tc, _ := Lookup(posix.MixedFiles)
		l, _ := check.New(tc.Spec)
		c := clientIOContext(t, l)
		c.Clients["client1"] = alteredIO{c.Clients["client1"].(clientIOFixture), func(q posix.ClientIORequest, v *posix.ClientIOEvidence, timing *executor.OperationTiming) {
			if q.Stage == "concurrent" {
				timing.Helper = nil
			}
			if q.Stage == "verify" && corrupt {
				v.Mismatch = "wrong byte"
			}
		}}
		err := tc.Run(t.Context(), c)
		var gap *InconclusiveError
		var mismatch *ConsistencyError
		if corrupt && !errors.As(err, &mismatch) || !corrupt && (!errors.As(err, &gap) || l.Finish().Status != report.Inconclusive) {
			t.Fatalf("corrupt=%t error=%v", corrupt, err)
		}
	}
}
