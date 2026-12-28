package cli

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"dingofs-test/internal/matrixrun"
	"dingofs-test/internal/runner"
)

func dryRunTotals(s *runner.DryRunSummary) string {
	return fmt.Sprintf("%d 个测试用例，%d 个测试场景（断言 %d，诊断 %d） · %d 个批次，选中 %d 项，不适用 %d 项，缺失必选项 %d，预计初始挂载 %d 次、最终卸载 %d 次",
		s.SelectedCases, s.UniqueScenarios, s.AssertionScenarios, s.ObservationScenarios, s.Batches, s.SelectedTasks, s.InapplicableTasks, s.UnmetRequiredSelections, s.EstimatedInitialMounts, s.EstimatedFinalUnmounts)
}

func planSummary(p runner.PlanReport) string {
	return planSummaryWithCoverage(p, nil)
}

func planSummaryWithCoverage(p runner.PlanReport, coverage *matrixrun.Coverage) string {
	if p.DryRun == nil {
		return "无法生成离线计划，请检查配置。\n"
	}
	var out strings.Builder
	out.WriteString(matrixRunSummary(coverage))
	if p.RequireDirectCTO {
		fmt.Fprintln(&out, "无缓存 CTO · 待在线核验写端、读端各 8 个参数")
	}
	if e := p.Preparation; e != nil && e.Spec.Server != nil {
		d := e.Spec.Server
		fmt.Fprintf(&out, "服务端准备 · %s · %s / %s · %s · %s · %s · %s（离线未探测）\n", e.Policy, d.ClusterID, d.Managed, d.User, d.Topology, strings.Join(d.Endpoints, ","), e.Spec.Components[0].TargetVersion)
	}
	if p.SuiteDescription != "" {
		fmt.Fprintf(&out, "套件 · %s  %s\n", p.SuiteName, p.SuiteDescription)
	}
	fmt.Fprintf(&out, "离线计划 · %s\nRun 并发上限 · 同时 %d 个组（Group），每组 %d 个用例（Case）。资源冲突时等待。挂载估算不含用例中的重挂载。\n",
		dryRunTotals(p.DryRun), p.GroupJobs, p.Jobs)

	if coverage != nil && coverage.Baseline != "none" {
		cells := make([]runner.PlanItem, 0, len(coverage.Targets))
		for _, row := range coverage.Targets {
			mark := "+"
			if row.Covered {
				mark = "B"
			}
			cells = append(cells, runner.PlanItem{CaseID: row.Case, EnvironmentProfile: row.Profile, Applicability: mark})
		}
		writeMatrix(&out, cells, "B 基线已有  + 本次补测  - 不在目标中")
	} else if p.SuiteName != "" {
		writeSuiteMatrix(&out, p.Items)
	}
	if p.MountPair != nil {
		fmt.Fprintln(&out, p.MountPair.Summary())
	}
	out.WriteString(p.ResourcePreview.Summary())
	items := make(map[string][]runner.PlanItem)
	for _, item := range p.Items {
		if item.Applicability == "PENDING_PROBE" {
			items[item.GroupID] = append(items[item.GroupID], item)
		}
	}
	resources := make(map[string][]runner.GroupResourcePlan)
	for _, r := range p.GroupResources {
		resources[r.GroupID] = append(resources[r.GroupID], r)
	}
	for i, batch := range p.BatchPlans {
		id := batch.GroupID
		var labels []string
		for _, item := range items[id] {
			for _, src := range item.SelectionSources {
				label := strings.Trim(src.Suite+" / "+src.EnvironmentProfile, " /")
				if src.Source.Path != "" {
					label = filepath.Base(src.Source.Path) + " / " + label
				}
				if label != "" && !slices.Contains(labels, label) {
					labels = append(labels, label)
				}
			}
		}
		if len(labels) == 0 {
			labels = []string{id}
		}
		fmt.Fprintf(&out, "\n%02d  %s · %d 项（允许并发 %d，批次内独占 %d，组内最多同时执行 %d 个用例）\n",
			i+1, strings.Join(labels, "、"), batch.SelectedTasks, batch.ParallelTasks, batch.SelectedTasks-batch.ParallelTasks, batch.Jobs)
		switch {
		case batch.Clients == 0:
			fmt.Fprintf(&out, "    无客户端，逐用例准备和回收缓存，共 %d 次\n", batch.SelectedTasks)
		case batch.Mode == "attached":
			fmt.Fprintf(&out, "    借用 %d 个已有挂载，结束时保留挂载\n", batch.Clients)
		default:
			scope := "按配置准备"
			switch {
			case batch.JointCache:
				scope = "临时分布式缓存，独立会话"
			case batch.FreshClient && batch.SelectedTasks > 1:
				scope = "配置冲突，要求全新客户端的用例与其他用例共用会话"
			case batch.FreshClient:
				scope = "用例需要全新客户端，独立会话"
			case batch.SelectedTasks > 1:
				scope = "批内复用客户端"
			}
			fmt.Fprintf(&out, "    %s · %d 个客户端，初始挂载 %d 次，准备和回收各 1 次\n", scope, batch.Clients, batch.InitialMounts)
		}
		if batch.NewFilesystem {
			out.WriteString("    为本批次新建文件系统\n")
		}
		for _, r := range resources[id] {
			var bindings []string
			for _, role := range slices.Sorted(maps.Keys(r.ClientProfiles)) {
				bindings = append(bindings, role+"="+r.ClientProfiles[role])
			}
			if r.SlotID != "" {
				fmt.Fprintf(&out, "    候选资源 %s\n", r.SlotID)
			}
			if len(bindings) > 0 {
				fmt.Fprintf(&out, "    %s\n", strings.Join(bindings, "，"))
			}
			if len(r.Scheduling.SharedResourceClaims) > 0 {
				fmt.Fprintf(&out, "    可共享读写，观测期间互斥 · %s\n", strings.Join(r.Scheduling.SharedResourceClaims, "，"))
			}
			if len(r.Scheduling.ExclusiveReasons) > 0 {
				fmt.Fprintf(&out, "    全局独占 · %s\n", exclusiveLabel(r.Scheduling.ExclusiveReasons))
			} else if len(r.Scheduling.ResourceClaims) > 0 {
				fmt.Fprintf(&out, "    资源互斥 · %s\n", strings.Join(r.Scheduling.ResourceClaims, "，"))
			} else if len(p.BatchPlans) == 1 {
				out.WriteString("    本次只有一个批次\n")
			} else if p.GroupJobs == 1 {
				out.WriteString("    本次各组串行执行\n")
			} else {
				out.WriteString("    非全局独占，可与独立批次并行\n")
			}
		}
		for _, item := range items[id] {
			if a := item.Isolation; a.Client != "" && (len(items[id]) == 1 || a.Cache != "none") {
				fmt.Fprintf(&out, "    %s · 客户端 %s · 缓存 %s/%s · 前提 %s · 观测 %s · 影响 %s\n", item.CaseID, a.Client, a.Cache, a.Access, a.Preconditions, a.Observations, a.Effects)
			}
			if policy := item.CaseConcurrency; policy != nil && policy.Mode == "RunAlone" {
				fmt.Fprintf(&out, "    %s · %s\n", item.CaseID, isolationLabel(string(policy.Reason)))
			}
		}
	}
	return out.String()
}

