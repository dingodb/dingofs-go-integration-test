package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/testscope"
)

type featureInfo struct {
	ID string `json:"id"`
	cases.Feature
	Cases     []string `json:"cases"`
	Modules   []string `json:"modules"`
	Scenarios int      `json:"scenarios"`
	Ordinary  int      `json:"ordinary"`
	Quick     int      `json:"quick"`
}

type routeCounts struct{ ordinary, quick, total int }

func countsForCase(c testscope.Catalog, id string) routeCounts {
	var n routeCounts
	for _, r := range c.Selections {
		if r.Case == id {
			n.ordinary++
			if r.Quick > 0 {
				n.quick++
			}
		}
	}
	n.total = n.ordinary
	for _, r := range c.Excluded {
		if r.Case == id {
			n.total++
		}
	}
	return n
}

func featuresMain(args []string, out, log io.Writer) int {
	validate := len(args) > 0 && args[0] == "validate"
	if validate || len(args) > 0 && args[0] == "list" {
		args = args[1:]
	}
	f := flag.NewFlagSet("features", flag.ContinueOnError)
	f.SetOutput(log)
	format := f.String("format", "text", "text or json")
	if f.Parse(args) != nil || f.NArg() != 0 || !oneOf(*format, "text", "json") {
		fmt.Fprintln(log, "usage: features [list|validate] [--format text|json]")
		return 2
	}
	dict, err := cases.Features()
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	c, err := testscope.Load()
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	defs := cases.Definitions()
	var rows []featureInfo
	for _, id := range slices.Sorted(maps.Keys(dict)) {
		row := featureInfo{ID: id, Feature: dict[id]}
		mods := map[string]bool{}
		for _, d := range defs {
			if !slices.Contains(d.Features, id) {
				continue
			}
			_, m := testscope.Ownership(d.ID)
			mods[m] = true
			row.Cases = append(row.Cases, d.ID)
			n := countsForCase(c, d.ID)
			row.Ordinary += n.ordinary
			row.Quick += n.quick
			row.Scenarios += n.total
		}
		row.Modules = slices.Sorted(maps.Keys(mods))
		rows = append(rows, row)
	}
	if *format == "json" {
		if err := json.NewEncoder(out).Encode(rows); err != nil {
			return 2
		}
		return 0
	}
	if validate {
		tagged := 0
		for _, d := range defs {
			if len(d.Features) > 0 {
				tagged++
			}
		}
		fmt.Fprintf(out, "%d 个功能、%d / %d 条注册用例已标注，功能词典校验通过\n", len(rows), tagged, len(defs))
		return 0
	}
	fmt.Fprintln(out, "FEATURE\t功能\t用例\t40 全量场景\t常规\t快测候选\t模块\t说明")
	for _, r := range rows {
		note := ""
		if r.Ordinary == 0 {
			note = "（仅专项）"
		} else if r.Quick == 0 {
			note = "（需 --all-profiles）"
		}
		fmt.Fprintf(out, "%s\t%s%s\t%d\t%d\t%d\t%d\t%s\t%s\n", r.ID, r.Name, note, len(r.Cases), r.Scenarios, r.Ordinary, r.Quick, strings.Join(r.Modules, ","), r.Description)
	}
	return 0
}

func (b businessFlags) featureMatches(d cases.CaseDefinition) []string {
	var result []string
	for _, id := range b.features {
		if slices.Contains(d.Features, id) {
			result = append(result, id)
		}
	}
	return result
}

type featureChoice struct {
	route    testscope.Route
	features []string
	selected bool
	reason   string
	blocked  string
}

