package environment

import (
	"context"
	"dingofs-test/internal/fault"
	"errors"
	"fmt"
)

// RunWriterFault preserves the writer's cache on restart. Workload and Verify
// must resolve current session resources rather than retain old client handles.
func (s *Session) RunWriterFault(ctx context.Context, workload, verify func(context.Context) error) error {
	scenario := fault.Scenario{
		Precheck: func(context.Context) error {
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.closed || s.state != "Running" || s.spec.Mode != "managed" || s.holdErr != nil || s.writerCrashed {
				return fmt.Errorf("writer fault requires healthy managed session")
			}
			return nil
		},
		Inject: s.CrashWriter,
		Active: func(context.Context) error {
			s.mu.Lock()
			defer s.mu.Unlock()
			if !s.writerCrashed {
				return fmt.Errorf("writer crash not confirmed")
			}
			return nil
		},
		Workload:        workload,
		Recover:         s.RestartReusingWriterCache,
		Verify:          verify,
		RecoveryTimeout: s.spec.Lifecycle.WithDefaults().CleanupTimeout,
		Record: func(p fault.Phase, phase string, failure error) error {
			s.mu.Lock()
			defer s.mu.Unlock()
			return s.recordError("fault-"+string(p)+"-"+phase, Resource{}, failure)
		},
	}
	err := scenario.Run(ctx)
	if errors.Is(err, fault.ErrRecovery) {
		s.HoldCleanup(err)
	}
	return err
}
