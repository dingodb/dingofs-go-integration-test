// Package fault coordinates a single process-fault scenario. Destructive
// operations remain in ownership-checking client/cache adapters.
package fault

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Phase string

var ErrRecovery = errors.New("fault recovery is unverified")

const (
	Precheck Phase = "precheck"
	Inject   Phase = "inject"
	Active   Phase = "active"
	Workload Phase = "workload"
	Recover  Phase = "recover"
	Verify   Phase = "verify"
)

// Record must persist intent before returning. Recovery must be idempotent:
// an injection error can mean the target changed but its response was lost.
type Scenario struct {
	Precheck, Inject, Active, Workload, Recover, Verify func(context.Context) error
	Record                                              func(Phase, string, error) error
	RecoveryTimeout                                     time.Duration
}

type PhaseError struct {
	Phase Phase
	Err   error
}

func (e *PhaseError) Error() string { return fmt.Sprintf("fault %s: %v", e.Phase, e.Err) }
func (e *PhaseError) Unwrap() error { return e.Err }

func (s Scenario) step(ctx context.Context, phase Phase, fn func(context.Context) error) error {
	if err := s.Record(phase, "intent", nil); err != nil {
		return &PhaseError{phase, err}
	}
	err := fn(ctx)
	err = errors.Join(err, s.Record(phase, "result", err))
	if err != nil {
		return &PhaseError{phase, err}
	}
	return nil
}

func (s Scenario) Run(ctx context.Context) (err error) {
	if s.Precheck == nil || s.Inject == nil || s.Active == nil || s.Workload == nil || s.Recover == nil || s.Verify == nil || s.Record == nil || s.RecoveryTimeout <= 0 {
		return fmt.Errorf("fault scenario requires all phases, a durable recorder and positive recovery timeout")
	}
	if err = s.step(ctx, Precheck, s.Precheck); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	completed := false
	// Register recovery before injection, including partial failures and panics.
	defer func() {
		recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.RecoveryTimeout)
		defer cancel()
		// A broken journal must not prevent an attempted recovery.
		intentErr := s.Record(Recover, "intent", nil)
		recoverErr := s.Recover(recovery)
		recordErr := s.Record(Recover, "result", recoverErr)
		if e := errors.Join(intentErr, recoverErr, recordErr); e != nil {
			err = errors.Join(err, ErrRecovery, &PhaseError{Recover, e})
			return
		}
		if err == nil && completed {
			err = s.step(recovery, Verify, s.Verify)
		}
	}()
	if err = s.step(ctx, Inject, s.Inject); err != nil {
		return err
	}
	if err = s.step(ctx, Active, s.Active); err != nil {
		return err
	}
	if err = s.step(ctx, Workload, s.Workload); err != nil {
		return err
	}
	// Detect a fault that disappeared before the observation window ended.
	err = s.step(ctx, Active, s.Active)
	completed = err == nil
	return err
}
