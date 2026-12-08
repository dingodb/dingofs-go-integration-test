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
	var overview, detail bytes.Buffer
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
		fmt.Fprintf(&detail, "\n### %s\n\n[套件 YAML](../../configs/suites/%s)\n\n", label, label)
		groupCases := make(map[string][]string, len(doc.Groups))
		groupAnchors := make(map[string]string, len(doc.Groups))
		groupNames := coverageKeys(doc.Groups)
		for _, name := range groupNames {
			if !posix.SafeName(name) {
				return nil, fmt.Errorf("%s: invalid group name %q", file, name)
			}
			selectedCases, err := doc.groupCases(name)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", file, err)
			}
			groups++
			groupAnchors[name] = fmt.Sprintf("group-%d", groups)
			instances += len(selectedCases)
			for _, testCase := range selectedCases {
				groupCases[name] = append(groupCases[name], testCase.ID)
			}
		}
		if len(doc.Suites) > 0 {
			detail.WriteString("| Suite | 按配置顺序选择的 Group |\n| --- | --- |\n")
		}
		for _, name := range coverageKeys(doc.Suites) {
			suites++
			anchor := fmt.Sprintf("suite-%d", suites)
			members := doc.Suites[name].Groups
			links := make([]string, 0, len(members))
			count := 0
			for _, group := range members {
				count += len(groupCases[group])
				links = append(links, fmt.Sprintf("[%s](#%s)", group, groupAnchors[group]))
			}
			fmt.Fprintf(&overview, "| `%s` | [%s](#%s) | %d | %d |\n", label, name, anchor, len(members), count)
			fmt.Fprintf(&detail, "| <a id=\"%s\"></a>`%s` | %s |\n", anchor, name, strings.Join(links, "<br>"))
		}
		for _, name := range groupNames {
			g := doc.Groups[name]
			ids := groupCases[name]
			anchor := groupAnchors[name]
			fmt.Fprintf(&detail, "\n<a id=\"%s\"></a>\n\n#### %s\n\n", anchor, name)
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
	definitions := cases.Definitions()
	sort.Slice(definitions, func(i, j int) bool { return definitions[i].ID < definitions[j].ID })
	var index, unselected bytes.Buffer
	for _, d := range definitions {
		refs := selected[d.ID]
		status := "已选择"
		if len(refs) == 0 {
			status = "未选择"
			fmt.Fprintf(&unselected, "- `%s`\n", d.ID)
		}
		fmt.Fprintf(&index, "| `%s` | %s | %s |\n", d.ID, status, strings.Join(refs, "<br>"))
	}

	var out bytes.Buffer
	out.WriteString("# 正式 Suite 覆盖清单\n\n")
	out.WriteString("> 本清单由配置自动生成。更新用 `go run ./cmd/dingofs-test-runner-suite-doc`，校验用 `go run ./cmd/dingofs-test-runner-suite-doc --check`。\n\n")
	out.WriteString("按测试目标选择入口，见[套件选择指南](../suite-selection.md)。按用例 ID 查所属 Group，见[Case 覆盖索引](#case-覆盖索引)。\n\n")
	fmt.Fprintf(&out, "%d 份配置定义了 %d 个 Suite 和 %d 个 Group。按每个 Group 计一次，共 %d 个用例实例，选用了 %d 个不同 Case（共注册 %d 个）。\n\n", len(files), suites, groups, instances, len(selected), len(definitions))
	if unselected.Len() > 0 {
		fmt.Fprintf(&out, "**未被正式 Group 选用的 Case（%d）**\n\n", len(definitions)-len(selected))
		out.Write(unselected.Bytes())
	} else {
		out.WriteString("全部已注册 Case 均被正式 Group 选用。\n")
	}
	out.WriteString("\n## Suite 总览\n\n选择 Suite 名称可查看成员 Group。同一 Case 被两个 Group 选用，在该 Suite 中计为两个实例。\n\n")
	out.WriteString("| 配置文件 | Suite | Group 数 | 用例实例数 |\n| --- | --- | ---: | ---: |\n")
	out.Write(overview.Bytes())
	out.WriteString("\n## Group 明细\n\n客户端角色与 Profile 来自 Group 声明。用 `validate --environment` 校验配置，用 `plan` 检查现场资源和挂载条件。\n")
	out.Write(detail.Bytes())
	out.WriteString("\n## Case 覆盖索引\n\n| Case | 正式 Group 是否选用 | Group |\n| --- | --- | --- |\n")
	out.Write(index.Bytes())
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
