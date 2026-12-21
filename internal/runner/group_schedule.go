package runner

import (
	"context"
	"slices"
	"sort"
	"time"

	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type groupCandidate struct {
	Spec             environment.GroupSpec
	Probed           map[string]executor.Identity
	Keys             []string
	SharedKeys       []string // ordinary cache traffic, conflicts with exclusive observations
	QuarantineKeys   []string // checked only after a cleanup failure or quarantine
	Exclusive        bool
	ExclusiveReasons []string
}
type groupTask struct {
	Candidates []groupCandidate
	Suite      string
}
type groupOutcome struct {
	Started                                  bool
	Candidate                                groupCandidate
	Report                                   report.Report
	QueueDuration                            time.Duration
	BlockReason                              string
	WaitReasons                              []string
	ExecutionStartOffset, ExecutionEndOffset time.Duration
}

// The 50-generation matrix includes 50 publication windows. Dispatch these
// long groups first within each nonexclusive segment. Keep the plan, result
// indices, serial runs, and all exclusive barriers in their original order.
func dispatchOrder(tasks []groupTask, jobs int) []int {
	order := make([]int, len(tasks))
	for i := range tasks {
		order[i] = i
	}
	if jobs < 2 {
		return order
	}
	begin := 0
	for i := 0; i <= len(tasks); i++ {
		if i < len(tasks) && !slices.ContainsFunc(tasks[i].Candidates, func(c groupCandidate) bool { return c.Exclusive }) {
			continue
		}
		segment := order[begin:i]
		long := func(index int) bool {
			candidates := tasks[index].Candidates
			return len(candidates) > 0 && slices.Contains(candidates[0].Spec.Cases, "data.generation_invalidation_matrix")
		}
		// Interleave independent suites, preserving source order within
		// a suite. Never move work past an exclusive group.
		seen := map[string]int{}
		rank := map[int]int{}
		for _, index := range segment {
			suite := tasks[index].Suite
			if suite != "" {
				rank[index] = seen[suite]
				seen[suite]++
			}
		}
		sort.SliceStable(segment, func(a, b int) bool {
			x, y := segment[a], segment[b]
			if long(x) != long(y) {
				return long(x)
			}
			return rank[x] < rank[y]
		})
		begin = i + 1
	}
	return order
}

// scheduleGroups owns all leases in one coordinator. A callback retains its lease
// until it returns, including cleanup; reports never share writable state here.
func scheduleGroups(ctx context.Context, jobs int, tasks []groupTask, execute func(context.Context, environment.GroupSpec) report.Report) ([]groupOutcome, int) {
	if jobs < 1 {
		jobs = 1
	}
	outcomes := make([]groupOutcome, len(tasks))
	pending := make([]bool, len(tasks))
	for i := range pending {
		pending[i] = true
	}
	order := dispatchOrder(tasks, jobs)
	queuedAt := time.Now()
	held := map[string]bool{}
	shared := map[string]int{}
	poisoned := map[string]bool{}
	// Dynamic clients can have no fixed resource keys. Even then a dirty
	// session means we can no longer promise a clean global window.
	hadQuarantine := false
	active, peak, remaining := 0, 0, len(tasks)
	exclusive, globalPoison := false, false
	exclusiveGroup := ""
	noteWait := func(i int, reason string) {
		if !slices.Contains(outcomes[i].WaitReasons, reason) {
			outcomes[i].WaitReasons = append(outcomes[i].WaitReasons, reason)
		}
	}
	waitFrom := func(start int, reason string) {
		for _, i := range order[start:] {
			if pending[i] {
				noteWait(i, reason)
			}
		}
	}
	type completion struct {
		index      int
		result     report.Report
		start, end time.Duration
	}
	completed := make(chan completion, jobs)
	finish := func(c completion) {
		o := &outcomes[c.index]
		o.Report = c.result
		o.ExecutionStartOffset, o.ExecutionEndOffset = c.start, c.end
		candidate := o.Candidate
		quarantine := len(c.result.CleanupErrors) > 0
		for _, g := range c.result.Groups {
			if g.State == "Quarantined" {
				quarantine = true
			}
		}
		hadQuarantine = hadQuarantine || quarantine
		if quarantine {
			for _, key := range candidate.QuarantineKeys {
				poisoned[key] = true
			}
		}
		for _, key := range candidate.Keys {
			delete(held, key)
			if quarantine {
				poisoned[key] = true
			}
		}
		for _, key := range candidate.SharedKeys {
			shared[key]--
			if quarantine {
				poisoned[key] = true
			}
		}
		if candidate.Exclusive {
			exclusive = false
			exclusiveGroup = ""
			if quarantine {
				globalPoison = true
			}
		}
		active--
		remaining--
	}
	block := func(i int, reason string) {
		pending[i] = false
		remaining--
		outcomes[i].BlockReason = reason
		outcomes[i].QueueDuration = time.Since(queuedAt)
	}
	for remaining > 0 {
		// Observe completed cleanup before allocating any more resources.
	drain:
		for {
			select {
			case c := <-completed:
				finish(c)
			default:
				break drain
			}
		}
		if ctx.Err() != nil {
			for i := range pending {
				if pending[i] {
					block(i, ctx.Err().Error())
				}
			}
		} else {
			for pos, i := range order {
				task := tasks[i]
				if !pending[i] {
					continue
				}
				healthy := false
				barrier := false
				selected := -1
				var waits []string
				for j, candidate := range task.Candidates {
					bad := globalPoison || (candidate.Exclusive && hadQuarantine)
					for _, key := range candidate.Keys {
						bad = bad || poisoned[key]
					}
					for _, key := range candidate.SharedKeys {
						bad = bad || poisoned[key]
					}
					for _, key := range candidate.QuarantineKeys {
						bad = bad || poisoned[key]
					}
					if bad {
						continue
					}
					healthy = true
					barrier = barrier || candidate.Exclusive
					busy := exclusive || (candidate.Exclusive && active > 0)
					if exclusive {
						waits = append(waits, "exclusive-group:"+exclusiveGroup)
					}
					if candidate.Exclusive && active > 0 {
						waits = append(waits, "exclusive-request")
					}
					for _, key := range candidate.Keys {
						if held[key] || shared[key] > 0 {
							busy = true
							waits = append(waits, "resource:"+key)
						}
					}
					for _, key := range candidate.SharedKeys {
						if held[key] {
							busy = true
							waits = append(waits, "resource:"+key)
						}
					}
					if !busy && selected < 0 {
						selected = j
					}
				}
				if !healthy {
					block(i, "all candidate resources unavailable or quarantined")
					continue
				}
				if active >= jobs {
					waitFrom(pos, "group_jobs")
					if exclusive {
						waitFrom(pos, "exclusive-group:"+exclusiveGroup)
					}
					break
				}
				if selected < 0 {
					for _, reason := range waits {
						noteWait(i, reason)
					}
					if barrier {
						waitFrom(pos+1, "exclusive-barrier:"+task.Candidates[0].Spec.ID)
						break
					}
					continue
				}
				if ctx.Err() != nil {
					break
				}
				candidate := task.Candidates[selected]
				pending[i] = false
				outcomes[i] = groupOutcome{Started: true, Candidate: candidate, QueueDuration: time.Since(queuedAt), WaitReasons: outcomes[i].WaitReasons}
				for _, key := range candidate.Keys {
					held[key] = true
				}
				for _, key := range candidate.SharedKeys {
					shared[key]++
				}
				exclusive = candidate.Exclusive
				active++
				if active > peak {
					peak = active
				}
				go func(index int, spec environment.GroupSpec) {
					start := time.Since(queuedAt)
					result := execute(ctx, spec)
					completed <- completion{index: index, result: result, start: start, end: time.Since(queuedAt)}
				}(i, candidate.Spec)
				if exclusive {
					exclusiveGroup = candidate.Spec.ID
					waitFrom(pos+1, "exclusive-group:"+exclusiveGroup)
					break
				}
			}
		}
		if remaining == 0 {
			break
		}
		if active > 0 {
			// Once cancelled, wait only for running callbacks so cleanup is fully drained.
			if ctx.Err() != nil {
				finish(<-completed)
			} else {
				select {
				case c := <-completed:
					finish(c)
				case <-ctx.Done():
				}
			}
		}
	}
	for i := range outcomes {
		sort.Strings(outcomes[i].WaitReasons)
	}
	return outcomes, peak
}
