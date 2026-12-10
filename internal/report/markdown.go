package report

import (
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
}
type ExecutionSnapshot struct {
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
	b.WriteString("检查表保留检查 ID。通过条件取自本次运行保存的定义快照。缺失结果显示为未记录，不推断已经通过或尚未执行。内容检查的 Detail 中数字是长度，Passed 来自 checker 的内容判定。耗时只展示报告已有的用例耗时和观察时间，不推算单项检查耗时。\n\n")
	for _, c := range r.Cases {
		if c.ConsistencyContract == "final-consistency" {
			b.WriteString("跨客户端采用 10 秒最终一致性：发布后 10 秒边界启动最终观察。静默等待或持续采样的方式以本次用例定义为准，不能将两种负载的结果混同。结果不证明严格 CTO。历史 first-open/stable/converged 检查键表示边界样本或逻辑窗口，真实读取起止时间见 observations；边界读取的 RPC 可以稍后完成。\n\n")
			break
		}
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
		b.WriteString("## 客户端配置证据\n\n`unknown` 表示未取得证据，不能据此认定满足严格 close-to-open。\n\n| Group | Role | 状态 | 路径 | SHA-256 | 允许公开的参数 | 原因 |\n|---|---|---|---|---|---|---|\n")
		for _, evidence := range r.ClientConfigs {
			path, digest := "", ""
			var flags []string
			if evidence.Snapshot != nil {
				path, digest = evidence.Snapshot.Path, evidence.Snapshot.SHA256
				keys := make([]string, 0, len(evidence.Snapshot.Flags))
				for key := range evidence.Snapshot.Flags {
					keys = append(keys, key)
				}
				sort.Strings(keys)
				for _, key := range keys {
					flags = append(flags, key+"="+evidence.Snapshot.Flags[key])
				}
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s |\n", md(evidence.GroupID), md(evidence.Role), md(evidence.Status), md(path), md(digest), md(strings.Join(flags, ", ")), md(evidence.Reason))
		}
		b.WriteString("\n")
	}
	for _, c := range r.Cases {
		fmt.Fprintf(&b, "## %s — %s\n\n结果：%s；Group：%s；Instance：%s；耗时：%s；已验证字节：%d。\n\n", md(c.ID), md(c.CaseName), md(string(c.Status)), md(c.GroupID), md(c.InstanceID), c.RunDuration, c.VerifiedBytes)
		fmt.Fprintf(&b, "定义版本：%d；SHA-256：%s。\n\n", c.CaseDefinitionVersion, md(c.CaseDefinitionSHA256))
		if c.CaseContractSHA256 != "" {
			fmt.Fprintf(&b, "执行契约 SHA-256：%s。\n\n", md(c.CaseContractSHA256))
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
