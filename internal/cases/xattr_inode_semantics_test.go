package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"testing"
)

func TestXattrInodeHandlersExist(t *testing.T) {
	for _, tc := range []struct {
		id     string
		run    Handler
		checks []string
	}{
		{"xattr.rename_preservation", XattrRenamePreservation, []string{"inode-preserved", "xattr-preserved"}},
		{"xattr.cross_directory_move_preservation", XattrCrossDirectoryMovePreservation, []string{"inode-preserved", "xattr-preserved"}},
		{"xattr.truncate_preservation", XattrTruncatePreservation, []string{"inode-preserved", "xattr-preserved", "size-truncated"}},
		{"xattr.hardlink_inode_sharing", XattrHardlinkInodeSharing, []string{"shared-inode", "source-xattr", "alias-xattr", "alias-updated"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			ledger, err := check.New(check.Spec{Required: tc.checks})
			if err != nil {
				t.Fatal(err)
			}
			ctx := successfulCaseContext(t, tc.id, ledger)
			if err = tc.run(context.Background(), ctx); err != nil || ledger.Finish().Status != report.Pass {
				t.Fatalf("result=%+v err=%v", ledger.Finish(), err)
			}
		})
	}
}

func TestXattrInodeHandlersRejectCorruptValues(t *testing.T) {
	for _, tc := range []struct {
		id     string
		run    Handler
		checks []string
	}{
		{"rename", XattrRenamePreservation, []string{"inode-preserved", "xattr-preserved"}},
		{"move", XattrCrossDirectoryMovePreservation, []string{"inode-preserved", "xattr-preserved"}},
		{"truncate", XattrTruncatePreservation, []string{"inode-preserved", "xattr-preserved", "size-truncated"}},
		{"hardlink", XattrHardlinkInodeSharing, []string{"shared-inode", "source-xattr", "alias-xattr", "alias-updated"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			client := newSemanticsClient()
			client.badRead = true
			ledger, _ := check.New(check.Spec{Required: tc.checks})
			ctx := &CaseContext{Client: client, Reader: client, WriterMetadata: client, ReaderMetadata: client, WriterMutation: client, WriterDirectory: client, Checks: ledger}
			err := tc.run(context.Background(), ctx)
			if err == nil || ledger.Finish().Status != report.Fail {
				t.Fatalf("corruption accepted: result=%+v err=%v", ledger.Finish(), err)
			}
		})
	}
}
