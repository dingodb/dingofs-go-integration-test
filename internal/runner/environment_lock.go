package runner

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/evidence"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"fmt"
	"os"
)

func lockSpec(cfg environment.Config, o Options) (envlock.Spec, error) {
	s := cfg.EnvironmentLock
	if s.ID == "" {
		s.ID = os.Getenv("DINGOFS_ENVIRONMENT_ID")
	}
	if o.WorkerGuardDir != "" {
		if s.Remote != nil || s.Directory != "" {
			return s, fmt.Errorf("expected local worker inventory")
		}
		s.Directory = o.WorkerGuardDir
	} else {
		s = config.ResolveID(s)
	}
	if s.WaitTimeout == "" {
		s.WaitTimeout = "10m"
	}
	if o.LockWaitSet {
		s.WaitTimeout = o.LockWait.String()
	}
	return s, s.Validate()
}

// For a cross-site development run keep both leases through cleanup. The
// primary lease always identifies the execution site in the existing report.
type environmentLease struct {
	*envlock.Lease
	service *envlock.Lease
}

func (l *environmentLease) Guard(ctx context.Context) (context.Context, context.CancelFunc) {
	ctx, stop := l.Lease.Guard(ctx)
	if l.service == nil {
		return ctx, stop
	}
	ctx, stopService := l.service.Guard(ctx)
	return ctx, func() { stopService(); stop() }
}
func (l *environmentLease) Close(safe bool, reason string) error {
	err := l.Lease.Close(safe, reason)
	if l.service != nil {
		err = errors.Join(err, l.service.Close(safe, reason))
	}
	return err
}

func acquireEnvironment(ctx context.Context, cfg environment.Config, o Options, runID, action, output string, tracker *recoveryTracker) (*environmentLease, error) {
	s, e := lockSpec(cfg, o)
	if e != nil {
		return nil, e
	}
	task := o.TaskID
	if task == "" {
		task = runID
	}
	var verify envlock.Verify
	if tracker != nil {
		verify = tracker.verify
	}
	owner := envlock.Owner{RunID: runID, Task: task, Action: action, Output: output}
	notify := func(state envlock.State) {
		if o.LockNotify != nil {
			id := state.EnvironmentID
			if id == "" {
				id = s.ID
			}
			if o.DevTarget != nil && s.WaitTimeout == "0s" {
				o.LockNotify(fmt.Sprintf("环境 %s %s，任务 %s，运行 %s。请稍后重试或指定 --lock-wait。", id, state.Usage(), state.Owner.Task, state.Owner.RunID))
				return
			}
			o.LockNotify(fmt.Sprintf("waiting for environment %s: task=%s run=%s host=%s pid=%d started=%s", id, state.Owner.Task, state.Owner.RunID, state.Owner.Host, state.Owner.PID, state.Owner.Started))
		}
	}
	if tracker == nil && sharedSelfTest(cfg, o) {
		l, err := envlock.AcquireShared(ctx, s, owner, notify)
		if err != nil {
			return nil, err
		}
		return &environmentLease{Lease: l}, nil
	}
	if o.DevTarget == nil || o.DevTarget.Service == nil || envlock.SiteID(o.DevTarget.Service.ID) == envlock.SiteID(s.ID) {
		l, err := envlock.AcquireWithRecovery(ctx, s, owner, notify, verify)
		if err != nil {
			return nil, err
		}
		return &environmentLease{Lease: l}, nil
	}
	return acquirePair(ctx, s, *o.DevTarget.Service, owner, notify)
}

func acquirePair(ctx context.Context, execution, service envlock.Spec, owner envlock.Owner, notify func(envlock.State)) (*environmentLease, error) {
	service.WaitTimeout = execution.WaitTimeout
	first, second := execution, service
	if envlock.SiteID(first.ID) > envlock.SiteID(second.ID) {
		first, second = second, first
	}
	a, err := envlock.Acquire(ctx, first, owner, notify)
	if err != nil {
		return nil, fmt.Errorf("environment %s: %w", first.ID, err)
	}
	wait, cancel := a.Guard(ctx)
	defer cancel()
	b, err := envlock.Acquire(wait, second, owner, notify)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("environment %s: %w", second.ID, err), a.Close(true, ""))
	}
	if first.ID == service.ID {
		a, b = b, a
	}
	return &environmentLease{Lease: a, service: b}, nil
}
func environmentReusable(r report.Report) bool {
	return len(r.CleanupErrors) == 0 && evidence.Resources(r) == nil
}

// An unsuccessful probe shutdown leaves environment reuse unverified.
type probeCleanupError struct{ error }

func (e *probeCleanupError) Unwrap() error { return e.error }
func unsafeProbeError(err error) bool {
	var residual *executor.ResidualError
	var cleanup *probeCleanupError
	return errors.As(err, &residual) || errors.As(err, &cleanup)
}

// Only reviewed devtest cases using run-scoped paths on borrowed mounts may
// overlap across controllers. Parallel within a batch alone is insufficient.
func sharedSelfTest(cfg environment.Config, o Options) bool {
	if o.DevTarget == nil || !o.DevTarget.Attached() || cfg.Preparation != nil || len(cfg.Groups) == 0 ||
		o.AllowProcessFault || o.AllowFilesystemControl || o.AllowDiskFixture || o.Upgrade || o.AutoRecover || cfg.PriorReport != nil {
		return false
	}
	for _, g := range cfg.Groups {
		if g.Mode != "attached" || len(g.Cases) == 0 || len(g.Clients) == 0 || g.MutableTestFilesystem || len(g.CacheResources) > 0 || g.AllowNonDingoFS {
			return false
		}
		for _, id := range g.Cases {
			switch id {
			case "fs.smoke", "data.overwrite", "data.overwrite_visibility", "data.fsync_visibility", "data.truncate_visibility", "data.unlink_recreate_visibility", "meta.rename_visibility", "data.close_to_open_visibility":
				c, ok := cases.Lookup(id)
				if !ok || c.Definition.Version != 2 || policyFor(c) != parallelPolicy {
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}
