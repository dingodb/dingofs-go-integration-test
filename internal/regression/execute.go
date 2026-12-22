package regression

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"dingofs-test/internal/envlock"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

type Request struct {
	OnControllerStart  func(id string, started time.Time)
	OnControllerResult func(Summary, Plan, []Attempt, string)
	AllowDiskFixture   bool
	Resume             string
	Options            runner.Options
	RetryFailed        bool
}
type engine struct {
	db      *store
	state   *State
	request Request
	log     io.Writer
	run     func(context.Context, runner.Options) (report.Report, error)
}

func Execute(ctx context.Context, q Request, out, log io.Writer) (int, error) {
	binary, err := hashFile(q.Options.HelperPath)
	if err != nil {
		return 2, err
	}
	var s State
	var plan Plan
	if q.Resume == "" {
		plan, err = Build(ctx, q.Options.RunFile, q.Options.EnvironmentPath)
		if err != nil {
			return 2, err
		}
		if err = plan.lock.Validate(); err != nil {
			return 2, err
		}
	}
	db, err := open(q.Resume)
	if err != nil {
		return 2, err
	}
	defer db.lock.Close()
	if q.Resume != "" {
		s, err = db.load()
		if err != nil {
			return 2, err
		}
		if s.Binary != binary {
			return 2, errors.New("runner binary changed since regression started")
		}
		plan, err = Build(ctx, s.Plan.RunFile, s.Plan.Environment)
		if err != nil {
			return 2, err
		}
		if s.Directory != plan.lock.Location() || plan.Fingerprint() != s.Fingerprint {
			return 2, errors.New("plan, inputs or environment lock directory changed since regression started")
		}
	} else {
		if err := plan.saveReleaseInputs(db.dir); err != nil {
			return 2, err
		}
		s = State{Version: 1, ID: filepath.Base(db.dir), Directory: plan.lock.Location(), Binary: binary, Fingerprint: plan.Fingerprint(), Started: time.Now().UTC()}
	}
	s.Plan = plan
	if q.Options.LockWaitSet {
		s.Plan.lock.WaitTimeout = q.Options.LockWait.String()
	}
	if err = s.Plan.lock.Validate(); err != nil {
		return 2, err
	}
	if q.OnControllerStart != nil {
		q.OnControllerStart(s.ID, s.Started)
	}
	fmt.Fprintf(log, "regression_id=%s output=%s\n", s.ID, db.dir)
	e := engine{db: db, state: &s, request: q, log: log, run: runner.Run}
	s.Cancelled = false
	s.Problem = ""
	if err = e.reconcile(); err != nil {
		return 2, err
	}
	s.Ended = time.Time{}
	if err = e.save(); err != nil {
		return 2, err
	}
	err = e.runBatches(ctx)
	if problem := s.verifyController(); problem != nil {
		err = errors.Join(err, problem)
	}
	if ctx.Err() != nil {
		s.Cancelled = true
		if err == nil {
			err = ctx.Err()
		}
	}
	if s.Cancelled && err == nil {
		err = errors.New("child execution cancelled")
	}
	if err != nil {
		s.Problem = err.Error()
	}
	s.Ended = time.Now().UTC()
	if problem := e.save(); problem != nil {
		return 2, errors.Join(err, problem)
	}
	summary := s.summary()
	if q.OnControllerResult != nil {
		q.OnControllerResult(summary, s.Plan, s.Attempts, db.dir)
	}
	if scope := plan.Release; scope != nil {
		fmt.Fprintf(out, "发布必测 %d 项 · 通过 %d 项 · 单列 %d 项诊断、%d 项能力缺口（均未计通过）\n", plan.Tasks, summary.Statuses[report.Pass], scope.Diagnostics, scope.Gaps)
	}
	fmt.Fprintf(out, "首轮实际启动 %d/%d 项 · 首轮通过 %d 项 · 补测后通过 %d 项 · 回收未确认 %d 次\n", summary.FirstExecuted, plan.Tasks, summary.First[report.Pass], summary.Recovered, summary.CleanupProblems)
	sc := summary.Scenarios
	fmt.Fprintf(out, "回归 %s · 已启动 %d/%d 个测试用例 · %d/%d 个测试场景 · 未匹配规则的失败 %d · 已知失败 %d · 未决 %d（阻塞 %d） · 诊断 %d · 清理未确认 %d\n报告 %s/report.html\n", s.ID, sc.ExecutedCases, sc.Cases, sc.Executed, sc.Total, sc.NewFailures, sc.KnownFailures, sc.Unresolved, sc.AssertionStatuses[report.Blocked], sc.Observations, summary.CleanupProblems, db.dir)
	return summary.ExitCode, err
}

