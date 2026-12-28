package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"

	"dingofs-test/internal/runadapt"
	"dingofs-test/internal/testscope"
)

// A development Run selects case IDs, never a substitute for the original
// scenario IDs. Only existing, mode-specific routes may instantiate the IDs.
type devRunScope struct {
	name  string
	ids   []string
	tasks int
}

func resolveDevRun(ctx context.Context, f *flag.FlagSet, name string) (*devRunScope, error) {
	name = strings.TrimSuffix(name, ".yaml")
	if !oneOf(name, "smoke", "regular", "full") {
		return nil, fmt.Errorf("--attached/--mount/--dev 仅支持 --run smoke、regular 或 full，发布验收须使用集成环境")
	}
	var conflict string
	f.Visit(func(opt *flag.Flag) {
		if oneOf(opt.Name, "attached", "mount", "dev", "run", "target", "environment", "summary", "require-all", "dry-run", "lock-wait", "worker", "client-binary") {
			return
		}
		conflict = opt.Name
	})
	if conflict != "" {
		return nil, fmt.Errorf("--run conflicts with --%s", conflict)
	}
	path, err := shortFile("runs", name)
	if err != nil {
		return nil, err
	}
	tasks, err := runadapt.TargetTasks(ctx, path, "")
	if err != nil {
		return nil, err
	}
	q := &devRunScope{name: name, tasks: len(tasks)}
	seen := map[string]bool{}
	for _, t := range tasks {
		if !seen[t.Case] {
			q.ids = append(q.ids, t.Case)
			seen[t.Case] = true
		}
	}
	if len(q.ids) == 0 {
		return nil, fmt.Errorf("--run %s has no target cases", name)
	}
	return q, nil
}

func (q *devRunScope) coverage(mode string, available map[string]bool, strict bool, log io.Writer) ([]string, []scopeGap, error) {
	var ids []string
	var gaps []scopeGap
	for _, id := range q.ids {
		if available[id] {
			ids = append(ids, id)
			continue
		}
		_, mod := testscope.Ownership(id)
		gaps = append(gaps, scopeGap{mod, id, mode + " 无适用的自测场景"})
	}
	fmt.Fprintf(log, "模式选测 · %s · %s 参考计划 %d 项，选中 %d/%d 个 Case，未覆盖 %d 个 Case。按本模式的场景执行，不能替代正式回归。\n", mode, q.name, q.tasks, len(ids), len(q.ids), len(gaps))
	for _, g := range gaps {
		fmt.Fprintf(log, "未覆盖 %s · %s · %s\n", g.Module, g.Case, g.Reason)
	}
	if len(ids) == 0 {
		return nil, gaps, fmt.Errorf("%s has no matching cases for --run %s", mode, q.name)
	}
	if strict && len(gaps) > 0 {
		return nil, gaps, fmt.Errorf("--require-all: %s 有 %d 个 Case 未纳入%s选测", q.name, len(gaps), mode)
	}
	return ids, gaps, nil
}
