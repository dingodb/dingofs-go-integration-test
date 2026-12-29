package external

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/fault"
	"dingofs-test/internal/report"
)

type event struct {
	At            time.Time
	Phase         fault.Phase
	Action, Error string
	StepID, Check string
	CacheSample   int        `json:",omitempty"` // one-based index into journal.Cache
	Observations  attributes `json:",omitempty"` // per-role, bounded read diagnostics
}

type journal struct {
	RaceRecovery                           *raceRecovery       `json:",omitempty"`
	ProbeIdentity                          map[string][]uint64 `json:",omitempty"`
	WeightBaseline, WeightGrowth           attributes          `json:",omitempty"`
	ReaderEvidence                         attributes          `json:",omitempty"`
	Recovery                               []recoveryRecord    `json:",omitempty"`
	HoldReason                             string              `json:",omitempty"`
	StageArchiveSHA256                     string              `json:",omitempty"`
	ReadRecoveryVerified                   bool                `json:",omitempty"`
	StartedAt, FinishedAt                  time.Time
	WorkflowReleased                       bool          `json:",omitempty"`
	Actions                                []faultAction `json:",omitempty"`
	ReferenceReleased                      bool          `json:",omitempty"`
	Inspection                             *Inspection   `json:",omitempty"`
	Group                                  report.GroupResult
	Plan                                   Plan
	OwnerRunID, ExecutionID, Status, Error string
	Events                                 []event
	Cache                                  []cachegroup.Snapshot
	ProxyHits, ProxyRetries                int
	Reads                                  []readCheck
	Writer, Reader                         []executor.Event
	Checks                                 []report.CheckResult
	clientsEvidence                        []report.ClientConfigEvidence
	ledger                                 *check.Ledger
	afterWorkload                          bool
	cacheStart                             int
	dir                                    string
}

func (j *journal) save() error {
	b, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	return report.AtomicWrite(j.dir, "fault.json", b)
}

// Resolve by check, not by elapsed step count. Recovery and cleanup can run
// immediately after an error, skipping any number of workload steps.
var phaseChecks = map[fault.Phase]string{
	fault.Precheck: "baseline", fault.Inject: "injected", fault.Active: "active-before",
	fault.Workload: "cross-client", fault.Recover: "recovered", fault.Verify: "persistence", "cleanup": "released",
}

func (j *journal) record(phase fault.Phase, action string, err error) error {
	key := phaseChecks[phase]
	if phase == fault.Workload {
		j.afterWorkload = true
	}
	if phase == fault.Active && j.afterWorkload {
		key = "active-after"
	}
	e := event{At: time.Now().UTC(), Phase: phase, Action: action, Check: key}
	for _, step := range j.Plan.Steps {
		if step.Checks[0] == key {
			e.StepID = step.ID
			break
		}
	}
	if e.StepID == "" {
		return fmt.Errorf("fault definition missing check %s", key)
	}
	if action == "intent" {
		j.cacheStart = len(j.Cache)
	}
	if action == "result" {
		if len(j.Cache) > j.cacheStart {
			e.CacheSample = len(j.Cache)
		}
		if failure := j.ledger.Bool(key, true, err == nil); failure != nil && err == nil {
			return failure
		}
	}
	if err != nil {
		e.Error = err.Error()
	}
	j.Events = append(j.Events, e)
	return j.save()
}

func (p Plan) newJournal(run, dir string) (*journal, error) {
	var required []string
	for _, step := range p.Steps {
		required = append(required, step.Checks...)
	}
	ledger, err := check.New(check.Spec{Required: required})
	if err != nil {
		return nil, err
	}
	return &journal{StartedAt: time.Now().UTC(), Plan: p, OwnerRunID: run, dir: dir, Status: "running", ledger: ledger}, nil
}

func (j *journal) finish(err error) error {
	j.FinishedAt = time.Now().UTC()
	result := j.ledger.Finish()
	j.Checks = result.Checks
	if err == nil && result.Status != report.Pass {
		err = fmt.Errorf("fault checks incomplete or failed: %s", result.Status)
	}
	j.Status = "passed"
	if err != nil {
		j.Status = "failed"
		j.Error = err.Error()
	}
	return errors.Join(err, j.save())
}

func (p Plan) Run(ctx context.Context, out string, allow, highRisk bool) (string, error) {
	return Run(ctx, []Plan{p}, out, allow, highRisk)
}

// Baseline uses the same two clients and data checks, with no injection,
// heartbeat or recovery commands and a separate result outside case coverage.
func (p Plan) Baseline(ctx context.Context, out string) (string, error) {
	if p.root == "" || p.Scene != "remote_cache_shrink_1" {
		return "", fmt.Errorf("expected env79 cache plan")
	}
	p.ID, p.Name, p.Suite = "env79-baseline", "双客户端无故障基线", "env79-baseline"
	p.Plan, p.Scene, p.PlanSHA256, p.ContractDigest, p.Target = "", "", "", "", ""
	var steps []cases.StepDefinition
	for _, s := range p.Steps {
		switch s.Checks[0] {
		case "baseline", "released":
		case "cross-client":
			s.Operation = "验证跨端读写"
		case "persistence":
			s.Operation = "复读并校验新数据"
		default:
			continue
		}
		s.After = ""
		if len(steps) > 0 {
			s.After = steps[len(steps)-1].ID
		}
		steps = append(steps, s)
	}
	p.Steps = steps
	return runBatch(ctx, []Plan{p}, out, true)
}

