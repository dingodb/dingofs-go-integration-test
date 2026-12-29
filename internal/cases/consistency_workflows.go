package cases

import "context"

func init() {
	registerConsistencyCase("fs.failed_operations_preserve_state", failedOperations, singleRegistration, []string{"filesystem", "errno", "exception"}, []workflowStep{
		{Operation: "排他创建已有文件", Checks: []string{"exclusive/errno", "exclusive/listing", "exclusive/identity", "exclusive/size", "exclusive/content"}},
		{Operation: "打开缺失文件", Checks: []string{"missing/errno", "missing/listing", "missing/identity", "missing/size", "missing/content"}},
		{Operation: "删除非空目录", Checks: []string{"nonempty/errno", "nonempty/listing", "nonempty/identity", "nonempty/size", "nonempty/content"}},
		{Operation: "通过普通文件访问子项", Checks: []string{"notdir/errno", "notdir/listing", "notdir/identity", "notdir/size", "notdir/content"}},
	})
	registerConsistencyCase("data.unlink_recreate_immediate", immediateRecreate, pairRegistration, []string{"multi-client", "data", "unlink", "recreate"}, []workflowStep{
		{Operation: "写入并观察原版本", Checks: []string{"write-complete/v1", "reader-converged/v1", "reader-length/v1", "reader-content/v1"}},
		{Operation: "删除后直接同名重建并核验新版", Checks: []string{"unlink-success", "write-complete/v2", "reader-converged/v2", "reader-length/v2", "reader-content/v2"}},
		{Operation: "删除重建的文件", Checks: []string{"reader-cleanup-converged", "reader-cleaned"}},
	})
	registerConsistencyCase("metadata.rsync_directory_mtime", directoryMtime, singleRegistration, []string{"metadata", "rsync"}, []workflowStep{
		{Operation: "同步目录并立即查询时间", Checks: []string{"mtime-first-stat"}},
		{Operation: "校验同步后的两个子文件", Checks: []string{"exact-list", "content/alpha", "content/beta"}},
	})
	registerConsistencyCase("meta.directory_publish_cold", publishCold, peerAndCold, []string{"multi-client", "metadata", "directory-tree", "rename"}, []workflowStep{
		{Operation: "准备临时目录树", Checks: []string{"created"}},
		{Operation: "第二端预读并同步覆盖一个文件", Checks: []string{"peer-before", "peer-write"}},
		{Operation: "发布目录并采集新旧根状态", Checks: []string{"sampled"}},
		{Operation: "到期核验旧路径和发布清单", Checks: []string{"old-root", "old-leaf", "parent", "published/names", "published/files", "published/bytes"}},
	})
	registerConsistencyCase("meta.directory_publish_participant", publishParticipant, peerWriter, []string{"multi-client", "metadata", "directory-tree", "rename"}, []workflowStep{
		{Operation: "准备临时目录树", Checks: []string{"created"}},
		{Operation: "第二端预读并同步覆盖一个文件", Checks: []string{"peer-before", "peer-write"}},
		{Operation: "发布目录并采集新旧根状态", Checks: []string{"sampled"}},
		{Operation: "到期核验旧路径和发布清单", Checks: []string{"old-root", "old-leaf", "parent", "published/names", "published/files", "published/bytes"}},
	})
	registerConsistencyCase("meta.warm_tree_replacement", replaceWarmTree, pairRegistration, []string{"multi-client", "metadata", "directory-tree", "rename"}, []workflowStep{
		{Operation: "准备两代同名文件并预热旧树", Checks: []string{"warm/names", "warm/files", "warm/bytes"}},
		{Operation: "移走旧树并替换为新版", Checks: []string{"replaced"}},
		{Operation: "对照新旧两棵树的完整内容", Checks: []string{"parent", "current/names", "current/files", "current/bytes", "previous/names", "previous/files", "previous/bytes"}},
	})
	registerConsistencyCase("data.manifest_first_read", firstManifestRead, readersRegistration, []string{"multi-client", "data", "manifest"}, []workflowStep{
		{Operation: "按创建计划写入深树和独立清单", Checks: []string{"entries-created"}},
		{Operation: "两读端各自遍历后首次打开清单", Checks: []string{"client2/counts", "client2/tree", "client2/length", "client2/first", "client3/counts", "client3/tree", "client3/length", "client3/first"}},
	})
}

func peerWriter(h Handler, caps ...string) Registration {
	return withCrossClientAccess(pairRegistration(h, caps...), CrossClientWrite)
}

func peerAndCold(h Handler, caps ...string) Registration {
	return withCrossClientAccess(readersRegistration(h, caps...), CrossClientWrite)
}

// Bind the same phase implementation to the compiled steps and the direct
// handler. Step names and check lists are validated at catalog load time.
func registerConsistencyCase(id string, phases func(context.Context, *CaseContext, workflowBegin) error, requirements func(Handler, ...string) Registration, tags []string, steps []workflowStep) {
	registrations[id] = requirements(func(ctx context.Context, c *CaseContext) error { return phases(ctx, c, directMetadataPhase(ctx)) })
	switch id {
	case "meta.rename_overwrite_strict", "meta.rename_unlink_race", "meta.unlink_open_race":
		registrations[id] = withBehaviorRevision(registrations[id], 2)
	}
	registerWorkflow(id, tags, steps, metadataPhases(phases))
}
