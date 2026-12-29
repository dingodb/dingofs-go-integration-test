package cases

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"dingofs-test/internal/steptrace"
)

func isInodePlan(d CaseDefinition) bool {
	return len(d.Steps) > 0 && d.Steps[0].Operation == "准备文件并设置属性"
}

// A plan operates on one file model. In particular a prepared zero-filled
// positioning target cannot also be treated as a deterministic version.
type fileModel uint8

const (
	versionedFile fileModel = iota
	appendFile
	truncatedFile
	inodeFile
	positionedFile
)

// Changes to the Go semantics of an operation must bump its revision so old
// acceptance evidence cannot certify the changed operation.
type operationSpec struct {
	model      fileModel
	revision   int
	actor      string
	generation bool
	checks     []string
}

var operations = map[string]operationSpec{
	"写入并读回截断前文件":   {model: truncatedFile, revision: 1, checks: []string{"write-complete", "reader-baseline-converged", "reader-baseline-length", "reader-baseline-content"}},
	"截断并校验大小和内容":   {model: truncatedFile, revision: 1, checks: []string{"truncate-complete", "reader-truncate-converged", "reader-truncated-size", "reader-truncated-length", "reader-truncated-content"}},
	"删除并确认读端不可见":   {model: truncatedFile, revision: 1, checks: []string{"reader-delete-converged", "reader-deleted"}},
	"准备文件并设置属性":    {revision: 1, model: inodeFile, actor: "client1", checks: []string{"source-inode"}},
	"改名文件":         {revision: 1, model: inodeFile, actor: "client1", checks: []string{"mutation-complete"}},
	"跨目录移动文件":      {revision: 1, model: inodeFile, actor: "client1", checks: []string{"mutation-complete"}},
	"截短至三字节":       {revision: 1, model: inodeFile, actor: "client1", checks: []string{"mutation-complete"}},
	"核验文件身份和属性":    {revision: 1, model: inodeFile, actor: "client2", checks: []string{"inode-preserved", "xattr-preserved"}},
	"核验文件身份、属性和长度": {revision: 1, model: inodeFile, actor: "client2", checks: []string{"inode-preserved", "xattr-preserved", "size-truncated"}},
	"写入文件":         {revision: 1, actor: "client1", generation: true, checks: []string{"write-complete/v${generation}"}},
	"读回校验":         {revision: 1, actor: "client1", generation: true, checks: []string{"length/v${generation}", "content/v${generation}"}},
	"删除并确认":        {revision: 1, actor: "client1", checks: []string{"deleted"}},
	"准备定位写文件":      {revision: 1, actor: "client1", model: positionedFile, checks: []string{"initial-size"}},
	"并发定位写":        {revision: 2, model: positionedFile, checks: []string{"write-count"}},
	"校验定位写结果":      {revision: 2, actor: "client2", model: positionedFile, checks: []string{"final-digest", "reader-converged", "block-content"}},
	"写入并观察基线":      {model: appendFile, revision: 1, checks: []string{"baseline/write-complete", "baseline/converged", "baseline/size", "baseline/length", "baseline/content"}},
	"追加并观察结果":      {model: appendFile, revision: 1, checks: []string{"append/write-complete", "append/converged", "append/size", "append/length", "append/prefix", "append/suffix", "append/content"}},
	"删除并观察消失":      {model: appendFile, revision: 1, checks: []string{"cleanup/remove-complete", "cleanup/converged", "cleanup/absent"}},
}

type fragment struct {
	Steps []StepDefinition `yaml:"steps"`
}

