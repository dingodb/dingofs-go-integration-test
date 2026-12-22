package cases

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Generic actions share their descriptions and exact ordered check keys. Decode
// once, then copy on expansion: catalog callers may edit a returned draft.
var compactActions = sync.OnceValues(func() (map[string]StepDefinition, error) {
	var templates map[string]StepDefinition
	const file = "actions.yaml"
	data, err := definitionFiles.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if err := decodeStrictYAML(file, data, &templates); err != nil {
		return nil, err
	}
	const basic = "fragments/write-read.yaml"
	data, err = definitionFiles.ReadFile(basic)
	if err != nil {
		return nil, err
	}
	var pair fragment
	if err := decodeStrictYAML(basic, data, &pair); err != nil {
		return nil, err
	}
	for _, s := range pair.Steps {
		templates[s.Operation] = s
	}
	return templates, nil
})

// Shorthand is only a source format. The same validation, scheduling, trace
// and contract digest apply after expansion as for an explicit version 2 plan.
func expandCompact(d *CaseDefinition) error {
	if d.Version == 0 {
		d.Version = 2
	}
	if d.Version != 2 {
		return fmt.Errorf("compact steps require version 2")
	}
	if d.RunLevel == "" {
		d.RunLevel = "regression"
	}
	if d.Category == "" {
		prefix, _, _ := strings.Cut(d.ID, ".")
		switch prefix {
		case "fs":
			d.Category = "filesystem-function"
		case "xattr", "meta", "metadata":
			d.Category = "metadata-consistency"
		default:
			d.Category = "data-consistency"
		}
	}
	if d.Description == "" {
		d.Description = d.Name
		if isOverwritePlan(*d) {
			d.Description = "写端在同一路径发布长度相同、内容不同的 v1 和 v2，随后删除文件。读端在 10 秒内轮询确认 v1，在覆盖和删除成功后的各自 10 秒边界核验结果。"
		}
	}
	if _, ok := workflows[d.ID]; ok {
		return fmt.Errorf("%s requires its explicit workflow steps", d.ID)
	}
	if _, ok := memberRecipes[d.ID]; ok {
		return fmt.Errorf("%s requires its explicit cache steps", d.ID)
	}
	if isOverwritePlan(*d) {
		steps := overwriteStepDefaults()
		if len(d.Steps) != len(steps) {
			return fmt.Errorf("cross-client overwrite requires %d steps, got %d", len(steps), len(d.Steps))
		}
		for i, raw := range d.Steps {
			if err := validateCompactChecks(i+1, raw, steps[i]); err != nil {
				return err
			}
			// Keep the author's choices for validateOverwritePlan to check.
			steps[i].Operation, steps[i].Actor, steps[i].Generation = raw.Operation, raw.Actor, raw.Generation
		}
		d.Steps = steps
		return nil
	}
	actions, err := compactActions()
	if err != nil {
		return err
	}
	used := map[string]int{}
	current := 0
	for i, raw := range d.Steps {
		step, ok := actions[raw.Operation]
		if !ok {
			return fmt.Errorf("step %d: unknown reusable operation %q", i+1, raw.Operation)
		}
		step.Operation, step.Actor = raw.Operation, raw.Actor
		if operations[raw.Operation].generation {
			step = instantiateStep(step, raw.Generation)
			step.ID += "-v" + strconv.Itoa(raw.Generation)
			if i > 0 {
				step.After = d.Steps[i-1].ID
			} else {
				step.After = ""
			}
		} else {
			step.Generation = raw.Generation
			step.Checks = slices.Clone(step.Checks)
			step.Expectations = cloneMap(step.Expectations)
		}
		switch raw.Operation {
		case "写入文件":
			current = raw.Generation
		case "读回校验":
			if current == 0 || current != raw.Generation {
				return fmt.Errorf("step %d: read requires a preceding write of generation %d", i+1, raw.Generation)
			}
		case "删除并确认":
			if current == 0 {
				return fmt.Errorf("step %d: delete requires a preceding write", i+1)
			}
			current = 0
		}
		used[step.ID]++
		n := used[step.ID]
		if n > 1 {
			if !operations[raw.Operation].generation && raw.Operation != "删除并确认" {
				return fmt.Errorf("step %d: cannot repeat %s", i+1, raw.Operation)
			}
			step.ID += "-" + strconv.Itoa(n)
		}
		// Report the final step ID but match names against the original check keys.
		if err := validateCompactChecks(i+1, raw, step); err != nil {
			return err
		}
		if n > 1 {
			for j, key := range step.Checks {
				unique := key + "/" + step.ID
				step.Checks[j] = unique
				step.Expectations[unique] = step.Expectations[key]
				delete(step.Expectations, key)
			}
		}
		d.Steps[i] = step
	}
	return nil
}