// Match only already published routes. Quick is a reviewed preference, never
// authorization to start a fault, reconfigure a mount, or invent a profile.
func (b businessFlags) featureChoices(c testscope.Catalog, routes []testscope.Route, owner map[string]string, tag string, attached bool) ([]featureChoice, error) {
	matches := map[string][]string{}
	for _, d := range cases.Definitions() {
		if owner[d.ID] == "" || len(b.caseIDs) > 0 && !slices.Contains(b.caseIDs, d.ID) || tag != "" && !slices.Contains(cases.QueryTags(d), tag) {
			continue
		}
		if fs := b.featureMatches(d); len(fs) > 0 {
			matches[d.ID] = fs
		}
	}
	for _, id := range b.caseIDs {
		if matches[id] == nil {
			return nil, fmt.Errorf("case %q outside selected feature, module or tag", id)
		}
	}
	var choices []featureChoice
	seen := map[string]bool{}
	quick := !b.allProfiles && b.profile == "" && len(b.caseIDs) == 0
	best := map[string]int{}
	for _, r := range routes {
		fs := matches[r.Case]
		if len(fs) == 0 {
			continue
		}
		seen[r.Case] = true
		x := featureChoice{route: r, features: fs}
		if b.checkRoute != nil && (b.inspectAll || quick && r.Quick > 0) {
			x.blocked = b.checkRoute(r)
		}
		switch {
		case x.blocked != "":
			x.reason = "RESOURCE · " + x.blocked
		case b.profile != "" && r.Profile != b.profile:
			x.reason = "PROFILE_FILTER"
		case !quick:
			x.selected = true
		case x.route.Quick == 0:
			x.reason = "NOT_SAMPLED · 可用 --all-profiles"
		case b.cacheBuild && !r.Isolated:
			x.reason = "BUILD_UNUSED · 未启动目标缓存节点"
		default:
			x.reason = "NOT_SAMPLED · 其他快测候选"
			for _, id := range fs {
				j, ok := best[id]
				if !ok || x.route.Quick < choices[j].route.Quick ||
					x.route.Quick == choices[j].route.Quick && x.route.Case < choices[j].route.Case {
					best[id] = len(choices)
				}
			}
		}
		choices = append(choices, x)
	}
	for _, idx := range best {
		choices[idx].selected = true
		choices[idx].reason = ""
	}
	if !attached {
		for _, r := range c.Excluded {
			if fs := matches[r.Case]; len(fs) > 0 {
				seen[r.Case] = true
				choices = append(choices, featureChoice{route: testscope.Route{Case: r.Case, Profile: r.Profile}, features: fs, reason: "DEDICATED · " + r.Reason + " · " + r.Source})
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(matches)) {
		if !seen[id] {
			reason := "NO_ROUTE · 无正式路由"
			if attached {
				reason = "TOPOLOGY · 已有挂载套件不支持，检查拓扑或使用 Managed"
			}
			choices = append(choices, featureChoice{route: testscope.Route{Case: id}, features: matches[id], reason: reason})
		}
	}
	return choices, nil
}

func (b businessFlags) selectFeatures(c testscope.Catalog, routes []testscope.Route, owner map[string]string, tag string, attached, smoke bool, log io.Writer) ([]testscope.Route, []scopeGap, error) {
	choices, err := b.featureChoices(c, routes, owner, tag, attached)
	if err != nil {
		return nil, nil, err
	}
	hit := map[string]bool{}
	usesCache := false
	chosen := map[testscope.Route]bool{}
	var gaps []scopeGap
	for _, x := range choices {
		r := x.route
		if x.selected {
			for _, id := range x.features {
				hit[id] = true
			}
			chosen[r] = true
			usesCache = usesCache || r.Isolated
			continue
		}
		if smoke && r.Smoke && x.blocked == "" && (b.profile == "" || b.profile == r.Profile) {
			continue
		}
		reason := strings.TrimSpace(r.Profile + " " + x.reason)
		gaps = append(gaps, scopeGap{owner[r.Case], r.Case, reason})
		fmt.Fprintf(log, "未纳入 %s · %s\n", r.Case, reason)
	}
	for _, id := range b.features {
		if !hit[id] {
			return nil, nil, fmt.Errorf("feature %s 无匹配的功能场景，请检查筛选、挂载、专项权限或 --all-profiles", id)
		}
	}
	if b.cacheBuild && !usesCache {
		return nil, nil, fmt.Errorf("选中的功能场景未启动指定 Cache 构建，请选择独立缓存组路由")
	}
	var result []testscope.Route
	extras, smokes := 0, 0
	for _, r := range routes {
		pick := chosen[r]
		extra := smoke && r.Smoke && (b.profile == "" || r.Profile == b.profile)
		if extra {
			smokes++
			if !pick {
				extras++
			}
		}
		if !pick && !extra {
			continue
		}
		r.Sample = pick
		result = append(result, r)
	}
	if smoke && smokes == 0 {
		return nil, nil, fmt.Errorf("--smoke has no matching profile %q", b.profile)
	}
	fmt.Fprintf(log, "功能 %s · 功能场景 %d · 额外冒烟 %d · 未纳入 %d\n", strings.Join(b.features, ","), len(chosen), extras, len(gaps))
	return result, gaps, nil
}