// Includes are resolved only against this catalog's fragment directory. Step
// IDs gain the invocation suffix; "after" an include refers to its last step.
func expandSteps(fsys fs.FS, steps []StepDefinition, source, suffix string, generation int, stack []string) ([]StepDefinition, error) {
	if len(steps) == 0 {
		return nil, fmt.Errorf("%s: at least one step is required", source)
	}
	var result []StepDefinition
	last := make(map[string]string)
	for _, step := range steps {
		id := step.ID
		if !tokenID.MatchString(id) || last[id] != "" {
			return nil, fmt.Errorf("%s: invalid or duplicate step id %q", source, id)
		}
		if suffix != "" {
			step.ID += "-" + suffix
		}
		if step.After != "" {
			earlier, ok := last[step.After]
			if !ok {
				return nil, fmt.Errorf("step %q must follow an earlier step %q", step.ID, step.After)
			}
			step.After = earlier
		}
		if step.Include != "" {
			if !tokenID.MatchString(step.Include) || slices.Contains(stack, step.Include) {
				return nil, fmt.Errorf("step %q: invalid or cyclic fragment %q", step.ID, step.Include)
			}
			path := "fragments/" + step.Include + ".yaml"
			data, err := fs.ReadFile(fsys, path)
			if err != nil {
				return nil, fmt.Errorf("step %q: %w", step.ID, err)
			}
			var f fragment
			if err := decodeStrictYAML(path, data, &f); err != nil {
				return nil, err
			}
			arg := step.Generation
			if arg == 0 {
				arg = generation
			}
			children, err := expandSteps(fsys, f.Steps, path, step.ID, arg, append(stack, step.Include))
			if err != nil {
				return nil, err
			}
			children[0].After = step.After
			result = append(result, children...)
		} else {
			if source != "" {
				step.Source = source
				step = instantiateStep(step, generation)
			}
			result = append(result, step)
		}
		last[id] = result[len(result)-1].ID
	}
	return result, nil
}

func instantiateStep(step StepDefinition, generation int) StepDefinition {
	if step.Generation == 0 && operations[step.Operation].generation {
		step.Generation = generation
	}
	substitute := strings.NewReplacer("${generation}", strconv.Itoa(step.Generation), "${step}", step.ID)
	step.Description = substitute.Replace(step.Description)
	checks := make([]string, len(step.Checks))
	var expectations map[string]string
	if len(step.Expectations) > 0 {
		expectations = make(map[string]string, len(step.Expectations))
	}
	for i, key := range step.Checks {
		checks[i] = substitute.Replace(key)
		if expect, ok := step.Expectations[key]; ok {
			expectations[checks[i]] = substitute.Replace(expect)
		}
	}
	step.Checks, step.Expectations = checks, expectations
	return step
}

