package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"fmt"
)

func runCacheActions(ctx context.Context, run workflowRun, operations ...string) error {
	for _, op := range operations {
		if err := run(ctx, StepDefinition{Operation: op}); err != nil {
			return err
		}
	}
	return nil
}

var jointMutationSteps = map[string][]workflowStep{
	"delete_recreate":     {{"删除旧文件并确认路径消失", []string{"old-absent"}}, {"在原路径写入较短的新版本", []string{"recreate-complete"}}},
	"overwrite_refresh":   {{"覆盖写入第二版", []string{"overwrite-complete"}}},
	"truncate_refresh":    {{"将文件截短至原长度的一半", []string{"truncate-complete"}}},
	"rename_visibility":   {{"改名并确认旧路径消失", []string{"old-absent"}}},
	"remount_persistence": {{"重新挂载缓存客户端", []string{"remounted"}}},
	"writeback_flush":     {{"等待缓存节点完成后端上传", []string{"backend-flush"}}, {"重新挂载缓存客户端", []string{"remounted"}}},
}

func jointHitRounds(scenario string) int {
	switch scenario {
	case "repeated_hit":
		return 3
	case "delete_recreate", "overwrite_refresh", "rename_visibility", "truncate_refresh":
		return 1
	default:
		return 0
	}
}

func jointHitRound(round int) (operation, key string) {
	return fmt.Sprintf("复核远端缓存命中（第 %d 轮）", round), fmt.Sprintf("hit-%d", round)
}

