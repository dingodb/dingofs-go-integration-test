package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"errors"
	"testing"
	"time"
)

type flushFixture struct {
	*jointNormalController
	invalid bool
}

type scriptedFlushFixture struct {
	*flushFixture
	samples []cachegroup.FlushSnapshot
	n       int
}

func (f *scriptedFlushFixture) FlushSnapshot(context.Context, string) (cachegroup.FlushSnapshot, error) {
	i := f.n
	f.n++
	if i >= len(f.samples) {
		i = len(f.samples) - 1
	}
	return f.samples[i], nil
}
func TestJointFlushConsecutiveSamplesAndReset(t *testing.T) {
	for _, kind := range []string{"interrupted", "reset", "deadline"} {
		t.Run(kind, func(t *testing.T) {
			tc, _ := Lookup("cache.joint_remote_writeback_flush")
			l, _ := check.New(tc.Spec)
			c := jointSuccessContext(t, tc.ID, l)
			fixture := c.CacheControl.(*flushFixture)
			base, _ := fixture.FlushSnapshot(context.Background(), "member1")
			done := base
			done.SuccessBytes = 65536
			done.SuccessRequests = 1
			pending := done
			pending.StageBlocks = map[int]uint64{0: 1}
			sequence := []cachegroup.FlushSnapshot{base, base, done, pending, done, done}
			if kind == "reset" {
				reset := done
				reset.SuccessBytes = 32768
				sequence = []cachegroup.FlushSnapshot{base, base, done, reset}
			}
			if kind == "deadline" {
				sequence = []cachegroup.FlushSnapshot{base}
			}
			f := &scriptedFlushFixture{flushFixture: fixture, samples: sequence}
			c.CacheControl = f
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
			defer cancel()
			err := beginJointFlush(ctx, c, 65536)(ctx)
			if kind == "interrupted" {
				if err != nil || f.n != 6 || c.ServerFlush.Status != "PASS" {
					t.Fatalf("err=%v n=%d evidence=%+v", err, f.n, c.ServerFlush)
				}
			} else {
				if _, ok := err.(*InconclusiveError); !ok || c.ServerFlush.Status != "INCONCLUSIVE" {
					t.Fatalf("unexpected result: %v %+v", err, c.ServerFlush)
				}
			}
		})
	}
}

func TestJointFlushInsufficientUploadCannotCoverPayload(t *testing.T) {
	tc, _ := Lookup("cache.joint_remote_writeback_flush")
	l, _ := check.New(tc.Spec)
	c := jointSuccessContext(t, tc.ID, l)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	finish := beginJointFlush(ctx, c, 65536)
	c.Client.(*jointNormalClient).stage = 32
	if err := finish(ctx); err == nil {
		t.Fatal("insufficient upload covered payload")
	}
}

func TestJointFlushReactorSamplingCrossesPublishInterval(t *testing.T) {
	for _, requested := range []time.Duration{time.Nanosecond, time.Second, 2 * time.Second} {
		got := serverFlushQuiet(requested, "reactor-stage")
		if got <= time.Second || got < requested {
			t.Fatalf("unsafe gauge observation interval %s", got)
		}
	}
}

func (f *flushFixture) FlushSnapshot(context.Context, string) (cachegroup.FlushSnapshot, error) {
	s := cachegroup.FlushSnapshot{SessionID: "owned", MemberID: "member1", StartToken: "process1", Version: "main:f018b8dc2", StageBlocks: map[int]uint64{0: 0}, SuccessBytes: f.client.stage}
	s.UploadModel, s.QueueGaugesObserved = "storage-client", true
	if s.SuccessBytes > 0 {
		s.SuccessRequests = 1
		if f.invalid {
			s.Errors = 1
		}
	}
	return s, nil
}
func TestJointFlushServerCompletion(t *testing.T) {
	for _, kind := range []string{"success", "errors", "missing"} {
		t.Run(kind, func(t *testing.T) {
			tc, _ := Lookup("cache.joint_remote_writeback_flush")
			l, _ := check.New(tc.Spec)
			c := jointSuccessContext(t, tc.ID, l)
			var ev cachegroup.FlushEvidence
			c.ServerFlush = &ev
			remount := c.SingleRemount
			c.SingleRemount = func(ctx context.Context, name string, payload []byte) (Client, CacheClient, error) {
				if ev.Status != "PASS" {
					t.Error("remount auxiliary writes began before payload upload was proven")
				}
				return remount(ctx, name, payload)
			}
			control := c.CacheControl.(*flushFixture).jointNormalController
			if kind != "missing" {
				c.CacheControl = &flushFixture{jointNormalController: control, invalid: kind == "errors"}
			} else {
				c.CacheControl = control
			}
			recorder := &steptrace.Recorder{Checks: l.StepChecks}
			err := tc.Run(steptrace.WithRecorder(context.Background(), recorder), c)
			steps := recorder.Snapshot()
			if len(steps) != 7 || steps[2].ID != "initial-read" || steps[3].ID != "backend" || steps[4].ID != "remount" || steps[5].ID != "read" {
				t.Fatalf("unexpected flush step order: %+v", steps)
			}
			if kind != "success" && (steps[4].Status != "NOT_RUN" || steps[5].Status != "NOT_RUN" || steps[6].Status != "NOT_RUN") {
				t.Fatalf("ran post-flush work after failure: %+v", steps)
			}
			switch kind {
			case "success":
				if err != nil || l.Finish().Status != report.Pass || ev.Status != "PASS" || len(ev.Samples) < 4 {
					t.Fatalf("err=%v evidence=%+v checks=%+v", err, ev, l.Finish())
				}
			case "errors":
				if err == nil || l.Finish().Status != report.Fail || ev.Status != "FAIL" {
					t.Fatalf("backend error accepted: %v %+v", err, ev)
				}
			case "missing":
				var inconclusive *InconclusiveError
				if !errors.As(err, &inconclusive) {
					t.Fatalf("missing observer accepted: %v", err)
				}
			}
		})
	}
}