func validateExecutable(d CaseDefinition) error {
	if d.Category == FaultCategory {
		return validateFault(d)
	}
	if w, ok := workflows[d.ID]; ok {
		return w.validate(d)
	}
	if recipe, ok := memberRecipes[d.ID]; ok {
		return recipe.validate(d)
	}
	if isOverwritePlan(d) {
		return validateOverwritePlan(d)
	}
	if kind := publicationKind(d); kind != "" {
		return validatePublication(d, kind)
	}
	inodePlan := isInodePlan(d)
	keys := []string{"filename"}
	if inodePlan {
		if len(d.Steps) != 3 {
			return fmt.Errorf("inode change requires preparation, mutation and observation")
		}
		op := d.Steps[1].Operation
		if _, ok := inodePaths[op]; !ok {
			return fmt.Errorf("invalid inode mutation %q", op)
		}
		observe := "核验文件身份和属性"
		if op == "截短至三字节" {
			observe = "核验文件身份、属性和长度"
		}
		if d.Steps[2].Operation != observe {
			return fmt.Errorf("invalid inode observation for %s", op)
		}
		keys = nil
	}
	positionedWritesPublished := false
	appendSequence := 0
	truncateStage := 0
	for _, step := range d.Steps {
		spec, ok := operations[step.Operation]
		if !ok {
			return fmt.Errorf("step %q: unknown operation %q", step.ID, step.Operation)
		}
		if spec.model != operations[d.Steps[0].Operation].model {
			return fmt.Errorf("step %q: %s cannot share file state with %s", step.ID, step.Operation, d.Steps[0].Operation)
		}
		if (spec.model == inodeFile) != inodePlan {
			return fmt.Errorf("step %q requires a matching inode plan", step.ID)
		}
		if step.Actor != spec.actor {
			return fmt.Errorf("step %q: invalid actor %q for %s", step.ID, step.Actor, step.Operation)
		}
		if spec.generation != (step.Generation > 0) || step.Generation < 0 {
			return fmt.Errorf("step %q: invalid generation for %s", step.ID, step.Operation)
		}
		switch step.Operation {
		case "写入并读回截断前文件":
			truncateStage = 1
		case "截断并校验大小和内容":
			if truncateStage != 1 {
				return fmt.Errorf("truncate requires baseline")
			}
			truncateStage = 2
		case "删除并确认读端不可见":
			if truncateStage == 0 {
				return fmt.Errorf("delete requires truncate baseline")
			}
			truncateStage = 3
		case "写入并观察基线":
			if appendSequence != 0 {
				return fmt.Errorf("step %q: baseline must be first", step.ID)
			}
			appendSequence = 1
		case "追加并观察结果":
			if appendSequence != 1 {
				return fmt.Errorf("step %q: append requires baseline", step.ID)
			}
			appendSequence = 2
		case "删除并观察消失":
			if appendSequence != 1 && appendSequence != 2 {
				return fmt.Errorf("step %q: cleanup requires baseline", step.ID)
			}
			appendSequence = 3
		case "准备定位写文件":
			positionedWritesPublished = false
		case "并发定位写":
			positionedWritesPublished = true
		case "校验定位写结果":
			if !positionedWritesPublished {
				return fmt.Errorf("step %q: 校验定位写结果 requires a preceding 并发定位写 since file preparation", step.ID)
			}
		}
		if spec.generation && len(keys) == 1 {
			keys = append(keys, "version_size")
		}
		if len(step.Checks) != len(spec.checks) {
			return fmt.Errorf("step %q: %s requires %d ordered checks", step.ID, step.Operation, len(spec.checks))
		}
		for i, pattern := range spec.checks {
			key := strings.ReplaceAll(pattern, "${generation}", strconv.Itoa(step.Generation))
			if step.Checks[i] != key && spec.model != versionedFile && spec.model != positionedFile {
				return fmt.Errorf("step %q: expected check %q, got %q", step.ID, key, step.Checks[i])
			}
			if step.Checks[i] != key && step.Checks[i] != key+"/"+step.ID {
				return fmt.Errorf("step %q: expected check %q or %q, got %q", step.ID, key, key+"/"+step.ID, step.Checks[i])
			}
		}
	}
	if truncateStage != 0 || appendSequence != 0 {
		keys = append(keys, "initial_size")
	}
	if truncateStage != 0 {
		keys = append(keys, "truncated_size")
	}
	if appendSequence != 0 {
		keys = append(keys, "append_size")
	}
	if err := validateParameterKeys(d, keys...); err != nil {
		return err
	}
	if truncateStage != 0 {
		initial, err := parseParameterSize(d.Parameters["initial_size"])
		if err != nil {
			return err
		}
		final, err := parseParameterSize(d.Parameters["truncated_size"])
		if err != nil {
			return err
		}
		if initial > 16<<20 || final >= initial {
			return fmt.Errorf("truncate requires truncated_size < initial_size <= 16 MiB")
		}
	}
	if appendSequence != 0 {
		initial, err := parseParameterSize(d.Parameters["initial_size"])
		if err != nil {
			return err
		}
		added, err := parseParameterSize(d.Parameters["append_size"])
		if err != nil {
			return err
		}
		if initial+added > 16<<20 {
			return fmt.Errorf("append read exceeds 16 MiB")
		}
	}
	if inodePlan {
		return nil
	}
	if err := validateParameterName(d.Parameters["filename"]); err != nil {
		return err
	}
	if size, ok := d.Parameters["version_size"]; ok {
		n, err := parseParameterSize(size)
		if err != nil {
			return err
		}
		if n > 16<<20 {
			return fmt.Errorf("version_size exceeds 16 MiB read limit")
		}
	}
	return nil
}