func (e *engine) save() error {
	if err := e.db.write(e.state); err != nil {
		return err
	}
	return e.state.publish(e.db.dir)
}

// If the child finished just before the parent died, import its final report.
// Never accept a startup snapshot as a successful child.
func (e *engine) reconcile() error {
	s := e.state
	if len(s.Attempts) == 0 {
		return nil
	}
	a := &s.Attempts[len(s.Attempts)-1]
	if !a.Ended.IsZero() {
		return nil
	}
	if a.Path != "" {
		data, err := os.ReadFile(a.Path)
		var r report.Report
		if err == nil && json.Unmarshal(data, &r) == nil && !r.FinishedAt.IsZero() && (a.RunID == "" || r.RunID == a.RunID) {
			s.record(a, r, nil)
			if err := s.verifyController(); err != nil {
				a.Cleanup = "unverified"
				a.Problem = err.Error()
			}
			return e.db.write(s)
		}
	}
	a.Path = ""
	a.finish(report.CancelledStatus, "previous controller stopped before final report")
	a.Cleanup = "interrupted"
	return e.db.write(s)
}

func pending(b Batch, last []Result, retryFailed bool) []int {
	var next []int
	for j, t := range b.Tasks {
		if t.Unsupported != "" || last[j].previousFailure && (!retryFailed || last[j].Known != "") {
			continue
		}
		switch last[j].Status {
		case report.Pass, report.Observed:
			continue
		case report.Fail:
			if !retryFailed || last[j].Known != "" {
				continue
			}
		}
		next = append(next, j)
	}
	return next
}

