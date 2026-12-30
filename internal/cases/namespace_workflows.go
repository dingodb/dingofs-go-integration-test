package cases

func init() {
	registerConsistencyCase("meta.exclusive_create_race", exclusiveRace, peerAndCold, []string{"metadata", "meta-concurrency", "multi-client", "concurrency"}, []workflowStep{
		{Operation: "双端排他创建同名文件", Checks: []string{"overlap", "exclusive"}},
		{Operation: "三端核对唯一胜者", Checks: []string{"winner"}},
	})
	registerConsistencyCase("meta.rename_unlink_race", renameUnlinkRace, peerAndCold, []string{"metadata", "meta-concurrency", "multi-client", "concurrency"}, []workflowStep{
		{Operation: "确认竞争源与空目标", Checks: []string{"ready"}},
		{Operation: "并发改名与删除", Checks: []string{"overlap", "atomic"}},
		{Operation: "核验改名与删除终态", Checks: []string{"final"}},
	})
	registerConsistencyCase("meta.cross_parent_subtree", moveSubtree, readersRegistration, []string{"metadata", "meta-basic", "multi-client"}, []workflowStep{
		{Operation: "预热源树与负目录项", Checks: []string{"warm"}},
		{Operation: "移动非空子树并核对冷热视图", Checks: []string{"hot", "cold"}},
	})
	registerConsistencyCase("metadata.denied_mutations", deniedMutations, pairRegistration, []string{"metadata", "meta-permissions", "multi-client", "exception"}, []workflowStep{
		{Operation: "确认非属主和只读基线", Checks: []string{"identity"}},
		{Operation: "尝试非属主修改权限", Checks: []string{"chmod/errno", "chmod/state"}},
		{Operation: "尝试未授权写入", Checks: []string{"write/errno", "write/state"}},
		{Operation: "尝试未授权改名", Checks: []string{"rename/errno", "rename/state"}},
		{Operation: "尝试未授权删除", Checks: []string{"unlink/errno", "unlink/state"}},
	})
	registerConsistencyCase("fs.rename_nonempty_integrity", nonemptyIntegrity, singleRegistration, []string{"metadata", "meta-integrity", "exception"}, []workflowStep{
		{Operation: "建立两个非空目录快照", Checks: []string{"baseline"}},
		{Operation: "尝试改名覆盖非空目录", Checks: []string{"errno", "source", "target"}},
		{Operation: "类型冲突和目录移入自身", Checks: []string{"file-dir/errno", "file-dir/state", "dir-file/errno", "dir-file/state", "cycle/errno", "cycle/state"}},
	})
}
