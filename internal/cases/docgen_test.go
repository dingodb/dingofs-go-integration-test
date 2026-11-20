package cases

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderCatalogMarkdownIsDeterministicAndLinked(t *testing.T) {
	first, err := RenderCatalogMarkdown(Definitions())
	if err != nil {
		t.Fatal(err)
	}
	second, err := RenderCatalogMarkdown(Definitions())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("catalog generation is not deterministic")
	}
	text := string(first)
	for _, want := range []string{
		"自动生成，请勿手工编辑",
		"## Cache",
		"能力要求",
		"client.crash",
		"至少 2 个 reader，使用全部已配置 reader",
		"## Data consistency",
		"../../internal/cases/definitions/data/unlink_recreate_visibility.yaml",
		"| `data.unlink_recreate_visibility` | 删除后同路径重建可见性 | regression | client1, client2；独立挂载；同一文件系统 |",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in generated catalog:\n%s", want, text)
		}
	}
	if strings.Contains(text, "publish-v1") {
		t.Fatal("generated overview duplicated full case steps")
	}
}

func TestUpdateCatalogMarkdownDetectsStaleFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catalog.md")
	if err := os.WriteFile(path, []byte("stale"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := UpdateCatalogMarkdown(path, true); err == nil {
		t.Fatal("stale catalog accepted")
	}
	if err := UpdateCatalogMarkdown(path, false); err != nil {
		t.Fatal(err)
	}
	if err := UpdateCatalogMarkdown(path, true); err != nil {
		t.Fatalf("fresh catalog rejected: %v", err)
	}
}
