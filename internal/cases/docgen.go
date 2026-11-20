package cases

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func RenderCatalogMarkdown(definitions []CaseDefinition) ([]byte, error) {
	definitions = append([]CaseDefinition(nil), definitions...)
	sort.Slice(definitions, func(i, j int) bool {
		if definitions[i].Category == definitions[j].Category {
			return definitions[i].ID < definitions[j].ID
		}
		return definitions[i].Category < definitions[j].Category
	})
	var out bytes.Buffer
	out.WriteString("# DingoFSTest 用例目录\n\n> 自动生成，请勿手工编辑。用例内容以链接的 YAML 为准；客户端与能力要求来自 Go 注册。\n")
	category := ""
	for _, definition := range definitions {
		if definition.SourcePath == "" {
			return nil, fmt.Errorf("case %s has no source path", definition.ID)
		}
		if definition.Category != category {
			category = definition.Category
			out.WriteString("\n## " + categoryTitle(category) + "\n\n")
			out.WriteString("| ID | 名称 | Run level | 客户端要求 | 能力要求 | Tags | 定义 |\n| --- | --- | --- | --- | --- | --- | --- |\n")
		}
		execution, _ := ExecutionFor(definition.ID)
		requiredRoles := execution.RequiredRoles()
		sort.Strings(requiredRoles)
		roles := strings.Join(requiredRoles, ", ")
		if execution.Clients.Mode == NoClients {
			roles = "无客户端"
		}
		if execution.Clients.Mode == WriterReaders {
			roles += fmt.Sprintf("（至少 %d 个 reader，使用全部已配置 reader）", execution.Clients.MinReaders)
		}
		if execution.Clients.IndependentMounts {
			roles += "；独立挂载"
		}
		if execution.Clients.SameFilesystem {
			roles += "；同一文件系统"
		}

		link := "../../internal/cases/" + filepath.ToSlash(definition.SourcePath)
		fmt.Fprintf(&out, "| `%s` | %s | %s | %s | %s | %s | [YAML](%s) |\n", definition.ID, definition.Name, definition.RunLevel, roles, strings.Join(execution.Capabilities, ", "), strings.Join(definition.Tags, ", "), link)
	}
	return out.Bytes(), nil
}

func UpdateCatalogMarkdown(path string, checkOnly bool) error {
	want, err := RenderCatalogMarkdown(Definitions())
	if err != nil {
		return err
	}
	got, readErr := os.ReadFile(path)
	if checkOnly {
		if readErr != nil {
			return fmt.Errorf("read generated catalog: %w", readErr)
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("generated catalog is stale: %s", path)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, want, 0644)
}

func categoryTitle(category string) string {
	words := strings.Split(category, "-")
	for i := range words {
		if i == 0 && len(words[i]) > 0 {
			words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
		}
	}
	return strings.Join(words, " ")
}
