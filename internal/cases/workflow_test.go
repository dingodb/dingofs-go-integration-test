package cases

import (
	"context"
	"errors"
	"testing"
)

func TestInterruptedWorkflowReleasesHandleAndReportsCleanupError(t *testing.T) {
	c := &CaseContext{}
	release := errors.New("release failed")
	touched := false
	run := workflowPhases(c, func(ctx context.Context, begin workflowBegin) (err error) {
		if _, err = begin("open"); err != nil {
			return err
		}
		defer func() { err = errors.Join(err, release) }()
		if _, err = begin("read"); err != nil {
			return err
		}
		touched = true
		return nil
	})
	if err := run(context.Background(), StepDefinition{Operation: "open"}); err != nil {
		t.Fatal(err)
	}
	if err := c.finishWorkflow(); !errors.Is(err, release) || touched {
		t.Fatalf("cleanup=%v next phase executed=%t", err, touched)
	}
}
