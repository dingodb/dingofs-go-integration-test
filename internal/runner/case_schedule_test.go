package runner

import (
	"context"
	"dingofs-test/internal/report"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestScheduleCasesUnsafeInconclusiveStops(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	tasks := []caseTask{{Index: 0, Policy: clientLifecyclePolicy}, {Index: 1, Policy: parallelPolicy}}
	out, _ := scheduleCases(context.Background(), 2, tasks, func(ctx context.Context, task caseTask) caseOutcome {
		if task.Index == 0 {
			return caseOutcome{Result: report.CaseResult{Status: report.Inconclusive}, SafetyErr: errors.New("unsafe restart")}
		}
		return caseOutcome{Result: report.CaseResult{Status: report.Pass}}
	})
	if out[1].Started {
		t.Fatalf("started after unsafe session: %+v", out)
	}
}

func TestScheduleCasesMaxJobsAndOverlap(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	started := make(chan int, 3)
	release := make(chan struct{})
	tasks := []caseTask{{Index: 0, Policy: parallelPolicy}, {Index: 1, Policy: parallelPolicy}, {Index: 2, Policy: parallelPolicy}}
	done := make(chan int, 1)
	go func() {
		_, peak := scheduleCases(context.Background(), 2, tasks, func(ctx context.Context, task caseTask) caseOutcome {
			started <- task.Index
			<-release
			return caseOutcome{Result: report.CaseResult{Status: report.Pass}}
		})
		done <- peak
	}()
	<-started
	<-started
	select {
	case x := <-started:
		t.Fatalf("third case started before a slot freed: %d", x)
	default:
	}
	close(release)
	select {
	case peak := <-done:
		if peak != 2 {
			t.Fatalf("peak=%d", peak)
		}
	case <-time.After(time.Second):
		t.Fatal("scheduler stuck")
	}
}

func TestScheduleCasesExclusiveBarrier(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, policy := range []casePolicy{sharedObservationPolicy, clientLifecyclePolicy, metadataLoadPolicy} {
		t.Run(string(policy.Reason), func(t *testing.T) {
			first := make(chan struct{})
			release := make(chan struct{})
			var exclusiveDone atomic.Bool
			tasks := []caseTask{{Index: 0, Policy: parallelPolicy}, {Index: 1, Policy: policy}, {Index: 2, Policy: parallelPolicy}}
			done := make(chan struct{})
			go func() {
				scheduleCases(context.Background(), 2, tasks, func(ctx context.Context, task caseTask) caseOutcome {
					switch task.Index {
					case 0:
						close(first)
						<-release
					case 1:
						if !exclusiveDone.CompareAndSwap(false, true) {
							t.Error("duplicate exclusive")
						}
					case 2:
						if !exclusiveDone.Load() {
							t.Error("case overtook exclusive")
						}
					}
					return caseOutcome{Result: report.CaseResult{Status: report.Pass}}
				})
				close(done)
			}()
			<-first
			if exclusiveDone.Load() {
				t.Fatal("exclusive ran before first ended")
			}
			close(release)
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("scheduler stuck")
			}
		})
	}
}

func TestScheduleCasesSafeRunsAroundObservationBarrier(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	firstPair := make(chan int, 2)
	releaseFirst := make(chan struct{})
	observationStarted := make(chan struct{})
	releaseObservation := make(chan struct{})
	secondPair := make(chan int, 2)
	tasks := []caseTask{
		{Index: 0, Policy: parallelPolicy},
		{Index: 1, Policy: parallelPolicy},
		{Index: 2, Policy: sharedObservationPolicy},
		{Index: 3, Policy: parallelPolicy},
		{Index: 4, Policy: parallelPolicy},
	}
	done := make(chan int, 1)
	go func() {
		_, peak := scheduleCases(context.Background(), 2, tasks, func(_ context.Context, task caseTask) caseOutcome {
			switch task.Index {
			case 0, 1:
				firstPair <- task.Index
				<-releaseFirst
			case 2:
				close(observationStarted)
				<-releaseObservation
			case 3, 4:
				secondPair <- task.Index
			}
			return caseOutcome{Result: report.CaseResult{Status: report.Pass}}
		})
		done <- peak
	}()
	<-firstPair
	<-firstPair
	select {
	case <-observationStarted:
		t.Fatal("observation overlapped the first safe run")
	default:
	}
	close(releaseFirst)
	<-observationStarted
	select {
	case index := <-secondPair:
		t.Fatalf("safe case %d overtook observation barrier", index)
	default:
	}
	close(releaseObservation)
	<-secondPair
	<-secondPair
	if peak := <-done; peak != 2 {
		t.Fatalf("peak=%d", peak)
	}
}

