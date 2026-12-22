package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

type onStepKey struct{}
type stepGroupKey struct{}

// Group workers share the terminal sink, while each case owns its journal.
func withStepHook(ctx context.Context, hook func(steptrace.Record)) context.Context {
	if hook == nil {
		return ctx
	}
	var mu sync.Mutex
	return context.WithValue(ctx, onStepKey{}, func(r steptrace.Record) {
		mu.Lock()
		defer mu.Unlock()
		hook(r)
	})
}

type stepJournal struct {
	recorder *steptrace.Recorder
	plan     cases.CaseDefinition
	file     *os.File
	hook     func(steptrace.Record)
	notified map[string]bool
}

func newStepJournal(ctx context.Context, spec executor.StartSpec, tc cases.Case, l *check.Ledger) (context.Context, *stepJournal, error) {
	if tc.Definition.Version != 2 {
		return ctx, nil, nil
	}
	groupID, _ := ctx.Value(stepGroupKey{}).(string)
	recorder := &steptrace.Recorder{
		Identity: steptrace.Identity{GroupID: groupID, RunID: spec.RunID, InstanceID: spec.InstanceID, SessionID: spec.SessionID, CaseID: tc.ID},
		Classify: func(err error) string { return string(applyCaseError(report.CaseResult{}, err).Status) },
	}
	if l != nil {
		recorder.Checks = l.StepChecks
	}
	hook, _ := ctx.Value(onStepKey{}).(func(steptrace.Record))
	j := &stepJournal{recorder: recorder, plan: tc.Definition, hook: hook}
	if hook != nil {
		j.notified = make(map[string]bool)
	}
	ctx = steptrace.WithRecorder(ctx, recorder)
	if spec.OutputDir != "" {
		if !posix.SafeName(spec.InstanceID) {
			return ctx, j, fmt.Errorf("invalid step journal instance %q", spec.InstanceID)
		}
		var err error
		j.file, err = os.OpenFile(filepath.Join(spec.OutputDir, spec.InstanceID+"-steps.jsonl"), os.O_CREATE|os.O_EXCL|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return ctx, j, fmt.Errorf("create step journal: %w", err)
		}
	}
	recorder.Emit = func(r steptrace.Record) error {
		if j.file != nil {
			err := json.NewEncoder(j.file).Encode(r)
			if err == nil {
				err = j.file.Sync()
			}
			if err != nil {
				return fmt.Errorf("record step %s %s: %w", r.ID, r.Status, err)
			}
		}
		if hook != nil {
			hook(r)
			if r.Status != "START" {
				j.notified[r.ID] = true
			}
		}
		return nil
	}
	return ctx, j, nil
}
func (j *stepJournal) finish(ctx context.Context, r *report.CaseResult, dispatched bool) {
	if j == nil {
		return
	}
	seen := map[string]bool{}
	for _, rec := range j.recorder.Snapshot() {
		if rec.ParentID == "" {
			seen[rec.ID] = true
		}
	}
	for i, s := range j.plan.Steps {
		if seen[s.ID] {
			continue
		}
		info := j.plan.StepInfo(i)
		if dispatched {
			_ = steptrace.Missing(ctx, info)
		} else {
			reason := "case setup failed before dispatch"
			if len(r.Errors) > 0 {
				reason += ": " + r.Errors[0]
			}
			_ = steptrace.NotRun(ctx, info, reason)
		}
	}
	r.StepExecutions = j.recorder.Snapshot()
	for _, rec := range r.StepExecutions {
		if j.hook != nil && !j.notified[rec.ID] {
			j.hook(rec)
		}
		if r.Status == report.Fail || r.Status == report.Error || rec.Status == "PASS" {
			continue
		}
		switch rec.Status {
		case "FAIL":
			r.Status = report.Fail
		case "ERROR":
			r.Status = report.Error
		default:
			if r.Status != report.Pass {
				continue
			}
			r.Status = report.Inconclusive
		}
		r.Errors = append(r.Errors, fmt.Sprintf("step %s: %s", rec.ID, rec.Status))
	}
	err := j.recorder.Err()
	if j.file != nil {
		r.StepJournal = filepath.Base(j.file.Name())
		err = errors.Join(err, j.file.Close())
	}
	if err != nil {
		r.Status = report.Error
		r.Errors = append(r.Errors, err.Error())
	}
}

// Called only after preflight has failed or the scheduler has joined every worker.
// Scheduled cases receive an instance ID in applyCaseOutcomes, including failed ones.
// Keep selection placeholders untouched until one of these terminal boundaries.
func finishPendingSteps(ctx context.Context, draft *cases.Draft, runID string, selected []report.CaseResult, preflightReason string) {
	hook, _ := ctx.Value(onStepKey{}).(func(steptrace.Record))
	for i := range selected {
		c := &selected[i]
		if c.CaseDefinitionVersion != 2 || c.InstanceID != "" || len(c.StepExecutions) > 0 {
			continue
		}
		tc, ok := draft.Lookup(c.ID)
		if !ok {
			continue
		}
		reason := preflightReason
		if c.SkipReason != "" {
			reason = c.SkipReason
		} else if reason == "" {
			reason = strings.Join(c.Errors, ", ")
		}
		if reason == "" {
			continue
		}
		for index := range tc.Definition.Steps {
			rec := steptrace.Record{Identity: steptrace.Identity{RunID: runID, GroupID: c.GroupID, SessionID: c.SessionID, CaseID: c.ID}, Info: tc.Definition.StepInfo(index), At: time.Now().UTC(), Status: "NOT_RUN", Detail: reason}
			c.StepExecutions = append(c.StepExecutions, rec)
			if hook != nil {
				hook(rec)
			}
		}
	}
}