func exclusiveLabel(reasons []string) string {
	var labels []string
	unreviewed := 0
	for _, reason := range reasons {
		if strings.HasPrefix(reason, "unreviewed-case:") {
			unreviewed++
			continue
		}
		labels = append(labels, reason)
	}
	if unreviewed > 0 {
		labels = append(labels, fmt.Sprintf("%d 项用例尚未通过并发评审", unreviewed))
	}
	return strings.Join(labels, "，")
}

func isolationLabel(reason string) string {
	switch reason {
	case "MetadataLoad":
		return "大目录元数据负载"
	case "SharedObservation":
		return "共享缓存指标"
	case "ClientLifecycle":
		return "客户端生命周期操作"
	case "CacheLifecycle":
		return "缓存生命周期操作"
	case "CaseExclusive":
		return "用例要求单独执行"
	case "Unreviewed":
		return "当前版本尚未通过并发评审"
	}
	return reason
}

// Use the actual offline selection, including skips, rather than expanding
// YAML a second time. Profile numbers follow their first appearance in the plan.
func writeSuiteMatrix(out *strings.Builder, items []runner.PlanItem) {
	writeMatrix(out, items, "+ 待探测  - 未选中  SKIP 不适用  BLOCKED 阻塞")
}

func writeMatrix(out *strings.Builder, items []runner.PlanItem, legend string) {
	var ids, profiles []string
	cells := make(map[string]map[string]string)
	for _, item := range items {
		if item.EnvironmentProfile == "" {
			return // Older groups have no profile identity.
		}
		if cells[item.CaseID] == nil {
			ids = append(ids, item.CaseID)
			cells[item.CaseID] = make(map[string]string)
		}
		if !slices.Contains(profiles, item.EnvironmentProfile) {
			profiles = append(profiles, item.EnvironmentProfile)
		}
		cells[item.CaseID][item.EnvironmentProfile] = item.Applicability
	}
	if len(ids) == 0 {
		return
	}
	fmt.Fprintf(out, "\n用例 × 配置（离线预览）  %s\n", legend)
	for i, profile := range profiles {
		fmt.Fprintf(out, "  P%02d  %s\n", i+1, profile)
	}
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprint(table, "  Case")
	for i := range profiles {
		fmt.Fprintf(table, "\tP%02d", i+1)
	}
	fmt.Fprintln(table)
	for _, id := range ids {
		fmt.Fprint(table, "  ", id)
		for _, profile := range profiles {
			status := cells[id][profile]
			switch status {
			case "PENDING_PROBE":
				status = "+"
			case "":
				status = "-"
			}
			fmt.Fprint(table, "\t", status)
		}
		fmt.Fprintln(table)
	}
	table.Flush()
	fmt.Fprintln(out)
}

func matrixRunSummary(c *matrixrun.Coverage) string {
	if c == nil {
		return ""
	}
	if c.Baseline == "none" {
		return fmt.Sprintf("无基线，选中 %d 个目标场景\n", len(c.Targets))
	}
	return fmt.Sprintf("目标 %d 个场景，基线 %s 已覆盖 %d 个，仅补测 %d 个（不执行基线）\n", len(c.Targets), filepath.Base(c.Baseline), c.Covered, len(c.Targets)-c.Covered)
}