func TestScheduleCasesPreservesIndices(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	first := make(chan struct{})
	second := make(chan struct{})
	tasks := []caseTask{{Index: 0, Policy: parallelPolicy}, {Index: 1, Policy: parallelPolicy}}
	done := make(chan []caseOutcome, 1)
	go func() {
		out, _ := scheduleCases(context.Background(), 2, tasks, func(ctx context.Context, task caseTask) caseOutcome {
			if task.Index == 0 {
				close(first)
				<-second
			} else {
				<-first
				close(second)
			}
			return caseOutcome{Result: report.CaseResult{Status: report.Pass}}
		})
		done <- out
	}()
	select {
	case out := <-done:
		if len(out) != 2 || out[0].Index != 0 || out[1].Index != 1 || !out[0].Started || !out[1].Started {
			t.Fatalf("out=%+v", out)
		}
	case <-time.After(time.Second):
		t.Fatal("scheduler stuck")
	}
}

func TestScheduleCasesFatalDrains(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	otherStarted := make(chan struct{})
	var drained atomic.Bool
	tasks := []caseTask{{Index: 0, Policy: parallelPolicy}, {Index: 1, Policy: parallelPolicy}, {Index: 2, Policy: parallelPolicy}}
	out, _ := scheduleCases(context.Background(), 2, tasks, func(ctx context.Context, task caseTask) caseOutcome {
		if task.Index == 0 {
			<-otherStarted
			return caseOutcome{Result: report.CaseResult{Status: report.Error}}
		}
		if task.Index == 1 {
			close(otherStarted)
			<-ctx.Done()
			drained.Store(true)
		}
		return caseOutcome{Result: report.CaseResult{Status: report.Pass}}
	})
	if !drained.Load() || out[2].Started {
		t.Fatalf("did not drain/stop: %+v", out)
	}
}

func TestScheduleCasesCancellation(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	tasks := []caseTask{{Index: 0, Policy: parallelPolicy}, {Index: 1, Policy: parallelPolicy}}
	done := make(chan []caseOutcome, 1)
	go func() {
		out, _ := scheduleCases(ctx, 1, tasks, func(ctx context.Context, task caseTask) caseOutcome {
			close(started)
			<-ctx.Done()
			return caseOutcome{Result: report.CaseResult{Status: report.Error}}
		})
		done <- out
	}()
	<-started
	cancel()
	select {
	case out := <-done:
		if out[1].Started {
			t.Fatal("started after cancel")
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not drain")
	}
}

func TestCleanupFailureStopsRefillAndDrains(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	otherStarted := make(chan struct{})
	tasks := []caseTask{{Index: 0, Policy: parallelPolicy}, {Index: 1, Policy: parallelPolicy},
		{Index: 2, Policy: parallelPolicy}, {Index: 3, Policy: metadataLoadPolicy}}
	out, _ := scheduleCases(ctx, 2, tasks, func(worker context.Context, task caseTask) caseOutcome {
		ok := caseOutcome{Result: report.CaseResult{Status: report.Pass}}
		switch task.Index {
		case 0:
			<-otherStarted
			ok.CleanupErr = errors.New("helper still active")
		case 1:
			close(otherStarted)
			<-worker.Done()
		default:
			t.Errorf("started %d on a dirty session", task.Index)
		}
		return ok
	})
	if ctx.Err() != nil || out[0].CleanupErr == nil || !out[1].Started || out[2].Started || out[3].Started {
		t.Fatalf("did not drain safely: %+v", out)
	}
}
