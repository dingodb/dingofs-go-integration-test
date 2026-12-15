package cachegroup

import (
	"context"
	"dingofs-test/internal/fault"
	"errors"
	"fmt"
)

// ProcessFaultController owns the entire inject / recover interval.
type ProcessFaultController interface {
	Controller
	RunProcessFault(context.Context, string, func(context.Context) error, func(context.Context) error) error
}

// GuardedProcessFaultController checks the requested upload window after
// verifying the member, before the fault coordinator arms recovery.
type GuardedProcessFaultController interface {
	ProcessFaultController
	RunProcessFaultWhen(context.Context, string, func(context.Context) error, func(context.Context) error, func(context.Context) error) error
}

// RunProcessFault uses only owned members of this isolated session. Its normal
// session journal remains the recovery entry point after controller failure.
func (s *Session) RunProcessFault(ctx context.Context, role string, workload, verify func(context.Context) error) error {
	return s.RunProcessFaultWhen(ctx, role, nil, workload, verify)
}
func (s *Session) RunProcessFaultWhen(ctx context.Context, role string, guard, workload, verify func(context.Context) error) error {
	state := func(ctx context.Context, running bool) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.closed {
			return fmt.Errorf("cache session closed")
		}
		if err := s.node(ctx, role, "status"); err != nil {
			return err
		}
		_, r, err := s.resource(role)
		if err != nil {
			return err
		}
		if r.Running != running {
			return fmt.Errorf("cache member %s running=%v, expected %v", role, r.Running, running)
		}
		return nil
	}
	scenario := fault.Scenario{
		Precheck: func(ctx context.Context) error {
			if err := state(ctx, true); err != nil {
				return err
			}
			if guard != nil {
				return guard(ctx)
			}
			return nil
		},
		Inject:          func(ctx context.Context) error { return s.Kill(ctx, role) },
		Active:          func(ctx context.Context) error { return state(ctx, false) },
		Workload:        workload,
		Recover:         func(ctx context.Context) error { return s.Start(ctx, role) },
		Verify:          verify,
		RecoveryTimeout: s.options.CleanupTimeout,
		Record: func(p fault.Phase, phase string, err error) error {
			s.mu.Lock()
			defer s.mu.Unlock()
			return s.record(role, "fault-"+string(p), phase, nil, err)
		},
	}
	err := scenario.Run(ctx)
	if errors.Is(err, fault.ErrRecovery) {
		s.mu.Lock()
		s.evidence.Quarantined = true
		s.evidence.CleanupError = err.Error()
		err = errors.Join(err, s.save())
		s.mu.Unlock()
	}
	return err
}
