package cli

import (
	"bytes"
	"context"
	"dingofs-test/internal/cases"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func runCLI(args ...string) (int, string) {
	var output bytes.Buffer
	code := Main(context.Background(), args, &output, &output)
	return code, output.String()
}

func TestSmokeShowsExpandedExecutableSteps(t *testing.T) {
	code, out := runCLI("cases", "show", "fs.smoke")
	if code != 0 {
		t.Fatal(out)
	}
	for _, want := range []string{"write-v1", "read-v1", "写入文件", "读回校验", "删除并确认", "client1", "payload", "content/v1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in expanded plan:\n%s", want, out)
		}
	}
	if strings.Index(out, "read-v1") < strings.Index(out, "write-v1") {
		t.Fatalf("read is shown ahead of write:\n%s", out)
	}
}

func TestCaseExportsMatchSourceDefinitions(t *testing.T) {
	for _, id := range []string{"fs.smoke", "data.overwrite"} {
		t.Run(id, func(t *testing.T) {
			b, err := os.ReadFile("../cases/definitions/" + strings.Replace(id, ".", "/", 1) + ".yaml")
			if err != nil {
				t.Fatal(err)
			}
			source, err := cases.ParseDefinition(id+".yaml", b)
			if err != nil {
				t.Fatal(err)
			}
			code, exported := runCLI("cases", "show", id, "--format", "yaml")
			planned, err := cases.ParseDefinition(id+".yaml", []byte(exported))
			if code != 0 || err != nil || !reflect.DeepEqual(source, planned) {
				t.Fatalf("source definition differs from the runner's executable steps: %v\n%s", err, exported)
			}
		})
	}
}

func TestCasesListFiltersAndSorts(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	code, output := runCLI("cases", "list", "--tag", "multi-client", "--category", "data-consistency", "--run-level", "regression", "--format", "json")
	var got []cases.CaseDefinition
	if code != 0 || json.Unmarshal([]byte(output), &got) != nil || len(got) == 0 {
		t.Fatalf("code=%d output=%q", code, output)
	}
	for i, definition := range got {
		if definition.Category != "data-consistency" || definition.RunLevel != "regression" || !containsString(definition.Tags, "multi-client") || i > 0 && got[i-1].ID >= definition.ID {
			t.Fatalf("invalid filtered order: %+v", got)
		}
	}
	code, output = runCLI("cases", "list", "--tag", "does-not-exist")
	if code != 0 || strings.TrimSpace(output) != "ID  NAME  CATEGORY  RUN LEVEL  ROLES" {
		t.Fatalf("empty filter code=%d output=%q", code, output)
	}
}

func TestCasesShowHumanAndYAML(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	code, output := runCLI("cases", "show", "data.unlink_recreate_visibility")
	if !strings.Contains(output, "execution inputs; expected data are derived from parameters") {
		t.Fatalf("parameter semantics missing: %q", output)
	}
	for _, want := range []string{"删除后同路径重建可见性", "Roles:", "client1: required=true", "client2: required=true", "Requirements:", "same filesystem: true", "Parameters:", "Steps", "publish-v1", "通过条件", "实际写入字节数等于提交的全部数据长度", "write-complete/v1", "reader-converged/v1"} {
		if code != 0 || !strings.Contains(output, want) {
			t.Fatalf("code=%d missing %q in %q", code, want, output)
		}
	}
	code, output = runCLI("cases", "show", "data.unlink_recreate_visibility", "--format", "yaml")
	for _, field := range []string{"tags:", "limitations:", "cache_layers:"} {
		if strings.Contains("\n"+output, "\n"+field) {
			t.Fatalf("unexpected YAML field %s", field)
		}
	}
	var definition cases.CaseDefinition
	if code != 0 || yaml.Unmarshal([]byte(output), &definition) != nil || definition.ID != "data.unlink_recreate_visibility" || strings.Contains(output, "DefinitionDigest") || strings.Contains(output, "verification:") {
		t.Fatalf("yaml code=%d definition=%+v output=%q", code, definition, output)
	}
}

func TestCasesShowNoAdjustableParameters(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	code, output := runCLI("cases", "show", "cache_node.member_list")
	if code != 0 || !strings.Contains(output, "Parameters:\n无可调参数") {
		t.Fatalf("no-parameter case unclear: %s", output)
	}
	code, output = runCLI("cases", "show", "cache_node.member_list", "--format", "yaml")
	if code != 0 || strings.Contains(output, "parameters:") {
		t.Fatalf("empty parameters should be omitted from YAML: %s", output)
	}
	if _, err := cases.ParseDefinition("export.yaml", []byte(output)); err != nil {
		t.Fatalf("exported YAML rejected: %v", err)
	}
}

