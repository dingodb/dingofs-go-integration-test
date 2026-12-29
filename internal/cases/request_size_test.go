package cases

import (
	"errors"
	"strings"
	"syscall"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func TestRequestSizeRejectsFalsePass(t *testing.T) {
	for _, test := range []struct {
		id, role, stage, fault string
		change                 func(*posix.ClientIOEvidence)
	}{
		{posix.RequestSizesSingle, "client1", "write", "missing sync", func(v *posix.ClientIOEvidence) { v.Synced = false }},
		{posix.RequestSizesSingle, "client1", "read", "wrong offset", func(v *posix.ClientIOEvidence) { v.Transfers[1].Offset = 0 }},
		{posix.RequestSizesSingle, "client1", "read", "bad short read", func(v *posix.ClientIOEvidence) { v.Transfers[len(v.Transfers)-2].Returned-- }},
		{posix.RequestSizesSingle, "client1", "read", "missing EOF probe", func(v *posix.ClientIOEvidence) { v.Transfers = v.Transfers[:len(v.Transfers)-1] }},
		{posix.RequestSizesSingle, "client1", "read", "different MD5", func(v *posix.ClientIOEvidence) { v.MD5 = strings.Repeat("0", 32) }},
		{posix.RequestSizesTriple, "client2", "read", "buffered fallback", func(v *posix.ClientIOEvidence) { v.Flags &^= syscall.O_DIRECT }},
		{posix.RequestSizesTriple, "client1", "check-client3", "stale peer", func(v *posix.ClientIOEvidence) { v.Digest = strings.Repeat("a", 64) }},
		{posix.LargeRequestsSingle, "client1", "write", "smaller requests", func(v *posix.ClientIOEvidence) { v.Transfers[0].Requested = 1 << 20 }},
		{posix.LargeRequestsTriple, "client3", "write", "short write", func(v *posix.ClientIOEvidence) { v.Transfers[1].Returned-- }},
	} {
		t.Run(test.id+"/"+test.fault, func(t *testing.T) {
			tc, _ := Lookup(test.id)
			l, _ := check.New(tc.Spec)
			c := clientIOContext(t, l)
			cl := alteredIO{c.Clients[test.role].(clientIOFixture), func(q posix.ClientIORequest, v *posix.ClientIOEvidence, _ *executor.OperationTiming) {
				if q.Stage == test.stage {
					test.change(v)
				}
			}}
			c.Clients[test.role] = cl
			if posix.SingleRequestSizes(test.id) {
				c.Client = cl
				c.Clients = nil
			}
			err := tc.Run(t.Context(), c)
			var mismatch *ConsistencyError
			if err == nil || (!errors.As(err, &mismatch) && l.Finish().Status != report.Fail) {
				t.Fatalf("expected invariant failure, got %v", err)
			}
		})
	}
}

func TestRequestSizeRequiresBothIntervals(t *testing.T) {
	for _, stage := range []string{"read", "write"} {
		t.Run(stage, func(t *testing.T) {
			tc, _ := Lookup(posix.RequestSizesTriple)
			l, _ := check.New(tc.Spec)
			c := clientIOContext(t, l)
			c.Clients["client2"] = alteredIO{c.Clients["client2"].(clientIOFixture), func(q posix.ClientIORequest, _ *posix.ClientIOEvidence, tm *executor.OperationTiming) {
				if q.Round == 0 && q.Stage == stage {
					tm.Helper = nil
				}
			}}
			err := tc.Run(t.Context(), c)
			var gap *InconclusiveError
			if !errors.As(err, &gap) || !strings.Contains(gap.Reason, "overlap/4096") || l.Finish().Status == report.Pass {
				t.Fatalf("missing evidence for %s: %v", stage, err)
			}
		})
	}
}
