package report

import (
	"dingofs-test/internal/configfile"
	"encoding/json"
	"fmt"
	"html"
	"sort"
	"strings"
)

// DefinitionSnapshot is captured by the runner. Rendering never consults the current catalog.
type ClientRequirementsSnapshot struct {
	Mode              string `json:"mode"`
	MinReaders        int    `json:"min_readers,omitempty"`
	IndependentMounts bool   `json:"independent_mounts"`
	SameFilesystem    bool   `json:"same_filesystem"`
	SameNamespaceRoot bool   `json:"same_namespace_root,omitempty"`
}
type ExecutionSnapshot struct {
	AttachedMetricsRole  string                     `json:"attached_metrics_role,omitempty"`
	Clients              ClientRequirementsSnapshot `json:"clients"`
	Capabilities         []string                   `json:"capabilities,omitempty"`
	ConsistencyContracts []string                   `json:"consistency_contracts,omitempty"`
	CacheMembers         []string                   `json:"cache_members,omitempty"`
}
type DefinitionSnapshot struct {
	Execution   *ExecutionSnapshot `json:"execution,omitempty"`
	Description string             `json:"description"`
	CacheLayers []string           `json:"cache_layers,omitempty"`
	Operations  []string           `json:"operations,omitempty"` // historical reports only
	Parameters  map[string]string  `json:"parameters,omitempty"`
	Steps       []StepSnapshot     `json:"steps"`
	// Legacy fields are read from historical snapshots; new runs leave them absent.
	AcceptanceSummary string `json:"acceptance_summary,omitempty"`
	MinVerifiedBytes  *int64 `json:"min_verified_bytes,omitempty"`
}
type StepSnapshot struct {
	ID           string            `json:"id"`
	Description  string            `json:"description"`
	Actor        string            `json:"actor,omitempty"`
	Operation    string            `json:"operation,omitempty"`
	Generation   int               `json:"generation,omitempty"`
	Source       string            `json:"source,omitempty"`
	Checks       []string          `json:"checks"`
	Expectations map[string]string `json:"expectations,omitempty"`
}

func md(s string) string {
	s = html.EscapeString(s)
	for _, c := range []string{"\\", "|", "`", "*", "_", "[", "]", "#"} {
		s = strings.ReplaceAll(s, c, "\\"+c)
	}
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r", ""), "\n", "<br>")
}
func WriteMarkdown(dir string, r Report) error {
	return AtomicWrite(dir, "report.md", []byte(RenderMarkdown(r)))
}