func TestIOPatternCasePresentationAndTagCompatibility(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	const id = "io.random_sequential_pattern_matrix"
	for _, format := range []string{"text", "yaml"} {
		code, output := runCLI("cases", "show", id, "--format", format)
		if code != 0 || strings.Contains(strings.ToLower(output), "tags:") || strings.Contains(strings.ToLower(output), "limitations:") {
			t.Errorf("%s show should omit unused metadata: %s", format, output)
		}
	}
	for _, tag := range []string{"multi-client", "io", "random", "integrity"} {
		code, output := runCLI("cases", "list", "--tag", tag, "--format", "json")
		var rows []cases.CaseDefinition
		if code != 0 || json.Unmarshal([]byte(output), &rows) != nil {
			t.Fatalf("query %s failed: %s", tag, output)
		}
		found := false
		for _, row := range rows {
			if row.ID == id && containsString(row.Tags, tag) {
				found = true
			}
		}
		if !found {
			t.Errorf("query %s no longer returns %s and its filter tag", tag, id)
		}
	}
}

func TestCasesShowCheckExpectationsAcrossFormats(t *testing.T) {
	const id = "io.random_sequential_pattern_matrix"
	const check = "client2/overlap"
	code, out := runCLI("cases", "show", id, "--format", "yaml")
	if code != 0 {
		t.Fatal(out)
	}
	def, err := cases.ParseDefinition("export.yaml", []byte(out))
	if err != nil {
		t.Fatalf("could not reload exported YAML: %v", err)
	}
	expect := def.Steps[0].Expectations[check]
	if strings.TrimSpace(expect) == "" {
		t.Fatalf("exported YAML lacks the expectation for %s", check)
	}

	code, out = runCLI("cases", "show", id)
	if code != 0 || !strings.Contains(out, strings.TrimSpace(expect)+" ["+check+"]") {
		t.Fatalf("human view should show the expected outcome next to its ID: %s", out)
	}

	code, out = runCLI("cases", "show", id, "--format", "json")
	var view struct {
		Steps []struct {
			Checks       []string
			Expectations map[string]string
		}
	}
	if code != 0 || json.Unmarshal([]byte(out), &view) != nil || len(view.Steps) == 0 {
		t.Fatalf("expected an ID list in the JSON view: %s", out)
	}
	if !containsString(view.Steps[0].Checks, check) || view.Steps[0].Expectations[check] != expect {
		t.Fatalf("JSON view lost the ID or expectation: %+v", view.Steps[0])
	}
}

func TestCasesUnknownAndInvalidOptions(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	code, output := runCLI("cases", "show", "data.unlink_recreate_visibilit")
	if code != 2 || !strings.Contains(output, "data.unlink_recreate_visibility") {
		t.Fatalf("unknown id code=%d output=%q", code, output)
	}
	for _, args := range [][]string{
		{"cases", "list", "--format", "bad"},
		{"cases", "list", "--format", "json", "--format", "yaml"},
		{"cases", "show"},
		{"cases", "unknown"},
	} {
		if code, output := runCLI(args...); code != 2 {
			t.Fatalf("args=%v code=%d output=%q", args, code, output)
		}
	}
}

func TestRenameStepsWithoutActorRemainReadable(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	code, output := runCLI("cases", "show", "meta.rename_visibility")
	if code != 0 || strings.Contains(output, "[]") || !strings.Contains(output, "2. rename 将 old") || !strings.Contains(output, "reader-old-absent") {
		t.Fatalf("invalid multi-role step display: %s", output)
	}
}

func TestCasesValidate(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	code, output := runCLI("cases", "validate")
	if code != 0 || !strings.Contains(output, fmt.Sprintf("%d case definitions valid", len(cases.Catalog()))) {
		t.Fatalf("code=%d output=%q", code, output)
	}
}

func containsString(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func TestRegisteredExecutionPresentationAndYAMLReload(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	code, out := runCLI("cases", "show", "data.multi_reader_visibility")
	if code != 0 || !strings.Contains(out, "minimum readers: 2") || !strings.Contains(out, "all configured readers") {
		t.Fatalf("code=%d output=%s", code, out)
	}
	code, out = runCLI("cases", "show", "fs.smoke", "--format", "yaml")
	if code != 0 {
		t.Fatal(out)
	}
	for _, key := range []string{"roles:", "requirements:", "same_filesystem:", "capabilities:", "consistency_contracts:", "cache_members:", "execution:"} {
		if strings.Contains(out, key) {
			t.Fatalf("derived field %s in YAML: %s", key, out)
		}
	}
	if _, err := cases.ParseDefinition("export.yaml", []byte(out)); err != nil {
		t.Fatal(err)
	}
	code, out = runCLI("cases", "show", "data.fsync_crash_recovery", "--format", "json")
	var view map[string]json.RawMessage
	if code != 0 || json.Unmarshal([]byte(out), &view) != nil || len(view["execution"]) == 0 {
		t.Fatalf("execution absent: %s", out)
	}
	code, out = runCLI("cases", "show", "cache_node.member_list")
	if code != 0 || !strings.Contains(out, "cache members: member1, member2, member3") || strings.Contains(out, "Operations (descriptive):") {
		t.Fatalf("cache requirements absent: %s", out)
	}
	code, out = runCLI("cases", "show", "data.close_to_open_overwrite_visibility")
	if code != 0 || !strings.Contains(out, "consistency contracts: final-consistency") || strings.Contains(out, "consistency contracts: close-to-open") {
		t.Fatalf("final contract presentation incorrect: %s", out)
	}
}