// The caller holds the cluster lock across all cases in the selected suite.
func (j *journal) execute(ctx context.Context, c *client) (err error) {
	marker := c.marker()
	if _, err := os.Lstat(marker); !os.IsNotExist(err) {
		return fmt.Errorf("unverified earlier fault run, inspect %s", marker)
	}
	if err = c.clean(ctx); err != nil {
		return err
	}
	c.initProgress(j.dir)
	if err = c.precheckPlan(ctx, j.Plan); err != nil {
		return err
	}
	if j.Plan.Workflow != nil {
		return j.runWorkflow(ctx, c, marker)
	}
	if j.Plan.Reference != nil {
		return j.runReference(ctx, c, marker)
	}
	if err = report.AtomicWrite(filepath.Dir(marker), filepath.Base(marker), []byte(j.dir+"\n")); err != nil {
		return err
	}
	return j.clients(ctx, c, marker)
}

func (j *journal) clients(ctx context.Context, c *client, marker string) (err error) {
	w := workload{record: j}
	defer func() {
		intent := j.record("cleanup", "intent", nil)
		probeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 90*time.Second)
		var probeErr error
		if intent == nil && !errors.Is(err, fault.ErrRecovery) {
			probeErr = w.cleanupRejectedCreate(probeCtx)
		}
		cancel()
		cleanup := errors.Join(probeErr, w.close())
		if w.session != nil {
			j.Group.State = w.session.State()
			j.clientsEvidence = w.session.ClientConfigEvidence()
			counts := w.session.LifecycleEvidence()
			j.Group.ClientLifecycle = &counts
			j.Group.ResourceJournal = filepath.Base(w.session.Journal())
		}
		if w.writer != nil {
			j.Writer = w.writer.Events()
		}
		if w.reader != nil {
			j.Reader = append(j.Reader, w.reader.Events()...)
		}
		err = errors.Join(err, intent, cleanup, j.record("cleanup", "result", cleanup))
		if marker != "" && cleanup == nil && !errors.Is(err, fault.ErrRecovery) {
			err = errors.Join(err, os.Remove(marker))
		}
	}()
	if err = w.start(ctx, j.Plan.group(c.run, j.dir)); err != nil {
		var residual *executor.ResidualError
		if w.session != nil && errors.As(err, &residual) {
			w.session.HoldCleanup(residual)
		}
		return err
	}
	if marker == "" {
		w.record = j
		for _, step := range []struct {
			phase fault.Phase
			do    func(context.Context) error
		}{
			{fault.Precheck, func(ctx context.Context) error { return w.publish(ctx, "baseline", baselineSize) }},
			{fault.Workload, w.active}, {fault.Verify, w.verifyRecovery},
		} {
			if err = j.record(step.phase, "intent", nil); err != nil {
				return err
			}
			err = step.do(ctx)
			if err = errors.Join(err, j.record(step.phase, "result", err)); err != nil {
				return err
			}
		}
		return nil
	}
	if j.Plan.rolling() {
		return j.runRolling(ctx, c, &w)
	}
	return j.scenario(ctx, c, &w)
}

func (j *journal) scenario(ctx context.Context, c *client, w *workload) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var stop func()
	w.record = j
	s := fault.Scenario{
		RecoveryTimeout: 2*c.env.Chaos.Timeout + 6*time.Minute,
		Record: func(phase fault.Phase, action string, err error) error {
			j.ExecutionID = c.id
			return j.record(phase, action, err)
		},
		Precheck: func(ctx context.Context) error {
			if err := j.waitCache(ctx, false); err != nil {
				return err
			}
			if err := w.publish(ctx, "baseline", baselineSize); err != nil {
				return err
			}
			if j.trackProbe() {
				return w.inspectProbe(ctx, "before", nil)
			}
			return nil
		},
		Inject: func(ctx context.Context) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			// After dispatch, let the bounded call return its execution ID even on
			// SIGINT. The cancelled parent will skip I/O and enter recovery.
			if err := c.transition(context.WithoutCancel(ctx), "inject", "active"); err != nil {
				return err
			}
			stop = c.renew(cancel)
			return nil
		},
		Active: func(ctx context.Context) error {
			if c.scenario.Scene == "remote_cache_shrink_1" {
				if err := j.waitCache(ctx, true); err != nil {
					return err
				}
			}
			return c.transition(ctx, "status", "active")
		},
		Workload: w.active,
		Recover: func(ctx context.Context) error {
			if stop != nil {
				stop()
			}
			if err := c.recover(ctx); err != nil {
				return err
			}
			return j.waitCache(ctx, false)
		},
		Verify: w.verifyRecovery,
	}
	if j.Plan.s3Integrity() {
		j.s3Scenario(&s, c, w)
	}
	err := s.Run(ctx)
	if err != nil && ctx.Err() == nil && j.needsGETDiagnostics() {
		// Verify is skipped on workload errors. Preserve the original failure
		// while collecting evidence after a confirmed proxy recovery.
		diag, stopDiagnostics := context.WithTimeout(ctx, 2*time.Minute)
		defer stopDiagnostics()
		err = errors.Join(err, j.diagnoseGET(diag, w.verify, w.restartReader))
	}
	return errors.Join(err, context.Cause(ctx))
}
