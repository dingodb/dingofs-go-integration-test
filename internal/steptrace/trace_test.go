package steptrace

import (
	"context"
	"errors"
	"testing"
)

func TestNestedLiveRecords(t *testing.T) {
	r := &Recorder{}
	ctx := WithRecorder(context.Background(), r)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- Run(ctx, Info{ID: "parent"}, func(parent context.Context) error {
			return Run(parent, Info{ID: "child"}, func(child context.Context) error {
				AttachEvent(child, HelperEvent{Actor: "client2", Seq: 4, Op: "read"})
				close(entered)
				<-release
				return nil
			})
		})
	}()
	<-entered
	live := r.Snapshot()
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if len(live) != 2 || live[0].Status != "UNKNOWN" || live[1].ParentID != "parent" || live[1].ID != "parent/child" {
		t.Fatal(live)
	}
	final := r.Snapshot()
	if final[1].Status != "PASS" || len(final[1].HelperEvents) != 1 || final[1].Duration <= 0 {
		t.Fatal(final)
	}
	if err := NotRun(ctx, Info{ID: "next"}, "stopped"); err != nil {
		t.Fatal(err)
	}
	if r.Snapshot()[2].Status != "NOT_RUN" {
		t.Fatal(r.Snapshot())
	}
}
func TestMissingChecksAndJournalFailure(t *testing.T) {
	r := &Recorder{}
	err := Run(WithRecorder(context.Background(), r), Info{ID: "test", Checks: []string{"required"}}, func(context.Context) error { return nil })
	if !errors.Is(err, ErrMissingEvidence) || r.Snapshot()[0].Status != "INCONCLUSIVE" {
		t.Fatal(err, r.Snapshot())
	}
	failure := errors.New("disk full")
	r = &Recorder{Emit: func(record Record) error {
		if record.Status == "PASS" {
			return failure
		}
		return nil
	}}
	err = Run(WithRecorder(context.Background(), r), Info{ID: "step"}, func(context.Context) error { return nil })
	if !errors.Is(err, failure) || r.Snapshot()[0].Status != "UNKNOWN" {
		t.Fatal(err, r.Snapshot())
	}
}

func TestCheckFromEarlierStepCannotSatisfyMissingCurrentCheck(t *testing.T) {
	r := &Recorder{Checks: func() []Check { return []Check{{Key: "required", Passed: true}} }}
	err := Run(WithRecorder(context.Background(), r), Info{ID: "incomplete", Checks: []string{"required"}}, func(context.Context) error { return nil })
	if !errors.Is(err, ErrMissingEvidence) || r.Snapshot()[0].Status != "INCONCLUSIVE" {
		t.Fatal(err, r.Snapshot())
	}
}

func TestCancellationDistinguishesDispatchedAndUnscheduled(t *testing.T) {
	r := &Recorder{}
	ctx, cancel := context.WithCancel(WithRecorder(context.Background(), r))
	err := Run(ctx, Info{ID: "active"}, func(ctx context.Context) error { cancel(); return ctx.Err() })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	err = Run(ctx, Info{ID: "later"}, func(context.Context) error { t.Fatal("unexpected dispatch"); return nil })
	records := r.Snapshot()
	if !errors.Is(err, context.Canceled) || records[0].Status != "ERROR" || records[1].Status != "NOT_RUN" || !records[1].StartedAt.IsZero() {
		t.Fatal(err, records)
	}
}

func TestBrokenSinkPreservesWhetherWorkWasDispatched(t *testing.T) {
	failure := errors.New("write failed")
	r := &Recorder{Emit: func(Record) error { return failure }}
	ctx := WithRecorder(context.Background(), r)
	err := Run(ctx, Info{ID: "first"}, func(context.Context) error { t.Fatal("dispatched despite failed START"); return nil })
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if err := NotRun(ctx, Info{ID: "later"}, "case stopped"); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	for _, s := range r.Snapshot() {
		if s.Status != "NOT_RUN" || !s.StartedAt.IsZero() {
			t.Fatal(s)
		}
	}
}

func TestCompletedChecksStopWhenEvidenceIsMissingOrJournalFails(t *testing.T) {
	digestMismatch := errors.New("wrong digest")
	journalError := errors.New("failed to write completed step")
	for _, tc := range []struct {
		name      string
		checks    []string
		emitError error
		want      error
	}{
		{"missing check", []string{"digest", "length"}, nil, ErrMissingEvidence},
		{"journal failure", []string{"digest"}, journalError, journalError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var results []Check
			r := &Recorder{
				Checks: func() []Check { return results },
				Emit: func(rec Record) error {
					if rec.Status == "FAIL" {
						return tc.emitError
					}
					return nil
				},
			}
			err := Run(WithRecorder(context.Background(), r), Info{ID: "read", Checks: tc.checks}, func(context.Context) error {
				results = append(results, Check{Key: "digest", Passed: false})
				return CompletedChecks(digestMismatch)
			})
			if CanContinue(err) || !errors.Is(err, tc.want) || !errors.Is(err, digestMismatch) {
				t.Fatalf("err=%v", err)
			}
		})
	}
}