func init() {
	twoReadSteps := []workflowStep{
		{"写入并验证缓存路径", []string{"write-complete", "write-no-remote-cache", "write-no-remote-stage"}},
		{"测量首次直接读取", []string{"first-length", "first-content", "first-cache-path"}},
		{"测量第二次直接读取", []string{"second-length", "second-content", "second-cache-path"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}
	for _, scenario := range []string{"fill_write_read", "lazy_fill_read", "repeated_hit", "direct_read", "overwrite_refresh", "delete_recreate", "truncate_refresh", "rename_visibility", "remount_persistence", "writeback_flush"} {
		steps := []workflowStep{
			{"验证成员与缓存组绑定", []string{"initial-online", "group-binding"}},
			{"写入并验证缓存路径", []string{"write-complete", "write-path"}},
			{"直接读取初始载荷", []string{"initial-read-content", "initial-read-path"}},
		}
		mode := cachepath.JointFillCTO
		switch scenario {
		case "lazy_fill_read":
			mode = cachepath.JointLazyCTO
		case "writeback_flush":
			mode = cachepath.JointWriteback
		}
		steps = append(steps, jointMutationSteps[scenario]...)
		steps = append(steps, workflowStep{"再次直接读取并核验缓存路径", []string{"read-content", "read-path"}})
		for round := 1; round <= jointHitRounds(scenario); round++ {
			op, key := jointHitRound(round)
			steps = append(steps, workflowStep{op, []string{key + "-content", key + "-path"}})
		}
		steps = append(steps, workflowStep{"删除缓存用例文件", []string{"deleted"}})
		registerWorkflow("cache.joint_remote_"+scenario, []string{"joint-cache", "normal", "remote-cache", "path-evidence"}, steps, func(c *CaseContext) workflowRun { return jointNormalWorkflow(c, scenario, mode) })
	}
	registerWorkflow("cache.local_disk_read", []string{"single-client", "local-cache", "cto", "path-evidence"}, twoReadSteps, func(c *CaseContext) workflowRun { return localDiskReadWorkflow(c, false) })
	registerWorkflow("cache.local_disk_writeback_read", []string{"single-client", "local-cache", "writeback", "path-evidence"}, []workflowStep{
		{"写入并验证缓存路径", []string{"write-complete", "write-local-stage", "write-no-remote-cache", "write-no-remote-stage"}},
		{"测量首次直接读取", []string{"first-length", "first-content", "first-cache-path"}},
		{"测量第二次直接读取", []string{"second-length", "second-content", "second-cache-path"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}, func(c *CaseContext) workflowRun { return localDiskReadWorkflow(c, true) })
	registerWorkflow("cache.local_stage_remote_fill_false_cto_read", []string{"single-client", "local-stage", "remote-cache", "fill-false", "cto", "path-evidence"}, []workflowStep{
		{"写入并验证缓存路径", []string{"write-complete", "write-no-local-stage", "write-no-local-cache", "write-no-remote-cache", "write-no-remote-stage"}},
		{"测量首次直接读取", []string{"first-length", "first-content", "first-cache-path"}},
		{"测量第二次直接读取", []string{"second-length", "second-content", "second-cache-path"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}, func(c *CaseContext) workflowRun { return remoteCacheFillFalseReadWorkflow(c, true, false, false) })
	registerWorkflow("cache.local_stage_remote_fill_false_writeback_read", []string{"single-client", "local-stage", "remote-cache", "fill-false", "writeback", "cache-clear", "path-evidence"}, []workflowStep{
		{"写入并验证缓存路径", []string{"write-complete", "write-local-stage", "write-no-remote-cache", "write-no-remote-stage"}},
		{"测量首次直接读取", []string{"first-length", "first-content", "first-cache-path"}},
		{"等待暂存清空并清理本地缓存", []string{"local-cache-cleared"}},
		{"测量第二次直接读取", []string{"second-length", "second-content", "second-cache-path"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}, func(c *CaseContext) workflowRun { return localStageRemoteWritebackReadWorkflow(c, false) })
	registerWorkflow("cache.local_stage_remote_fill_true_cto_read", []string{"single-client", "local-stage", "remote-cache", "fill-true", "cto", "path-evidence"}, []workflowStep{
		{"写入并验证缓存路径", []string{"write-complete", "write-no-local-stage", "write-no-local-cache", "write-remote-fill"}},
		{"测量首次直接读取", []string{"first-length", "first-content", "first-cache-path"}},
		{"测量第二次直接读取", []string{"second-length", "second-content", "second-cache-path"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}, func(c *CaseContext) workflowRun { return remoteCacheFillFalseReadWorkflow(c, true, true, false) })
	registerWorkflow("cache.local_stage_remote_fill_true_writeback_read", []string{"single-client", "local-stage", "remote-cache", "fill-true", "writeback", "cache-clear", "path-evidence"}, []workflowStep{
		{"写入并验证缓存路径", []string{"write-complete", "write-local-stage", "write-no-remote-cache", "write-no-remote-stage"}},
		{"测量首次直接读取", []string{"first-length", "first-content", "first-cache-path"}},
		{"测量第二次本地读取", []string{"second-local-length", "second-local-content", "second-local-cache-path"}},
		{"等待暂存清空并清理本地缓存", []string{"local-cache-cleared"}},
		{"测量清理后的远程读取", []string{"second-length", "second-content", "second-cache-path"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}, func(c *CaseContext) workflowRun { return localStageRemoteWritebackReadWorkflow(c, true) })
	registerWorkflow("cache.member_outage_overwrite_visibility", []string{"multi-client", "isolated", "cache-fault", "overwrite", "final-consistency"}, []workflowStep{
		{"确认缓存成员在线", []string{"initial-online"}},
		{"发布初始版本", []string{"write-complete/v1"}},
		{"读取并验证初始版本", []string{"reader-length/v1", "reader-content/v1"}},
		{"停止成员并解锁", []string{"offline", "unlocked"}},
		{"发布覆盖版本", []string{"write-complete/v2"}},
		{"读取并验证覆盖版本", []string{"reader-length/v2", "reader-content/v2"}},
		{"重启并确认成员在线", []string{"restarted-online"}},
		{"读取恢复后的数据", []string{"reader-length/recovered", "reader-content/recovered"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}, cacheOutageDualWorkflow)
	registerWorkflow("cache.member_outage_read", []string{"single-client", "isolated", "cache-fault", "read-write"}, []workflowStep{
		{"确认缓存成员在线", []string{"initial-online"}},
		{"写入并读取基线数据", []string{"write-complete/v1", "length/v1", "content/v1"}},
		{"停止成员并解锁", []string{"offline", "unlocked"}},
		{"读取离线期间的数据", []string{"length/offline", "content/offline"}},
		{"重启并确认成员在线", []string{"restarted-online"}},
		{"读取恢复后的数据", []string{"length/recovered", "content/recovered"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}, cacheOutageReadWorkflow)
	registerWorkflow("cache.no_cache_read", []string{"single-client", "no-cache", "path-evidence"}, []workflowStep{
		{"写入并验证缓存路径", []string{"write-complete", "write-object-put", "write-no-local-stage", "write-no-local-cache", "write-no-remote-cache", "write-no-remote-stage"}},
		{"直接读取并验证路径", []string{"read-length", "read-content", "read-object-get", "read-no-cache-path"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}, noCacheReadWorkflow)
	registerWorkflow("cache.remote_read", []string{"single-client", "remote-cache", "path-evidence"}, []workflowStep{
		{"写入并预热远程缓存", []string{"write-complete", "warm-length", "warm-content"}},
		{"测量远程缓存读取", []string{"read-length", "read-content", "cache-path"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}, remoteCacheReadWorkflow)
	registerWorkflow("cache.remote_read_fill_false", []string{"single-client", "remote-cache", "fill-false", "path-evidence"}, twoReadSteps, func(c *CaseContext) workflowRun { return remoteCacheFillFalseReadWorkflow(c, false, false, false) })
	registerWorkflow("cache.remote_writeback_read", []string{"single-client", "remote-cache", "writeback", "path-evidence"}, []workflowStep{
		{"写入并验证缓存路径", []string{"write-complete", "write-no-client-object", "write-remote-stage", "write-no-local-stage", "write-no-local-cache"}},
		{"测量首次直接读取", []string{"first-length", "first-content", "first-cache-path"}},
		{"测量第二次直接读取", []string{"second-length", "second-content", "second-cache-path", "read-no-client-object"}},
		{"删除缓存用例文件", []string{"deleted"}},
	}, func(c *CaseContext) workflowRun { return remoteCacheFillFalseReadWorkflow(c, false, false, true) })
}
