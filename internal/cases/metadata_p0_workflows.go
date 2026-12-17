package cases

func init() {
	registerConsistencyCase("fs.cross_parent_lifecycle", crossParentLifecycle, singleRegistration, []string{"metadata", "meta-basic"}, []workflowStep{
		{Operation: "创建双目录与源文件", Checks: []string{"source"}},
		{Operation: "跨父目录移动并改名", Checks: []string{"old", "parents", "identity", "content"}},
		{Operation: "删除文件并移除空目录", Checks: []string{"gone", "empty"}},
	})
	registerConsistencyCase("meta.unlink_open_race", unlinkOpenRace, pairRegistration, []string{"metadata", "meta-concurrency", "multi-client", "concurrency"}, []workflowStep{
		{Operation: "双端准备并预读八个文件", Checks: []string{"warm"}},
		{Operation: "跨端并发删除与打开", Checks: []string{"overlap", "legal"}},
		{Operation: "核对双端删除终态", Checks: []string{"writer", "reader"}},
	})
	registerConsistencyCase("metadata.access_revocation", accessRevocation, pairRegistration, []string{"metadata", "meta-permissions", "multi-client"}, []workflowStep{
		{Operation: "核实两端身份并授权读取", Checks: []string{"users", "granted"}},
		{Operation: "撤销其他用户读取权限", Checks: []string{"denied", "private"}},
		{Operation: "恢复其他用户读取权限", Checks: []string{"restored"}},
	})
	registerConsistencyCase("fs.directory_failure_integrity", directoryFailureIntegrity, singleRegistration, []string{"metadata", "meta-integrity", "exception"}, []workflowStep{
		{Operation: "重复创建已有目录", Checks: []string{"duplicate/errno", "duplicate/state", "duplicate/content"}},
		{Operation: "删除非空目录并复核", Checks: []string{"nonempty/errno", "nonempty/state", "nonempty/content"}},
	})
}
