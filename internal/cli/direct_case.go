package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/suiteindex"
)

type caseProfile struct {
	Profile string             `json:"profile"`
	Sources []suiteindex.Match `json:"sources"`
}

// Use the source matrices, including optional suites outside Full.
func indexedProfiles(id string) ([]caseProfile, error) {
	if _, ok := cases.Lookup(id); !ok {
		return nil, fmt.Errorf("unknown case %q", id)
	}
	index, err := suiteindex.LoadSuites(".")
	if err != nil {
		return nil, err
	}
	var rows []caseProfile
	byName := map[string]int{}
	for _, m := range index.Find(id) {
		i, ok := byName[m.Profile]
		if !ok {
			i = len(rows)
			byName[m.Profile] = i
			rows = append(rows, caseProfile{Profile: m.Profile})
		}
		rows[i].Sources = append(rows[i].Sources, m)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%s 未在正式 Suite 的 Matrix 中配置", id)
	}
	// A file move must not change which equivalent Suite supplies execution
	// limits. Keep all sources for the ambiguity and isolation checks below.
	for _, row := range rows {
		slices.SortFunc(row.Sources, func(a, b suiteindex.Match) int {
			if a.Suite != b.Suite {
				return strings.Compare(a.Suite, b.Suite)
			}
			return strings.Compare(a.Config, b.Config)
		})
	}
	slices.SortFunc(rows, func(a, b caseProfile) int { return strings.Compare(a.Profile, b.Profile) })
	return rows, nil
}

func caseProfiles(ctx context.Context, args []string, out, log io.Writer) int {
	f := flag.NewFlagSet("cases profiles", flag.ContinueOnError)
	f.SetOutput(log)
	target := f.String("target", "", "resolve each profile offline in this public environment")
	format := f.String("format", "text", "text or json")
	if len(args) == 0 || f.Parse(args[1:]) != nil || f.NArg() != 0 || !oneOf(*format, "text", "json") || duplicateOption(args[1:], "format", "target") {
		fmt.Fprintln(log, "usage: cases profiles ID [--target NAME] [--format text|json]")
		return 2
	}
	empty := false
	f.Visit(func(v *flag.Flag) {
		if v.Value.String() == "" {
			empty = true
		}
	})
	if empty {
		fmt.Fprintln(log, "empty profile query option")
		return 2
	}
	rows, err := indexedProfiles(args[0])
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	if *target != "" {
		return showTargetProfiles(ctx, args[0], *target, *format, rows, out, log)
	}
	if *format == "json" {
		if err := json.NewEncoder(out).Encode(rows); err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		return 0
	}
	fmt.Fprintf(out, "%s · %d 个 Profile（静态候选，实际场景由目标环境解析）\n", args[0], len(rows))
	for _, r := range rows {
		var sources []string
		for _, s := range r.Sources {
			sources = append(sources, s.Config+"#"+s.Suite)
		}
		fmt.Fprintf(out, "%-42s %s\n", r.Profile, strings.Join(sources, ", "))
	}
	return 0
}

func validateDirectCase(f *flag.FlagSet, b businessFlags, o runner.Options) error {
	if f.NArg() != 0 || len(b.caseIDs) != 1 || b.allProfiles && o.EnvironmentProfile != "" {
		return fmt.Errorf("use one --case and at most one of --profile or --all-profiles")
	}
	var conflict string
	f.Visit(func(x *flag.Flag) {
		switch x.Name {
		case "environment", "case", "profile", "environment-profile", "all-profiles", "dry-run", "describe", "summary", "run-name", "run-type", "keep-report", "lock-wait", "task-id", "report-context", "allow-process-fault", "allow-filesystem-control", "allow-disk-fixture", "fsync-execution", "cto-expiry-control", "cto-mode":
		case "timeout":
			if o.Timeout <= 0 {
				conflict = x.Name
			}
		default:
			conflict = x.Name
		}
	})
	if conflict != "" {
		return fmt.Errorf("invalid --%s for direct case selection", conflict)
	}
	return nil
}

type caseCandidate struct {
	step            sequenceStep
	scenario        string
	isolation       runner.Isolation
	worker, fixture bool
}

func (c caseCandidate) source() string { return c.step.Config + "#" + c.step.Suite }

