package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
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

type slowReleaseWriter struct {
	*heldSyncClient
	closedAt time.Time
}

func (w *slowReleaseWriter) ReleaseFile(ctx context.Context) (executor.OpResult, error) {
	time.Sleep(25 * time.Millisecond)
	result, err := w.heldSyncClient.ReleaseFile(ctx)
	w.closedAt = time.Now()
	return result, err
}

func TestRemountBaselineWindowStartsAfterClose(t *testing.T) {
	const window = 10 * time.Millisecond
	for _, id := range []string{"data.remount_persistence", "data.writeback_restart_recovery", "data.writeback_remote_persistence"} {
		t.Run(id, func(t *testing.T) {
			tc, _ := Lookup(id)
			ledger, _ := check.New(tc.Spec)
			base := localClient{t.TempDir()}
			writer := &slowReleaseWriter{heldSyncClient: &heldSyncClient{localClient: base}}
			var observations []report.VisibilityObservation
			err := tc.Run(context.Background(), &CaseContext{
				Client: writer, WriterSync: writer, Reader: base, Checks: ledger,
				ConsistencyContract: "final-consistency", ConsistencyWindow: window, Observations: &observations,
				Remount: func(context.Context, []byte) (Client, bool, error) { return base, true, nil },
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(observations) != 2 || observations[0].Phase != "before-remount" || observations[1].Phase != "after-remount" {
				t.Fatalf("unexpected observations: %+v", observations)
			}
			baseline := observations[0]
			if baseline.PhaseStartedUnixNano < writer.closedAt.UnixNano() || baseline.RoundStartedElapsed < window {
				t.Fatalf("baseline window started before close or read too early: close=%v observation=%+v", writer.closedAt, baseline)
			}
		})
	}
}
