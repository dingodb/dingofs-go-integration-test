package fault

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestScenarioOrderAndRecoveryFailure(t *testing.T) {
	for _, failRecovery := range []bool{false, true} {
		var phases []Phase
		step := func(p Phase) func(context.Context) error {
			return func(context.Context) error {
				phases = append(phases, p)
				if p == Recover && failRecovery {
					return errors.New("restart failed")
				}
				return nil
			}
		}
		s := Scenario{Precheck: step(Precheck), Inject: step(Inject), Active: step(Active), Workload: step(Workload), Recover: step(Recover), Verify: step(Verify), RecoveryTimeout: time.Second, Record: func(Phase, string, error) error { return nil }}
		err := s.Run(context.Background())
		want := []Phase{Precheck, Inject, Active, Workload, Active, Recover}
		if !failRecovery {
			want = append(want, Verify)
		}
		if !reflect.DeepEqual(phases, want) || errors.Is(err, ErrRecovery) != failRecovery || (!failRecovery && err != nil) {
			t.Fatalf("phases=%v want=%v err=%v", phases, want, err)
		}
	}
}

func TestPanicStillRecoversWithoutVerification(t *testing.T) {
	var recovered, verified bool
	ok := func(context.Context) error { return nil }
	s := Scenario{Precheck: ok, Inject: ok, Active: ok, Workload: func(context.Context) error { panic("workload") }, Recover: func(context.Context) error { recovered = true; return nil }, Verify: func(context.Context) error { verified = true; return nil }, RecoveryTimeout: time.Second, Record: func(Phase, string, error) error { return nil }}
	defer func() {
		if p := recover(); p != "workload" || !recovered || verified {
			t.Fatalf("panic=%v recovered=%v verified=%v", p, recovered, verified)
		}
	}()
	_ = s.Run(context.Background())
}

func TestRecoverySurvivesCancellationAndInjectionFailure(t *testing.T) {
	for _, cancelDuring := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		var recovered, verified bool
		ok := func(context.Context) error { return nil }
		s := Scenario{Precheck: ok, Active: ok, Workload: ok, RecoveryTimeout: time.Second,
			Record: func(Phase, string, error) error { return nil },
			Inject: func(context.Context) error {
				if cancelDuring {
					cancel()
					return context.Canceled
				}
				return errors.New("lost response")
			},
			Recover: func(ctx context.Context) error { recovered = true; return ctx.Err() },
			Verify:  func(context.Context) error { verified = true; return nil },
		}
		err := s.Run(ctx)
		cancel()
		if err == nil || !recovered || verified {
			t.Fatalf("err=%v recovered=%v verified=%v", err, recovered, verified)
		}
	}
}

func TestIntentFailurePreventsInjectionButNotRecovery(t *testing.T) {
	var injected, recovered bool
	ok := func(context.Context) error { return nil }
	s := Scenario{Precheck: ok, Active: ok, Workload: ok, Verify: ok, RecoveryTimeout: time.Second,
		Inject:  func(context.Context) error { injected = true; return nil },
		Recover: func(context.Context) error { recovered = true; return nil },
		Record: func(p Phase, state string, _ error) error {
			if state == "intent" && p != Precheck {
				return errors.New("disk full")
			}
			return nil
		},
	}
	if err := s.Run(context.Background()); err == nil || injected || !recovered {
		t.Fatalf("err=%v injected=%v recovered=%v", err, injected, recovered)
	}
}
