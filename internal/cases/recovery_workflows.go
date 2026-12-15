package cases

import "context"

func registerRecovery(id string, tags []string, steps []workflowStep, handler Handler) {
	registerWorkflow(id, tags, steps, func(c *CaseContext) workflowRun {
		return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
			local := *c
			local.recoveryBegin = func(i int) (context.Context, error) { return begin(steps[i].Operation) }
			return handler(ctx, &local)
		})
	})
}
func recoveryPhase(ctx context.Context, c *CaseContext, index int) (context.Context, error) {
	if c == nil || c.recoveryBegin == nil {
		return ctx, nil
	}
	sample := ctx.Value(recoverySamplingKey{})
	next, err := c.recoveryBegin(index)
	if sample != nil {
		next = context.WithValue(next, recoverySamplingKey{}, sample)
	}
	return next, err
}
func init() {
	registerRecovery("data.fsync_crash_recovery", []string{"multi-client", "fsync", "crash", "persistence"}, []workflowStep{{"准备恢复标记", []string{"ownership-prepared"}}, {"同步写入并关闭文件", []string{"fsync-write-complete", "writer-closed", "writer-metadata"}}, {"终止写端并恢复挂载", []string{"client-restarted"}}, {"核验恢复后的内容和元数据", []string{"first-open/after-recovery", "content/after-recovery", "metadata/after-recovery", "eof/after-recovery", "read/after-recovery", "stable/after-recovery"}}}, FsyncCrashRecovery)
	registerRecovery("data.fdatasync_open_crash_recovery", []string{"multi-client", "fdatasync", "crash", "durability"}, []workflowStep{{"准备恢复标记", []string{"ownership-prepared"}}, {"同步文件数据并保持句柄打开", []string{"fdatasync-write-complete"}}, {"终止写端并恢复挂载", []string{"client-restarted"}}, {"核验恢复后的内容和元数据", []string{"first-open/after-recovery", "content/after-recovery", "metadata/after-recovery", "eof/after-recovery", "read/after-recovery", "stable/after-recovery"}}}, FdatasyncOpenCrashRecovery)
	registerRecovery("data.open_unsynced_crash_diagnostic", []string{"multi-client", "crash", "diagnostic"}, []workflowStep{{"准备恢复标记", []string{"ownership-prepared"}}, {"写入并保持未同步句柄打开", []string{"writes-acknowledged"}}, {"终止写端并恢复挂载", []string{"client-restarted"}}, {"记录恢复后的首次读取", []string{"observation-recorded"}}}, openUnsyncedCrashDiagnostic)
	registerRecovery("data.close_only_crash_diagnostic", []string{"multi-client", "crash", "diagnostic"}, []workflowStep{{"准备恢复标记", []string{"ownership-prepared"}}, {"写入并直接关闭文件", []string{"writes-acknowledged"}}, {"终止写端并恢复挂载", []string{"client-restarted"}}, {"记录恢复后的首次读取", []string{"observation-recorded"}}}, closeOnlyCrashDiagnostic)
	registerRecovery("data.remount_persistence", []string{"multi-client", "fsync", "remount", "persistence"}, []workflowStep{{"同步写入并关闭文件", []string{"fsync-write-complete", "writer-closed"}}, {"读端核验重挂载前基线", []string{"baseline-converged", "baseline-length", "baseline-content"}}, {"重挂载并获取新读端", []string{"client-restarted"}}, {"读端核验重挂载后的内容", []string{"remount-read-within-window", "remount-length", "remount-content"}}}, RemountPersistence)
	registerRecovery("data.writeback_remote_persistence", []string{"multi-client", "writeback", "stage", "remount", "persistence"}, []workflowStep{{"同步写入并关闭文件", []string{"fsync-write-complete", "writer-closed"}}, {"读端核验重挂载前基线", []string{"baseline-converged", "baseline-length", "baseline-content"}}, {"等待上传排空并以新缓存重启", []string{"client-restarted"}}, {"读端核验重挂载后的内容", []string{"remount-read-within-window", "remount-length", "remount-content"}}}, WritebackRemotePersistence)
	registerRecovery("data.writeback_restart_recovery", []string{"multi-client", "writeback", "stage", "remount", "recovery"}, []workflowStep{{"同步写入并关闭文件", []string{"fsync-write-complete", "writer-closed"}}, {"读端核验重挂载前基线", []string{"baseline-converged", "baseline-length", "baseline-content"}}, {"复用缓存重启并核验积压回放", []string{"client-restarted"}}, {"读端核验重挂载后的内容", []string{"remount-read-within-window", "remount-length", "remount-content"}}}, WritebackRestartRecovery)
}
