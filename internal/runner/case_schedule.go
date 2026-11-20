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
	Index         int
	Started       bool
	Policy        casePolicy
	QueueDuration time.Duration
	RunDuration   time.Duration
	Result        report.CaseResult
	Events        map[string][]executor.Event
	CleanupErr    error
	SafetyErr     error
	InstanceID    string
}

func fatalCase(out caseOutcome) bool {
	return out.Result.Status == report.Error || out.CleanupErr != nil || out.SafetyErr != nil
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
		queueDuration := time.Since(queuedAt)
		start := time.Now()
		out := execute(workCtx, task)
		out.Index, out.InstanceID, out.Policy, out.Started = task.Index, task.InstanceID, task.Policy, true
		out.QueueDuration, out.RunDuration = queueDuration, time.Since(start)
		done <- completion{position, out}
	}
	stop := false
	for cursor := 0; cursor < len(tasks) && !stop; {
		if ctx.Err() != nil {
			cancel()
			break
		}
		if tasks[cursor].Policy.Mode != parallelMode {
			run(cursor)
			completed := <-done
			outcomes[completed.position] = completed.outcome
			if peak < 1 {
				peak = 1
			}
			cursor++
			if fatalCase(completed.outcome) {
				cancel()
				stop = true
			}
			continue
		}
		end := cursor
		for end < len(tasks) && tasks[end].Policy.Mode == parallelMode {
			end++
		}
		active := 0
		for cursor < end || active > 0 {
			if ctx.Err() != nil {
				cancel()
				stop = true
			}
			for !stop && cursor < end && active < jobs {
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
			var completed completion
			if stop {
				completed = <-done
			} else {
				select {
				case completed = <-done:
				case <-ctx.Done():
					cancel()
					stop = true
					completed = <-done
				}
			}
			active--
			outcomes[completed.position] = completed.outcome
			if fatalCase(completed.outcome) {
				cancel()
				stop = true
			}
		}
	}
	return outcomes, peak
}
