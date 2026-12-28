package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/testscope"
)

const moduleUsage = `       dingofs-test-runner features [list|validate] [--format json]
       cases list|plan|run --feature ID ... [--module ID] [--tag TAG]
       plan|run --feature ID [--all-profiles | --environment-profile NAME] [--smoke]
       dingofs-test-runner modules list|pending [--format text|json]
       dingofs-test-runner specials list [--format text|json]
       dingofs-test-runner cases list [--domain NAME] [--module ID] [--tag TAG]
       dingofs-test-runner plan|run [--smoke] [--domain NAME] [--module ID] [--case ID ...] [--tag concurrency|exception] [--environment FILE]
       [--mount PATH [--mount PATH] [--worker HOST ...] [--target NAME]] or
       [--client-binary PATH] [--cache-binary PATH] [--client-flag KEY=VALUE] [--cache-flag KEY=VALUE] [--work-root DIR]
       Repeat --case to select exact IDs within the requested modules or domains. --smoke stays complete.
       Relative binaries are local builds. Absolute paths are on nodes. Use local:/PATH for local absolute paths.
       Domains: filesystem, data, cache, management, application. Repeat --domain or --module for a union.
       Use fault list|plan|run for external faults. Ordinary runs do not accept --special.
`

func modulesMain(args []string, out, log io.Writer) int {
	if len(args) < 2 || !(args[1] == "list" || args[0] == "modules" && args[1] == "pending") {
		fmt.Fprint(log, moduleUsage)
		return 2
	}
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	f.SetOutput(log)
	format := f.String("format", "text", "text or json")
	if f.Parse(args[2:]) != nil || f.NArg() != 0 || !oneOf(*format, "text", "json") {
		fmt.Fprint(log, moduleUsage)
		return 2
	}
	c, err := testscope.Load()
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	if args[0] == "modules" && args[1] == "list" {
		if *format == "json" {
			err = json.NewEncoder(out).Encode(c.Modules)
		} else {
			for _, m := range c.Modules {
				fmt.Fprintf(out, "%s\t%s\t%s\t%d\n", m.Domain, m.ID, m.Name, len(m.Cases))
			}
		}
	} else {
		entries := c.Pending
		if args[0] == "specials" {
			entries = c.Special
		}
		if *format == "json" {
			err = json.NewEncoder(out).Encode(entries)
		} else {
			for _, e := range entries {
				fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\n", e.ID, e.Name, e.Module, e.Status, e.Scope)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	return 0
}

type businessFlags struct {
	sampleGap                           func(testscope.Route) string
	checkRoute                          func(testscope.Route) string
	inspectAll                          bool
	domains, modules, caseIDs, features []string
	profile                             string
	allProfiles, cacheBuild             bool
	requireAll, standalone              bool
}

func (b *businessFlags) bind(f *flag.FlagSet) {
	f.Func("feature", "select a product feature (repeatable)", func(id string) error {
		dict, err := cases.Features()
		if err != nil {
			return err
		}
		if _, ok := dict[id]; !ok {
			return fmt.Errorf("unknown feature %q", id)
		}
		if !slices.Contains(b.features, id) {
			b.features = append(b.features, id)
		}
		return nil
	})
	for name, dst := range map[string]*[]string{"domain": &b.domains, "module": &b.modules} {
		f.Func(name, "select business "+name+" (repeatable)", func(value string) error {
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("empty --%s", name)
			}
			*dst = append(*dst, value)
			return nil
		})
	}
}
func (b businessFlags) active() bool { return len(b.domains)+len(b.modules)+len(b.features) > 0 }
func (b businessFlags) ids() ([]string, error) {
	if !b.active() {
		return nil, nil
	}
	c, err := testscope.Load()
	if err != nil {
		return nil, err
	}
	ms, err := c.Select(b.domains, b.modules)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, m := range ms {
		for _, id := range m.Cases {
			if len(b.features) > 0 {
				tc, _ := cases.Lookup(id)
				if len(b.featureMatches(tc.Definition)) == 0 {
					continue
				}
			}
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("empty business scope")
	}
	return ids, nil
}

// Use the reviewed samples for business selection. An explicit dimension
// instead selects all ordinary profiles carrying that tag in the requested scope.
func businessSequence(b businessFlags, smoke bool, tag, environment string, log io.Writer) ([]sequenceStep, error) {
	c, err := testscope.Load()
	if err != nil {
		return nil, err
	}
	return selectBusiness(c, c.Selections, b, smoke, tag, environment, 0, log)
}

func selectBusiness(c testscope.Catalog, routes []testscope.Route, b businessFlags, smoke bool, tag, environment string, mountCount int, log io.Writer) ([]sequenceStep, error) {
	ms, err := c.Select(b.domains, b.modules)
	if err != nil {
		return nil, err
	}
	owner := map[string]string{}
	for _, m := range ms {
		for _, id := range m.Cases {
			owner[id] = m.ID
		}
	}
	// Validate before adding smoke. A smoke route must never hide an
	// unknown, out-of-scope or unavailable explicit request.
	requested := make(map[string]bool, len(b.caseIDs))
	for _, id := range b.caseIDs {
		if !b.active() && mountCount == 0 && !b.standalone {
			return nil, fmt.Errorf("--case requires --module or --domain for business selection")
		}
		tc, ok := cases.Lookup(id)
		if !ok {
			return nil, fmt.Errorf("unknown case %q", id)
		}
		if owner[id] == "" {
			_, module := testscope.Ownership(id)
			return nil, fmt.Errorf("case %q belongs to module %q outside the selected scope", id, module)
		}
		if tag != "" && !slices.Contains(cases.QueryTags(tc.Definition), tag) {
			return nil, fmt.Errorf("case %q does not match --tag %s", id, tag)
		}
		requested[id] = false
	}
	var outside []scopeGap
	if len(b.features) > 0 {
		routes, outside, err = b.selectFeatures(c, routes, owner, tag, mountCount > 0, smoke, log)
		if err != nil {
			return nil, err
		}
	}
	type key struct{ file, suite, profile, ctoMode string }
	byKey := map[key]int{}
	var steps []sequenceStep
	hit := map[string]bool{}
	for _, r := range routes {
		mod := owner[r.Case]
		match := mod != "" && b.active() && r.Sample
		if len(b.features) > 0 {
			if match && len(requested) > 0 {
				requested[r.Case] = true
			}
		} else if len(requested) > 0 {
			// One route per case/profile in the reviewed catalog. Repeated
			// IDs and overlap with smoke select each route only once.
			_, match = requested[r.Case]
			if match {
				requested[r.Case] = true
			}
		} else if tag != "" {
			tc, ok := cases.Lookup(r.Case)
			match = mod != "" && ok && slices.Contains(cases.QueryTags(tc.Definition), tag)
		}
		if match && b.sampleGap != nil {
			if reason := b.sampleGap(r); reason != "" {
				outside = append(outside, scopeGap{mod, r.Case, reason})
				fmt.Fprintf(log, "未覆盖 %s · %s · %s\n", mod, r.Case, reason)
				continue
			}
		}
		if match {
			hit[mod] = true
		}
		if !match && !(smoke && r.Smoke) {
			continue
		}
		k := key{r.Config, r.Suite, r.Profile, r.CTOMode}
		i, ok := byKey[k]
		if !ok {
			i = len(steps)
			byKey[k] = i
			steps = append(steps, sequenceStep{RunSequenceSelection: config.RunSequenceSelection{Config: r.Config, Suite: r.Suite, Environment: environment}, profile: r.Profile, ctoMode: r.CTOMode, reasons: map[string][]string{}})
		}
		if steps[i].reasons[r.Case] == nil {
			steps[i].ids = append(steps[i].ids, r.Case)
		}
		var reasons []string
		if smoke && r.Smoke {
			reasons = append(reasons, "smoke")
		}
		if match {
			if len(b.features) > 0 {
				tc, _ := cases.Lookup(r.Case)
				for _, id := range b.featureMatches(tc.Definition) {
					reasons = append(reasons, "feature:"+id)
				}
			}
			if len(requested) > 0 {
				reasons = append(reasons, "case:"+r.Case)
			}
			if b.active() {
				reasons = append(reasons, "module:"+mod)
			}
			if tag != "" {
				reasons = append(reasons, "tag:"+tag)
			}
		}
		steps[i].reasons[r.Case] = reasons
	}
	if len(steps) > 0 {
		steps[0].outside = outside
	}
	if len(requested) > 0 {
		for _, id := range b.caseIDs {
			if !requested[id] {
				if mountCount > 0 {
					return nil, mountCaseError(id, mountCount)
				}
				return nil, fmt.Errorf("case %q has no ordinary development route; inspect suites find --case %s for dedicated suites and required permissions", id, id)
			}
		}
		return steps, nil
	}
	if b.active() && len(b.features) == 0 {
		for _, m := range ms {
			for _, id := range m.Cases {
				if tag != "" {
					tc, ok := cases.Lookup(id)
					if !ok || !slices.Contains(cases.QueryTags(tc.Definition), tag) {
						continue
					}
				}
				if slices.ContainsFunc(routes, func(r testscope.Route) bool { return r.Case == id && (r.Sample || tag != "" || smoke && r.Smoke) }) {
					continue
				}
				reason := "未列入日常样本"
				if mountCount > 0 {
					reason = fmt.Sprintf("%d 个已有挂载的套件不支持", mountCount)
				} else if !slices.ContainsFunc(routes, func(r testscope.Route) bool { return r.Case == id }) {
					reason = dedicatedReason(c, id)
					if reason == "" {
						reason = "无常规执行场景，需核对专项套件及权限"
					}
				}
				outside = append(outside, scopeGap{m.ID, id, reason})
				fmt.Fprintf(log, "未覆盖 %s · %s · %s\n", m.ID, id, reason)
			}
		}
	}
	for _, id := range b.modules {
		if !hit[id] {
			if mountCount > 0 {
				return nil, fmt.Errorf("module %s has no compatible cases · 当前 %d 个已有挂载及筛选条件没有匹配用例，请核对挂载拓扑或查看 --integration 计划", id, mountCount)
			}
			reason := "需单独选套件或检查标签"
			for _, gap := range outside {
				if gap.Module == id && gap.Reason != "未列入日常样本" {
					reason = gap.Case + " · " + gap.Reason
					break
				}
			}
			return nil, fmt.Errorf("%s 无匹配的常规样本，%s", id, reason)
		}
	}
	for _, domain := range b.domains {
		group, _ := c.Select([]string{domain}, nil)
		if !slices.ContainsFunc(group, func(m testscope.Module) bool { return hit[m.ID] }) {
			return nil, fmt.Errorf("%s 无匹配的常规样本", domain)
		}
		for _, m := range group {
			if len(b.features) == 0 && !hit[m.ID] {
				fmt.Fprintf(log, "未覆盖 %s · 无匹配常规样本\n", m.ID)
			}
		}
	}
	if len(steps) == 0 || tag != "" && len(hit) == 0 {
		return nil, fmt.Errorf("no ordinary cases match selection")
	}
	steps[0].outside = outside
	steps[0].byCase = b.active() && len(b.features) == 0
	if b.requireAll && len(outside) > 0 {
		return steps, fmt.Errorf("--require-all: %d module cases outside selected routes, first %s", len(outside), outside[0].Case)
	}
	return steps, nil
}

func businessCommand(ctx context.Context, command string, b businessFlags, smoke bool, o runner.Options, summary bool, out, log io.Writer) int {
	if o.EnvironmentPath == "" {
		o.EnvironmentPath = config.ResolveInventoryPath(os.Getenv("DINGOFS_TEST_ENVIRONMENT"))
	}
	if len(b.features) > 0 && o.EnvironmentPath != "" {
		b.checkRoute = offlineRouteCheck(ctx, o)
	}
	// Only implicit development samples may omit unavailable resources.
	// Explicit cases, smoke, retries and strict requests keep their original scope.
	if b.standalone && b.active() && len(b.features) == 0 && len(b.caseIDs) == 0 && !smoke && !b.requireAll && o.Tag == "" && ctx.Value(retryKey{}) == nil {
		o.AllowConditionSkip = true
		preview := o
		preview.DryRun = true
		b.sampleGap = func(r testscope.Route) string {
			var step sequenceStep
			step.Config, step.Suite, step.Environment = r.Config, r.Suite, o.EnvironmentPath
			step.ctoMode, step.profile, step.ids = r.CTOMode, r.Profile, []string{r.Case}
			_, err := runner.Plan(ctx, step.options(preview))
			var gap config.ResourceGap
			if errors.As(err, &gap) {
				return r.Profile + " · " + gap.Error()
			}
			return ""
		}
	}
	steps, err := businessSequence(b, smoke, o.Tag, o.EnvironmentPath, log)
	if err != nil {
		if x := currentExecution(ctx); x != nil {
			x.Request = freezeRequest(steps)
		}
		currentExecution(ctx).problem(err)
		fmt.Fprintln(log, err)
		return 2
	}
	if o.EnvironmentPath == "" {
		currentExecution(ctx).problem(fmt.Errorf("missing --environment or DINGOFS_TEST_ENVIRONMENT"))
		fmt.Fprintln(log, "use --environment FILE or DINGOFS_TEST_ENVIRONMENT")
		return 2
	}
	if command == "plan" {
		o.DryRun = true
	}
	o.Tag = "" // Tag matching is resolved before the union with smoke.
	return executeSequence(ctx, command, o, steps, out, log, summary, runner.Run)
}
