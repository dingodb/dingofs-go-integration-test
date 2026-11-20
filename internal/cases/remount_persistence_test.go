package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

func TestRemountPersistenceChecksBothMountGenerations(t *testing.T) {
	testCase, ok := Lookup("data.remount_persistence")
	if !ok {
		t.Fatal("remount case missing")
	}
	writer := &heldSyncClient{localClient: localClient{dir: t.TempDir()}}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	restarted := false
	ctx := &CaseContext{Client: writer, Reader: writer.localClient, WriterSync: writer, Checks: ledger, Seed: 2, ConsistencyWindow: time.Second, Remount: func(_ context.Context, _ []byte) (Client, bool, error) {
		restarted = true
		if writer.file != nil {
			t.Fatal("writer descriptor remained open across remount")
		}
		return writer.localClient, true, nil
	}}
	err = RemountPersistence(context.Background(), ctx)
	if err != nil || ledger.Finish().Status != report.Pass || !restarted {
		t.Fatalf("remount case: %v %+v", err, ledger.Finish())
	}
}
