package cases

func init() {
	registerConsistencyCase("meta.publish_add", publishJoint("add"), peerAndCold, []string{"multi-client", "metadata", "joint-publication", "rename"}, []workflowStep{
		{Operation: "准备目录并跨端修改", Checks: []string{"prepared"}},
		{Operation: "改名并记录首查", Checks: []string{"published"}},
		{Operation: "判定时限并复查目录树", Checks: []string{"early", "final", "repeat"}},
	})
	registerConsistencyCase("meta.publish_delete", publishJoint("delete"), peerAndCold, []string{"multi-client", "metadata", "joint-publication", "rename"}, []workflowStep{
		{Operation: "准备目录并跨端修改", Checks: []string{"prepared"}},
		{Operation: "改名并记录首查", Checks: []string{"published"}},
		{Operation: "判定时限并复查目录树", Checks: []string{"early", "final", "repeat"}},
	})
	registerConsistencyCase("meta.publish_edit", publishJoint("edit"), peerAndCold, []string{"multi-client", "metadata", "joint-publication", "rename"}, []workflowStep{
		{Operation: "准备目录并跨端修改", Checks: []string{"prepared"}},
		{Operation: "改名并记录首查", Checks: []string{"published"}},
		{Operation: "判定时限并复查目录树", Checks: []string{"early", "final", "repeat"}},
	})
	registerConsistencyCase("meta.publish_positive", publishJoint("positive"), peerWriter, []string{"multi-client", "metadata", "joint-publication", "rename"}, []workflowStep{
		{Operation: "准备目录并跨端修改", Checks: []string{"prepared"}},
		{Operation: "改名并记录首查", Checks: []string{"published"}},
		{Operation: "判定时限并复查目录树", Checks: []string{"early", "final", "repeat"}},
	})
	registerConsistencyCase("meta.publish_negative", publishJoint("negative"), peerWriter, []string{"multi-client", "metadata", "joint-publication", "rename"}, []workflowStep{
		{Operation: "准备目录并跨端修改", Checks: []string{"prepared"}},
		{Operation: "改名并记录首查", Checks: []string{"published"}},
		{Operation: "判定时限并复查目录树", Checks: []string{"early", "final", "repeat"}},
	})
	registerConsistencyCase("meta.publish_first", publishJoint("first"), peerAndCold, []string{"multi-client", "metadata", "joint-publication", "rename"}, []workflowStep{
		{Operation: "准备目录并跨端修改", Checks: []string{"prepared"}},
		{Operation: "改名并记录首查", Checks: []string{"published"}},
		{Operation: "判定时限并复查目录树", Checks: []string{"early", "final", "repeat"}},
	})
	registerConsistencyCase("meta.swap_plain", swapJoint("plain"), pairRegistration, []string{"multi-client", "metadata", "joint-publication", "rename"}, []workflowStep{
		{Operation: "预热第一代目录树", Checks: []string{"prepared"}},
		{Operation: "切换两棵目录树", Checks: []string{"published"}},
		{Operation: "核对替换可见性与稳定性", Checks: []string{"early", "final", "repeat"}},
	})
	registerConsistencyCase("meta.swap_local", swapJoint("local"), invalidationPlan{profile: "local-read-cto"}.registration, []string{"multi-client", "metadata", "joint-publication", "rename"}, []workflowStep{
		{Operation: "预热第一代目录树", Checks: []string{"prepared", "warm/first", "warm/repeat"}},
		{Operation: "切换两棵目录树", Checks: []string{"published"}},
		{Operation: "核对替换可见性与稳定性", Checks: []string{"early", "final", "repeat"}},
	})
	registerConsistencyCase("meta.swap_layered", swapJoint("layered"), invalidationPlan{profile: "layered-fill-cto"}.registration, []string{"multi-client", "metadata", "joint-publication", "rename"}, []workflowStep{
		{Operation: "预热第一代目录树", Checks: []string{"prepared", "warm/first", "warm/repeat"}},
		{Operation: "切换两棵目录树", Checks: []string{"published"}},
		{Operation: "核对替换可见性与稳定性", Checks: []string{"early", "final", "repeat"}},
	})
	registerConsistencyCase("data.hot_replace", hotJoint(false), writebackPair, []string{"multi-client", "data", "joint-publication", "rename"}, []workflowStep{
		{Operation: "预热单字节文件", Checks: []string{"prepared"}},
		{Operation: "同步并原子替换", Checks: []string{"published"}},
		{Operation: "核对首次访问及后续版本", Checks: []string{"early", "final", "repeat"}},
	})
	registerConsistencyCase("data.hot_replace_held", hotJoint(true), writebackPair, []string{"multi-client", "data", "joint-publication", "rename"}, []workflowStep{
		{Operation: "预热单字节文件", Checks: []string{"prepared"}},
		{Operation: "同步并原子替换", Checks: []string{"published"}},
		{Operation: "核对首次访问及后续版本", Checks: []string{"early", "final", "repeat", "held"}},
	})
	registerConsistencyCase("data.overlap_serial", transitionWorkflow(serialOverlap, 8, 8192, false, true), peerAndCold, []string{"multi-client", "data", "joint-publication", "concurrency"}, []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	})
}
