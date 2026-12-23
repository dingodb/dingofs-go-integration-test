package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dingofs-test/internal/runadapt"
	"dingofs-test/internal/runner"
)

type adaptationKey struct{}

// Keep the reference scope visible independently of the narrowed execution.
// Never use the synthetic subset as a new release policy.
type runCoverage struct {
	Source      string         `json:"source"`
	Target      int            `json:"target"`
	Selected    int            `json:"selected"`
	Unsupported int            `json:"unsupported"`
	Executable  int            `json:"executable"`
	Gaps        []runadapt.Gap `json:"gaps"`
	Executed    int            `json:"executed"`
	Passed      int            `json:"passed"`
}

func (r runCoverage) Ratio() float64 {
	if r.Target == 0 {
		return 0
	}
	return 100 * float64(r.Executed) / float64(r.Target)
}
func runCoverageFor(ctx context.Context) *runCoverage {
	r, _ := ctx.Value(adaptationKey{}).(*runCoverage)
	return r
}

func (r runCoverage) describe(w io.Writer) {
	fmt.Fprintf(w, "环境适配 · %s · 目标 %d 项，选中 %d 项，环境缺口 %d 项，选中项中已知能力缺口 %d 项，预计可执行 %d 项。部分覆盖不代表完整验收。\n", r.Source, r.Target, r.Selected, len(r.Gaps), r.Unsupported, r.Executable)
	counts := map[string]int{}
	var reasons []string
	for _, g := range r.Gaps {
		if counts[g.Reason] == 0 {
			reasons = append(reasons, g.Reason)
		}
		counts[g.Reason]++
	}
	slices.Sort(reasons)
	for _, reason := range reasons {
		fmt.Fprintf(w, "  未覆盖 %d 项 · %s\n", counts[reason], reason)
	}
}

// Only reviewed, public manifests can be projected. Explicit custom files,
// replay inputs, release gates and the single-writer fault run remain strict.
func adaptIntegration(ctx context.Context, o runner.Options) (*runadapt.Plan, error) {
	if o.RunFile == "" || o.EnvironmentPath == "" || o.FailedFrom != "" || o.ServerInventory != "" || o.Upgrade {
		return nil, nil
	}
	path := filepath.ToSlash(filepath.Clean(o.RunFile))
	_, name, ok := strings.Cut("/"+path, "/configs/runs/")
	if !ok {
		return nil, nil
	}
	switch name {
	case "smoke.yaml", "regular.yaml", "full.yaml", "client/baseline.yaml", "cache/consistency.yaml", "cache/observation.yaml", "cache/capacity.yaml", "fault/worker-process-fault.yaml", "fault/diagnostics.yaml":
	default:
		return nil, nil
	}
	root := strings.TrimSuffix(path, "runs/"+name)
	ref := filepath.Join(root, "environments/40-dingofs.yaml")
	// Standalone worker bundles contain only their execution inventories.
	// Without a reference, require the original plan in full.
	if _, err := os.Stat(ref); os.IsNotExist(err) {
		return nil, nil
	}
	a, _ := filepath.Abs(ref)
	b, _ := filepath.Abs(o.EnvironmentPath)
	if a == b {
		return nil, nil
	}
	return runadapt.Build(ctx, o.RunFile, o.EnvironmentPath, ref)
}

func applyProjection(ctx context.Context, o *runner.Options, p *runadapt.Plan, action string, summary bool, out, log io.Writer) (context.Context, bool) {
	if p == nil || len(p.Gaps) == 0 {
		return ctx, true
	}
	c := &runCoverage{Source: o.RunFile, Target: p.Target, Selected: p.Selected, Unsupported: p.Unsupported, Executable: p.Selected - p.Unsupported, Gaps: p.Gaps}
	if summary && action == "plan" {
		c.describe(out)
	} else if action == "run" {
		c.describe(log)
	}
	// A dedicated fault/fixture request must not silently degrade to another test.
	if p.RunFile == "" || c.Executable <= 0 || o.StrictCoverage || strings.HasSuffix(filepath.ToSlash(o.RunFile), "/fault/worker-process-fault.yaml") {
		if !summary && action == "plan" {
			_ = json.NewEncoder(out).Encode(map[string]any{"adaptation": c, "blocked": true})
		}
		fmt.Fprintln(log, "BLOCKED · 无可执行场景或请求范围要求完整覆盖")
		return ctx, false
	}
	o.RunFile = p.RunFile
	return context.WithValue(ctx, adaptationKey{}, c), true
}