// Resolve against the requested inventory before comparing aliases. The case
// identity fixes the registered definition and contract across all sources.
func resolveCase(ctx context.Context, o runner.Options, id string, rows []caseProfile, all bool) ([]sequenceStep, error) {
	return resolveProfiles(ctx, o, id, rows, all, nil)
}

func resolveProfiles(ctx context.Context, o runner.Options, id string, rows []caseProfile, all bool, preview *profilePreview) ([]sequenceStep, error) {
	var candidates []caseCandidate
	var names []string
	for _, row := range rows {
		names = append(names, row.Profile)
		if o.EnvironmentProfile != "" && row.Profile != o.EnvironmentProfile {
			continue
		}
		for _, m := range row.Sources {
			step := sequenceStep{
				RunSequenceSelection: config.RunSequenceSelection{Config: m.Config, Suite: m.Suite, Environment: o.EnvironmentPath},
				profile:              m.Profile, ids: []string{id},
				reasons: map[string][]string{id: {"case:" + id}},
			}
			opts := step.options(o)
			opts.DryRun = true
			p, err := runner.Plan(ctx, opts)
			if err == nil {
				err = step.verify(p)
			}
			if err != nil {
				return nil, fmt.Errorf("%s / %s (%s#%s): %w", id, m.Profile, m.Config, m.Suite, err)
			}
			if preview != nil {
				if err := sequenceRequirement(opts, p); err != nil {
					return nil, err
				}
				if p.FilesystemControlRequested {
					return nil, fmt.Errorf("需要显式授权 --allow-filesystem-control")
				}
				for _, item := range p.Items {
					if item.Applicability == "BLOCKED" {
						return nil, fmt.Errorf("能力受限 %v", item.Missing)
					}
					if item.Applicability != "SKIP" && preview.Scenario == "" {
						preview.capture(p, item)
					}
				}
			}
			step.digest = p.SelectionDigest
			for _, item := range p.Items {
				if item.Applicability == "SKIP" {
					continue
				}
				candidates = append(candidates, caseCandidate{step, item.ScenarioID, item.Isolation, p.RequiresWorker, p.UsesDiskFixture})
			}
		}
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("%s 未匹配 --profile %q，可选 %s", id, o.EnvironmentProfile, strings.Join(names, ", "))
	}
	return uniqueCaseSteps(candidates, all)
}

func uniqueCaseSteps(candidates []caseCandidate, all bool) ([]sequenceStep, error) {
	byProfile := map[string]caseCandidate{}
	byScenario := map[string]caseCandidate{}
	var steps []sequenceStep
	var choices []string
	for _, c := range candidates {
		name := c.step.profile
		if c.scenario == "" {
			return nil, fmt.Errorf("missing scenario ID for %s", c.source())
		}
		prev, exists := byProfile[name]
		if exists && prev.scenario != c.scenario {
			return nil, fmt.Errorf("Profile %s 存在不同场景，请用 --config 和 --suite 指定来源 %s 或 %s", name, prev.source(), c.source())
		}
		byProfile[name] = c
		if !exists {
			choices = append(choices, name)
		}
		if other, ok := byScenario[c.scenario]; ok {
			if c.isolation != other.isolation || c.worker != other.worker || c.fixture != other.fixture {
				return nil, fmt.Errorf("场景执行约束不同，请用 --config 和 --suite 指定来源 %s 或 %s", other.source(), c.source())
			}
			continue
		}
		byScenario[c.scenario] = c
		c.step.scenario = c.scenario
		steps = append(steps, c.step)
	}
	if len(steps) > 1 && !all {
		return nil, fmt.Errorf("匹配 %d 个不同场景，请指定 --profile NAME 或 --all-profiles，可选 %s", len(steps), strings.Join(choices, ", "))
	}
	return steps, nil
}

func directCase(ctx context.Context, command string, o runner.Options, id string, all, summary bool, out, log io.Writer) (code int) {
	rows, err := indexedProfiles(id)
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	steps, err := resolveCase(ctx, o, id, rows, all)
	if err != nil {
		fmt.Fprintln(log, err)
		profileHint(log, id, o.EnvironmentPath)
		return 2
	}
	if command == "run" {
		var finish func(*int)
		ctx, finish = beginExecution(ctx, "", "suite", id, envStem(o.EnvironmentPath), time.Now().UTC(), log, "integration", "case")
		defer finish(&code)
		o.ExecutionID = recording(ctx).ID
	}
	return executeSequence(ctx, command, o, steps, out, log, summary, runner.Run)
}
