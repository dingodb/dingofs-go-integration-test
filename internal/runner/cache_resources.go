package runner

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func cacheSessionOptions(g environment.GroupSpec, resource cachegroup.Resource, runID, caseID, output string, timeout time.Duration) cachegroup.SessionOptions {
	cleanup := g.Lifecycle.WithDefaults().CleanupTimeout
	// Member heartbeat expiry can exceed the client's cleanup default.
	if cleanup < 2*time.Minute {
		cleanup = 2 * time.Minute
	}
	return cachegroup.SessionOptions{RunID: runID, CaseID: caseID, OutputDir: output, MDS: g.MDS, Pool: resource.Pool, Members: resource.Request.Members, InitialOnline: resource.Request.InitialOnline, Timeout: timeout, CleanupTimeout: cleanup, DiskLayout: resource.Request.DiskLayout}
}

// Cache-only groups retain the outer scheduler lease but get a fresh session per
// case. Client+cache fault scenarios are intentionally rejected by validation.
func (engine Engine) executeCacheGroup(ctx context.Context, cfg environment.Config, g environment.GroupSpec, o Options, output, runID string, pending []report.CaseResult) report.Report {
	started := time.Now()
	r := report.Report{RunID: runID, Cases: append([]report.CaseResult(nil), pending...), Environment: map[string]string{}}
	group := report.GroupResult{ResourcePolicies: resourcePolicies(g), GroupID: g.ID, SessionID: ID(), State: "Closed", Jobs: 1}
	var resource cachegroup.Resource
	valid := len(g.CacheResources) == 1
	for _, v := range g.CacheResources {
		resource = v
		valid = valid && v.Request.Mode == "isolated"
	}
	factory := engine.CacheFactory
	if factory == nil {
		factory = func(ctx context.Context, o cachegroup.SessionOptions) (cachegroup.Controller, error) {
			s, e := cachegroup.NewSession(ctx, o)
			if s == nil {
				return nil, e
			}
			return s, e
		}
	}
	reason := ""
	if !valid {
		reason = "cache-only group requires exactly one isolated resource"
		group.State = "Blocked"
		group.Errors = append(group.Errors, reason)
	}
	for i, id := range g.Cases {
		if i >= len(r.Cases) {
			break
		}
		result := &r.Cases[i]
		if result.Status == report.Skip {
			continue
		}
		result.ID, result.GroupID, result.InstanceID = id, g.ID, ID()
		result.ConcurrencyMode = string(cacheLifecyclePolicy.Mode)
		result.IsolationReason = string(cacheLifecyclePolicy.Reason)
		testCase, ok := g.LookupCase(id)
		if !ok {
			result.Status = report.Error
			result.Errors = []string{"unknown cache case"}
			group.State = "Blocked"
			continue
		}
		addCaseMetadata(result, testCase)
		caseStart := time.Now()
		timeout := o.Timeout
		if timeout <= 0 {
			timeout = 30 * time.Second
		}
		caseCtx, cancel := context.WithTimeout(ctx, timeout)
		opts := cacheSessionOptions(g, resource, runID, id, output, timeout)
		ledger, ledgerErr := check.New(testCase.Spec)
		result.SessionID = group.SessionID
		spec := executor.StartSpec{RunID: runID, SessionID: result.SessionID, InstanceID: result.InstanceID, OutputDir: output}
		caseCtx, journal, journalErr := newStepJournal(caseCtx, spec, testCase, ledger)
		err := errors.Join(ledgerErr, journalErr)
		alreadyBlocked := reason != ""
		if alreadyBlocked {
			err = errors.Join(err, errors.New(reason))
		} else {
			err = errors.Join(err, ctx.Err())
		}
		var controller cachegroup.Controller
		if err == nil {
			group.PrepareCount++
			controller, err = factory(caseCtx, opts)
			if controller == nil && err == nil {
				err = fmt.Errorf("cache factory returned no session")
			}
			if err != nil {
				err = fmt.Errorf("cache preparation: %w", err)
			}
		}
		if controller != nil {
			if sessionID := controller.Evidence().SessionID; sessionID != "" {
				result.SessionID = sessionID
			}
		}
		if journal != nil {
			journal.recorder.SessionID = result.SessionID
			journal.recorder.GroupID = g.ID
		}
		p := progressFrom(ctx)
		err = errors.Join(err, p.record(*result, false))
		dispatched := err == nil
		if dispatched {
			group.PeakJobs = 1
			err = testCase.Run(caseCtx, &cases.CaseContext{CacheControl: controller, Checks: ledger, Seed: cfg.Seed})
			checked := ledger.Finish()
			result.Status, result.Required, result.Checks, result.VerifiedBytes, result.Errors = checked.Status, checked.Required, checked.Checks, checked.VerifiedBytes, checked.Errors
		} else {
			result.Errors = nil
		}
		*result = applyCaseError(*result, err)
		if alreadyBlocked {
			result.Status = unstartedStatus(ctx.Err())
		}
		journal.finish(caseCtx, result, dispatched)
		if err == nil && result.Status == report.Error {
			// A journal may fail while persisting the final record or closing.
			err = errors.New(strings.Join(result.Errors, ", "))
		}
		cancel()
		if controller != nil {
			if result.NeedsDiagnosis() {
				result.CaptureMembers(controller.Evidence())
			}
			cleanup, cc := context.WithTimeout(context.Background(), opts.CleanupTimeout)
			cleanupErr := controller.Close(cleanup)
			cc()
			group.CloseCount++
			ev := controller.Evidence()
			result.CacheSession = &ev
			if cleanupErr == nil && ev.Quarantined {
				cleanupErr = fmt.Errorf("cache session remains quarantined: %s", ev.CleanupError)
			}
			if cleanupErr != nil {
				reason = "cache cleanup failed: " + cleanupErr.Error()
				r.CleanupErrors = append(r.CleanupErrors, reason)
				group.Errors = append(group.Errors, reason)
				group.State = "Quarantined"
				result.Status = report.Error
				result.Errors = append(result.Errors, reason)
			}
		}
		if err != nil && !alreadyBlocked {
			group.Errors = append(group.Errors, err.Error())
			// Infrastructure errors stop this group even if teardown succeeded.
			if (result.Status == report.Error || result.Status == report.Timeout || result.Status == report.CancelledStatus) && reason == "" {
				reason = "cache case failed: " + err.Error()
				if group.State != "Quarantined" {
					group.State = "Blocked"
				}
			}
		}
		result.RunDuration = time.Since(caseStart)
		if saveErr := p.record(*result, true); saveErr != nil {
			result.Status = report.Error
			result.Errors = append(result.Errors, saveErr.Error())
			group.Errors = append(group.Errors, saveErr.Error())
			reason = saveErr.Error()
		}
	}
	if group.PrepareCount == 0 && len(group.Errors) == 0 {
		group.State = "Skipped"
	}
	group.WallDuration = time.Since(started)
	r.Groups = []report.GroupResult{group}
	return r
}

