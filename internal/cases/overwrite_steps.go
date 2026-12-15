package cases

import (
	"context"
	"fmt"
	"slices"
	"time"
)

// The compact definition and direct Go calls use the same six operations.
// Return fresh slices and maps so a caller cannot change a later compilation.
func overwriteStepDefaults() []StepDefinition {
	return []StepDefinition{
		{
			ID: "write-v1", Actor: "client1", Operation: "写入文件", Generation: 1,
			Description:  "写入由种子、文件名和版本号生成的 v1 数据。",
			Checks:       []string{"write-complete/v1"},
			Expectations: map[string]string{"write-complete/v1": "写入字节数等于 v1 的完整长度。"},
		},
		{
			ID: "read-v1", Actor: "client2", Operation: "轮询校验内容", Generation: 1,
			Description: "在观察窗口内轮询读回文件，确认完整的 v1 可见后再开始覆盖。",
			Checks:      []string{"reader-converged/v1", "reader-length/v1", "reader-content/v1"},
			Expectations: map[string]string{
				"reader-converged/v1": "在观察窗口内读到完整且匹配的 v1。",
				"reader-length/v1":    "读回字节数等于 v1 的完整长度。",
				"reader-content/v1":   "读回的全部内容与预期的 v1 逐字节一致。",
			},
		},
		{
			ID: "write-v2", Actor: "client1", Operation: "覆盖写入", Generation: 2,
			Description:  "在同一路径覆盖写入与 v1 等长、内容不同的 v2。",
			Checks:       []string{"write-complete/v2"},
			Expectations: map[string]string{"write-complete/v2": "写入字节数等于 v2 的完整长度。"},
		},
		{
			ID: "read-v2", Actor: "client2", Operation: "窗口到期校验内容", Generation: 2,
			Description: "从覆盖写返回时开始计时，等观察窗口结束后再读回整个文件。",
			Checks:      []string{"reader-converged/v2", "reader-length/v2", "reader-content/v2"},
			Expectations: map[string]string{
				"reader-converged/v2": "到达覆盖写观察边界时能读到完整的 v2。",
				"reader-length/v2":    "读回字节数等于 v2 的完整长度。",
				"reader-content/v2":   "读回的全部内容与预期的 v2 逐字节一致。",
			},
		},
		{
			ID: "remove", Actor: "client1", Operation: "删除文件",
			Description: "删除覆盖后的文件，删除操作必须成功。",
			Checks:      []string{}, // The syscall result is recorded in helper_events.
		},
		{
			ID: "check-deleted", Actor: "client2", Operation: "窗口到期确认路径不存在",
			Description: "从删除返回时重新计时，等观察窗口结束后再查询原路径。",
			Checks:      []string{"reader-delete-converged", "reader-deleted"},
			Expectations: map[string]string{
				"reader-delete-converged": "到达删除观察边界时原路径已不可见。",
				"reader-deleted":          "读端确认原路径不存在。",
			},
		},
	}
}

func isOverwritePlan(d CaseDefinition) bool {
	// Keep the established ID from silently falling back to single-client IO
	// if the cross-client steps are removed. New IDs select by operation.
	if d.ID == "data.overwrite_visibility" {
		return true
	}
	for _, s := range d.Steps {
		switch s.Operation {
		case "轮询校验内容", "覆盖写入", "窗口到期校验内容", "窗口到期确认路径不存在":
			return true
		}
	}
	return false
}

func validateOverwritePlan(d CaseDefinition) error {
	layout := overwriteStepDefaults()
	if len(d.Steps) != len(layout) {
		return fmt.Errorf("cross-client overwrite requires %d steps, got %d", len(layout), len(d.Steps))
	}
	for i, want := range layout {
		s := d.Steps[i]
		if s.ID != want.ID || s.Operation != want.Operation || s.Actor != want.Actor || s.Generation != want.Generation {
			return fmt.Errorf("step %d (%s): expected %s by %s with generation %d, got %s (%s) by %s with generation %d",
				i+1, want.ID, want.Operation, want.Actor, want.Generation, s.ID, s.Operation, s.Actor, s.Generation)
		}
		if s.Boundary != "" || s.Include != "" {
			return fmt.Errorf("step %s does not accept boundary or include", s.ID)
		}
		if !slices.Equal(s.Checks, want.Checks) {
			return fmt.Errorf("step %s requires ordered checks %v, got %v", s.ID, want.Checks, s.Checks)
		}
	}
	// Apply the same filename and size limits to a new ID using this plan.
	d.ID = "data.overwrite_visibility"
	_, err := validateDataParameters(d)
	return err
}

// Publication times belong to a single invocation. Capture each timestamp at
// syscall completion, before step tracing, ledger writes or the next action.
func overwriteActions(c *CaseContext) workflowRun {
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil {
		return func(context.Context, StepDefinition) error {
			return fmt.Errorf("writer, reader and checks are required")
		}
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return func(context.Context, StepDefinition) error { return err }
	}
	path := c.paramString("filename", "payload")
	var published time.Time
	var expected, firstVersion []byte
	return func(ctx context.Context, s StepDefinition) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		switch s.Operation {
		case "写入文件", "覆盖写入":
			data, err := versionPayload(c, path, s.Generation)
			if err != nil {
				return err
			}
			written, err := c.Client.WriteFile(ctx, path, data)
			published = time.Now()
			if err := operation("writer write", written, err); err != nil {
				return err
			}
			if s.Generation == 1 {
				firstVersion = data
			}
			expected = data
			return c.Checks.Length(s.Checks[0], int64(len(data)), written.Bytes)
		case "轮询校验内容", "窗口到期校验内容":
			return verifyOverwriteVersion(ctx, c, s, path, expected, firstVersion, window, published)
		case "删除文件":
			removed, err := c.Client.Remove(ctx, path)
			published = time.Now()
			return operation("writer remove", removed, err)
		case "窗口到期确认路径不存在":
			return verifyOverwriteDeletion(ctx, c, s, path, window, published)
		default:
			return fmt.Errorf("unsupported overwrite operation %q", s.Operation)
		}
	}
}
