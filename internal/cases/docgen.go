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
		fmt.Fprintf(&out, "| `%s` | %s | %s | %s | %s | %s | [YAML](%s) |\n", definition.ID, definition.Name, definition.RunLevel, roles, strings.Join(execution.Capabilities, ", "), strings.Join(QueryTags(definition), ", "), link)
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

// QueryTags preserves catalog searches independently of author-facing YAML.
var migratedMemberTags = map[string][]string{
	"cache_node.capacity_ratio_configuration":        {"cache-node", "cache-disk", "capacity-ratio"},
	"cache_node.free_space_threshold_10pct":          {"cache-node", "cache-disk", "threshold", "privileged"},
	"cache_node.free_space_threshold_5pct":           {"cache-node", "cache-disk", "threshold", "privileged"},
	"cache_node.member_delete":                       {"cache-node", "isolated", "lifecycle"},
	"cache_node.member_leave":                        {"cache-node", "isolated", "lifecycle"},
	"cache_node.member_list":                         {"cache-node", "isolated", "lifecycle"},
	"cache_node.member_unlock":                       {"cache-node", "isolated", "lifecycle"},
	"cache_node.member_weight":                       {"cache-node", "isolated", "lifecycle"},
	"cache_node.multi_cache_dirs_initialization":     {"cache-node", "cache-disk", "topology"},
	"cache_node.multi_dir_independent_status":        {"cache-node", "cache-disk", "observation"},
	"cache_node.multi_dir_size_ratio_initialization": {"cache-node", "cache-disk", "capacity"},
	"cache_node.sigkill_restart":                     {"cache-node", "isolated", "lifecycle"},
	"cache_node.sigterm_restart":                     {"cache-node", "isolated", "lifecycle"},
	"cache_node.start_args":                          {"cache-node", "isolated", "lifecycle"},
	"cache_node.start_conf":                          {"cache-node", "isolated", "lifecycle"},
	"cache_node.start_mixed":                         {"cache-node", "isolated", "lifecycle"},
}

func QueryTags(d CaseDefinition) []string {
	if w, ok := workflows[d.ID]; ok {
		return append([]string(nil), w.tags...)
	}
	if tags, ok := migratedMemberTags[d.ID]; ok {
		return append([]string(nil), tags...)
	}
	switch d.ID {
	case "data.overwrite_visibility":
		return []string{"multi-client", "overwrite", "visibility"}
	case "data.close_to_open_shrink_visibility":
		return []string{"multi-client", "final-consistency", "shrink", "fsync", "metadata"}
	case "data.close_to_open_extend_visibility":
		return []string{"multi-client", "final-consistency", "extend", "fsync", "metadata"}
	case "data.close_to_open_append_visibility":
		return []string{"multi-client", "final-consistency", "append", "fsync", "metadata"}
	case "data.close_to_open_chunk_visibility":
		return []string{"multi-client", "final-consistency", "chunk", "fsync", "metadata"}
	case "xattr.rename_preservation":
		return []string{"multi-client", "xattr", "rename"}
	case "xattr.cross_directory_move_preservation":
		return []string{"multi-client", "xattr", "rename"}
	case "xattr.truncate_preservation":
		return []string{"multi-client", "xattr", "truncate"}
	case "fs.smoke":
		return []string{"single-client", "read-write", "delete"}
	case "data.overwrite":
		return []string{"single-client", "overwrite", "data-integrity"}
	case "data.disjoint_pwrite":
		return []string{"multi-client", "pwrite", "concurrency"}
	case "data.truncate_visibility":
		return []string{"multi-client", "truncate", "eof"}
	case "data.append_visibility":
		return []string{"multi-client", "append", "content", "metadata"}
	case "io.random_sequential_pattern_matrix":
		return []string{"multi-client", "io", "random", "integrity"}
	}
	return d.Tags
}
