package cases

func init() {
	registerConsistencyCase("fs.metadata_single", singleMetadata, singleRegistration, []string{"metadata", "meta-basic"}, []workflowStep{
		{Operation: "创建并核对空目录", Checks: []string{"mkdir"}},
		{Operation: "创建硬链接并移除一个名称", Checks: []string{"hardlink"}},
		{Operation: "移动相对符号链接", Checks: []string{"symlink"}},
		{Operation: "修改并回读文件权限", Checks: []string{"chmod"}},
		{Operation: "设置时间并保持未指定字段", Checks: []string{"times"}},
		{Operation: "截断到零后重新扩展", Checks: []string{"truncate"}},
	})
	registerConsistencyCase("fs.metadata_errno", singleErrno, singleRegistration, []string{"metadata", "meta-integrity", "exception"}, []workflowStep{
		{Operation: "准备文件与旁路目录", Checks: []string{"baseline"}},
		{Operation: "查询普通文件的子项", Checks: []string{"stat/errno", "stat/state"}},
		{Operation: "列举普通文件", Checks: []string{"list-file/errno", "list-file/state"}},
		{Operation: "列举缺失目录", Checks: []string{"list-missing/errno", "list-missing/state"}},
		{Operation: "删除从未创建的文件", Checks: []string{"missing/errno", "missing/state"}},
		{Operation: "重复删除文件", Checks: []string{"repeat/errno", "repeat/state"}},
		{Operation: "指定负长度截断", Checks: []string{"negative/errno", "negative/state"}},
		{Operation: "截断目录", Checks: []string{"directory/errno", "directory/state"}},
	})
	registerConsistencyCase("meta.directory_reuse_visibility", directoryReuse, readersRegistration, []string{"metadata", "multi-client", "directory"}, []workflowStep{
		{Operation: "预热不存在和已存在目录", Checks: []string{"warm"}},
		{Operation: "新建删除并立即同名重建", Checks: []string{"writer"}},
		{Operation: "独立端首查与预热端到期复核", Checks: []string{"cold", "hot"}},
	})
}
