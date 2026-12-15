package runner

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"time"
)

type caseTask struct {
	Index      int
	Case       cases.Case
	InstanceID string
	Policy     casePolicy
}

type caseOutcome struct {
	NotStartedCause error
	Index           int
	Started         bool
	Policy          casePolicy
	QueueDuration   time.Duration
	RunDuration     time.Duration
	Result          report.CaseResult
	Events          map[string][]executor.Event
	ArtifactErr     error
	CleanupErr      error
	SafetyErr       error
	InstanceID      string
}

func fatalCase(out caseOutcome) bool {
	return out.Result.Status == report.Error || out.Result.Status == report.Timeout || out.Result.Status == report.CancelledStatus || out.CleanupErr != nil || out.SafetyErr != nil
}

func scheduleCases(ctx context.Context, jobs int, tasks []caseTask, execute func(context.Context, caseTask) caseOutcome) ([]caseOutcome, int) {
	outcomes := make([]caseOutcome, len(tasks))
	for i, task := range tasks {
		outcomes[i] = caseOutcome{Index: task.Index, InstanceID: task.InstanceID}
	}
	if jobs < 1 {
		jobs = 1
	}
	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	queuedAt := time.Now()
	peak := 0
	type completion struct {
		position int
		outcome  caseOutcome
	}
	done := make(chan completion, jobs)
	run := func(position int) {
		task := tasks[position]
		if workCtx.Err() != nil {
			done <- completion{position, caseOutcome{Index: task.Index, InstanceID: task.InstanceID}}
			return
		}
		queueDuration := time.Since(queuedAt)
		start := time.Now()
		out := execute(workCtx, task)
		// Stop refilling slots even if an earlier successful completion is
		// still ahead of this cleanup/safety failure in the queue.
		if fatalCase(out) {
			cancel()
		}
		out.Index, out.InstanceID, out.Policy, out.Started = task.Index, task.InstanceID, task.Policy, true
		out.QueueDuration, out.RunDuration = queueDuration, time.Since(start)
		done <- completion{position, out}
	}
	for cursor := 0; cursor < len(tasks) && workCtx.Err() == nil; {
		if tasks[cursor].Policy.Mode != parallelMode {
			run(cursor)
			completed := <-done
			outcomes[completed.position] = completed.outcome
			if peak < 1 {
				peak = 1
			}
			cursor++
			continue
		}
		end := cursor
		for end < len(tasks) && tasks[end].Policy.Mode == parallelMode {
			end++
		}
		active := 0
		for cursor < end || active > 0 {
			for cursor < end && active < jobs && workCtx.Err() == nil {
				go run(cursor)
				cursor++
				active++
				if active > peak {
					peak = active
				}
			}
			if active == 0 {
				break
			}
			// Parent cancellation propagates to workCtx. Drain every dispatched
			// worker before a barrier or session close, even on cancellation.
			completed := <-done
			active--
			outcomes[completed.position] = completed.outcome
		}
	}
	if cause := ctx.Err(); cause != nil {
		for i := range outcomes {
			if !outcomes[i].Started {
				outcomes[i].NotStartedCause = cause
			}
		}
	}
	return outcomes, peak
}
