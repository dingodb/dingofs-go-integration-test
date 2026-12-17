package report

import (
	"dingofs-test/internal/steptrace"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// Expectations reads the original acceptance criteria, including for a
// child operation recorded below a declared step.
func (c CaseResult) Expectations(step string) map[string]string {
	if c.DefinitionSnapshot != nil {
		for _, s := range c.DefinitionSnapshot.Steps {
			if s.ID == step || strings.HasPrefix(step, s.ID+"/") {
				return s.Expectations
			}
		}
	}
	return nil
}

// StepLine formats a journal record for the live terminal and CI log.
func StepLine(r steptrace.Record) string {
	var fields []string
	if !r.At.IsZero() {
		fields = append(fields, r.At.Format(time.RFC3339Nano))
	}
	fields = append(fields, r.Status)
	if r.Total > 0 {
		fields = append(fields, fmt.Sprintf("[%d/%d]", r.Index, r.Total))
	}
	if r.GroupID != "" {
		fields = append(fields, "group="+r.GroupID)
	}
	fields = append(fields, r.CaseID, r.InstanceID, r.ID, r.Actor, r.Operation, r.Path)
	if r.Generation != 0 {
		fields = append(fields, fmt.Sprintf("v%d", r.Generation))
	}
	if r.Duration > 0 {
		fields = append(fields, r.Duration.String())
	}
	if r.Status == "START" {
		fields = append(fields, r.Description)
	}
	fields = append(fields, stepEvidence(r))
	var nonempty []string
	for _, field := range fields {
		if field != "" {
			nonempty = append(nonempty, field)
		}
	}
	return strings.Join(nonempty, " ")
}

func stepEvidence(r steptrace.Record) string {
	var evidence []string
	if len(r.Results) == 0 && len(r.Checks) > 0 {
		evidence = append(evidence, strings.Join(r.Checks, ", "))
	}
	for _, result := range r.Results {
		status := "PASS"
		if !result.Passed {
			status = "FAIL"
		}
		item := result.Key + " " + status
		if !result.Passed && result.Detail != "" {
			item += " " + result.Detail
		} else if result.Expected != "" || result.Actual != "" {
			item += fmt.Sprintf(" (expected=%s actual=%s)", result.Expected, result.Actual)
		} else if result.Detail != "" {
			item += " " + result.Detail
		}
		evidence = append(evidence, item)
	}
	evidence = append(evidence, helperEvidence(r.HelperEvents)...)
	if r.Detail != "" {
		evidence = append(evidence, r.Detail)
	}
	return strings.Join(evidence, " · ")
}

// Adjacent identical successful calls share a sequence range in the rendered report.
// The step journal and JSON retain every call.
func helperEvidence(events []steptrace.HelperEvent) []string {
	var evidence []string
	omitted := 0
	for i := 0; i < len(events); {
		start := i
		e := events[i]
		first := e.Seq
		i++
		for i < len(events) && e.Errno == 0 && !e.Unknown && e.Error == "" {
			next := events[i]
			expect := e
			expect.Seq++
			if !reflect.DeepEqual(next, expect) {
				break
			}
			e = next
			i++
		}
		// Multi-file operations can issue thousands of distinct successful calls.
		if len(events) > 16 && start >= 8 && i <= len(events)-4 && e.Errno == 0 && !e.Unknown && e.Error == "" {
			omitted += i - start
			continue
		}
		if omitted > 0 {
			evidence = append(evidence, fmt.Sprintf("另有 %d 次成功调用，逐条记录见 report.json", omitted))
			omitted = 0
		}
		item := fmt.Sprintf("%s#%d", e.Actor, first)
		if e.Seq != first {
			item += fmt.Sprintf("–%d", e.Seq)
		}
		item += " " + e.Op
		if e.Path != "" {
			item += " " + e.Path
		}
		if e.NewPath != "" {
			item += " → " + e.NewPath
		}
		switch {
		case e.Unknown:
			item += " UNKNOWN"
		case e.Error == "":
			if e.Seq == first {
				item += fmt.Sprintf(" errno=%d bytes=%d", e.Errno, e.Bytes)
			} else {
				item += fmt.Sprintf(" errno=0 bytes/op=%d", e.Bytes)
			}
		}
		if e.Error != "" {
			item += " " + e.Error
		}
		evidence = append(evidence, item)
	}
	return evidence
}

func writeStepTable(b *strings.Builder, c CaseResult) {
	if c.StepJournal != "" {
		fmt.Fprintf(b, "步骤日志 %s\n\n", md(c.StepJournal))
	}
	if len(c.StepExecutions) == 0 {
		return
	}
	b.WriteString("### 实际执行步骤\n\n| 步骤 ID | 状态 | 客户端 | 操作 | 文件 | 版本 | 开始时间 | 耗时 | 检查及 Helper 证据 |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range c.StepExecutions {
		var version, start, duration string
		if r.Generation != 0 {
			version = fmt.Sprintf("v%d", r.Generation)
		}
		if !r.StartedAt.IsZero() {
			start = r.StartedAt.Format(time.RFC3339Nano)
		}
		if r.Duration > 0 {
			duration = r.Duration.String()
		}
		fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s | %s | %s | %s |\n", md(r.ID), md(r.Status), md(r.Actor), md(r.Operation), md(r.Path), version, start, duration, md(stepEvidence(r)))
	}
	b.WriteString("\n")
}
