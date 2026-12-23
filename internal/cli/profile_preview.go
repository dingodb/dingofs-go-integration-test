package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/runner"
)

func profileHint(out io.Writer, id, path string) {
	if _, ok := cases.Lookup(id); !ok {
		return
	}
	option := ""
	target := envStem(path)
	if abs, err := filepath.Abs(path); err == nil && targetName.MatchString(target) {
		if public, e := publicEnvironment(target); e == nil && public == abs {
			option = " --target " + target
		}
	}
	fmt.Fprintf(out, "可用 ./devtest cases profiles %s%s 查看候选配置。用 --profile NAME 单独验证一种配置。\n", id, option)
}

// Only expose the effective topology, never paths, endpoints or client flags.
type profilePreview struct {
	caseProfile
	Target   string   `json:"target"`
	Status   string   `json:"status"`
	Scenario string   `json:"scenario_id,omitempty"`
	Mode     string   `json:"mode,omitempty"`
	Clients  []string `json:"clients,omitempty"`
	Cache    string   `json:"cache,omitempty"`
	Source   string   `json:"selected_source,omitempty"`
	Reason   string   `json:"reason,omitempty"`
	Preview  string   `json:"preview,omitempty"`
}

func (v *profilePreview) capture(p runner.PlanReport, item runner.PlanItem) {
	v.Scenario = item.ScenarioID
	v.Cache = item.Isolation.Cache + "/" + item.Isolation.Access
	if v.Cache == "none/none" {
		v.Cache = "无独立缓存资源，客户端缓存见角色配置"
	}
	if p.ResourcePreview == nil {
		return
	}
	for _, b := range p.ResourcePreview.Bindings {
		if !slices.Contains(b.Groups, item.GroupID) {
			continue
		}
		v.Mode = b.Mode
		for _, c := range b.Clients {
			name := c.Role + "@" + c.Host
			if profile := item.ClientProfiles[c.Role]; profile != "" {
				name += " (" + profile + ")"
			}
			v.Clients = append(v.Clients, name)
		}
		for _, pool := range b.Pools {
			v.Cache += " · 隔离池 " + pool
		}
		for _, group := range b.Borrowed {
			v.Cache += " · 借用 " + group
		}
	}
}

func showTargetProfiles(ctx context.Context, id, target, format string, rows []caseProfile, out, log io.Writer) int {
	path, err := publicEnvironment(target)
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	target = envStem(path)
	results := make([]profilePreview, 0, len(rows))
	for _, r := range rows {
		if ctx.Err() != nil {
			return 130
		}
		v := profilePreview{caseProfile: r, Target: target, Status: "BLOCKED"}
		opts := runner.Options{EnvironmentPath: path, EnvironmentProfile: r.Profile, DryRun: true}
		steps, e := resolveProfiles(ctx, opts, id, []caseProfile{r}, false, &v)
		if e != nil {
			v = profilePreview{caseProfile: r, Target: target, Status: "BLOCKED", Reason: diagnosticText(e.Error())}
		} else {
			v.Status = "PLANNABLE"
			v.Source = steps[0].Config + "#" + steps[0].Suite
			v.Preview = fmt.Sprintf("./devtest plan --target %s --case %s --profile %s --summary", target, id, r.Profile)
		}
		results = append(results, v)
	}
	if format == "json" {
		if err := json.NewEncoder(out).Encode(results); err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		return 0
	}
	fmt.Fprintf(out, "%s · %s · 离线候选，切换配置可能改变主机分布和缓存路径。复现请核对原场景 ID 及构建。\n", target, id)
	for _, v := range results {
		if v.Reason != "" {
			fmt.Fprintf(out, "[受限] %s · %s\n", v.Profile, v.Reason)
			continue
		}
		fmt.Fprintf(out, "[可规划] %s · %s · %s\n  %s · 缓存 %s\n  %s\n  %s\n", v.Profile, v.Mode, v.Source, strings.Join(v.Clients, ", "), v.Cache, v.Scenario, v.Preview)
	}
	return 0
}
