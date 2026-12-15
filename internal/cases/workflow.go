package cases

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"slices"
)

// Each invocation gets a fresh runner so handles, snapshots and expected data
// cannot leak across case instances, even when the same case runs concurrently.
type workflowRun func(context.Context, StepDefinition) error
type workflowStep struct {
	Operation string
	Checks    []string
}
type caseWorkflow struct {
	tags  []string
	steps []workflowStep
	build func(*CaseContext) workflowRun
}

var workflows = map[string]caseWorkflow{}

func registerWorkflow(id string, tags []string, steps []workflowStep, build func(*CaseContext) workflowRun) {
	if _, exists := workflows[id]; exists || id == "" || len(steps) == 0 || build == nil {
		panic("invalid or duplicate workflow: " + id)
	}
	workflows[id] = caseWorkflow{tags, steps, build}
}
func (w caseWorkflow) validate(d CaseDefinition) error {
	if len(d.Steps) != len(w.steps) {
		return fmt.Errorf("%s requires %d executable steps", d.ID, len(w.steps))
	}
	for i, s := range d.Steps {
		want := w.steps[i]
		if s.Operation != want.Operation || s.Generation != 0 || !slices.Equal(s.Checks, want.Checks) {
			return fmt.Errorf("step %s requires operation %q and its ordered checks", s.ID, want.Operation)
		}
	}
	_, err := validateParameters(d)
	return err
}

// onWorkflowEnd installs per-invocation cleanup for resources that span steps.
func (c *CaseContext) onWorkflowEnd(f func() error) {
	c.workflowCleanup = append(c.workflowCleanup, f)
}
func (c *CaseContext) finishWorkflow() error {
	var err error
	for i := len(c.workflowCleanup) - 1; i >= 0; i-- {
		err = errors.Join(err, c.workflowCleanup[i]())
	}
	c.workflowCleanup = nil
	return err
}

type workflowBegin = func(string) (context.Context, error)

// workflowPhases keeps native local variables and defers alive between YAML
// steps. begin yields before each phase does IO. Only the matching YAML
// operation can resume it, with that operation's trace and cancellation context.
func workflowPhases(c *CaseContext, body func(context.Context, workflowBegin) error) workflowRun {
	var active context.Context
	var result error
	var pending string
	var started, suspended bool
	stopped := errors.New("workflow stopped before next phase")
	next, stop := iter.Pull(func(yield func(string) bool) {
		result = body(active, func(operation string) (context.Context, error) {
			if !yield(operation) {
				return active, stopped
			}
			return active, active.Err()
		})
	})
	c.onWorkflowEnd(func() error {
		stop()
		if suspended {
			return withoutStop(result, stopped)
		}
		return nil
	})
	return func(ctx context.Context, step StepDefinition) error {
		active = ctx
		if !started {
			started = true
			pending, suspended = next()
		}
		if !suspended {
			return errors.Join(fmt.Errorf("workflow ended before operation %q", step.Operation), result)
		}
		if pending != step.Operation {
			return fmt.Errorf("workflow awaiting %q, got %q", pending, step.Operation)
		}
		pending, suspended = next()
		if c.workflowLast && suspended {
			return fmt.Errorf("operation %q is absent from the YAML", pending)
		}
		return result
	}
}

// A stopped phase may have deferred a release that also failed. Keep that
// failure when removing the private signal used to unwind the native stack.
func withoutStop(err, stop error) error {
	if err == stop {
		return nil
	}
	if !errors.Is(err, stop) {
		return err
	}
	if multi, ok := err.(interface{ Unwrap() []error }); ok {
		var remaining []error
		for _, part := range multi.Unwrap() {
			remaining = append(remaining, withoutStop(part, stop))
		}
		return errors.Join(remaining...)
	}
	return withoutStop(errors.Unwrap(err), stop)
}
