package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"errors"
	"fmt"
	"slices"
	"time"
)

func init() {
	start := []workflowStep{
		{"验证成员与缓存组绑定", []string{"initial-online", "group-binding"}},
		{"写入并验证缓存路径", []string{"write-complete", "write-path"}},
	}
	cleanup := workflowStep{"删除缓存用例文件", []string{"deleted"}}
	registerWorkflow("cache.joint_remote_node_read", []string{"joint-cache", "remote-cache", "node-read", "path-evidence"}, append(start,
		workflowStep{"核验冷读未命中和节点回源", []string{"cold-content", "cold-path", "cold-node"}},
		workflowStep{"核验热读命中和节点零回源", []string{"warm-content", "warm-path", "warm-node"}}, cleanup),
		func(c *CaseContext) workflowRun { return jointNormalWorkflow(c, "node_read", cachepath.JointLazyCTO) })
	registerWorkflow("cache.joint_remote_capacity_cycle", []string{"joint-cache", "remote-cache", "node-read", "path-evidence"}, append(start,
		workflowStep{"核验冷读未命中和节点回源", []string{"cold-content", "cold-path", "cold-node"}},
		workflowStep{"核验热读命中和节点零回源", []string{"warm-content", "warm-path", "warm-node"}},
		workflowStep{"独占节点容量与填充压力", []string{"capacity", "admitted", "bounded"}},
		workflowStep{"淘汰后回源及再命中", []string{"refetched"}}, cleanup),
		func(c *CaseContext) workflowRun {
			return jointNormalWorkflow(c, "capacity_cycle", cachepath.JointLazyCTO)
		})
	for _, scenario := range []string{"writeback_pending_restart", "writeback_flushed_restart"} {
		steps := append([]workflowStep(nil), start...)
		if scenario == "writeback_flushed_restart" {
			steps = append(steps, workflowStep{"等待缓存节点完成后端上传", []string{"backend-flush"}})
		}
		steps = append(steps,
			workflowStep{"确认上传阶段并停止成员", []string{"fault-window", "offline", "unlocked"}},
			workflowStep{"重启并确认成员在线", []string{"restarted-online"}},
			workflowStep{"核对新进程和上传状态", []string{"recovery-state"}},
			workflowStep{"重新挂载缓存客户端", []string{"remounted"}},
			workflowStep{"直接读取初始载荷", []string{"initial-read-content", "initial-read-path"}},
			workflowStep{"再次直接读取并核验缓存路径", []string{"read-content", "read-path"}}, cleanup)
		registerWorkflow("cache.joint_remote_"+scenario, []string{"joint-cache", "remote-cache", "writeback", "process-fault", "path-evidence"}, steps,
			func(c *CaseContext) workflowRun { return jointNormalWorkflow(c, scenario, cachepath.JointWriteback) })
	}
}

func measureNodeReads(c *CaseContext, begin workflowBegin, read func(context.Context, string, bool) error, size uint64) error {
	for i, operation := range []string{"核验冷读未命中和节点回源", "核验热读命中和节点零回源"} {
		phase := []string{"cold", "warm"}[i]
		step, err := begin(operation)
		if err != nil {
			return err
		}
		if err = measureNodeRead(step, c, phase, phase, size, read, false); err != nil {
			return err
		}
	}
	return nil
}

func measureNodeRead(step context.Context, c *CaseContext, key, phase string, size uint64, read func(context.Context, string, bool) error, requireClientHit bool) error {
	observer, ok := c.CacheControl.(cachegroup.NodeReadController)
	if !ok || c.NodeReads == nil {
		return &InconclusiveError{Reason: "node read observation unavailable"}
	}
	sample := func() (cachegroup.NodeReadSnapshot, error) {
		s, e := observer.NodeReadSnapshot(step, "member1")
		if e != nil {
			return s, &InconclusiveError{Reason: e.Error()}
		}
		return s, nil
	}
	q, err := sample()
	if err != nil {
		return err
	}
	period := c.CacheQuietPeriod
	if period <= 0 {
		period = time.Second
	}
	if err = jointPause(step, period); err != nil {
		return err
	}
	before, err := sample()
	if err != nil {
		return err
	}
	readErr := read(step, key, requireClientHit)
	after, err := sample()
	if err != nil {
		return errors.Join(readErr, err)
	}
	e := cachegroup.EvaluateNodeRead(phase, q, before, after, size)
	if n := len(*c.NodeReads); n > 0 {
		prev := (*c.NodeReads)[n-1].After
		if prev.SessionID != q.SessionID || prev.MemberID != q.MemberID || prev.StartToken != q.StartToken || prev.Version != q.Version ||
			!slices.Equal(prev.Disks, q.Disks) || q.Hits != prev.Hits || q.Misses != prev.Misses || q.Errors != prev.Errors || q.GetBytes < prev.GetBytes || q.GetRequests < prev.GetRequests {
			e.Status, e.Reason = "INCONCLUSIVE", "member changed or unexpected activity between reads"
		}
	}
	*c.NodeReads = append(*c.NodeReads, e)
	if readErr != nil {
		return readErr
	}
	if e.Status == "INCONCLUSIVE" {
		return &InconclusiveError{Reason: e.Reason}
	}
	return c.Checks.Bool(key+"-node", true, e.Status == "PASS")
}

