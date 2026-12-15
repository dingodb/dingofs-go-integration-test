package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"errors"
	"testing"
	"time"
)

type corruptOutageRead struct {
	Client
	cache *cacheNodeFixture
}

func (c corruptOutageRead) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	b, r, e := c.Client.ReadFile(ctx, p)
	if c.cache.members["member1"].State == 3 && len(b) > 0 {
		b[0] ^= 1
	}
	return b, r, e
}
func TestJointCacheOutageHandler(t *testing.T) {
	c, ok := Lookup("cache.member_outage_read")
	if !ok {
		t.Fatal("joint outage case missing")
	}
	for _, corrupt := range []bool{false, true} {
		f := newCacheNodeFixture()
		_ = f.Start(context.Background(), "member1")
		ledger, _ := check.New(c.Spec)
		var client Client = localClient{t.TempDir()}
		if corrupt {
			client = corruptOutageRead{Client: client, cache: f}
		}
		err := c.Run(context.Background(), &CaseContext{Client: client, CacheControl: f, Checks: ledger, Seed: 7})
		result := ledger.Finish()
		if !corrupt && (err != nil || result.Status != report.Pass) {
			t.Fatalf("valid case: %v %+v", err, result)
		}
		if corrupt && (err == nil || result.Status == report.Pass) {
			t.Fatal("corrupted outage read passed")
		}
	}
}

func (f *cacheNodeFixture) RunProcessFault(ctx context.Context, role string, workload, verify func(context.Context) error) (err error) {
	if err := f.Kill(ctx, role); err != nil {
		return err
	}
	defer func() {
		recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		startErr := f.Start(recovery, role)
		if err == nil && startErr == nil {
			err = verify(recovery)
		}
		err = errors.Join(err, startErr)
	}()
	return workload(ctx)
}

func TestCacheFaultCallbackRecoveryAcrossSteps(t *testing.T) {
	tc, ok := Lookup("cache.member_outage_read")
	if !ok {
		t.Fatal("missing cache outage case")
	}
	for _, interrupted := range []bool{false, true} {
		f := newCacheNodeFixture()
		if err := f.Start(context.Background(), "member1"); err != nil {
			t.Fatal(err)
		}
		ledger, _ := check.New(tc.Spec)
		recorder := &steptrace.Recorder{Checks: ledger.StepChecks}
		if interrupted {
			recorder.Emit = func(r steptrace.Record) error {
				if r.ID == "read-offline" && r.Status == "START" {
					return errors.New("step journal unavailable")
				}
				return nil
			}
		}
		err := tc.Run(steptrace.WithRecorder(context.Background(), recorder), &CaseContext{Client: localClient{t.TempDir()}, CacheControl: f, Checks: ledger, Seed: 7})
		if (err != nil) != interrupted || f.members["member1"].State != 1 {
			t.Fatalf("interrupted=%v err=%v members=%+v", interrupted, err, f.members)
		}
		for i, record := range recorder.Snapshot() {
			want := "PASS"
			if interrupted && i >= 3 {
				want = "NOT_RUN"
			}
			if record.Status != want {
				t.Fatalf("step %s status %s want %s", record.ID, record.Status, want)
			}
		}
	}
}

func TestDualMemberOutageRecoversIfJournalFailsDuringWrite(t *testing.T) {
	c, ok := Lookup("cache.member_outage_overwrite_visibility")
	if !ok {
		t.Fatal("missing case")
	}
	f := newCacheNodeFixture()
	if err := f.Start(context.Background(), "member1"); err != nil {
		t.Fatal(err)
	}
	ledger, _ := check.New(c.Spec)
	interrupted := false
	recorder := &steptrace.Recorder{Checks: ledger.StepChecks, Emit: func(r steptrace.Record) error {
		if r.ID == "write-v2" && r.Status == "START" {
			interrupted = f.members["member1"].State == 3
			return errors.New("journal unavailable")
		}
		return nil
	}}
	client := localClient{t.TempDir()}
	err := c.Run(steptrace.WithRecorder(context.Background(), recorder), &CaseContext{Client: client, Reader: client, CacheControl: f, Checks: ledger, Seed: 42, ConsistencyContract: "close-to-open"})
	if err == nil || !interrupted || f.members["member1"].State != 1 {
		t.Fatalf("err=%v interrupted=%v members=%+v", err, interrupted, f.members)
	}
}
