package cases

func init() {
	registerConsistencyCase("data.overlap_ranges", transitionWorkflow(overlapRanges, 8, 8192, false), peerAndCold, []string{"multi-client", "data", "data-transitions", "concurrency"}, []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	})
	registerConsistencyCase("data.overwrite_read_race", transitionWorkflow(overwriteRead, 8, 4096, false), readersRegistration, []string{"multi-client", "data", "data-transitions", "concurrency"}, []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	})
	registerConsistencyCase("data.shrink_read_race", transitionWorkflow(shrinkRead, 8, 4096, false), readersRegistration, []string{"multi-client", "data", "data-transitions", "concurrency"}, []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	})
	registerConsistencyCase("data.regrow_cycles", transitionWorkflow(shrinkRegrow, 1, 8192, false), readersRegistration, []string{"multi-client", "data", "data-transitions"}, []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	})
	registerConsistencyCase("data.seeded_boundary_patches", transitionWorkflow(randomBoundary, 1, 4202496, false), readersRegistration, []string{"multi-client", "data", "data-transitions"}, []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	})
	registerConsistencyCase("data.writer_return", transitionWorkflow(cycleWriters, 1, 8192, false), peerAndCold, []string{"multi-client", "data", "data-transitions"}, []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	})
	registerConsistencyCase("data.replace_held_updates", transitionWorkflow(replacedHandle, 1, 8192, false), readersRegistration, []string{"multi-client", "data", "data-transitions", "concurrency"}, []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	})
	registerConsistencyCase("data.recreate_held_updates", transitionWorkflow(recreatedHandle, 1, 8192, false), readersRegistration, []string{"multi-client", "data", "data-transitions"}, []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	})
	registerConsistencyCase("data.fsync_two_readers", transitionWorkflow(syncedReaders, 1, 8192, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	})
}
