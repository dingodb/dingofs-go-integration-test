package cases

import "context"

func directDataPhases(ctx context.Context) workflowBegin {
	return func(string) (context.Context, error) { return ctx, nil }
}
func dataWorkflow(body func(context.Context, *CaseContext, workflowBegin) error) func(*CaseContext) workflowRun {
	return func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error { return body(ctx, c, begin) })
	}
}

func init() {
	registerWorkflow("io.block_size_integrity_matrix", []string{"multi-client", "io", "integrity"}, []workflowStep{
		{Operation: "按指定尺寸写入并核对摘要", Checks: []string{"digest/4096"}},
		{Operation: "按指定尺寸写入并核对摘要", Checks: []string{"digest/131072"}},
		{Operation: "按指定尺寸写入并核对摘要", Checks: []string{"digest/4194304"}},
		{Operation: "按指定尺寸写入并核对摘要", Checks: []string{"digest/16777216"}},
		{Operation: "按指定尺寸写入并核对摘要", Checks: []string{"digest/67108864", "all-block-sizes"}},
		{Operation: "重复首个尺寸并比较摘要", Checks: []string{"repeatable"}},
	}, blockSizeWorkflow)

	registerWorkflow("data.hardlink_open_fd_lifecycle", []string{"multi-client", "held-fd", "hardlink"}, []workflowStep{
		{Operation: "发布文件并创建硬链接", Checks: []string{"linked"}},
		{Operation: "通过别名保留读句柄", Checks: []string{"opened"}},
		{Operation: "删除原路径和硬链接", Checks: []string{"unlinked-original", "unlinked-alias"}},
		{Operation: "删除后从原句柄读回数据", Checks: []string{"held-content"}},
	}, dataWorkflow(hardlinkOpenFDPhases))

	registerWorkflow("data.rename_open_fd_persistence", []string{"multi-client", "held-fd", "rename"}, []workflowStep{
		{Operation: "记录打开句柄的初始状态", Checks: []string{"original-size"}},
		{Operation: "改名并保留原句柄", Checks: []string{"renamed"}},
		{Operation: "通过原句柄核对内容和身份", Checks: []string{"held-content", "held-inode"}},
	}, dataWorkflow(renameOpenFDPhases))

	registerWorkflow("data.truncate_open_fd_visibility", []string{"multi-client", "held-fd", "truncate"}, []workflowStep{
		{Operation: "发布文件并保留读句柄", Checks: []string{"opened"}},
		{Operation: "将文件截断至三字节", Checks: []string{"truncated"}},
		{Operation: "从原句柄核对截断结果", Checks: []string{"truncated-content", "truncated-size"}},
	}, dataWorkflow(truncateOpenFDPhases))

	registerWorkflow("data.overwrite_reopen_visibility", []string{"multi-client", "held-fd", "normal-operation"}, []workflowStep{
		{Operation: "打开并读取旧版本", Checks: []string{"v1-prefix-content"}},
		{Operation: "覆盖写入新版本", Checks: []string{"overwrite-length"}},
		{Operation: "等待观察窗口并重新打开", Checks: []string{"reopened"}},
		{Operation: "通过新句柄校验新版", Checks: []string{"reopen-length", "reopen-content"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(_ context.Context, begin workflowBegin) error {
			return runOverwriteReopen(c, false, begin)
		})
	})

	registerWorkflow("data.write_during_read_consistency", []string{"multi-client", "held-fd", "normal-operation"}, []workflowStep{
		{Operation: "打开并读取旧版本", Checks: []string{"v1-prefix-content"}},
		{Operation: "覆盖写入新版本", Checks: []string{"overwrite-length"}},
		{Operation: "观察覆盖后的旧句柄", Checks: []string{"held-read"}},
		{Operation: "关闭旧句柄并重新打开", Checks: []string{"reopened"}},
		{Operation: "通过新句柄校验新版", Checks: []string{"reopen-length", "reopen-content"}},
	}, dataWorkflow(writeDuringReadPhases))

	registerWorkflow("io.random_sequential_pattern_matrix", []string{"multi-client", "io", "random", "integrity"}, []workflowStep{
		{Operation: "写入并校验四种模式", Checks: []string{"client2/sequential", "client2/reverse", "client2/random", "client2/overlap"}},
		{Operation: "重复随机写入并校验", Checks: []string{"client2/random-repeat", "repeatable"}},
	}, randomPatternWorkflow)
}

func init() {
	registerWorkflow("data.hardlink_inode_coherence", []string{"multi-client", "hardlink", "inode"}, []workflowStep{
		{Operation: "发布文件并建立硬链接", Checks: []string{"source-published", "link-created"}},
		{Operation: "核对两个路径的 inode 和内容", Checks: []string{"same-inode", "nlink-two", "alias-content"}},
		{Operation: "删除原路径并核对剩余链接", Checks: []string{"source-absent", "remaining-inode", "remaining-nlink", "remaining-link"}},
	}, dataWorkflow(hardlinkInodeCoherencePhases))

	registerWorkflow("data.symlink_semantics", []string{"multi-client", "symlink", "metadata"}, []workflowStep{
		{Operation: "创建文件和符号链接", Checks: []string{"target-created", "link-created"}},
		{Operation: "核对链接及其目标", Checks: []string{"readlink-target", "lstat-link", "stat-target", "content-through-link"}},
	}, dataWorkflow(symlinkSemanticsPhases))

	registerWorkflow("data.fsync_visibility", []string{"multi-client", "fsync", "visibility", "open-fd"}, []workflowStep{
		{Operation: "写入并同步保留句柄", Checks: []string{"fsync-write-complete"}},
		{Operation: "从独立读端打开并校验", Checks: []string{"reader-converged", "reader-length", "reader-content"}},
	}, dataWorkflow(fsyncVisibilityPhases))

	registerWorkflow("data.close_to_open_visibility", []string{"multi-client", "fsync", "final-consistency", "metadata"}, []workflowStep{
		{Operation: "写入同步并关闭", Checks: []string{"write-complete", "writer-size"}},
		{Operation: "重新打开并核对属性与内容", Checks: []string{"reader-converged", "reader-length", "reader-content", "reader-size", "reader-mtime"}},
	}, dataWorkflow(closeToOpenVisibilityPhases))

	registerWorkflow("data.multi_reader_visibility", []string{"multi-client", "visibility"}, []workflowStep{
		{Operation: "发布供多个读端读取的文件", Checks: []string{"reader-count", "write-complete"}},
		{Operation: "并发核对独立读端", Checks: []string{"all-readers-converged", "all-readers-content"}},
	}, dataWorkflow(multiReaderVisibilityPhases))

	registerWorkflow("data.chunk_boundary_partial_overwrite", []string{"multi-client", "chunk-boundary", "pwrite", "truncate", "remount"}, []workflowStep{
		{Operation: "写入边界文件并修改", Checks: []string{"writer-published"}},
		{Operation: "原挂载核验覆盖文件", Checks: []string{"baseline-overwrite-minus-1-size", "baseline-overwrite-minus-1-digest", "baseline-overwrite-minus-1-guard", "baseline-overwrite-exact-size", "baseline-overwrite-exact-digest", "baseline-overwrite-exact-guard", "baseline-overwrite-plus-1-size", "baseline-overwrite-plus-1-digest", "baseline-overwrite-plus-1-guard"}},
		{Operation: "原挂载核验截断文件", Checks: []string{"baseline-truncate-minus-1-size", "baseline-truncate-minus-1-digest", "baseline-truncate-minus-1-guard", "baseline-truncate-exact-size", "baseline-truncate-exact-digest", "baseline-truncate-exact-guard", "baseline-truncate-plus-1-size", "baseline-truncate-plus-1-digest", "baseline-truncate-plus-1-guard", "baseline-converged"}},
		{Operation: "重新挂载客户端", Checks: []string{"client-restarted"}},
		{Operation: "新挂载核验覆盖文件", Checks: []string{"remount-overwrite-minus-1-size", "remount-overwrite-minus-1-digest", "remount-overwrite-minus-1-guard", "remount-overwrite-exact-size", "remount-overwrite-exact-digest", "remount-overwrite-exact-guard", "remount-overwrite-plus-1-size", "remount-overwrite-plus-1-digest", "remount-overwrite-plus-1-guard"}},
		{Operation: "新挂载核验截断文件", Checks: []string{"remount-truncate-minus-1-size", "remount-truncate-minus-1-digest", "remount-truncate-minus-1-guard", "remount-truncate-exact-size", "remount-truncate-exact-digest", "remount-truncate-exact-guard", "remount-truncate-plus-1-size", "remount-truncate-plus-1-digest", "remount-truncate-plus-1-guard", "remount-converged"}},
	}, dataWorkflow(chunkBoundaryPartialOverwritePhases))

	registerWorkflow("data.serial_strict_matrix", []string{"multi-client", "serial", "final-consistency", "overwrite", "truncate", "rename", "recreate"}, []workflowStep{
		{Operation: "发布初始版本并验证", Checks: []string{"publish/v1", "first-open/v1", "content/v1", "metadata/v1", "eof/v1", "read/v1", "stable/v1"}},
		{Operation: "覆盖并验证", Checks: []string{"publish/v2", "first-open/v2", "content/v2", "metadata/v2", "eof/v2", "read/v2", "stable/v2"}},
		{Operation: "缩短并验证", Checks: []string{"publish/v3", "first-open/v3", "content/v3", "metadata/v3", "eof/v3", "read/v3", "stable/v3"}},
		{Operation: "改名并核对旧路径", Checks: []string{"publish/v4", "old-path-absent", "first-open/v4", "content/v4", "metadata/v4", "eof/v4", "read/v4", "stable/v4"}},
		{Operation: "删除重建并核对新版本", Checks: []string{"deleted-path-absent", "publish/v5", "first-open/v5", "content/v5", "metadata/v5", "eof/v5", "read/v5", "stable/v5"}},
	}, dataWorkflow(serialStrictMatrixPhases))

	registerWorkflow("data.generation_invalidation_matrix", []string{"multi-client", "generation", "cache-invalidation", "rename", "truncate", "remount"}, []workflowStep{
		{Operation: "发布初始版本并预热", Checks: []string{"initial-published"}},
		{Operation: "逐代更新并从热读端校验", Checks: []string{"hot-all-generations"}},
		{Operation: "冷读端校验最终版本", Checks: []string{"cold-final"}},
		{Operation: "重挂载后核对最终版本", Checks: []string{"hot-remounted", "hot-after-remount"}},
	}, dataWorkflow(generationMatrixPhases))

	registerWorkflow("data.writeback_rename_publish", []string{"multi-client", "final-consistency", "normal-operation"}, []workflowStep{
		{Operation: "发布并读取原文件", Checks: []string{"baseline-published", "baseline-visible"}},
		{Operation: "同步临时文件后改名替换", Checks: []string{"temporary-fsynced", "rename-published", "first-open-new", "temporary-absent"}},
	}, dataWorkflow(writebackRenamePublishPhases))

	registerWorkflow("data.writeback_rename_held_fd", []string{"multi-client", "final-consistency", "normal-operation"}, []workflowStep{
		{Operation: "发布原文件并保留句柄", Checks: []string{"old-published", "old-warmed", "old-fd-held"}},
		{Operation: "替换路径并区分新旧句柄", Checks: []string{"temporary-fsynced", "rename-published", "new-first-open", "old-fd-content"}},
	}, dataWorkflow(writebackRenameHeldFDPhases))

	registerWorkflow("data.writeback_recreate_inode", []string{"multi-client", "final-consistency", "normal-operation"}, []workflowStep{
		{Operation: "发布原 inode 并保留句柄", Checks: []string{"old-published", "old-visible", "old-inode-known", "old-fd-held"}},
		{Operation: "删除重建后验证 inode 与句柄", Checks: []string{"path-absent", "new-published", "new-visible", "inode-changed", "old-fd-content"}},
	}, dataWorkflow(writebackRecreateInodePhases))

	registerWorkflow("data.two_writer_truncate_append", []string{"multi-client", "final-consistency", "normal-operation"}, []workflowStep{
		{Operation: "第一写端发布原文件", Checks: []string{"writer-a-published", "writer-a-visible"}},
		{Operation: "移交所有权并截断", Checks: []string{"writer-b-owned", "truncate-published", "truncate-visible"}},
		{Operation: "第二写端重写并验证", Checks: []string{"rewrite-published", "rewrite-visible"}},
		{Operation: "追加并校验完整内容", Checks: []string{"append-complete", "append-visible"}},
	}, dataWorkflow(twoWriterTruncateAppendPhases))

	registerWorkflow("data.writeback_stale_stage_no_replay", []string{"multi-client", "writeback", "stage", "version", "normal-unmount"}, []workflowStep{
		{Operation: "发布旧版并确认旧块待上传", Checks: []string{"v1-published", "v1-visible", "old-stage-write", "stage-pending"}},
		{Operation: "移交所有权并发布新版", Checks: []string{"v2-published", "v2-visible"}},
		{Operation: "卸载旧写端并确认新版稳定", Checks: []string{"old-writer-stopped", "v2-stable", "cold-reader-remounted", "v2-after-remount"}},
	}, dataWorkflow(writebackStaleStageNoReplayPhases))

	registerWorkflow("data.unlink_recreate_visibility", []string{"multi-client", "cache-invalidation", "unlink", "recreate"}, []workflowStep{
		{Operation: "写入并观察原版本", Checks: []string{"write-complete/v1", "reader-converged/v1", "reader-length/v1", "reader-content/v1"}},
		{Operation: "删除并观察旧路径消失", Checks: []string{"reader-delete-converged/v1", "reader-deleted/v1"}},
		{Operation: "重建路径并读取新版", Checks: []string{"write-complete/v2", "reader-converged/v2", "reader-length/v2", "reader-content/v2"}},
		{Operation: "删除重建的文件", Checks: []string{"reader-cleanup-converged", "reader-cleaned"}},
	}, dataWorkflow(unlinkRecreateVisibilityPhases))

	registerWorkflow("data.truncate_extend_zero_fill", []string{"multi-client", "truncate", "zero-fill"}, []workflowStep{
		{Operation: "写入并核对原文件", Checks: []string{"write-complete", "reader-baseline-converged", "reader-baseline-length", "reader-baseline-content"}},
		{Operation: "扩展文件并验证零填充", Checks: []string{"extend-complete", "reader-extend-converged", "reader-extended-exists", "reader-extended-size", "reader-extended-length", "reader-extended-prefix", "reader-extended-zero-fill"}},
		{Operation: "删除并验证读端路径消失", Checks: []string{"reader-delete-converged", "reader-deleted"}},
	}, dataWorkflow(truncateExtendZeroFillPhases))

	registerWorkflow("data.unlink_open_fd", []string{"multi-client", "unlink", "open-fd"}, []workflowStep{
		{Operation: "创建文件并保留读句柄", Checks: []string{"write-complete"}},
		{Operation: "删除路径并验证打开的句柄", Checks: []string{"held-content", "path-enoent", "path-converged"}},
	}, dataWorkflow(unlinkOpenFDPhases))

	registerWorkflow("data.sparse_seek_write", []string{"multi-client", "sparse", "seek", "zero-fill"}, []workflowStep{
		{Operation: "定位写入稀疏文件", Checks: []string{"empty-created", "tail-write"}},
		{Operation: "核验空洞尾部与摘要", Checks: []string{"reader-size", "reader-digest", "reader-converged", "hole-zero", "tail-content", "eof"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			return sparseSeekWritePhases(ctx, c, int64(c.paramSize("hole_offset", 64<<20)), begin)
		})
	})

	registerWorkflow("data.truncate_append_visibility", []string{"multi-client", "truncate", "append", "content", "metadata"}, []workflowStep{
		{Operation: "写入并观察初始文件", Checks: []string{"baseline/write-complete", "baseline/converged", "baseline/size", "baseline/length", "baseline/content"}},
		{Operation: "截断并验证空文件", Checks: []string{"truncate/complete", "truncate/converged", "truncate/size", "truncate/length", "truncate/content"}},
		{Operation: "重写并核对文件", Checks: []string{"rewrite/write-complete", "rewrite/converged", "rewrite/size", "rewrite/length", "rewrite/content"}},
		{Operation: "追加并核对前缀和尾部", Checks: []string{"append/write-complete", "append/converged", "append/size", "append/length", "append/prefix", "append/suffix", "append/content"}},
		{Operation: "删除并核对路径消失", Checks: []string{"cleanup/remove-complete", "cleanup/converged", "cleanup/absent"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			return truncateAppendVisibilityPhases(ctx, c, false, begin)
		})
	})

	registerWorkflow("data.truncate_append_continuous_visibility", []string{"multi-client", "truncate", "append", "content", "metadata"}, []workflowStep{
		{Operation: "写入并观察初始文件", Checks: []string{"baseline/write-complete", "baseline/converged", "baseline/size", "baseline/length", "baseline/content"}},
		{Operation: "截断并验证空文件", Checks: []string{"truncate/complete", "truncate/converged", "truncate/size", "truncate/length", "truncate/content"}},
		{Operation: "重写并核对文件", Checks: []string{"rewrite/write-complete", "rewrite/converged", "rewrite/size", "rewrite/length", "rewrite/content"}},
		{Operation: "追加并核对前缀和尾部", Checks: []string{"append/write-complete", "append/converged", "append/size", "append/length", "append/prefix", "append/suffix", "append/content"}},
		{Operation: "删除并核对路径消失", Checks: []string{"cleanup/remove-complete", "cleanup/converged", "cleanup/absent"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			return truncateAppendVisibilityPhases(ctx, c, true, begin)
		})
	})

	registerWorkflow("data.overwrite_visibility", []string{"multi-client", "overwrite", "visibility"}, []workflowStep{
		{Operation: "写入并验证第一版", Checks: []string{"write-complete/v1", "reader-converged/v1", "reader-length/v1", "reader-content/v1"}},
		{Operation: "覆盖并验证第二版", Checks: []string{"write-complete/v2", "reader-converged/v2", "reader-length/v2", "reader-content/v2"}},
		{Operation: "删除并确认路径消失", Checks: []string{"reader-delete-converged", "reader-deleted"}},
	}, dataWorkflow(overwriteVisibilityPhases))

	registerWorkflow("data.remote_cache_overwrite_visibility", []string{"multi-client", "remote-cache", "overwrite", "visibility"}, []workflowStep{
		{Operation: "写入并验证第一版", Checks: []string{"write-complete/v1", "reader-converged/v1", "reader-length/v1", "reader-content/v1"}},
		{Operation: "覆盖并验证第二版", Checks: []string{"write-complete/v2", "reader-converged/v2", "reader-length/v2", "reader-content/v2"}},
		{Operation: "测量第二版直接读取的远程缓存指标", Checks: []string{"cache-read-length", "cache-read-content", "cache-path"}},
		{Operation: "删除并确认路径消失", Checks: []string{"reader-delete-converged", "reader-deleted"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			return remoteCacheOverwriteVisibilityPhases(ctx, c, false, begin)
		})
	})

	registerWorkflow("data.remote_shared_cache_overwrite_visibility", []string{"multi-client", "shared-cache", "overwrite", "invalidation"}, []workflowStep{
		{Operation: "写入并验证第一版", Checks: []string{"write-complete/v1", "reader-converged/v1", "reader-length/v1", "reader-content/v1", "cache-read-length/v1", "cache-read-content/v1", "cache-path/v1"}},
		{Operation: "覆盖并验证第二版", Checks: []string{"write-complete/v2", "reader-converged/v2", "reader-length/v2", "reader-content/v2", "cache-read-length", "cache-read-content", "cache-path"}},
		{Operation: "删除并确认路径消失", Checks: []string{"reader-delete-converged", "reader-deleted"}},
	}, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			return remoteCacheOverwriteVisibilityPhases(ctx, c, true, begin)
		})
	})

	registerWorkflow("data.close_to_open_overwrite_visibility", []string{"multi-client", "final-consistency", "overwrite", "fsync", "metadata"}, []workflowStep{
		{Operation: "写入并预热原版本", Checks: []string{"write-complete/v1", "writer-size/v1", "reader-converged/v1", "reader-length/v1", "reader-content/v1", "reader-size/v1", "reader-mtime/v1"}},
		{Operation: "关闭文件后核对覆盖版本", Checks: []string{"write-complete/v2", "writer-size/v2", "reader-converged/v2", "reader-length/v2", "reader-content/v2", "reader-size/v2", "reader-mtime/v2"}},
		{Operation: "同步关闭后核对覆盖版本", Checks: []string{"write-complete/v3", "writer-size/v3", "reader-converged/v3", "reader-length/v3", "reader-content/v3", "reader-size/v3", "reader-mtime/v3"}},
	}, dataWorkflow(closeToOpenOverwriteVisibilityPhases))

	registerWorkflow("data.chunk_cache_matrix", []string{"multi-client", "chunk-boundary", "pwrite", "truncate", "cache-invalidation"}, []workflowStep{
		{Operation: "发布初始边界文件", Checks: []string{"publish/v1"}},
		{Operation: "热读端核验初始文件", Checks: []string{"first-open/hot-v1", "content/hot-v1", "metadata/hot-v1", "eof/hot-v1", "read/hot-v1", "stable/hot-v1"}},
		{Operation: "首次跨边界同步定位写", Checks: []string{"publish/v2"}},
		{Operation: "热读端核验首次覆盖", Checks: []string{"first-open/hot-v2", "content/hot-v2", "metadata/hot-v2", "eof/hot-v2", "read/hot-v2", "stable/hot-v2"}},
		{Operation: "第二次跨边界同步定位写", Checks: []string{"publish/v3"}},
		{Operation: "热读端核验第二次覆盖", Checks: []string{"first-open/hot-v3", "content/hot-v3", "metadata/hot-v3", "eof/hot-v3", "read/hot-v3", "stable/hot-v3"}},
		{Operation: "同步截断至块边界前", Checks: []string{"publish/v4"}},
		{Operation: "热读端核验截断结果", Checks: []string{"first-open/hot-v4", "content/hot-v4", "metadata/hot-v4", "eof/hot-v4", "read/hot-v4", "stable/hot-v4"}},
		{Operation: "冷读端核验截断结果", Checks: []string{"first-open/cold-v4", "content/cold-v4", "metadata/cold-v4", "eof/cold-v4", "read/cold-v4", "stable/cold-v4"}},
		{Operation: "两端核对保留的末字节", Checks: []string{"guard/hot", "guard/cold"}},
	}, dataWorkflow(chunkCacheMatrixPhases))

	registerWorkflow("data.size_transition_matrix", []string{"multi-client", "size", "truncate", "zero-fill", "final-consistency"}, []workflowStep{
		{Operation: "创建一字节初始文件", Checks: []string{"initial-created"}},
		{Operation: "截断为空文件并核验", Checks: []string{"publish/empty", "first-open/empty", "content/empty", "metadata/empty", "eof/empty", "read/empty", "stable/empty"}},
		{Operation: "扩展到小文件并核验零填充", Checks: []string{"publish/small", "first-open/small", "content/small", "metadata/small", "eof/small", "read/small", "stable/small"}},
		{Operation: "扩展到中等文件并核验零填充", Checks: []string{"publish/medium", "first-open/medium", "content/medium", "metadata/medium", "eof/medium", "read/medium", "stable/medium"}},
		{Operation: "扩展到大文件并核验零填充", Checks: []string{"publish/large", "first-open/large", "content/large", "metadata/large", "eof/large", "read/large", "stable/large"}},
	}, dataWorkflow(sizeTransitionMatrixPhases))
}