type CacheResourcePlan struct {
	GroupID       string   `json:"group_id"`
	Resource      string   `json:"resource"`
	Pool          string   `json:"pool"`
	GroupName     string   `json:"group_name"`
	Members       []string `json:"members"`
	InitialOnline []string `json:"initial_online"`
	Allocated     bool     `json:"allocated"`
	Error         string   `json:"error,omitempty"`
}

func (engine Engine) planCacheResources(ctx context.Context, g environment.GroupSpec, timeout time.Duration, result *PlanReport) error {
	planner := engine.CachePlanner
	if planner == nil {
		planner = cachegroup.PlanSession
	}
	var problem error
	names := make([]string, 0, len(g.CacheResources))
	for name := range g.CacheResources {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		resource := g.CacheResources[name]
		if resource.Request.Mode != "isolated" {
			continue
		}
		item := CacheResourcePlan{GroupID: g.ID, Resource: name, Pool: resource.Pool.Name, GroupName: "PLAN-ONLY-" + name, Members: resource.Request.Members, InitialOnline: resource.Request.InitialOnline}
		err := planner(ctx, cacheSessionOptions(g, resource, "PLAN-ONLY", "PLAN-ONLY", "", timeout))
		if err != nil {
			item.Error = err.Error()
			problem = errors.Join(problem, fmt.Errorf("cache resource %s: %w", name, err))
		}
		result.CacheResources = append(result.CacheResources, item)
	}
	return problem
}
