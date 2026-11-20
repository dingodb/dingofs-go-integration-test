package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

func lockSpec(cfg environment.Config, o Options) (envlock.Spec, error) {
	s := cfg.EnvironmentLock
	if s.ID == "" {
		s.ID = os.Getenv("DINGOFS_ENVIRONMENT_ID")
	}
	if s.Directory == "" {
		s.Directory = os.Getenv("DINGOFS_ENV_LOCK_DIR")
	}
	if s.WaitTimeout == "" {
		s.WaitTimeout = "10m"
	}
	if o.LockWaitSet {
		s.WaitTimeout = o.LockWait.String()
	}
	return s, s.Validate()
}
func acquireEnvironment(ctx context.Context, cfg environment.Config, o Options, runID, action, output string) (*envlock.Lease, error) {
	s, e := lockSpec(cfg, o)
	if e != nil {
		return nil, e
	}
	task := o.TaskID
	if task == "" {
		task = runID
	}
	return envlock.Acquire(ctx, s, envlock.Owner{RunID: runID, Task: task, Action: action, Output: output}, func(state envlock.State) {
		if o.LockNotify != nil {
			o.LockNotify(fmt.Sprintf("waiting for environment %s: task=%s run=%s host=%s pid=%d started=%s", s.ID, state.Owner.Task, state.Owner.RunID, state.Owner.Host, state.Owner.PID, state.Owner.Started))
		}
	})
}
func environmentReusable(r report.Report) bool {
	if len(r.CleanupErrors) > 0 {
		return false
	}
	for _, g := range r.Groups {
		if g.State == "Quarantined" {
			return false
		}
	}
	for key, raw := range r.Environment {
		if strings.HasSuffix(key, ".filesystem") {
			var state struct {
				Status string `json:"status"`
			}
			if json.Unmarshal([]byte(raw), &state) != nil || state.Status == "retained-uncertain" || state.Status == "create-intent" || state.Status == "delete-intent" {
				return false
			}
		}
	}
	return true
}

// An unsuccessful probe shutdown leaves environment reuse unverified.
type probeCleanupError struct{ error }

func (e *probeCleanupError) Unwrap() error { return e.error }
func unsafeProbeError(err error) bool {
	var residual *executor.ResidualError
	var cleanup *probeCleanupError
	return errors.As(err, &residual) || errors.As(err, &cleanup)
}
