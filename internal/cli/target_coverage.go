package cli

import (
	"fmt"
	"slices"

	"dingofs-test/internal/evidence"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

// Each source occurrence is separate, even if the scenario is shared.
// Freeze before dispatch so a failed batch cannot shrink the denominator.
type plannedOccurrence struct {
	Batch      int    `json:"batch"`
	Case       string `json:"case"`
	Scenario   string `json:"scenario_id"`
	Diagnostic bool   `json:"diagnostic,omitempty"`
}
type targetCoverage struct {
	Unit        string `json:"unit"`
	State       string `json:"state"`
	Target      int    `json:"target"`
	Selected    int    `json:"selected"`
	Executed    int    `json:"executed"`
	Passed      int    `json:"passed"`
	Gaps        int    `json:"gaps"`
	Tasks       int    `json:"selected_tasks"`
	Diagnostics int    `json:"diagnostic_tasks"`
	Unsupported int    `json:"unsupported_tasks"`
}

func (c targetCoverage) Line() string {
	if c.State == "UNKNOWN" {
		return "目标覆盖 UNKNOWN · 缺少完整的计划或执行证据"
	}
	unit := "执行项"
	if c.Unit == "case" {
		unit = "Case"
	}
	if c.State == "PLANNED" {
		return fmt.Sprintf("计划范围 · %s · 目标 %d，选中 %d，缺口 %d · 选中执行项 %d（诊断 %d，能力受限 %d）", unit, c.Target, c.Selected, c.Gaps, c.Tasks, c.Diagnostics, c.Unsupported)
	}
	return fmt.Sprintf("目标覆盖 %s · %s · 目标 %d，选中 %d，执行 %d，通过 %d，缺口 %d · 选中执行项 %d（诊断 %d，能力受限 %d）", c.State, unit, c.Target, c.Selected, c.Executed, c.Passed, c.Gaps, c.Tasks, c.Diagnostics, c.Unsupported)
}
func (x *executionRecord) rememberPlan(batch int, p runner.PlanReport) {
	for _, v := range p.Items {
		if v.Applicability != "SKIP" {
			x.Expected = append(x.Expected, plannedOccurrence{batch, v.CaseID, v.ScenarioID, v.Observation})
		}
	}
}
func (x *executionRecord) rememberSelection(rows []report.CaseResult) {
	for _, v := range rows {
		if v.Status != report.Skip {
			x.Expected = append(x.Expected, plannedOccurrence{1, v.ID, v.ScenarioID, v.Observation})
		}
	}
}

// Coverage measures execution. A failed assertion still counts as executed.
// A case with multiple selected occurrences needs every occurrence.
func (x executionRecord) measure() targetCoverage {
	c := targetCoverage{Unit: "task", State: "UNKNOWN", Tasks: len(x.Expected), Unsupported: x.Unsupported}
	if x.ByCase {
		c.Unit = "case"
	}
	if !x.Frozen || len(x.Expected) == 0 {
		return c
	}
	type key struct {
		batch        int
		id, scenario string
	}
	type counts struct{ selected, executed, passed int }
	remaining := map[key]int{}
	cases := map[string]*counts{}
	for _, p := range x.Expected {
		if p.Scenario == "" || p.Case == "" || p.Batch < 1 {
			return c
		}
		remaining[key{p.Batch, p.Case, p.Scenario}]++
		if cases[p.Case] == nil {
			cases[p.Case] = &counts{}
		}
		cases[p.Case].selected++
		if p.Diagnostic {
			c.Diagnostics++
		}
	}
	c.Selected = c.Tasks
	if x.ByCase {
		c.Selected = len(cases)
	}
	c.Target = c.Selected
	if a := x.Adaptation; a != nil {
		if x.ByCase || a.Selected != c.Selected || a.Target != c.Selected+len(a.Gaps) {
			return c
		}
		c.Target = a.Target
		c.Unsupported = a.Unsupported
	} else if x.ByCase {
		ids := map[string]bool{}
		for _, g := range x.Outside {
			if cases[g.Case] == nil {
				ids[g.Case] = true
			}
		}
		c.Target += len(ids)
	} else {
		c.Target += len(x.Outside)
	}
	c.Gaps = c.Target - c.Selected
	valid := true
	add := func(batch int, r taskRecord) {
		if r.Status == report.Skip {
			return
		}
		k := key{batch, r.ID, r.ScenarioID}
		if remaining[k] <= 0 {
			valid = false
			return
		}
		remaining[k]--
		if r.Executed {
			cases[r.ID].executed++
			if r.Status == report.Pass {
				cases[r.ID].passed++
			}
		}
	}
	if x.Kind == "regression" {
		for _, r := range x.Final {
			add(r.Batch, r)
		}
	} else {
		for _, b := range x.Batches {
			for _, r := range b.Cases {
				add(max(b.Number, 1), r)
			}
		}
	}
	for _, n := range cases {
		if x.ByCase {
			if n.executed == n.selected {
				c.Executed++
			}
			if n.passed == n.selected {
				c.Passed++
			}
		} else {
			c.Executed += n.executed
			c.Passed += n.passed
		}
	}
	if valid {
		c.State = "PARTIAL"
		if c.Executed == c.Target && len(x.Outside) == 0 {
			c.State = "COMPLETE"
		}
	}
	return c
}

// Historical records without a frozen plan may display recorded adaptation
// numbers, but they cannot pass a new strict gate.
func (x executionRecord) coverageSummary() targetCoverage {
	if x.Frozen || x.Adaptation == nil {
		return x.measure()
	}
	a := x.Adaptation
	c := targetCoverage{Unit: "task", State: "UNKNOWN", Target: a.Target, Selected: a.Selected, Tasks: a.Selected, Executed: a.Executed, Passed: a.Passed, Gaps: len(a.Gaps), Unsupported: a.Unsupported}
	if a.Target > 0 && a.Selected+c.Gaps == a.Target && a.Executed <= a.Selected && a.Passed <= a.Executed {
		c.State = "PARTIAL"
		if c.Executed == c.Target {
			c.State = "COMPLETE"
		}
	}
	return c
}
func (x executionRecord) gateError() error {
	c := x.measure()
	switch {
	case !x.Frozen || c.State == "UNKNOWN" || x.Coverage == nil || *x.Coverage != c:
		return fmt.Errorf("缺少可核验的目标范围或执行证据不一致")
	case c.State != "COMPLETE" || c.Target <= 0 || c.Passed != c.Target || c.Diagnostics != 0 || c.Unsupported != 0:
		return fmt.Errorf("要求目标范围全部执行且断言通过 · %s", c.Line())
	case x.Code != 0 || x.State != "COMPLETED" || x.Test != "PASS" || x.Verdict != "PASS" || x.Resources != "RELEASED" || len(x.Problems) > 0 || x.Finished.IsZero():
		return fmt.Errorf("验收未通过 · 执行 %s，测试 %s，结论 %s，资源 %s", x.State, x.Test, x.Verdict, x.Resources)
	case x.Gate != nil && (!x.Gate.Verified || x.Gate.Outstanding() != 0):
		return fmt.Errorf("发布矩阵未通过")
	}
	// Re-read original evidence for CI, never accept aggregate PASS alone.
	if len(x.Batches) == 0 {
		return fmt.Errorf("缺少原始批次")
	}
	var actual []executionBatch
	for _, b := range x.Batches {
		var r report.Report
		if b.Source == "" || (x.Imported && !archivedPathAllowed(b.Source)) || readRecord(b.Source, &r) != nil || r.RunID != b.ID || (r.ExecutionID != "" && r.ExecutionID != x.ID) {
			return fmt.Errorf("批次 %s 原始报告缺失或编号不匹配", b.ID)
		}
		if r.FinishedAt.IsZero() || r.ExecutionID != x.ID {
			return fmt.Errorf("批次 %s 缺少完成时间或执行编号不一致", b.ID)
		}
		seen := map[string]bool{}
		for _, item := range r.Cases {
			if item.Status != report.Pass {
				continue
			}
			if seen[item.InstanceID] {
				return fmt.Errorf("批次 %s 重复用例实例", b.ID)
			}
			seen[item.InstanceID] = true
			if err := evidence.Verdict(r, item); err != nil {
				return fmt.Errorf("批次 %s 用例 %s 的原始断言证据不完整或定义已变化", b.ID, item.ID)
			}
		}
		var raw executionRecord
		raw.ID = x.ID
		raw.Kind = x.Kind
		raw.add(r, b.Source)
		if len(raw.Batches) != 1 || raw.Batches[0].Resources != "RELEASED" || len(raw.Problems) > 0 {
			return fmt.Errorf("批次 %s 证据异常或资源未释放", b.ID)
		}
		actual = append(actual, raw.Batches[0])
	}
	if x.Kind == "regression" {
		// The controller already reconciled attempts. Verify each accepted task
		// also has an executed assertion in the underlying batch evidence.
		for _, row := range x.Final {
			if !slices.ContainsFunc(actual, func(b executionBatch) bool {
				return b.Number == row.Batch && slices.ContainsFunc(b.Cases, func(v taskRecord) bool {
					return v.ID == row.ID && v.ScenarioID == row.ScenarioID && v.Executed && v.Status == report.Pass
				})
			}) {
				return fmt.Errorf("缺少批次 %d 用例 %s 的原始通过证据", row.Batch, row.ID)
			}
		}
	} else {
		x.Batches = actual
		if x.measure() != c {
			return fmt.Errorf("原始报告与汇总覆盖不一致")
		}
	}
	return nil
}
