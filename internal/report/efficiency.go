package report

import "time"

// ExecutionEfficiency summarizes observed batch and client events. CaseTime
// can exceed wall time when tasks overlap. Cache-only batches own no mounts.
type ExecutionEfficiency struct {
	Batches                  int `json:"started_batches"`
	ClientPreparations       int `json:"client_prepare_attempts"`
	DispatchedClientTasks    int `json:"dispatched_client_tasks"`
	TasksAfterFirstInSession int `json:"tasks_after_first_in_client_session"`
	ClientRestarts           int `json:"client_restart_cycles"`
	ClientLifecycleCounts
	ClientPrepareTime time.Duration `json:"client_prepare_duration_ns"`
	ClientCloseTime   time.Duration `json:"client_close_duration_ns"`
	CaseTime          time.Duration `json:"sum_task_duration_ns"`
}

func (r Report) ObservedEfficiency() ExecutionEfficiency {
	var e ExecutionEfficiency
	clientBatches := map[string]bool{}
	counts := map[string]int{}
	for _, g := range r.Groups {
		if g.SessionID != "" && g.State != "Skipped" {
			e.Batches++
		}
		if len(g.ClientBindings) == 0 {
			continue
		}
		clientBatches[g.GroupID] = true
		e.ClientPreparations += g.PrepareCount
		e.ClientRestarts += g.RestartCount
		e.ClientPrepareTime += g.PrepareDuration
		e.ClientCloseTime += g.CloseDuration
		if c := g.ClientLifecycle; c != nil {
			e.Started += c.Started
			e.ReadyMounts += c.ReadyMounts
			e.Released += c.Released
			e.ReleasedMounts += c.ReleasedMounts
		}
	}
	for _, c := range r.Cases {
		e.CaseTime += c.RunDuration
		if c.InstanceID != "" && c.SessionID != "" && clientBatches[c.GroupID] {
			counts[c.SessionID]++
			e.DispatchedClientTasks++
		}
	}
	for _, tasks := range counts {
		e.TasksAfterFirstInSession += tasks - 1
	}
	return e
}
