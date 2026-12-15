package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"testing"
)

func TestXattrInodeHandlersRejectCorruptValues(t *testing.T) {
	for _, id := range []string{"xattr.rename_preservation", "xattr.cross_directory_move_preservation", "xattr.truncate_preservation", "xattr.hardlink_inode_sharing"} {
		t.Run(id, func(t *testing.T) {
			tc, ok := Lookup(id)
			if !ok {
				t.Fatal(id)
			}
			client := newSemanticsClient()
			client.badRead = true
			ledger, _ := check.New(tc.Spec)
			ctx := &CaseContext{Client: client, Reader: client, WriterMetadata: client, ReaderMetadata: client, WriterMutation: client, WriterDirectory: client, Checks: ledger}
			rec := &steptrace.Recorder{Checks: ledger.StepChecks}
			err := tc.Run(steptrace.WithRecorder(context.Background(), rec), ctx)
			want := []string{"PASS", "PASS", "FAIL"}
			if id == "xattr.hardlink_inode_sharing" {
				want = []string{"PASS", "FAIL", "NOT_RUN"}
			}
			steps := rec.Snapshot()
			if len(steps) != len(want) {
				t.Fatalf("trace %+v", steps)
			}
			for i, status := range want {
				if steps[i].Status != status {
					t.Fatalf("trace %+v", steps)
				}
			}
			if err == nil || ledger.Finish().Status != report.Fail {
				t.Fatalf("corruption accepted: result=%+v err=%v", ledger.Finish(), err)
			}
		})
	}
}

func TestXattrInodeHandlersExist(t *testing.T) {
	for _, id := range []string{"xattr.rename_preservation", "xattr.cross_directory_move_preservation", "xattr.truncate_preservation", "xattr.hardlink_inode_sharing"} {
		t.Run(id, func(t *testing.T) {
			tc, ok := Lookup(id)
			if !ok {
				t.Fatal(id)
			}
			ledger, err := check.New(tc.Spec)
			if err != nil {
				t.Fatal(err)
			}
			c := successfulCaseContext(t, id, ledger)
			if err := tc.Run(context.Background(), c); err != nil || ledger.Finish().Status != report.Pass {
				t.Fatalf("result=%+v err=%v", ledger.Finish(), err)
			}
		})
	}
}