// StepInfo identifies an expanded operation in both live and unscheduled evidence.
func (d CaseDefinition) StepInfo(i int) steptrace.Info {
	step := d.Steps[i]
	return steptrace.Info{
		ID: step.ID, Index: i + 1, Total: len(d.Steps),
		Description: step.Description, Actor: step.Actor, Operation: step.Operation,
		Path: d.Parameters["filename"], Generation: step.Generation, Checks: step.Checks,
	}
}

func compiledActions(plan CaseDefinition, c *CaseContext) workflowRun {
	if w, ok := workflows[plan.ID]; ok {
		return w.build(c)
	}
	if _, ok := memberRecipes[plan.ID]; ok {
		var members memberState
		return func(ctx context.Context, s StepDefinition) error { return members.execute(ctx, c, s) }
	}
	if isOverwritePlan(plan) {
		return overwriteActions(c)
	}
	if isInodePlan(plan) {
		paths := inodePaths[plan.Steps[1].Operation]
		state := inodeChange{source: paths[0], target: paths[1]}
		return func(ctx context.Context, s StepDefinition) error { return state.run(ctx, c, s) }
	}
	if kind := publicationKind(plan); kind != "" {
		var publication ctoMutationPlan
		return func(ctx context.Context, s StepDefinition) error {
			if s.Generation == 1 {
				var err error
				publication, err = strictCTOPlan(c.Seed, kind, c)
				if err != nil {
					return err
				}
			}
			return publishCTOVersion(ctx, c, publication, s.Generation-1)
		}
	}
	return func(ctx context.Context, s StepDefinition) error { return executeAction(ctx, c, s) }
}

func executableRegistration(d CaseDefinition) Registration {
	// Keep the executable plan independent of the caller's catalog/definition slices.
	plan := cloneDefinition(d)
	run := func(ctx context.Context, c *CaseContext) (result error) {
		var failure, completedFailures error
		next := compiledActions(plan, c)
		defer func() { result = errors.Join(result, c.finishWorkflow()) }()

		for i, step := range plan.Steps {
			info := plan.StepInfo(i)
			if failure == nil {
				failure = ctx.Err()
			}
			if failure != nil {
				if err := steptrace.NotRun(ctx, info, failure.Error()); err != nil {
					failure = errors.Join(failure, err)
				}
				continue
			}
			if err := steptrace.Run(ctx, info, func(ctx context.Context) error {
				c.workflowLast = i+1 == len(plan.Steps)
				return next(ctx, step)
			}); err != nil {
				stepErr := fmt.Errorf("step %s (%s): %w", step.ID, step.Operation, err)
				if steptrace.CanContinue(err) {
					completedFailures = errors.Join(completedFailures, stepErr)
				} else {
					failure = stepErr
				}
			}
		}
		return errors.Join(completedFailures, failure)
	}
	if recipe, ok := memberRecipes[plan.ID]; ok {
		reg := recipe.registration
		reg.Handler = run
		return reg
	}
	if isOverwritePlan(plan) {
		return pairRegistration(run)
	}
	if publicationKind(plan) != "" {
		return withContracts(pairRegistration(run), CloseToOpen)
	}
	if isInodePlan(plan) {
		return withContracts(pairRegistration(run), "final-consistency")
	}
	for _, step := range plan.Steps {
		if operations[step.Operation].model == positionedFile {
			pair := withCrossClientAccess(pairRegistration(run), CrossClientWrite)
			pair.Execution.Clients.SameNamespaceRoot = true
			return withContracts(pair, Atomicity)
		}
	}
	for _, step := range plan.Steps {
		if step.Operation == "写入并观察基线" || step.Operation == "写入并读回截断前文件" {
			return pairRegistration(run)
		}
	}
	return singleRegistration(run)
}