func writebackRestart(c *CaseContext, begin workflowBegin, pending bool, finish func(context.Context) error) error {
	controller, ok := c.CacheControl.(cachegroup.GuardedProcessFaultController)
	observer, observed := c.CacheControl.(cachegroup.FlushController)
	ev := c.ServerFlush
	if !ok || !observed || ev == nil {
		return &InconclusiveError{Reason: "guarded fault and server upload metrics required"}
	}
	if ev.Reason != "" {
		return &InconclusiveError{Reason: ev.Reason}
	}
	if len(ev.Samples) != 2 {
		return &InconclusiveError{Reason: "missing quiet server baseline"}
	}
	base := ev.Samples[1]
	ev.FaultWindow = "pending"
	if !pending {
		ev.FaultWindow = "flushed"
		step, err := begin("等待缓存节点完成后端上传")
		if err != nil {
			return err
		}
		if err = finish(step); err != nil {
			return err
		}
	}
	step, err := begin("确认上传阶段并停止成员")
	if err != nil {
		return err
	}
	unavailable := func(reason string) error {
		ev.Status, ev.Reason = "INCONCLUSIVE", reason
		return &InconclusiveError{Reason: reason}
	}
	guard := func(ctx context.Context) error {
		s, e := observer.FlushSnapshot(ctx, "member1")
		if e != nil {
			return unavailable(e.Error())
		}
		ev.Samples = append(ev.Samples, s)
		v := cachegroup.EvaluateFlush(base, s, ev.ExpectedBytes)
		if v.Status == "FAIL" {
			ev.Status, ev.Reason = v.Status, v.Reason
			return c.Checks.Bool("fault-window", true, false)
		}
		hasStage := false
		for _, n := range s.StageBlocks {
			hasStage = hasStage || n > 0
		}
		if pending {
			if v.Status != "WAIT" || !hasStage || s.SuccessBytes != base.SuccessBytes || s.SuccessRequests != base.SuccessRequests {
				return unavailable("no pending stage observed before upload; fault skipped")
			}
		} else if v.Status != "PASS" || s.SuccessBytes != ev.Samples[len(ev.Samples)-2].SuccessBytes || s.SuccessRequests != ev.Samples[len(ev.Samples)-2].SuccessRequests {
			return unavailable("upload no longer stable before fault")
		}
		ev.BeforeRestart = &s
		return c.Checks.Bool("fault-window", true, true)
	}
	err = controller.RunProcessFaultWhen(step, "member1", guard, func(ctx context.Context) error {
		if e := cacheUnlockOffline(ctx, c, "member1"); e != nil {
			return e
		}
		_, e := begin("重启并确认成员在线")
		return e
	}, func(ctx context.Context) error { return cacheOnline(ctx, c, "restarted-online", "member1") })
	if err != nil {
		return err
	}
	step, err = begin("核对新进程和上传状态")
	if err != nil {
		return err
	}
	wait, cancel := context.WithTimeout(step, 30*time.Second)
	defer cancel()
	// The verified server counters are process-local. Never subtract counters
	// across the restart. No remount marker or probe may write before this check.
	var previous cachegroup.FlushSnapshot
	stable := 0
	for {
		s, e := observer.FlushSnapshot(wait, "member1")
		if e != nil {
			return unavailable(e.Error())
		}
		ev.Samples = append(ev.Samples, s)
		if s.StartToken == base.StartToken || s.StartToken == "" || previous.StartToken != "" && (s.StartToken != previous.StartToken || s.SuccessBytes < previous.SuccessBytes || s.SuccessRequests < previous.SuccessRequests || s.Errors < previous.Errors) {
			return unavailable("restart identity missing or counters reset in recovery")
		}
		zero := base
		zero.StartToken = s.StartToken
		zero.SuccessBytes, zero.SuccessRequests, zero.Errors = 0, 0, 0
		verdict := cachegroup.EvaluateFlush(zero, s, ev.ExpectedBytes)
		if verdict.Status == "INCONCLUSIVE" {
			return unavailable(verdict.Reason)
		}
		if verdict.Status == "FAIL" {
			ev.Status, ev.Reason = verdict.Status, verdict.Reason
			return c.Checks.Bool("recovery-state", true, false)
		}
		if !pending && (s.SuccessBytes != 0 || s.SuccessRequests != 0) {
			ev.Status, ev.Reason = "FAIL", "unexpected backend upload after confirmed flush and restart"
			return c.Checks.Bool("recovery-state", true, false)
		}
		ready := pending && verdict.Status == "PASS" || !pending && s.Drained()
		if !ready {
			stable = 0
		} else if stable > 0 && s.SuccessBytes == previous.SuccessBytes && s.SuccessRequests == previous.SuccessRequests {
			ev.Status, ev.Reason = "PASS", "new member process stable and drained after "+ev.FaultWindow+" fault"
			return c.Checks.Bool("recovery-state", true, true)
		} else {
			stable = 1
		}
		previous = s
		if err = jointPause(wait, serverFlushQuiet(c.CacheQuietPeriod, s.UploadModel)); err != nil {
			return unavailable(fmt.Sprintf("recovery upload not established for %s window: %v", ev.FaultWindow, err))
		}
	}
}
