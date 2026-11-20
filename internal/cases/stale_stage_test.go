package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type stageSyncClient struct {
	localClient
	file           *os.File
	unsyncedWrites int
}

func (s *stageSyncClient) WriteFile(ctx context.Context, name string, data []byte) (executor.OpResult, error) {
	s.unsyncedWrites++
	return s.localClient.WriteFile(ctx, name, data)
}

func (s *stageSyncClient) WriteFileSyncOpen(_ context.Context, name string, data []byte) (executor.OpResult, error) {
	f, e := os.OpenFile(filepath.Join(s.dir, name), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if e != nil {
		return executor.OpResult{}, e
	}
	s.file = f
	n, e := f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	return executor.OpResult{Bytes: int64(n)}, e
}
func (s *stageSyncClient) ReleaseFile(context.Context) (executor.OpResult, error) {
	if s.file == nil {
		return executor.OpResult{}, os.ErrClosed
	}
	e := s.file.Close()
	s.file = nil
	return executor.OpResult{}, e
}

func TestWritebackStaleStageRejectsOldVersionAfterDrain(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		base := localClient{dir: t.TempDir()}
		a := &stageSyncClient{localClient: base}
		b := &stageSyncClient{localClient: base}
		reader := &countingMultiReader{Client: base}
		ledger, e := check.New(check.Spec{Required: []string{"stage-pending", "v1-published", "v1-visible", "old-stage-write", "v2-published", "v2-visible", "old-writer-stopped", "v2-stable", "cold-reader-remounted", "v2-after-remount"}})
		if e != nil {
			t.Fatal(e)
		}
		stopped, remounted, prepared := false, false, false
		c := &CaseContext{Clients: map[string]Client{"client1": a, "client2": reader, "client3": b}, Client: a, Reader: reader, Checks: ledger, Seed: 7, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open", parameters: map[string]string{"version_size": "256KiB", "read_count": "2"}, StageFileCheckpoint: func(_ context.Context, phase string) (uint64, error) {
			if !prepared {
				t.Fatal("V1 evidence must be collected before the staged rewrite")
			}
			if phase == "before-rewrite" {
				return 0, nil
			}
			if reader.reads == 0 || a.unsyncedWrites != 1 {
				t.Fatalf("stage sampled before baseline or old staged write: reads=%d writes=%d", reader.reads, a.unsyncedWrites)
			}
			return 1, nil
		}, PrepareOwnerTransfer: func(_ context.Context, token string, expected []byte) error {
			if a.unsyncedWrites != 0 || reader.reads == 0 || len(expected) == 0 || token == "" {
				t.Fatal("invalid preparation order or evidence")
			}
			prepared = true
			return nil
		}, TransferOwner: func(_ context.Context, from, to, token string, _ []byte) (Client, error) {
			if from != "client1" || to != "client3" || token == "" {
				t.Fatalf("transfer %s %s", from, to)
			}
			return b, nil
		}, StopClient: func(_ context.Context, role string) error {
			if role != "client1" {
				t.Fatal(role)
			}
			stopped = true
			reader.corrupt = corrupt
			return nil
		}, RestartClient: func(_ context.Context, role string) (Client, error) {
			if role != "client2" || !stopped {
				t.Fatalf("remount role=%s stopped=%v", role, stopped)
			}
			remounted = true
			return reader, nil
		}}
		err := WritebackStaleStageNoReplay(context.Background(), c)
		if !stopped || (!corrupt && !remounted) {
			t.Fatalf("lifecycle omitted: stopped=%v remounted=%v", stopped, remounted)
		}
		if corrupt && err == nil {
			t.Fatal("old content after drain accepted")
		}
		if !corrupt && (err != nil || ledger.Finish().Status != "PASS") {
			t.Fatalf("err=%v result=%+v", err, ledger.Finish())
		}
	}
}

func TestWritebackStaleStageRequiresPendingStage(t *testing.T) {
	for _, phase := range []string{"before-transfer", "after-v2-publish", "old-writer-stopped"} {
		t.Run(phase, func(t *testing.T) { testMissingStage(t, phase) })
	}
}
func testMissingStage(t *testing.T, missing string) {
	base := localClient{dir: t.TempDir()}
	a := &stageSyncClient{localClient: base}
	b := &stageSyncClient{localClient: base}
	ledger, _ := check.New(check.Spec{Required: []string{"stage-pending", "v1-published", "v1-visible", "old-stage-write", "v2-published", "v2-visible", "old-writer-stopped", "v2-stable", "cold-reader-remounted", "v2-after-remount"}})
	transferred := false
	c := &CaseContext{Clients: map[string]Client{"client1": a, "client2": base, "client3": b}, Client: a, Reader: base, Checks: ledger, Seed: 7, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open", parameters: map[string]string{"version_size": "256KiB", "read_count": "2"}, StageFileCheckpoint: func(_ context.Context, phase string) (uint64, error) {
		if phase == missing {
			return 0, nil
		}
		return 1, nil
	}, PrepareOwnerTransfer: func(context.Context, string, []byte) error { return nil }, TransferOwner: func(context.Context, string, string, string, []byte) (Client, error) {
		transferred = true
		return b, nil
	}, StopClient: func(context.Context, string) error {
		if missing != "old-writer-stopped" {
			t.Fatal("stopped without staged blocks")
		}
		return nil
	}, RestartClient: func(context.Context, string) (Client, error) {
		t.Fatal("remounted without staged blocks")
		return nil, nil
	}}
	err := WritebackStaleStageNoReplay(context.Background(), c)
	var inconclusive *InconclusiveError
	if !errors.As(err, &inconclusive) || transferred != (missing != "before-transfer") {
		t.Fatalf("err=%v transferred=%v", err, transferred)
	}
}