func (e *engine) runBatches(ctx context.Context) error {
	s := e.state
	kind := "initial"
	if e.request.Resume != "" {
		kind = "resume"
		// An imported cancellation remains on the original attempt. Once a
		// missing task is dispatched, cancellation refers to this invocation.
		if s.Cancelled {
			for i, b := range s.Plan.Batches {
				if len(pending(b, s.latest(i+1), e.request.RetryFailed)) != 0 {
					s.Cancelled = false
					break
				}
			}
		}
	}
	var stop string
	for i, b := range s.Plan.Batches {
		if err := ctx.Err(); err != nil {
			return err
		}
		next := pending(b, s.latest(i+1), e.request.RetryFailed)
		if len(next) == 0 {
			continue
		}
		grant := e.request.Options
		reason := stop
		if b.Fault && !grant.AllowProcessFault {
			reason = "requires --allow-process-fault"
		}
		if b.DiskFixture && !e.request.AllowDiskFixture {
			reason = "requires --allow-disk-fixture"
		}
		if b.Control && !grant.AllowFilesystemControl {
			reason = "requires --allow-filesystem-control"
		}
		for n := 0; len(next) > 0; n++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			if n > 0 {
				select {
				case <-time.After(time.Duration(n) * time.Second):
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			if reason == "" {
				lock, err := envlock.StatusContext(ctx, s.Plan.lock)
				if err != nil {
					return err
				}
				if !lock.Held && lock.Status != "ready" {
					stop = fmt.Sprintf("environment %s requires verification after %s (%s)", lock.EnvironmentID, lock.Owner.RunID, lock.Status)
					reason = stop
				}
			}
			k := kind
			if n > 0 {
				k = "retry"
			}
			s.Attempts = append(s.Attempts, Attempt{Batch: i + 1, Kind: k, Indices: next, Started: time.Now().UTC(), Cleanup: "not-started"})
			a := &s.Attempts[len(s.Attempts)-1]
			fmt.Fprintf(e.log, "[%d/%d] %s %s/%s · %s · %d tasks\n", a.Batch, len(s.Plan.Batches), b.Route, filepath.Base(b.Config), b.Suite, k, len(next))
			if reason != "" {
				a.finish(report.Blocked, reason)
			} else {
				if err := e.dispatch(ctx, b, a); err != nil {
					return err
				}
				if a.Cleanup == "unverified" {
					stop = "environment cleanup unverified after " + a.RunID
				}
			}
			if err := e.save(); err != nil {
				return err
			}
			if n >= s.Plan.Retries || stop != "" {
				break
			}
			next = nil
			for j, v := range a.Results {
				if v.Retry {
					next = append(next, a.Indices[j])
				}
			}
		}
	}
	return nil
}

func (e *engine) dispatch(ctx context.Context, b Batch, a *Attempt) error {
	s := e.state
	grant := e.request.Options
	o := b.options()
	o.ExecutionID = s.ID
	o.AttemptKind = a.Kind
	o.Batch = a.Batch
	o.Batches = len(s.Plan.Batches)
	o.TaskID = grant.TaskID
	if o.TaskID == "" {
		o.TaskID = "regression-" + s.ID
	}
	o.HelperPath = grant.HelperPath
	o.LockWait = grant.LockWait
	o.LockWaitSet = grant.LockWaitSet
	o.OnStep = grant.OnStep
	o.LockNotify = grant.LockNotify
	o.ClientNotify = grant.ClientNotify
	o.OnRunDirectoryCreated = grant.OnRunDirectoryCreated
	o.ReportContext = s.Plan.annotations
	o.ExpectedDigest = b.Digest
	o.AllowDiskFixture = b.DiskFixture && e.request.AllowDiskFixture
	o.AllowProcessFault = b.Fault && grant.AllowProcessFault
	o.AllowFilesystemControl = b.Control && grant.AllowFilesystemControl
	if a.Kind != "initial" || len(a.Indices) != len(b.Tasks) {
		last := s.latest(a.Batch)
		o.StrictCoverage = false
		for _, j := range a.Indices {
			ref := b.Tasks[j].TaskRef
			ref.Slot = last[j].Slot
			o.ResumeTasks = append(o.ResumeTasks, ref)
		}
	}
	// A failed checkpoint write must stop the child before it acquires resources.
	o.BeforeAcquire = func(id, dir string) error {
		a.RunID = id
		a.Path = filepath.Join(dir, "report.json")
		return e.db.write(s)
	}
	if err := e.db.write(s); err != nil {
		return err
	}
	if b.Controller != "" {
		return e.remote(ctx, b, a, o)
	}
	r, runErr := e.run(ctx, o)
	s.record(a, r, runErr)
	return nil
}

// A node-local worker can finish before the controller has committed release.
// A resume with no pending tasks must still detect a stale outer lease.
func (s *State) verifyController() error {
	state, err := envlock.Status(s.Plan.lock)
	if err != nil {
		return err
	}
	if state.Status == "ready" {
		return nil
	}
	for i := len(s.Attempts) - 1; i >= 0; i-- {
		a := &s.Attempts[i]
		if state.Owner.RunID != "" && (state.Owner.RunID == a.LockOwner || state.Owner.RunID == a.RunID) {
			a.Cleanup = "unverified"
			return fmt.Errorf("controller lock %s %s requires verification", state.Owner.RunID, state.Status)
		}
	}
	if !state.Held {
		return fmt.Errorf("environment %s requires verification after %s (%s)", state.EnvironmentID, state.Owner.RunID, state.Status)
	}
	return nil
}
