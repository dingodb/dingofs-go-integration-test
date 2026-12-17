package cases

func init() {
	registerConsistencyCase("fs.name_byte_boundary", nameByteBoundary, singleRegistration, []string{"metadata", "meta-basic", "exception"}, []workflowStep{
		{Operation: "按挂载上限创建边界名称", Checks: []string{"limit", "names"}},
		{Operation: "拒绝超长名称并复核原文件", Checks: []string{"errno", "unchanged"}},
	})
	registerConsistencyCase("fs.symlink_failure_lifecycle", symlinkFailureLifecycle, singleRegistration, []string{"metadata", "meta-integrity", "exception"}, []workflowStep{
		{Operation: "删除链接目标并核对断链", Checks: []string{"dangling", "missing"}},
		{Operation: "检查双向循环及安全删除", Checks: []string{"forward", "backward", "isolated"}},
	})
	registerConsistencyCase("meta.replace_open_snapshot", replaceOpenSnapshot, pairRegistration, []string{"metadata", "meta-concurrency", "multi-client", "concurrency"}, []workflowStep{
		{Operation: "建立八组独立的新旧版本", Checks: []string{"warm"}},
		{Operation: "并发覆盖并逐次校验打开结果", Checks: []string{"overlap", "atomic"}},
		{Operation: "核对替换后的目标集合和身份", Checks: []string{"writer", "reader"}},
	})
	registerConsistencyCase("metadata.directory_access_cycle", directoryAccessCycle, pairRegistration, []string{"metadata", "meta-permissions", "multi-client"}, []workflowStep{
		{Operation: "确认非属主能遍历并读取", Checks: []string{"other", "grant"}},
		{Operation: "撤销目录访问并验证拒绝", Checks: []string{"listing", "open", "private"}},
		{Operation: "恢复目录访问并校验对象", Checks: []string{"restored"}},
	})
}