// RenderMarkdown presents evidence without recalculating or upgrading any status.
func RenderMarkdown(r Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# DingoFS 测试报告\n\nRunID：%s；Suite：%s；Suite 完整性标记：%t；取消：%t。\n\n", md(r.RunID), md(r.SuiteName), r.SuiteComplete, r.Cancelled)
	if r.RunName != "" {
		fmt.Fprintf(&b, "**%s**　类型 %s　环境 %s　执行 %s\n\n[执行清单](manifest.json)\n\n", md(r.RunName), md(r.RunType), md(r.RunEnvironment), md(r.ExecutionID))
	}
	if r.KeepReport {
		b.WriteString("**长期保留**\n\n")
	}
	summary := r.Summary()
	q := summary.Scenarios
	fmt.Fprintf(&b, "**%s**　范围 `%s`　退出码 `%d`　测试用例 %d 个　测试场景 %d 个\n\n", summary.Verdict, md(summary.Scope), summary.ExitCode, q.Cases, q.Total)
	fmt.Fprintf(&b, "断言场景 %d 个，已通过 %d 个，失败 %d 个，未判定 %d 个。另有诊断场景 %d 个。计划执行项 %d 个，静态排除 %d 项。\n\n", q.Assertions, q.AssertionStatuses[Pass], q.AssertionStatuses[Fail], q.Unresolved, q.Observations, q.PlannedItems, summary.Excluded)
	if q.Legacy {
		b.WriteString("历史记录按用例和配置名估算场景。\n\n")
	}
	if r.Context != nil {
		fmt.Fprintf(&b, "CI 声明　%s　%s　%s　%s　%s　%s\n\n", md(r.Context.Revision), md(r.Context.Branch), md(r.Context.BuiltAt), md(r.Context.Trigger), md(r.Context.Filesystem), md(r.Context.Storage))
	}
	for _, v := range summary.Versions {
		fmt.Fprintf(&b, "- 组件 %s　%s　%s　%s\n", md(v.Component), md(v.Target), md(v.Version), md(v.Source))
	}
	for _, v := range summary.IssueMatches {
		fmt.Fprintf(&b, "- 问题关联 %s　%s / %s　%s　%s　%s\n", md(v.Issue), md(v.Group), md(v.Case), md(v.Step), md(string(v.Status)), md(v.Reason))
	}
	if r.HasDiagnostics() {
		b.WriteString("\n[查看失败现场](diagnostics.json)\n\n")
	}
	if r.SelectionScope == "mount" {
		b.WriteString("单挂载自测只验证所选操作。普通 POSIX 挂载也能执行，不能据此确认 DingoFS 集成验收通过。\n\n")
	}
	if r.unfinished() {
		b.WriteString("本次运行尚未定稿，以下状态是初始快照。\n\n")
	}
	for _, message := range summary.Errors {
		fmt.Fprintf(&b, "- 运行或清理异常　%s\n", md(message))
	}
	for _, gap := range summary.Gaps {
		fmt.Fprintf(&b, "- 必测项未通过　%s\n", md(gap))
	}
	if len(summary.Errors)+len(summary.Gaps) > 0 {
		b.WriteString("\n")
	}
	if len(summary.Retests) > 0 {
		fmt.Fprintf(&b, "## 复测对照\n\n原运行 `%s`\n\n| 批次 | 用例 | 原结果 | 本次结果 |\n| --- | --- | --- | --- |\n", md(r.ParentRun))
		for _, item := range summary.Retests {
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", md(item.Group), md(item.Case), md(string(item.Before)), md(string(item.After)))
		}
		b.WriteString("\n")
	}
	if len(summary.Issues) > 0 {
		b.WriteString("## 未通过与观察项\n\n| 状态 | 用例 | 批次 / 环境组合 | 步骤 / 检查 | 首条证据 |\n| --- | --- | --- | --- | --- |\n")
		for _, issue := range summary.Issues {
			fmt.Fprintf(&b, "| %s | %s | %s<br>%s | %s<br>%s | %s |\n", md(string(issue.Status)), md(issue.Case), md(issue.Group), md(issue.Profile), md(issue.Step), md(issue.Check), md(issue.Reason))
		}
		b.WriteString("\n")
	}
	b.WriteString("通过条件来自本次运行的定义快照。检查表按 ID 展示实际证据，缺失的检查显示为未记录。有步骤日志的用例还展示步骤状态、耗时和对应的 Helper 事件。\n\n")
	e := r.ObservedEfficiency()
	if len(r.Groups) > 0 {
		fmt.Fprintf(&b, "已进入 %d 个环境批次，客户端批次准备 %d 次。%d 个客户端任务中，%d 个在同一会话的首个任务之后开始。确认就绪挂载 %d 次，释放挂载 %d 次。用例内客户端重启周期 %d 次。\n\n", e.Batches, e.ClientPreparations, e.DispatchedClientTasks, e.TasksAfterFirstInSession, e.ReadyMounts, e.ReleasedMounts, e.ClientRestarts)
	}
	for _, c := range r.Cases {
		if c.ConsistencyContract != "" {
			b.WriteString("普通最终一致性用例按用例自身的观察窗口判定。专项用例各自按首次打开、读端缓存过期、并发采样或句柄操作判定。实际观察时间见 observations。\n\n")
			break
		}
	}
	for _, group := range r.Groups {
		if group.ClientLifecycle == nil {
			continue
		}
		c := group.ClientLifecycle
		fmt.Fprintf(&b, "批次 %s：已启动进程 %d，确认就绪挂载 %d，已释放客户端 %d，已释放挂载 %d。客户端准备耗时 %s，关闭耗时 %s。\n\n", md(group.GroupID), c.Started, c.ReadyMounts, c.Released, c.ReleasedMounts, group.PrepareDuration, group.CloseDuration)
	}
	for _, group := range r.Groups {
		if len(group.ResourcePolicies) == 0 {
			continue
		}
		fmt.Fprintf(&b, "## 资源使用策略：%s\n\n以下是配置意图，不表示资源已经创建或清理成功；实际状态见 Group 状态、资源日志和观测结果。创建资源不代表后端或机器完全独占。\n\n| 资源 | 名称 | 来源 | 配置目标 | 范围 | 回收责任与条件 |\n|---|---|---|---|---|---|\n", md(group.GroupID))
		for _, p := range group.ResourcePolicies {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", md(p.Kind), md(p.Name), md(p.Source), md(p.Target), md(p.Scope), md(p.Cleanup))
		}
		b.WriteString("\n")
	}
	if len(r.AttachedMounts) > 0 {
		b.WriteString("## 已有挂载识别结果\n\n以下资源由外部管理，框架不卸载客户端或删除文件系统。\n\n| Group | Role | 挂载路径 | 文件系统 | Source | Root | Host ID | Mount ID | 运行用户 | UID | GID | 补充组 |\n|---|---|---|---|---|---|---|---|---|---:|---:|---|\n")
		for _, m := range r.AttachedMounts {
			user, uid, gid, groups := "", "", "", ""
			if m.ProcessIdentity != nil {
				user = m.ProcessIdentity.User
				uid = fmt.Sprint(m.ProcessIdentity.UID)
				gid = fmt.Sprint(m.ProcessIdentity.GID)
				values := make([]string, len(m.ProcessIdentity.Groups))
				for i, group := range m.ProcessIdentity.Groups {
					values[i] = fmt.Sprint(group)
				}
				groups = strings.Join(values, ", ")
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %d | %s | %s | %s | %s |\n", md(m.GroupID), md(m.Role), md(m.Mount), md(m.Filesystem), md(m.Identity.Source), md(m.Identity.Root), md(m.Identity.HostID), m.Identity.MountID, md(user), uid, gid, md(groups))
		}
		b.WriteString("\n")
	}
	if len(r.ClientConfigs) > 0 {
		b.WriteString("## 客户端配置证据\n\n| Group | 角色 | 节点 | 配置 / 状态 | 文件路径 | SHA-256 | 参数（脱敏） | 说明 |\n|---|---|---|---|---|---|---|---|\n")
		for _, evidence := range r.ClientConfigs {
			if evidence.BaseConfig != nil {
				writeClientConfigRow(&b, evidence, "基础配置", evidence.BaseConfig, "")
			}
			label, note := evidence.Status, evidence.Reason
			if evidence.Status == "generated" {
				label = "本次 client.conf"
				if len(evidence.ConfigOverrides) > 0 {
					note = "覆盖的基础参数：" + strings.Join(evidence.ConfigOverrides, ", ")
				}
			}
			writeClientConfigRow(&b, evidence, label, evidence.Snapshot, note)
		}
		b.WriteString("\n")
	}
	for _, c := range r.Cases {
		fmt.Fprintf(&b, "## %s — %s\n\n结果：%s；Group：%s；Instance：%s；耗时：%s；已验证字节：%d。\n\n", md(c.ID), md(c.CaseName), md(string(c.Status)), md(c.GroupID), md(c.InstanceID), c.RunDuration, c.VerifiedBytes)
		if c.BusinessModule != "" {
			fmt.Fprintf(&b, "业务归属　%s / %s\n\n", md(c.BusinessDomain), md(c.BusinessModule))
		}
		if c.EnvironmentProfile != "" {
			fmt.Fprintf(&b, "Suite %s · 环境 Profile %s\n\n", md(c.Suite), md(c.EnvironmentProfile))
		}
		fmt.Fprintf(&b, "定义版本：%d；SHA-256：%s。\n\n", c.CaseDefinitionVersion, md(c.CaseDefinitionSHA256))
		if c.CaseContractSHA256 != "" {
			fmt.Fprintf(&b, "执行契约 SHA-256：%s。\n\n", md(c.CaseContractSHA256))
		}
		if len(c.JointPhases) > 0 {
			b.WriteString("| 步骤 | 客户端路径 | 本地加载 B | 远程读取 B | 对象 GET B | GET 次数 | 本地填充 B | 对象 PUT B | 远端填充 B | 远端暂存 B | 判定 |\n| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |\n")
			for _, p := range c.JointPhases {
				fmt.Fprintf(&b, "| %s | %s | %d | %d | %d | %s | %d | %d | %d | %d | %s |\n", md(p.StepID), md(string(p.Phase)), p.ReadDelta.LocalBytes, p.ReadDelta.RemoteBytes, p.ObjectDelta.GetBytes, jointGetCount(p), p.WriteDelta.CacheBytes, p.ObjectDelta.PutBytes, p.WriteDelta.RemoteCacheBytes, p.WriteDelta.RemotePutBytes, md(string(p.Status)))
			}
			b.WriteString("\n")
		}
		if ev := c.CacheClear; ev != nil {
			scope := "本地缓存清理"
			if c.ID == "cache.joint_remote_expire_refill" {
				scope = "独占成员缓存过期"
			}
			fmt.Fprintf(&b, "%s前后用量 %d → %d B，参数恢复 %t。\n\n", scope, ev.BeforeBytes, ev.AfterBytes, ev.FlagsRestored)
		}
		for _, ev := range c.NodeReads {
			fmt.Fprintf(&b, "缓存节点 %s · %s · 命中 %d 次，未命中 %d 次，回源 %d 字节，GET %d 次，错误 %d 次。%s\n\n", md(ev.Phase), md(ev.Status), ev.Delta.Hits, ev.Delta.Misses, ev.Delta.GetBytes, ev.Delta.GetRequests, ev.Delta.Errors, md(ev.Reason))
		}
		if ev := c.ServerFlush; ev != nil {
			fmt.Fprintf(&b, "节点上传 %s · %s · 预期 %d 字节，共 %d 个样本。%s\n\n", md(ev.FaultWindow), md(ev.Status), ev.ExpectedBytes, len(ev.Samples), md(ev.Reason))
		}
		if c.ConsistencyContract != "" {
			fmt.Fprintf(&b, "判定契约 %s\n\n", md(c.ConsistencyContract))
		}
		if p := c.CTOPolicy; p != nil {
			fmt.Fprintf(&b, "CTO 模式 %s，%s。首次创建立即检查。", md(p.Mode), md(p.Reason))
			if len(p.Updates) > 0 {
				fmt.Fprintf(&b, "更新阶段 %s 从写端关闭后等待 %d 秒。", md(strings.Join(p.Updates, ", ")), p.WindowS)
			}
			fmt.Fprint(&b, "\n\n")
		}
		if c.PublicationWindow > 0 {
			fmt.Fprintf(&b, "普通步骤观察窗口 %s\n\n", c.PublicationWindow)
		}
		for _, boundary := range c.CacheBoundaries {
			fmt.Fprintf(&b, "%s 的 %s 为 %d 秒，来源 %s，判定时间为操作完成后 %d 秒。\n\n", md(boundary.Role), md(boundary.Flag), boundary.TTLS, md(boundary.Source), boundary.WindowS)
		}
		if len(c.CTOExpiryControls) > 0 {
			fmt.Fprint(&b, "缓存过期对照仅用于诊断，严格 CTO 仍以首次打开为准。时间从写端关闭成功算起。\n\n")
			fmt.Fprint(&b, "| 阶段 | 对照 | 目标秒数 | 发起秒数 | 内容版本 | 实读字节 | SHA-256 | 结果 | 详情 |\n|---|---|---:|---:|---|---:|---|---|---|\n")
			for _, v := range c.CTOExpiryControls {
				mode := map[string]string{"same-file": "原文件重读", "delayed-only": "独立文件延迟首读", "setup": "参数检查"}[v.Mode]
				fmt.Fprintf(&b, "| %s | %s | %d | %.6f | %s | %d | %s | %s | %s |\n", md(v.Phase), mode, v.WindowS, v.Started.Seconds(), md(v.Version), v.Length, md(v.Digest), v.Status, md(v.Detail))
			}
			fmt.Fprintln(&b)
		}
		snapshot := c.DefinitionSnapshot
		if snapshot != nil {
			fmt.Fprintf(&b, "%s\n\n", md(snapshot.Description))
			if len(snapshot.CacheLayers) > 0 {
				fmt.Fprintf(&b, "缓存层：%s。\n\n", md(strings.Join(snapshot.CacheLayers, ", ")))
			}
			if len(snapshot.Operations) > 0 {
				fmt.Fprintf(&b, "历史操作索引（说明）：%s。\n\n", md(strings.Join(snapshot.Operations, ", ")))
			}
			if e := snapshot.Execution; e != nil {
				fmt.Fprintf(&b, "客户端需求：%s；独立挂载：%t；同一文件系统：%t。\n\n", md(e.Clients.Mode), e.Clients.IndependentMounts, e.Clients.SameFilesystem)
				if e.Clients.SameNamespaceRoot {
					b.WriteString("两个客户端须从同一命名空间根访问文件。\n\n")
				}
				if e.Clients.MinReaders > 0 {
					fmt.Fprintf(&b, "最少读端：%d；范围：Group 中配置的全部读端。\n\n", e.Clients.MinReaders)
				}
				if len(e.Capabilities) > 0 {
					fmt.Fprintf(&b, "所需能力：%s。\n\n", md(strings.Join(e.Capabilities, ", ")))
				}
				if len(e.ConsistencyContracts) > 0 {
					fmt.Fprintf(&b, "支持的一致性契约：%s。\n\n", md(strings.Join(e.ConsistencyContracts, ", ")))
				}
				if len(e.CacheMembers) > 0 {
					fmt.Fprintf(&b, "所需缓存成员：%s。\n\n", md(strings.Join(e.CacheMembers, ", ")))
				}
			}
			if snapshot.AcceptanceSummary != "" {
				fmt.Fprintf(&b, "历史验收摘要（说明文字）：%s\n\n", md(snapshot.AcceptanceSummary))
			}
			if snapshot.MinVerifiedBytes != nil {
				fmt.Fprintf(&b, "历史最低验证字节（仅保留原始记录）：%d。\n\n", *snapshot.MinVerifiedBytes)
			}
			keys := make([]string, 0, len(snapshot.Parameters))
			for k := range snapshot.Parameters {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Fprintf(&b, "- %s：%s\n", md(k), md(snapshot.Parameters[k]))
			}
			b.WriteString("\n")
		} else {
			b.WriteString("无定义快照：保留原始检查列表，不用当前 YAML 补写历史阶段。\n\n")
		}
		writeStepTable(&b, c)
		checks := map[string][]CheckResult{}
		for _, v := range c.Checks {
			checks[v.Key] = append(checks[v.Key], v)
		}
		shown := map[string]bool{}
		table := func(keys []string, expectations map[string]string) {
			if len(expectations) > 0 {
				b.WriteString("| 通过条件 | 检查 ID | 结果 | 预期与实际 / 证据原文 |\n|---|---|---|---|\n")
			} else {
				b.WriteString("| 检查 | 结果 | 预期与实际 / 证据原文 |\n|---|---|---|\n")
			}
			for _, k := range keys {
				shown[k] = true
				label := md(k)
				if len(expectations) > 0 {
					label = md(expectations[k]) + " | " + label
				}
				values := checks[k]
				if len(values) == 0 {
					fmt.Fprintf(&b, "| %s | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |\n", label)
					continue
				}
				for _, v := range values {
					state := "FAIL"
					if v.Passed {
						state = "PASS"
					}
					fmt.Fprintf(&b, "| %s | %s | %s |\n", label, state, md(v.Detail))
				}
			}
			b.WriteString("\n")
		}
		if snapshot != nil {
			for _, s := range snapshot.Steps {
				fmt.Fprintf(&b, "### %s：%s\n\n", md(s.ID), md(s.Description))
				table(s.Checks, s.Expectations)
			}
		}
		var remaining []string
		seen := map[string]bool{}
		for _, k := range c.Required {
			if !shown[k] && !seen[k] {
				remaining = append(remaining, k)
				seen[k] = true
			}
		}
		for _, v := range c.Checks {
			if !shown[v.Key] && !seen[v.Key] {
				remaining = append(remaining, v.Key)
				seen[v.Key] = true
			}
		}
		if len(remaining) > 0 {
			b.WriteString("### 未分组检查\n\n")
			table(remaining, nil)
		}
		if len(c.Observations) > 0 {
			b.WriteString("### 观察证据\n\n完整逐轮证据见 report.json 的 observations；下表保留每个观察阶段的最后一轮。观察阶段名称来自执行器，不自动等同 YAML 步骤 ID。\n\n| 观察阶段 | 轮次 | 距阶段开始 | 最后一轮证据 |\n|---|---|---|---|\n")
			var order []string
			latest := map[string]VisibilityObservation{}
			for _, o := range c.Observations {
				if _, ok := latest[o.Phase]; !ok {
					order = append(order, o.Phase)
				}
				latest[o.Phase] = o
			}
			for _, phase := range order {
				o := latest[phase]
				raw, _ := json.Marshal(o)
				fmt.Fprintf(&b, "| %s | %d | %s | %s |\n", md(phase), o.Attempt, o.Elapsed, md(string(raw)))
			}
			b.WriteString("\n")
		}
		if c.SkipReason != "" {
			fmt.Fprintf(&b, "跳过原因：%s\n\n", md(c.SkipReason))
		}
		for _, e := range c.Errors {
			fmt.Fprintf(&b, "- 用例错误：%s\n", md(e))
		}
		b.WriteString("\n")
	}
	b.WriteString("## 组与清理\n\n")
	for _, g := range r.Groups {
		fmt.Fprintf(&b, "- %s：%s\n", md(g.GroupID), md(g.State))
		for _, e := range g.Errors {
			fmt.Fprintf(&b, "- 组错误：%s\n", md(e))
		}
	}
	for _, e := range r.Errors {
		fmt.Fprintf(&b, "- 运行错误：%s\n", md(e))
	}
	for _, e := range r.CleanupErrors {
		fmt.Fprintf(&b, "- 清理错误：%s\n", md(e))
	}
	return b.String()
}

func writeClientConfigRow(b *strings.Builder, evidence ClientConfigEvidence, label string, snapshot *configfile.Snapshot, note string) {
	host := evidence.Host
	if host == "" {
		host = "local"
	}
	var path, digest string
	var flags []string
	if snapshot != nil {
		path, digest = snapshot.Path, snapshot.SHA256
		for key, value := range snapshot.Flags {
			flags = append(flags, key+"="+value)
		}
		sort.Strings(flags)
	}
	fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s | %s | %s |\n", md(evidence.GroupID), md(evidence.Role), md(host), md(label), md(path), md(digest), md(strings.Join(flags, ", ")), md(note))
}
