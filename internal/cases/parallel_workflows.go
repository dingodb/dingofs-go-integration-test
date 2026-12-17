package cases

func init() {
	registerConsistencyCase("meta.warm_exclusive_create", parallelWorkflow(warmMissing, sameName(false, false)), peerAndCold, []string{"metadata", "meta-concurrency", "multi-client", "concurrency", "namespace-parallel"}, []workflowStep{
		{Operation: "建立并预热双端视图", Checks: []string{"baseline"}},
		{Operation: "并发变更并核对每轮结果", Checks: []string{"results", "overlap"}},
		{Operation: "核对三端目录和对象身份", Checks: []string{"owner", "peer", "cold"}},
	})
	registerConsistencyCase("meta.mkdir_race", parallelWorkflow(warmMissing, sameName(true, true)), peerAndCold, []string{"metadata", "meta-concurrency", "multi-client", "concurrency", "namespace-parallel"}, []workflowStep{
		{Operation: "建立并预热双端视图", Checks: []string{"baseline"}},
		{Operation: "并发变更并核对每轮结果", Checks: []string{"results", "overlap"}},
		{Operation: "核对三端目录和对象身份", Checks: []string{"owner", "peer", "cold"}},
	})
	registerConsistencyCase("meta.file_directory_race", parallelWorkflow(warmMissing, sameName(false, true)), peerAndCold, []string{"metadata", "meta-concurrency", "multi-client", "concurrency", "namespace-parallel"}, []workflowStep{
		{Operation: "建立并预热双端视图", Checks: []string{"baseline"}},
		{Operation: "并发变更并核对每轮结果", Checks: []string{"results", "overlap"}},
		{Operation: "核对三端目录和对象身份", Checks: []string{"owner", "peer", "cold"}},
	})
	registerConsistencyCase("meta.parallel_create_unlink", parallelWorkflow(sharedDirectory(false), updateDirectory(false)), peerAndCold, []string{"metadata", "meta-concurrency", "multi-client", "concurrency", "namespace-parallel"}, []workflowStep{
		{Operation: "建立并预热双端视图", Checks: []string{"baseline"}},
		{Operation: "并发变更并核对每轮结果", Checks: []string{"results", "overlap"}},
		{Operation: "核对三端目录和对象身份", Checks: []string{"owner", "peer", "cold"}},
	})
	registerConsistencyCase("meta.parallel_rename", parallelWorkflow(sharedDirectory(true), updateDirectory(true)), peerAndCold, []string{"metadata", "meta-concurrency", "multi-client", "concurrency", "namespace-parallel"}, []workflowStep{
		{Operation: "建立并预热双端视图", Checks: []string{"baseline"}},
		{Operation: "并发变更并核对每轮结果", Checks: []string{"results", "overlap"}},
		{Operation: "核对三端目录和对象身份", Checks: []string{"owner", "peer", "cold"}},
	})
	registerConsistencyCase("meta.cross_parent_replace_read", parallelWorkflow(parentPair(true), moveAcrossParents(true)), readersRegistration, []string{"metadata", "meta-concurrency", "multi-client", "concurrency", "namespace-parallel"}, []workflowStep{
		{Operation: "建立并预热双端视图", Checks: []string{"baseline"}},
		{Operation: "并发变更并核对每轮结果", Checks: []string{"results", "overlap"}},
		{Operation: "核对三端目录和对象身份", Checks: []string{"owner", "peer", "cold"}},
	})
	registerConsistencyCase("meta.cross_parent_reuse", parallelWorkflow(parentPair(false), moveAcrossParents(false)), readersRegistration, []string{"metadata", "meta-concurrency", "multi-client", "concurrency", "namespace-parallel"}, []workflowStep{
		{Operation: "建立并预热双端视图", Checks: []string{"baseline"}},
		{Operation: "并发变更并核对每轮结果", Checks: []string{"results", "overlap"}},
		{Operation: "核对三端目录和对象身份", Checks: []string{"owner", "peer", "cold"}},
	})
}
