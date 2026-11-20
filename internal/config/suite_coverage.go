package config

import (
	"bytes"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/drivers/posix"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// RenderSuiteCoverageMarkdown lists declared selections before environment binding.
func RenderSuiteCoverageMarkdown(root string) ([]byte, error) {
	files, err := filepath.Glob(filepath.Join(root, "configs", "suites", "*", "*.yaml"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no formal suites under %s", root)
	}
	var detail bytes.Buffer
	selected := map[string][]string{}
	groups, instances, suites := 0, 0, 0
	for _, file := range files {
		f, err := os.Open(file)
		if err != nil {
			return nil, err
		}
		var doc document
		_, err = decodeDocument(f, &doc)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if doc.Version != 3 || len(doc.Groups) == 0 {
			return nil, fmt.Errorf("%s: version 3 and at least one group required", file)
		}
		if err := doc.validateSelectionReferences(); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		label := filepath.Base(filepath.Dir(file)) + "/" + filepath.Base(file)
		fmt.Fprintf(&detail, "\n## %s\n\n[套件 YAML](../../configs/suites/%s)\n\n", label, label)
		groupCases := make(map[string][]string, len(doc.Groups))
		for _, name := range coverageKeys(doc.Groups) {
			if !posix.SafeName(name) {
				return nil, fmt.Errorf("%s: invalid group name %q", file, name)
			}
			selectedCases, err := doc.groupCases(name)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", file, err)
			}
			for _, testCase := range selectedCases {
				groupCases[name] = append(groupCases[name], testCase.ID)
			}
		}
		detail.WriteString("| Suite | 用例实例 | 按执行顺序选择的 Group |\n| --- | ---: | --- |\n")
		for _, name := range coverageKeys(doc.Suites) {
			suites++
			members := doc.Suites[name].Groups
			count := 0
			for _, group := range members {
				count += len(groupCases[group])
			}
			fmt.Fprintf(&detail, "| `%s` | %d | %s |\n", name, count, strings.Join(members, "<br>"))
		}
		for _, name := range coverageKeys(doc.Groups) {
			g := doc.Groups[name]
			ids := groupCases[name]
			groups++
			instances += len(ids)
			anchor := fmt.Sprintf("group-%d", groups)
			fmt.Fprintf(&detail, "\n<a id=\"%s\"></a>\n\n### %s\n\n", anchor, name)
			contract, window, err := g.consistency()
			if err != nil {
				return nil, fmt.Errorf("%s group %s: %w", file, name, err)
			}
			if contract != "" {
				fmt.Fprintf(&detail, "跨客户端判定：`%s`，窗口 `%s`。\n\n", contract, window)
			}
			if len(g.Clients) > 0 {
				detail.WriteString("| 客户端角色 | Group 声明的 Profile |\n| --- | --- |\n")
				for _, role := range coverageKeys(g.Clients) {
					profile := g.Clients[role].Profile
					if profile == "" {
						profile = "—"
					}
					fmt.Fprintf(&detail, "| `%s` | %s |\n", role, profile)
				}
				detail.WriteByte('\n')
			}
			detail.WriteString("| Case（展开顺序） |\n| --- |\n")
			for _, id := range ids {
				fmt.Fprintf(&detail, "| `%s` |\n", id)
				selected[id] = append(selected[id], fmt.Sprintf("[%s/%s](#%s)", label, name, anchor))
			}
		}
	}
	var out bytes.Buffer
	out.WriteString("# 正式 Suite 覆盖清单\n\n> 自动生成，请勿手工编辑。生成：`go run ./cmd/dingofs-test-runner-suite-doc`；校验：`go run ./cmd/dingofs-test-runner-suite-doc --check`。\n\n")
	fmt.Fprintf(&out, "配置文件：%d；Suite 入口：%d；Group：%d；Case 实例：%d；已选择的不同 Case：%d；已注册 Case：%d。\n\n", len(files), suites, groups, instances, len(selected), len(cases.Definitions()))
	out.WriteString("每个正式 Group 计数一次。每个 Suite 的实例数按其 Group 展开顺序求和，同一 Case 在不同 Group 中分别计数。客户端角色与 Profile 来自 Group 声明。指定环境后的资源和挂载条件请用 `validate --environment` 校验配置，再用 `plan` 检查现场前提。\n\n## Case 覆盖索引\n\n| Case | 正式 Group 是否选用 | Group |\n| --- | --- | --- |\n")
	definitions := cases.Definitions()
	sort.Slice(definitions, func(i, j int) bool { return definitions[i].ID < definitions[j].ID })
	for _, d := range definitions {
		refs := selected[d.ID]
		status := "已选择"
		if len(refs) == 0 {
			status = "未选择"
		}
		fmt.Fprintf(&out, "| `%s` | %s | %s |\n", d.ID, status, strings.Join(refs, "<br>"))
	}
	out.Write(detail.Bytes())
	return out.Bytes(), nil
}

func coverageKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// UpdateSuiteCoverageMarkdown writes the inventory, or checks without mutation.
func UpdateSuiteCoverageMarkdown(root, path string, check bool) error {
	want, err := RenderSuiteCoverageMarkdown(root)
	if err != nil {
		return err
	}
	if check {
		got, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("generated suite coverage is stale: %s", path)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, want, 0644)
}
