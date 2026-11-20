package cases

import (
	"os"
	"strings"
	"testing"
)

func TestParseDefinitionValid(t *testing.T) {
	b, err := os.ReadFile("testdata/definitions/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	d, err := ParseDefinition("valid.yaml", b)
	if err != nil {
		t.Fatal(err)
	}
	if d.ID != "data.example" {
		t.Fatalf("definition lost fields: %+v", d)
	}
	want := []string{"write-complete", "reader-content"}
	if got := d.RequiredChecks(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("checks=%v want=%v", got, want)
	}
}

func TestOperationsFieldIsRetired(t *testing.T) {
	b, err := os.ReadFile("testdata/definitions/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseDefinition("new.yaml", b); err != nil {
		t.Fatalf("definition without operations rejected: %v", err)
	}
	legacy := strings.Replace(string(b), "parameters:", "operations: [write, read]\nparameters:", 1)
	if _, err := ParseDefinition("old.yaml", []byte(legacy)); err == nil || !strings.Contains(err.Error(), `unknown field "operations"`) {
		t.Fatalf("legacy operations should be rejected: %v", err)
	}
}

func TestStepChecksFieldReplacesExpected(t *testing.T) {
	b, err := os.ReadFile("testdata/definitions/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	d, err := ParseDefinition("checks.yaml", b)
	if err != nil {
		t.Fatalf("checks field rejected: %v", err)
	}
	if got := strings.Join(d.RequiredChecks(), ","); got != "write-complete,reader-content" {
		t.Fatalf("required checks = %q", got)
	}
	legacy := strings.Replace(string(b), "checks:", "expected:", 1)
	_, err = ParseDefinition("legacy.yaml", []byte(legacy))
	if err == nil || !strings.Contains(err.Error(), `unknown field "expected"`) {
		t.Fatalf("legacy expected field should be rejected clearly: %v", err)
	}
	mixed := strings.Replace(string(b), "checks:", "expected: [old-check]\n    checks:", 1)
	_, err = ParseDefinition("mixed.yaml", []byte(mixed))
	if err == nil || !strings.Contains(err.Error(), `unknown field "expected"`) {
		t.Fatalf("mixed legacy and new fields should be rejected: %v", err)
	}
}

func TestDefinitionRejectsObservationBeforeBoundary(t *testing.T) {
	b, err := os.ReadFile("testdata/definitions/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	invalid := strings.Replace(string(b), "  - id: read", "  - id: read\n    after: cleanup", 1)
	if _, err := ParseDefinition("invalid-order.yaml", []byte(invalid)); err == nil {
		t.Fatal("future observation boundary accepted")
	}
}

func TestDefinitionAllowsMultiRoleStepsWithoutActor(t *testing.T) {
	b, err := os.ReadFile("testdata/definitions/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	original, err := ParseDefinition("original", b)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(b), "    actor: client1\n", "")
	text = strings.ReplaceAll(text, "    actor: client2\n", "")
	d, err := ParseDefinition("no-step-actor", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range d.Steps {
		if step.Actor != "" {
			t.Fatalf("actor not removed: %+v", step)
		}
	}
	if strings.Join(d.RequiredChecks(), ",") != strings.Join(original.RequiredChecks(), ",") {
		t.Fatal("removing step annotations changed execution requirements")
	}
}
func TestDefinitionAcceptsExplicitObservationBoundary(t *testing.T) {
	b, err := os.ReadFile("testdata/definitions/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	withBoundary := strings.Replace(string(b), "  - id: read", "  - id: read\n    after: write", 1)
	d, err := ParseDefinition("boundary.yaml", []byte(withBoundary))
	if err != nil || len(d.Steps) < 2 || d.Steps[1].After != "write" {
		t.Fatalf("explicit boundary rejected: %+v %v", d.Steps, err)
	}
}

func TestParseDefinitionRejectsInvalidInput(t *testing.T) {
	valid, err := os.ReadFile("testdata/definitions/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	replace := func(old, new string) []byte {
		return []byte(strings.Replace(string(valid), old, new, 1))
	}
	tests := map[string][]byte{
		"removed roles":      append(append([]byte(nil), valid...), []byte("\nroles: {}\n")...),
		"fractional version": replace("version: 1", "version: 1.5"),
		"numeric name":       replace("name: 示例场景", "name: 123"),
		"boolean parameter":  replace("filename: payload", "filename: true"),
		"unknown field":      replace("name: 示例场景", "name: 示例场景\nunknown: true"),
		"duplicate key":      replace("name: 示例场景", "name: 示例场景\nname: 重复"),
		"invalid version":    replace("version: 1", "version: 2"),
		"invalid id":         replace("id: data.example", "id: Data example"),
		"invalid category":   replace("category: data-consistency", "category: other"),
		"invalid run level":  replace("run_level: regression", "run_level: often"),
		"duplicate tags":     replace("tags: [multi-client, example]", "tags: [example, example]"),
		"duplicate step id":  replace("  - id: read", "  - id: write"),
		"empty checks":       replace("checks: [reader-content]", "checks: []"),
		"duplicate check":    replace("checks: [reader-content]", "checks: [write-complete]"),
		"empty limitations":  replace("limitations:\n  - 不覆盖故障恢复", "limitations: []"),
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseDefinition(name+".yaml", input); err == nil {
				t.Fatalf("invalid definition accepted:\n%s", input)
			}
		})
	}
}

func TestDefinitionRejectsAliasesAnchorsAndMergesForTheirOwnReason(t *testing.T) {
	valid, err := os.ReadFile("testdata/definitions/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ name, old, replacement, reason string }{
		{"anchor", "name: 示例场景", "name: &title 示例场景", "aliases and anchors"},
		{"alias", "name: 示例场景\ndescription: 验证严格场景定义解析。", "name: &title 示例场景\ndescription: *title", "aliases and anchors"},
		{"merge", "  filename: payload", "  <<: {filename: payload}", "merge keys"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if !strings.Contains(string(valid), test.old) {
				t.Fatalf("fixture no longer contains mutation target %q", test.old)
			}
			input := strings.Replace(string(valid), test.old, test.replacement, 1)
			_, err := ParseDefinition(test.name, []byte(input))
			if err == nil || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("expected %q rejection, got %v", test.reason, err)
			}
		})
	}
}

func TestDefinitionRejectsRetiredVerification(t *testing.T) {
	raw, err := os.ReadFile("testdata/definitions/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, legacy := range []string{"verification: {}", "verification:\n  min_verified_bytes: 0\n  pass_criteria: old"} {
		_, err := ParseDefinition("legacy.yaml", append(raw, []byte("\n"+legacy+"\n")...))
		if err == nil || !strings.Contains(err.Error(), `unknown field "verification"`) {
			t.Fatalf("old verification not rejected clearly: %v", err)
		}
	}
}

func TestDefinitionCacheLayersAreValidatedAndCloned(t *testing.T) {
	raw, err := os.ReadFile("testdata/definitions/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	withLayers := strings.Replace(string(raw), "tags:", "cache_layers: [data-page, inode-attr]\ntags:", 1)
	d, err := ParseDefinition("layers.yaml", []byte(withLayers))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(d.CacheLayers, ",") != "data-page,inode-attr" {
		t.Fatalf("cache layers = %v", d.CacheLayers)
	}
	cloned := cloneDefinition(d)
	cloned.CacheLayers[0] = "xattr"
	if d.CacheLayers[0] != "data-page" {
		t.Fatalf("clone aliases cache layers: original=%v clone=%v", d.CacheLayers, cloned.CacheLayers)
	}
	for name, layers := range map[string]string{
		"unknown":   "[page-cache]",
		"duplicate": "[data-page, data-page]",
	} {
		t.Run(name, func(t *testing.T) {
			input := strings.Replace(string(raw), "tags:", "cache_layers: "+layers+"\ntags:", 1)
			if _, err := ParseDefinition(name+".yaml", []byte(input)); err == nil {
				t.Fatalf("invalid cache layers accepted: %s", layers)
			}
		})
	}
}
