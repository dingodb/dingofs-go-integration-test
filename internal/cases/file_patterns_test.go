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

func TestFilePatternRejectsFalsePass(t *testing.T) {
	for _, tc := range []struct {
		id, role, stage, fault string
		change                 func(*posix.ClientIOEvidence)
	}{
		{posix.RandomWriteSequentialRead, "client1", "write", "duplicate offset", func(v *posix.ClientIOEvidence) { v.Writes[0] = v.Writes[1] }},
		{posix.RandomWriteSequentialRead, "client1", "read", "wrong read order", func(v *posix.ClientIOEvidence) { v.Reads[0], v.Reads[1] = v.Reads[1], v.Reads[0] }},
		{posix.RandomWritePeerRead, "client2", "read", "stale peer", func(v *posix.ClientIOEvidence) { v.Digest = strings.Repeat("a", 64) }},
		{posix.RandomWritePeerRead, "client2", "read", "wrong inode", func(v *posix.ClientIOEvidence) { v.Inode++ }},
		{posix.ParallelFilesSingle, "client1", "write", "file alias", func(v *posix.ClientIOEvidence) { v.Workers[1].Inode = v.Workers[0].Inode }},
		{posix.ParallelFilesSingle, "client1", "write", "same contents", func(v *posix.ClientIOEvidence) { v.Workers[2].Digest = v.Workers[0].Digest }},
		{posix.ParallelFilesSingle, "client1", "read", "buffered fallback", func(v *posix.ClientIOEvidence) { v.Workers[0].Flags &^= syscall.O_DIRECT }},
		{posix.ParallelFilesSingle, "client1", "read", "missing EOF", func(v *posix.ClientIOEvidence) { v.Workers[2].EOF = false }},
		{posix.ParallelFilesSingle, "client1", "shuffled", "missing block", func(v *posix.ClientIOEvidence) { v.Workers[1].Reads = v.Workers[1].Reads[1:] }},
		{posix.ParallelFilesTriple, "client2", "write", "unconfirmed sync", func(v *posix.ClientIOEvidence) { v.Synced = false }},
		{posix.ParallelFilesTriple, "client3", "read", "direct instead of buffered", func(v *posix.ClientIOEvidence) { v.Flags |= syscall.O_DIRECT }},
		{posix.ParallelFilesTriple, "client1", "check-client3", "changed MD5", func(v *posix.ClientIOEvidence) { v.MD5 = strings.Repeat("0", 32) }},
	} {
		t.Run(tc.id+"/"+tc.fault, func(t *testing.T) {
			test, _ := Lookup(tc.id)
			ledger, _ := check.New(test.Spec)
			c := clientIOContext(t, ledger)
			target := alteredIO{c.Clients[tc.role].(clientIOFixture), func(q posix.ClientIORequest, v *posix.ClientIOEvidence, _ *executor.OperationTiming) {
				if q.Stage == tc.stage {
					tc.change(v)
				}
			}}
			c.Clients[tc.role] = target
			if posix.IsSingleClientIO(tc.id) {
				c.Client = target
				c.Clients = nil
			}
			err := test.Run(t.Context(), c)
			var mismatch *ConsistencyError
			if err == nil || !errors.As(err, &mismatch) && ledger.Finish().Status != report.Fail {
				t.Fatalf("expected mismatch, got %v", err)
			}
		})
	}
}

func TestFilePatternRequiresCommonInterval(t *testing.T) {
	for _, id := range []string{posix.ParallelFilesSingle, posix.ParallelFilesTriple} {
		t.Run(id, func(t *testing.T) {
			tc, _ := Lookup(id)
			l, _ := check.New(tc.Spec)
			c := clientIOContext(t, l)
			a := alteredIO{c.Clients["client1"].(clientIOFixture), func(q posix.ClientIORequest, v *posix.ClientIOEvidence, timing *executor.OperationTiming) {
				if q.Stage != "shuffled" {
					return
				}
				if id == posix.ParallelFilesSingle {
					// Pairwise intervals touching at a boundary give no common interval.
					v.Workers[1].Started = v.Workers[0].Completed
					v.Workers[1].Completed = v.Workers[1].Started + 1
				} else {
					timing.Helper = nil
				}
			}}
			c.Client, c.Clients["client1"] = a, a
			err := tc.Run(t.Context(), c)
			var gap *InconclusiveError
			if !errors.As(err, &gap) || !strings.Contains(gap.Reason, "random/overlap") || l.Finish().Status == report.Pass {
				t.Fatalf("expected missing shuffled overlap, got %v", err)
			}
		})
	}
}
