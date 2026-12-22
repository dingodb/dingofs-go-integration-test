package main

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dingofs-test/internal/config"
	"dingofs-test/internal/suiteindex"
)

func codeList(values []string) string {
	if len(values) == 0 {
		return "—"
	}
	return "`" + strings.Join(values, "`<br>`") + "`"
}

func paths(values []string) string {
	var links []string
	for _, path := range values {
		label := strings.TrimSuffix(strings.TrimPrefix(path, "configs/environments/"), ".yaml")
		links = append(links, "["+label+"](../../"+path+")")
	}
	return strings.Join(links, "、")
}

func renderIndex(root string) ([]byte, error) {
	x, err := suiteindex.Load(context.Background(), root)
	if err != nil {
		return nil, err
	}
	matrices, err := suiteindex.LoadMatrixRuns(context.Background(), root)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	fmt.Fprint(&b, "# Suite 与 Run 入口索引\n\n")
	fmt.Fprint(&b, "> 由 `go run ./cmd/dingofs-test-runner-suite-doc` 生成。用 `--check` 检查是否过期。只做离线解析，执行前仍需核实环境、能力和权限。\n\n")
	fmt.Fprintf(&b, "共 %d 个正式 Suite、%d 份常规 Run，另有 %d 份矩阵 Run。按目标选择见[选择指南](../suite-selection.md)，逐项配置见[覆盖清单](suite-coverage.md)。可用 `suites find --case ID` 查询某个用例进入哪些常规 Run。\n\n", len(x.Suites), len(x.Runs), len(matrices))
	fmt.Fprint(&b, "## Run\n\n")
	fmt.Fprint(&b, "任务含重复执行、观察和能力缺口。观察项和暂不支持项单独计数。v1、v2 的批次按执行 Group 统计，v3 按编排选择统计，一个选择可含多个 Group。初始挂载为预估的 Managed 挂载次数。客户端数为单个 Group 的最大值，并发时还需按计划核对资源。\n\n")
	fmt.Fprint(&b, "| Run | 参考环境 | Case / 场景 / 任务 | 批次 / 初始挂载 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 |\n| --- | --- | ---: | ---: | ---: | ---: | --- | --- |\n")
	for _, r := range x.Runs {
		fmt.Fprintf(&b, "| [%s](../../%s) v%d | %s | %d / %d / %d | %d / %d | %d / %d | %d | %s | %s |\n", r.Name, r.File, r.Version, paths(r.Environments), r.Cases, r.Scenarios, r.Tasks, r.Batches, r.Mounts, r.Observations, r.Unsupported, r.Clients, codeList(r.Resources), codeList(r.Permissions))
	}
	fmt.Fprint(&b, "\n`shared` 表示已有共享缓存，`pool=` 标明需要的隔离池。`local-writer` 需要本机控制写端，`local-disk` 需要节点本地磁盘夹具。通用 `process-fault` 借用本机示例离线解析。40 集群用 `cluster40-process-fault` 路由到本地写端。`same-host` 要求多端同机，`dedicated-fs` 要求专用测试文件系统。详见[资源使用策略](../resource-usage.md)。\n\n")
	if len(matrices) > 0 {
		fmt.Fprint(&b, "## 矩阵 Run\n\n")
		fmt.Fprint(&b, "v4 按场景 ID 扣除基线已有项，只执行剩余任务。下表单独统计，不计入常规 Run 或发布门槛。详见[缓存补测指南](../../configs/runs/cache/README.md)。\n\n")
		fmt.Fprint(&b, "| Run | 参考环境 | 基线 | 目标 / 已有 | 本次用例 / 任务 | 批次 / 初始挂载 | 资源与工具 | 执行授权 |\n| --- | --- | --- | ---: | ---: | ---: | --- | --- |\n")
		for _, r := range matrices {
			m := r.Matrix
			base := "无"
			if m.Baseline != "" {
				base = fmt.Sprintf("[%s](../../%s)", strings.TrimSuffix(filepath.Base(m.Baseline), ".yaml"), m.Baseline)
			}
			fmt.Fprintf(&b, "| [%s](../../%s) | %s | %s | %d / %d | %d / %d | %d / %d | %s | %s |\n", r.Name, r.File, paths(r.Environments), base, m.Targets, m.Covered, r.Cases, r.Tasks, r.Batches, r.Mounts, codeList(r.Resources), codeList(r.Permissions))
		}
		fmt.Fprintln(&b)
	}
	fmt.Fprint(&b, "## Suite\n\n")
	fmt.Fprint(&b, "按参考环境过滤不适用组合，保留尚需执行授权、节点路由或能力支持的任务。Run 栏表示至少选中一项，部分入口仅选特定 Profile 或用例。`release` 按冻结清单排除观察项和能力缺口。\n\n")
	var section string
	for _, s := range x.Suites {
		if dir := filepath.ToSlash(filepath.Dir(strings.TrimPrefix(s.Config, "configs/suites/"))); dir != section {
			section = dir
			fmt.Fprintf(&b, "\n### %s\n\n", section)
			fmt.Fprint(&b, "| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |\n| --- | --- | ---: | ---: | ---: | --- | --- | --- |\n")
		}
		fmt.Fprintf(&b, "| [%s](../../%s) | %s | %d / %d | %d / %d | %d | %s | %s | %s |\n", s.Label(), s.Config, paths([]string{s.Environment}), s.Groups, s.Tasks, s.Observations, s.Unsupported, s.Clients, codeList(s.Resources), codeList(s.Permissions), codeList(s.Runs))
	}
	if err := renderCI(&b, root); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// The separately shipped CI file is intentionally outside FormalSuiteFiles.
func renderCI(b *bytes.Buffer, root string) error {
	ids := func(file string) (map[string]bool, error) {
		l, err := config.ListFile(filepath.Join(root, file))
		if err != nil {
			return nil, err
		}
		set := map[string]bool{}
		for _, group := range l.Selections["integration"] {
			for _, id := range group.Cases {
				set[id] = true
			}
		}
		if len(set) == 0 {
			return nil, fmt.Errorf("missing integration in %s", file)
		}
		return set, nil
	}
	ci, err := ids("configs/ci/client-cache-integration.yaml")
	if err != nil {
		return err
	}
	formal, err := ids("configs/suites/cache/fill-policy.yaml")
	if err != nil {
		return err
	}
	only := func(a, b map[string]bool) string {
		var values []string
		for id := range maps.Keys(a) {
			if !b[id] {
				values = append(values, id)
			}
		}
		slices.Sort(values)
		return codeList(values)
	}
	fmt.Fprint(b, "\n## 独立 CI 包\n\n")
	fmt.Fprintf(b, "[自包含 CI](../../configs/ci/client-cache-integration.yaml) 单独分发，不计入正式入口。按 `integration` 声明的不同 Case ID 比较，CI 有 %d 个，正式缓存联测有 %d 个。仅 CI 选入 %s。仅正式入口选入 %s。故障授权见 [CI 操作说明](../client-cache-integration-ci.md)。\n", len(ci), len(formal), only(ci, formal), only(formal, ci))
	return nil
}

func updateIndex(root, path string, check bool) error {
	want, err := renderIndex(root)
	if err != nil {
		return err
	}
	if check {
		got, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("generated suite index is stale: %s", path)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, want, 0644)
}
