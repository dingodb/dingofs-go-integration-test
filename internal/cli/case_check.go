package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/regression"
	"dingofs-test/internal/suiteindex"
	"dingofs-test/internal/testscope"
)

// Check the built catalog and repository independently. A stale release digest
// must not obscure the suite or module the author still needs to update.
func checkCaseIntegration(ctx context.Context, args []string, out, log io.Writer) int {
	if len(args) > 1 && !strings.HasPrefix(args[0], "-") {
		args = append(slices.Clone(args[1:]), args[0])
	}
	f := flag.NewFlagSet("cases check", flag.ContinueOnError)
	f.SetOutput(log)
	file := f.String("file", "", "draft to compare against the embedded case")
	root := f.String("root", ".", "repository root")
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	empty := false
	f.Visit(func(o *flag.Flag) {
		if strings.TrimSpace(o.Value.String()) == "" {
			empty = true
		}
	})
	if empty || duplicateOption(args, "root", "file") || *root == "" || (*file == "" && f.NArg() != 1) || (*file != "" && f.NArg() != 0) {
		fmt.Fprint(log, casesUsage)
		return 2
	}
	dir, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	id := f.Arg(0)
	var draft cases.Case
	if *file != "" {
		draft, err = loadCaseDefinition("", *file)
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		id = draft.ID
	}
	status := 0
	problem := func(section string, reason any) {
		fmt.Fprintf(out, "[待处理] %s · %v\n", section, reason)
		status = 2
	}
	fmt.Fprintln(out, "正式接入检查 ·", id)
	c, ok := cases.Lookup(id)
	switch {
	case !ok:
		problem("用例目录", "未注册，请放入 internal/cases/definitions 并重新构建")
	case *file != "" && c.DefinitionDigest != draft.DefinitionDigest:
		problem("用例目录", "文件与当前二进制内容不同，请检查定义并重新构建")
	default:
		fmt.Fprintln(out, "[通过] 用例目录 ·", c.Definition.SourcePath)
	}
	if ok {
		if len(c.Definition.Features) == 0 {
			fmt.Fprintln(out, "[提示] 功能标签 · 未标注，按功能检索不会命中")
		} else {
			fmt.Fprintln(out, "[通过] 功能标签 ·", strings.Join(c.Definition.Features, ", "))
		}
	}
	catalog, err := testscope.Load()
	if err != nil {
		problem("模块归属", err)
	} else {
		var owners []string
		for _, m := range catalog.Modules {
			for _, name := range m.Cases {
				if name == id {
					owners = append(owners, m.ID)
				}
			}
		}
		if len(owners) != 1 {
			problem("模块归属", fmt.Sprintf("internal/testscope/catalog.json 应登记一次，当前 %d 次", len(owners)))
		} else {
			fmt.Fprintln(out, "[通过] 模块归属 ·", owners[0])
			total, sampled := 0, 0
			for _, route := range catalog.Selections {
				if route.Case == id {
					total++
					if route.Sample {
						sampled++
					}
				}
			}
			fmt.Fprintf(out, "[范围] 普通自测路由 %d · 默认样本 %d\n", total, sampled)
			if total == 0 {
				fmt.Fprintln(out, "[提示] 需单独核对专项入口与权限", dedicatedReason(catalog, id))
			}
		}
	}
	index, err := suiteindex.LoadSuites(dir)
	if err != nil {
		problem("Suite", err)
	} else if matches := index.Find(id); len(matches) == 0 {
		problem("Suite", "未选入正式套件")
	} else {
		for _, m := range matches {
			fmt.Fprintf(out, "[通过] Suite · %s#%s · %s\n", m.Config, m.Suite, m.Profile)
		}
	}
	// Full and release are reviewed against the same reference environment as suites list.
	env := filepath.Join(dir, "configs/environments/40-dingofs.yaml")
	var dispositions []string
	for _, name := range []string{"full", "release"} {
		p, err := regression.Build(ctx, filepath.Join(dir, "configs/runs", name+".yaml"), env)
		if err != nil {
			problem(name, err)
			continue
		}
		fmt.Fprintf(out, "[计划] %s · %d 个套件选择 · %d 个场景 · %d 个计划执行项\n", name, len(p.Batches), p.Scenarios, p.Tasks)
		count := 0
		for _, b := range p.Batches {
			for _, task := range b.Tasks {
				if task.Case == id {
					count++
					if name == "full" && !slices.Contains(dispositions, task.Disposition) {
						dispositions = append(dispositions, task.Disposition)
					}
				}
			}
		}
		switch {
		case count > 0:
			fmt.Fprintf(out, "[通过] %s · %d 个执行项\n", name, count)
		case name == "release" && len(dispositions) > 0 && !slices.Contains(dispositions, "required"):
			fmt.Fprintln(out, "[已审核排除] release ·", strings.Join(dispositions, ", "))
		case name == "release":
			problem(name, "未纳入发布必测，需审核范围和矩阵摘要")
		default:
			problem(name, "未纳入全量回归")
		}
	}
	fmt.Fprintln(out, "合入前运行 python3 tools/check_regression_quality.py，核对索引、文档统计和发布矩阵。")
	return status
}
