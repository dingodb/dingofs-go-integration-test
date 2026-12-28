package config

import (
	"bytes"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/drivers/posix"
	"fmt"
	"go.yaml.in/yaml/v3"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// FormalSuiteEnvironment returns the checked-in environment used to resolve the
// repository coverage inventory and export an acceptance batch.
func FormalSuiteEnvironment(source string) string {
	name := "40-dingofs.yaml"
	// Historical exports can refer to a path relative to a different checkout.
	if filepath.Base(source) == "16-tikv.yaml" || filepath.Base(source) == "16-TiKV.yaml" {
		name = "16-tikv.yaml"
	}
	if b, err := os.ReadFile(source); err == nil {
		var header struct {
			Reference string `yaml:"reference_environment"`
		}
		if yaml.Unmarshal(b, &header) == nil && validReferenceEnvironment(header.Reference) {
			name = InventoryID(strings.TrimSuffix(header.Reference, ".yaml")) + ".yaml"
		}
	}
	return filepath.ToSlash(filepath.Join("configs", "environments", name))
}

// FormalSuiteFiles accepts mode/file.yaml (including historical snapshots)
// and mode/domain/file.yaml. Never descend into archives or deeper trees.
func FormalSuiteFiles(root string) ([]string, error) {
	dir := filepath.Join(root, "configs", "suites", "[^.]*")
	files, err := filepath.Glob(filepath.Join(dir, "[^.]*.yaml"))
	if err != nil {
		return nil, err
	}
	nested, err := filepath.Glob(filepath.Join(dir, "[^.]*", "[^.]*.yaml"))
	if err != nil {
		return nil, err
	}
	files = append(files, nested...)
	// Keep the original v4 input at its original path for replay, without
	// counting the frozen pilot twice. Older checkouts may only have the pilot.
	client := filepath.Join(root, "configs", "suites", "managed", "client")
	if slices.Contains(files, filepath.Join(client, "cross-client-visibility.yaml")) {
		if i := slices.Index(files, filepath.Join(client, "core-matrix.yaml")); i >= 0 {
			files = slices.Delete(files, i, i+1)
		}
	}
	// A checkout predating the split still uses the three suites in cache.yaml.
	// A partial migration must never silently drop a suite or double count it.
	if i := slices.Index(files, filepath.Join(client, "cache.yaml")); i >= 0 {
		replacements := []string{"cache-read-path.yaml", "cache-refresh.yaml", "cache-layered-read.yaml"}
		found := 0
		for _, name := range replacements {
			if slices.Contains(files, filepath.Join(client, name)) {
				found++
			}
		}
		if found == len(replacements) {
			files = slices.Delete(files, i, i+1)
		} else if found != 0 {
			return nil, fmt.Errorf("incomplete client/cache.yaml migration: expected %s", strings.Join(replacements, ", "))
		}
	}
	sort.Strings(files)
	return files, nil
}

// RenderSuiteCoverageMarkdown lists v4 tasks after matching the reference environment.
func RenderSuiteCoverageMarkdown(root string) ([]byte, error) {
	files, err := FormalSuiteFiles(root)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no formal suites under %s", root)
	}
	matrix, err := newProfileCoverage(root)
	if err != nil {
		return nil, err
	}
	var overview, detail bytes.Buffer
	var section string
	selected := map[string][]string{}
	groups, instances, suites := 0, 0, 0
	for _, file := range files {
		f, err := os.Open(file)
		if err != nil {
			return nil, err
		}
		var doc document
		_, err = decodeDocumentAt(f, &doc, file)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if doc.Version != 3 || len(doc.Groups) == 0 {
			return nil, fmt.Errorf("%s: version 3 and at least one group required", file)
		}
		if doc.setupNames != nil {
			resolved, err := ValidateFile(file, filepath.Join(root, FormalSuiteEnvironment(file)))
			if err != nil {
				return nil, err
			}
			for name, ids := range resolved.Required {
				g := doc.Groups[name]
				g.Cases = ids
				doc.Groups[name] = g
			}
		}
		if err := doc.validateSelectionReferences(); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		rel, err := filepath.Rel(filepath.Join(root, "configs", "suites"), file)
		if err != nil {
			return nil, err
		}
		label := filepath.ToSlash(rel)
		if dir := filepath.ToSlash(filepath.Dir(rel)); dir != section {
			section = dir
			fmt.Fprintf(&overview, "\n### %s\n\n| 配置文件 | Suite | Group 数 | 用例实例数 |\n| --- | --- | ---: | ---: |\n", section)
		}
		fmt.Fprintf(&detail, "\n### %s\n\n[套件 YAML](../../configs/suites/%s)\n\n", label, label)
		groupCases := make(map[string][]string, len(doc.Groups))
		groupAnchors := make(map[string]string, len(doc.Groups))
		groupNames := coverageKeys(doc.Groups)
		for _, name := range groupNames {
			if !posix.SafeName(name) {
				return nil, fmt.Errorf("%s: invalid group name %q", file, name)
			}
			if doc.setupNames != nil && len(doc.Groups[name].Cases) == 0 {
				groups++
				groupAnchors[name] = fmt.Sprintf("group-%d", groups)
				continue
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
				if err := matrix.record(doc.Groups[group], groupCases[group], label, name, anchor); err != nil {
					return nil, err
				}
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
			if err := g.validateLegacyConsistency(); err != nil {
				return nil, fmt.Errorf("%s group %s: %w", file, name, err)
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
			detail.WriteString("| Case（展开顺序） | 判定契约 |\n| --- | --- |\n")
			for _, id := range ids {
				rule := "—"
				if len(g.Clients) > 1 {
					rule = cases.CaseContract(id)
				}
				fmt.Fprintf(&detail, "| `%s` | %s |\n", id, rule)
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
	out.WriteString("> 本清单由配置自动生成。v4 矩阵按正式参考环境筛选缓存路径。更新用 `go run ./cmd/dingofs-test-runner-suite-doc`，校验用 `go run ./cmd/dingofs-test-runner-suite-doc --check`。\n\n")
	out.WriteString("查 Run 范围、资源和权限，见[入口索引](suite-index.md)。按预设查适用用例，见[客户端预设与 Case 覆盖矩阵](#客户端预设与-case-覆盖矩阵)。按测试目标选择入口，见[套件选择指南](../suite-selection.md)。按用例 ID 查所属 Group，见[Case 覆盖索引](#case-覆盖索引)。\n\n")
	fmt.Fprintf(&out, "%d 份配置定义了 %d 个 Suite 和 %d 个 Group。按每个 Group 计一次，共 %d 个用例实例，选用了 %d 个不同 Case（共注册 %d 个）。\n\n", len(files), suites, groups, instances, len(selected), len(definitions))
	if unselected.Len() > 0 {
		fmt.Fprintf(&out, "**未被正式 Group 选用的 Case（%d）**\n\n", len(definitions)-len(selected))
		out.Write(unselected.Bytes())
	} else {
		out.WriteString("全部已注册 Case 均被正式 Group 选用。\n")
	}
	out.WriteString("\n## Suite 总览\n\n选择 Suite 名称可查看成员 Group。同一 Case 被两个 Group 选用，在该 Suite 中计为两个实例。\n\n")
	out.Write(overview.Bytes())
	matrix.render(&out)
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

func validReferenceEnvironment(name string) bool {
	return profileNamePattern.MatchString(name) && strings.HasSuffix(name, ".yaml")
}
