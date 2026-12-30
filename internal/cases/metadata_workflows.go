package cases

import "context"

func directMetadataPhase(ctx context.Context) workflowBegin {
	return func(string) (context.Context, error) { return ctx, nil }
}

func metadataPhases(run func(context.Context, *CaseContext, workflowBegin) error) func(*CaseContext) workflowRun {
	return func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error { return run(ctx, c, begin) })
	}
}

func init() {
	registerWorkflow("meta.batch_namespace_visibility", []string{"multi-client", "batch", "readdir", "rename", "unlink", "metadata"}, []workflowStep{
		{Operation: "批量创建原始文件", Checks: []string{"baseline/write-complete", "baseline/writer-regular"}},
		{Operation: "核验原始文件与目录清单", Checks: []string{"baseline/converged", "baseline/directory", "baseline/paths", "baseline/sizes", "baseline/modes", "baseline/open", "baseline/lengths", "baseline/content"}},
		{Operation: "批量改名并删除剩余原文件", Checks: []string{"mutate/rename-complete", "mutate/unlink-complete"}},
		{Operation: "核验改名后的目录和数据", Checks: []string{"mutate/converged", "mutate/directory", "mutate/paths", "mutate/sizes", "mutate/modes", "mutate/open", "mutate/lengths", "mutate/content"}},
		{Operation: "删除剩余的新文件", Checks: []string{"cleanup/unlink-complete"}},
		{Operation: "确认批量清理完成", Checks: []string{"cleanup/converged", "cleanup/directory", "cleanup/paths"}},
	}, metadataPhases(phasesBatchNamespaceVisibility))
	registerWorkflow("metadata.cross_client_manifest_10k", []string{"multi-client", "metadata", "manifest"}, []workflowStep{
		{Operation: "创建清单数据集", Checks: []string{"writer-created"}},
		{Operation: "生成并比对两端清单", Checks: []string{"writer-manifest", "reader-manifest", "metadata-match"}},
	}, metadataPhases(phasesMetadataCrossClientManifest))
	registerWorkflow("metadata.ctime_cross_client", []string{"multi-client", "metadata", "normal-operation"}, []workflowStep{
		{Operation: "记录权限修改前的文件属性", Checks: []string{"baseline"}},
		{Operation: "切换文件执行权限", Checks: []string{"mutation"}},
		{Operation: "核验读端 ctime 和权限", Checks: []string{"same-inode", "ctime-forward", "mode-visible"}},
	}, metadataPhases(phasesCTimeCrossClient))
	registerWorkflow("meta.deep_path_functionality", []string{"multi-client", "deep-path", "directory-tree", "rename", "metadata"}, []workflowStep{
		{Operation: "创建深目录和叶文件", Checks: []string{"initial/depth", "initial/stat", "initial/content"}},
		{Operation: "改名目录并追加叶文件", Checks: []string{"renamed/old-absent", "renamed/content", "renamed/appended"}},
		{Operation: "逐层删除深目录", Checks: []string{"removed/absent"}},
		{Operation: "重建深目录并核验内容", Checks: []string{"final/converged", "final/content"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			return phasesDeepPathFunctionality(ctx, c, c.paramInt("depth", 100), begin)
		})
	})
	registerWorkflow("metadata.directory_attr_roundtrip", []string{"multi-client", "directory", "metadata"}, []workflowStep{
		{Operation: "记录目录初始属性", Checks: []string{"baseline"}},
		{Operation: "设置目录权限", Checks: []string{"mutation"}},
		{Operation: "核验目录身份和权限", Checks: []string{"directory", "same-inode", "mode-visible"}},
	}, metadataPhases(phasesDirectoryAttrRoundtrip))
	registerWorkflow("meta.directory_tree_rename_visibility", []string{"multi-client", "directory-tree", "rename", "metadata", "content"}, []workflowStep{
		{Operation: "创建并写入源目录树", Checks: []string{"baseline/mkdir-complete", "baseline/write-complete"}},
		{Operation: "核验源目录树基线", Checks: []string{"baseline/converged", "baseline/directories", "baseline/paths", "baseline/types", "baseline/modes", "baseline/sizes", "baseline/open", "baseline/lengths", "baseline/content", "baseline/new-absent"}},
		{Operation: "改名整棵目录树", Checks: []string{"rename/complete"}},
		{Operation: "核验改名后的新旧目录树", Checks: []string{"rename/converged", "rename/directories", "rename/paths", "rename/types", "rename/modes", "rename/sizes", "rename/open", "rename/lengths", "rename/content", "rename/old-absent", "rename/old-open", "rename/old-directories"}},
		{Operation: "删除新树的文件和目录", Checks: []string{"cleanup/unlink-complete", "cleanup/rmdir-complete"}},
		{Operation: "确认两棵目录树均已清理", Checks: []string{"cleanup/converged", "cleanup/directories", "cleanup/paths", "cleanup/open"}},
	}, metadataPhases(phasesDirectoryTreeRenameVisibility))
	registerWorkflow("metadata.mtime_cross_client", []string{"multi-client", "metadata", "normal-operation"}, []workflowStep{
		{Operation: "记录覆盖前的文件属性", Checks: []string{"baseline"}},
		{Operation: "覆盖写入新内容", Checks: []string{"mutation"}},
		{Operation: "核验覆盖后的 mtime 和长度", Checks: []string{"same-inode", "mtime-forward", "size-visible"}},
	}, metadataPhases(phasesMTimeCrossClient))
	registerWorkflow("meta.negative_dentry_create_publish", []string{"multi-client", "negative-dentry", "create", "publish", "metadata"}, []workflowStep{
		{Operation: "查询尚未创建的文件", Checks: []string{"reader-target-absent"}},
		{Operation: "写入并关闭目标文件", Checks: []string{"write-complete", "writer-source-regular"}},
		{Operation: "核验新文件属性和内容", Checks: []string{"reader-create-converged", "reader-target-present", "reader-target-size", "reader-target-mode", "reader-target-directory", "reader-target-open", "reader-target-length", "reader-target-content"}},
		{Operation: "删除并核验目标路径", Checks: []string{"reader-delete-converged", "reader-deleted"}},
	}, metadataPhases(phasesNegativeDentryCreatePublish))
	registerWorkflow("meta.negative_dentry_rename_publish", []string{"multi-client", "negative-dentry", "rename", "publish", "metadata"}, []workflowStep{
		{Operation: "查询尚未发布的目标", Checks: []string{"reader-target-absent"}},
		{Operation: "写入暂存文件", Checks: []string{"write-complete", "writer-source-regular"}},
		{Operation: "将暂存文件改名发布", Checks: []string{"rename-complete"}},
		{Operation: "核验负目录项失效后的文件", Checks: []string{"reader-publish-converged", "reader-source-absent", "reader-source-open-absent", "reader-target-present", "reader-target-size", "reader-target-mode", "reader-target-directory", "reader-target-open", "reader-target-length", "reader-target-content"}},
		{Operation: "删除已发布文件", Checks: []string{"delete-complete"}},
		{Operation: "核验已发布路径消失", Checks: []string{"reader-delete-converged", "reader-deleted"}},
	}, metadataPhases(phasesNegativeDentryRenamePublish))
	registerWorkflow("metadata.permission_change_visibility", []string{"three-client", "chmod", "metadata"}, []workflowStep{
		{Operation: "记录写端文件 inode", Checks: []string{"baseline"}},
		{Operation: "发布文件权限变更", Checks: []string{"mutation"}},
		{Operation: "核验两个读端的权限和 inode", Checks: []string{"reader1-mode", "reader2-mode", "same-inode"}},
	}, metadataPhases(phasesPermissionChangeVisibility))
	registerWorkflow("meta.readdir_mutation", []string{"multi-client", "directory", "readdir", "concurrency"}, []workflowStep{
		{Operation: "创建目录变更基线", Checks: []string{"seed-count"}},
		{Operation: "并发变更和分页扫描", Checks: []string{"concurrent-scan"}},
		{Operation: "核验最终目录与文件内容", Checks: []string{"final-pages-valid", "final-manifest", "final-file-content"}},
	}, metadataPhases(phasesReaddirMutation))
	registerWorkflow("meta.readdir_pagination_large_dir", []string{"multi-client", "directory", "readdir", "pagination"}, []workflowStep{
		{Operation: "创建分页目录数据集", Checks: []string{"writer-count"}},
		{Operation: "两端分页扫描并比对清单", Checks: []string{"writer-pages-valid", "writer-manifest", "reader-pages-valid", "reader-manifest"}},
		{Operation: "抽样核验文件属性", Checks: []string{"sample-stat"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			return phasesReaddirPagination(ctx, c, c.paramInt("file_count", 5000), c.paramInt("page_size", 257), begin)
		})
	})
	registerWorkflow("metadata.readdir_stat_manifest_consistency", []string{"multi-client", "readdir", "manifest"}, []workflowStep{
		{Operation: "创建目录清单样本", Checks: []string{"baseline"}},
		{Operation: "核验读端目录项", Checks: []string{"exact-set"}},
		{Operation: "核验读端文件身份", Checks: []string{"stat-identities"}},
		{Operation: "比对写端和读端清单", Checks: []string{"writer-manifest-expected", "reader-manifest-expected", "manifest-match"}},
	}, metadataPhases(phasesReaddirStatManifestConsistency))
	registerWorkflow("meta.remote_cache_rename_overwrite_atomicity", []string{"concurrency", "multi-client", "rename", "overwrite", "final-consistency", "remote-cache"}, []workflowStep{
		{Operation: "发布并核验覆盖基线", Checks: []string{"baseline-write-complete", "baseline-visible", "baseline-content"}},
		{Operation: "并发改名覆盖与读端采样", Checks: []string{"concurrent-reads-recorded", "concurrent-read-sampled"}},
		{Operation: "核验最终覆盖版本", Checks: []string{"final-visible", "final-length", "final-content"}},
		{Operation: "测量最终版本的远端缓存命中", Checks: []string{"cache-read-length", "cache-read-content", "cache-path"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			return phasesRenameOverwriteAtomicity(ctx, c, renameOptions{measureCache: true}, begin)
		})
	})
	registerConsistencyCase("meta.rename_overwrite_strict", func(ctx context.Context, c *CaseContext, begin workflowBegin) error {
		return phasesRenameOverwriteAtomicity(ctx, c, renameOptions{strictReads: true}, begin)
	}, pairRegistration, []string{"concurrency", "multi-client", "rename", "overwrite"}, []workflowStep{
		{Operation: "发布并核验覆盖基线", Checks: []string{"baseline-write-complete", "baseline-visible", "baseline-content"}},
		{Operation: "并发改名覆盖与读端采样", Checks: []string{"concurrent-reads-recorded", "concurrent-read-sampled"}},
		{Operation: "核验最终覆盖版本", Checks: []string{"final-visible", "final-length", "final-content"}},
	})
	registerWorkflow("meta.rename_overwrite_atomicity", []string{"concurrency", "multi-client", "rename", "overwrite", "final-consistency"}, []workflowStep{
		{Operation: "发布并核验覆盖基线", Checks: []string{"baseline-write-complete", "baseline-visible", "baseline-content"}},
		{Operation: "并发改名覆盖与读端采样", Checks: []string{"concurrent-reads-recorded", "concurrent-read-sampled"}},
		{Operation: "核验最终覆盖版本", Checks: []string{"final-visible", "final-length", "final-content"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			return phasesRenameOverwriteAtomicity(ctx, c, renameOptions{}, begin)
		})
	})
	registerWorkflow("metadata.rename_overwrite_identity", []string{"multi-client", "rename", "inode"}, []workflowStep{
		{Operation: "记录源文件和目标文件身份", Checks: []string{"baseline"}},
		{Operation: "改名覆盖目标文件", Checks: []string{"mutation"}},
		{Operation: "核验覆盖后的目标 inode", Checks: []string{"source-identity", "old-target-gone"}},
	}, metadataPhases(phasesRenameOverwriteIdentity))
	registerWorkflow("meta.rename_recreate_old_visibility", []string{"multi-client", "rename", "recreate", "metadata", "cache-invalidation"}, []workflowStep{
		{Operation: "写入旧路径的第一版文件", Checks: []string{"baseline/write-complete", "baseline/writer-regular"}},
		{Operation: "核验旧路径的第一版文件", Checks: []string{"baseline/converged", "baseline/directory", "baseline/old/present", "baseline/old/size", "baseline/old/mode", "baseline/old/open", "baseline/old/length", "baseline/old/content"}},
		{Operation: "将旧路径改名为新路径", Checks: []string{"rename/complete"}},
		{Operation: "确认旧名消失且新名可读", Checks: []string{"rename/converged", "rename/directory", "rename/old/absent", "rename/new/present", "rename/new/size", "rename/new/mode", "rename/new/open", "rename/new/length", "rename/new/content"}},
		{Operation: "在旧路径重建第二版文件", Checks: []string{"recreate/write-complete", "recreate/writer-regular"}},
		{Operation: "同时核验新旧路径的版本", Checks: []string{"recreate/converged", "recreate/directory", "recreate/old/present", "recreate/old/size", "recreate/old/mode", "recreate/old/open", "recreate/old/length", "recreate/old/content", "recreate/new/present", "recreate/new/size", "recreate/new/mode", "recreate/new/open", "recreate/new/length", "recreate/new/content"}},
		{Operation: "删除新旧路径", Checks: []string{"cleanup/unlink-complete"}},
		{Operation: "核验新旧路径均已删除", Checks: []string{"cleanup/converged", "cleanup/directory", "cleanup/old/absent", "cleanup/new/absent"}},
	}, metadataPhases(phasesRenameRecreateOldVisibility))
	registerWorkflow("meta.rename_visibility", []string{"multi-client", "rename", "readdir", "metadata"}, []workflowStep{
		{Operation: "创建并核验改名前基线", Checks: []string{"write-complete", "writer-source-regular", "reader-baseline-converged", "reader-baseline-length", "reader-baseline-content", "reader-baseline-size", "reader-baseline-mode", "reader-baseline-directory"}},
		{Operation: "改名并核验目录项及文件内容", Checks: []string{"rename-complete", "reader-rename-converged", "reader-old-absent", "reader-new-size", "reader-new-mode", "reader-new-directory", "reader-new-content"}},
		{Operation: "删除目标并核验不可见", Checks: []string{"reader-delete-converged", "reader-deleted"}},
	}, metadataPhases(phasesRenameVisibility))
	registerWorkflow("metadata.rsync_incremental", []string{"multi-client", "metadata", "manifest", "rsync"}, []workflowStep{
		{Operation: "首次同步并比较清单", Checks: []string{"initial-manifest"}},
		{Operation: "增量同步并比较清单", Checks: []string{"incremental-manifest"}},
	}, func(c *CaseContext) workflowRun {
		return func(ctx context.Context, step StepDefinition) error {
			phase := "initial"
			if step.Operation == "增量同步并比较清单" {
				phase = "incremental"
			}
			return runRsyncPhases(ctx, c, phase)
		}
	})
	registerWorkflow("metadata.rsync_small_file_dataset", []string{"multi-client", "metadata", "manifest", "rsync", "small-files"}, []workflowStep{
		{Operation: "导入小文件数据集", Checks: []string{"published"}},
		{Operation: "核验读端目录树清单", Checks: []string{"dataset-manifest"}},
	}, metadataPhases(phasesRsyncSmallFileDataset))
	registerWorkflow("meta.single_dir_create_visibility", []string{"concurrency", "multi-client", "directory", "create", "concurrent-visibility"}, []workflowStep{
		{Operation: "并发发布文件与扫描目录", Checks: []string{"writer-published-count", "reader-scans-during-create"}},
		{Operation: "核验最终目录清单与完整内容", Checks: []string{"reader-no-duplicate-entries", "reader-published-readable", "final-file-count", "final-converged", "final-manifest-content"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			return phasesSingleDirCreateVisibility(ctx, c, c.paramInt("file_count", 1000), begin)
		})
	})
	registerWorkflow("metadata.tar_backup_restore", []string{"multi-client", "metadata", "manifest", "tar"}, []workflowStep{
		{Operation: "恢复 tar 归档", Checks: []string{"published"}},
		{Operation: "核验读端目录树清单", Checks: []string{"archive-manifest"}},
	}, metadataPhases(phasesTarBackupRestore))
	registerWorkflow("metadata.three_client_convergence", []string{"three-client", "readdir", "inode"}, []workflowStep{
		{Operation: "建立写端目录身份基准", Checks: []string{"baseline"}},
		{Operation: "核验两个读端的目录项", Checks: []string{"reader1-set", "reader2-set"}},
		{Operation: "比对三个客户端的文件身份", Checks: []string{"identity-convergence"}},
	}, metadataPhases(phasesThreeClientConvergence))
	registerWorkflow("metadata.unlink_recreate_identity", []string{"multi-client", "unlink", "inode"}, []workflowStep{
		{Operation: "记录并持有旧 inode", Checks: []string{"baseline"}},
		{Operation: "删除旧路径", Checks: []string{"mutation"}},
		{Operation: "同名重建文件", Checks: []string{"recreated-length"}},
		{Operation: "核验同名新文件身份", Checks: []string{"new-inode", "new-size"}},
		{Operation: "核验并释放旧文件句柄", Checks: []string{"held-old-inode", "released"}},
	}, metadataPhases(phasesUnlinkRecreateIdentity))
	registerWorkflow("meta.remote_metadata_matrix", []string{"multi-client", "final-consistency", "normal-operation"}, []workflowStep{
		{Operation: "同步创建并核验元数据", Checks: []string{"create-published", "created-stat", "created-content", "created-directory"}},
		{Operation: "同步覆盖并核验元数据", Checks: []string{"overwrite-published", "overwritten-stat", "overwritten-content", "overwritten-directory"}},
		{Operation: "同步截断并核验元数据", Checks: []string{"truncate-published", "truncated-stat", "truncated-content", "truncated-directory"}},
		{Operation: "改名并核验新旧目录项", Checks: []string{"rename-published", "old-path-enoent", "renamed-stat", "renamed-content", "renamed-directory", "directory-renamed"}},
	}, metadataPhases(phasesRemoteMetadataMatrix))
	registerWorkflow("xattr.cross_client_visibility", []string{"multi-client", "xattr", "visibility"}, []workflowStep{
		{Operation: "设置扩展属性并跨端读取", Checks: []string{"file-created", "xattr-set", "reader-value"}},
		{Operation: "更新扩展属性并跨端核验新值", Checks: []string{"xattr-updated", "reader-updated"}},
		{Operation: "删除扩展属性并跨端确认键消失", Checks: []string{"xattr-removed", "reader-removed"}},
	}, metadataPhases(phasesXattrCrossClientVisibility))
	registerWorkflow("xattr.hardlink_inode_sharing", []string{"multi-client", "xattr", "hardlink"}, []workflowStep{
		{Operation: "建立硬链接并核验 inode", Checks: []string{"shared-inode"}},
		{Operation: "读取两个名称的初始属性", Checks: []string{"source-xattr", "alias-xattr"}},
		{Operation: "从源路径替换属性并通过别名核验", Checks: []string{"alias-updated"}},
	}, metadataPhases(phasesXattrHardlinkInodeSharing))
	registerWorkflow("xattr.large_value_boundary", []string{"xattr", "boundary"}, []workflowStep{
		{Operation: "创建用于大属性测试的文件", Checks: []string{"file-created"}},
		{Operation: "写入指定长度的扩展属性", Checks: []string{"large-set"}},
		{Operation: "读回并核对大属性的全部字节", Checks: []string{"large-content"}},
	}, metadataPhases(phasesXattrLargeValueBoundary))
	registerWorkflow("xattr.lifecycle_matrix", []string{"xattr", "lifecycle", "exception"}, []workflowStep{
		{Operation: "创建属性并核验初值", Checks: []string{"file-created", "create", "create-visible"}},
		{Operation: "替换属性并核验新值", Checks: []string{"replace", "replace-visible"}},
		{Operation: "列举并删除属性", Checks: []string{"listed", "removed"}},
	}, metadataPhases(phasesXattrLifecycleMatrix))
	registerWorkflow("xattr.namespace_mutation_matrix", []string{"xattr", "namespace", "exception"}, []workflowStep{
		{Operation: "创建并列举三个扩展属性", Checks: []string{"file-created", "keys-created", "keys-listed"}},
		{Operation: "替换中间键并核验三个值", Checks: []string{"middle-updated", "alpha-unchanged", "omega-unchanged"}},
		{Operation: "删除首键并核验剩余属性", Checks: []string{"edge-removed", "final-list", "final-middle", "final-omega"}},
		{Operation: "验证属性操作失败后原键值不变", Checks: []string{"duplicate/errno", "duplicate/keys", "duplicate/user.alpha", "duplicate/user.middle", "duplicate/user.omega", "missing/errno", "missing/keys", "missing/user.alpha", "missing/user.middle", "missing/user.omega"}},
	}, metadataPhases(phasesXattrNamespaceMutationMatrix))
	registerWorkflow("xattr.unlink_recreate_isolation", []string{"xattr", "unlink", "recreate"}, []workflowStep{
		{Operation: "创建带旧属性的文件并删除", Checks: []string{"old-created", "old-value", "unlinked"}},
		{Operation: "同名重建并核验属性隔离", Checks: []string{"recreated", "old-xattr-absent", "new-value"}},
	}, metadataPhases(phasesXattrUnlinkRecreateIsolation))
	registerWorkflow("quota.cross_directory_move_accounting", []string{"quota", "rename"}, []workflowStep{
		{Operation: "设置并核验目录配额", Checks: []string{"limit-set"}},
		{Operation: "将源文件移入配额目录", Checks: []string{"moved"}},
		{Operation: "查询移动后的配额用量", Checks: []string{"accounted"}},
		{Operation: "清除目录配额", Checks: []string{"restored"}},
	}, metadataPhases(phasesQuotaCrossDirectoryMove))
	registerWorkflow("quota.fs_capacity_boundary", []string{"quota", "capacity"}, []workflowStep{
		{Operation: "设置并核验文件系统配额", Checks: []string{"limit-set"}},
		{Operation: "写入低于配额上限的数据", Checks: []string{"under-limit"}},
		{Operation: "写入恰好到达配额上限的数据", Checks: []string{"equal-limit"}},
		{Operation: "尝试超过配额上限的写入", Checks: []string{"over-limit"}},
		{Operation: "读取配额用量", Checks: []string{"usage-visible"}},
		{Operation: "清除文件系统配额", Checks: []string{"restored"}},
	}, metadataPhases(phasesQuotaFilesystemCapacity))
	registerWorkflow("quota.fs_inode_boundary", []string{"quota", "inode"}, []workflowStep{
		{Operation: "设置并核验文件系统配额", Checks: []string{"limit-set"}},
		{Operation: "写入低于配额上限的数据", Checks: []string{"under-limit"}},
		{Operation: "写入恰好到达配额上限的数据", Checks: []string{"equal-limit"}},
		{Operation: "尝试超过配额上限的写入", Checks: []string{"over-limit"}},
		{Operation: "读取配额用量", Checks: []string{"usage-visible"}},
		{Operation: "清除文件系统配额", Checks: []string{"restored"}},
	}, metadataPhases(phasesQuotaFilesystemInodes))
	registerWorkflow("quota.mutation_reclaim_matrix", []string{"quota", "reclaim"}, []workflowStep{
		{Operation: "设置并核验目录配额", Checks: []string{"limit-set"}},
		{Operation: "写入数据并核验目标目录用量", Checks: []string{"accounted"}},
		{Operation: "删除文件并核验用量回收", Checks: []string{"reclaimed"}},
		{Operation: "清除目录配额", Checks: []string{"restored"}},
	}, metadataPhases(phasesQuotaMutationReclaim))
	registerWorkflow("quota.subdir_capacity_inode_matrix", []string{"quota", "directory"}, []workflowStep{
		{Operation: "设置并核验目录配额", Checks: []string{"limit-set"}},
		{Operation: "写入数据并核验目标目录用量", Checks: []string{"accounted"}},
		{Operation: "清除目录配额", Checks: []string{"restored"}},
	}, metadataPhases(phasesQuotaSubdirMatrix))
	registerWorkflow("dirstat.basic_delta_matrix", []string{"dirstat"}, []workflowStep{
		{Operation: "读取空目录统计基线", Checks: []string{"baseline"}},
		{Operation: "变更目录并核验同步统计", Checks: []string{"delta"}},
		{Operation: "以递归扫描核验目录统计", Checks: []string{"reconciled"}},
	}, metadataPhases(phasesDirStatBasicDelta))
	registerWorkflow("dirstat.recursive_reconcile", []string{"dirstat", "recursive"}, []workflowStep{
		{Operation: "读取空目录统计基线", Checks: []string{"baseline"}},
		{Operation: "变更目录并核验同步统计", Checks: []string{"delta"}},
		{Operation: "以递归扫描核验目录统计", Checks: []string{"reconciled"}},
	}, metadataPhases(phasesDirStatRecursiveReconcile))
	registerWorkflow("dirstat.rename_accounting", []string{"dirstat", "rename"}, []workflowStep{
		{Operation: "读取空目录统计基线", Checks: []string{"baseline"}},
		{Operation: "变更目录并核验同步统计", Checks: []string{"delta"}},
		{Operation: "以递归扫描核验目录统计", Checks: []string{"reconciled"}},
	}, metadataPhases(phasesDirStatRenameAccounting))
	registerWorkflow("trash.delete_restore_integrity", []string{"trash", "restore"}, []workflowStep{
		{Operation: "写入待删除文件", Checks: []string{"created"}},
		{Operation: "删除文件并列举回收站", Checks: []string{"listed"}},
		{Operation: "恢复并核对文件和回收站", Checks: []string{"restored", "entry-gone"}},
	}, metadataPhases(phasesTrashDeleteRestoreIntegrity))
	registerWorkflow("warmup.directory_filelist_matrix", []string{"warmup", "cache"}, []workflowStep{
		{Operation: "创建目录预热的数据集", Checks: []string{"prepared-files"}},
		{Operation: "提交目录预热请求", Checks: []string{"directory-warm"}},
		{Operation: "按文件清单预热", Checks: []string{"filelist-warm"}},
		{Operation: "读取目标和对照文件", Checks: []string{"content/scope/a", "content/scope/b", "content/scope/guard", "content-intact"}},
	}, metadataPhases(phasesWarmupDirectoryFilelistMatrix))
	registerWorkflow("mount_subdir.bidirectional_visibility", []string{"multi-client", "subdir-mount", "visibility"}, []workflowStep{
		{Operation: "从全量挂载写入并在子目录读取", Checks: []string{"full-created", "sub-read"}},
		{Operation: "从子目录写入并在全量挂载读取", Checks: []string{"sub-created", "full-read"}},
		{Operation: "从全量挂载覆盖并在子目录读取", Checks: []string{"full-overwrite", "sub-overwrite-read"}},
		{Operation: "从子目录删除并在全量挂载确认", Checks: []string{"sub-removed", "full-absent"}},
	}, metadataPhases(phasesSubdirBidirectionalVisibility))
	registerWorkflow("mount_subdir.nested_mapping", []string{"managed", "subdir", "nested"}, []workflowStep{
		{Operation: "通过完整挂载写入正向文件", Checks: []string{"full-write"}},
		{Operation: "通过子目录挂载核验正向文件", Checks: []string{"sub-read"}},
		{Operation: "通过子目录挂载写入反向文件", Checks: []string{"sub-write"}},
		{Operation: "通过完整挂载核验反向文件", Checks: []string{"full-read", "mapping-exact"}},
	}, metadataPhases(phasesNestedSubdirMapping))
	registerWorkflow("mount_subdir.remount_persistence", []string{"multi-client", "subdir-mount", "remount"}, []workflowStep{
		{Operation: "发布待重挂验证的文件", Checks: []string{"published"}},
		{Operation: "从子目录挂载核验初始内容", Checks: []string{"before-remount"}},
		{Operation: "重新挂载子目录", Checks: []string{"remounted"}},
		{Operation: "通过新挂载核验持久内容", Checks: []string{"after-remount"}},
	}, metadataPhases(phasesSubdirRemountPersistence))
	registerWorkflow("mount_subdir.rename_boundary_visibility", []string{"managed", "subdir", "rename"}, []workflowStep{
		{Operation: "将文件移入子目录并核验", Checks: []string{"rename-in-visible"}},
		{Operation: "将文件移出子目录并核验", Checks: []string{"rename-out-absent", "rename-out-full"}},
	}, metadataPhases(phasesSubdirRenameBoundaryVisibility))
}
