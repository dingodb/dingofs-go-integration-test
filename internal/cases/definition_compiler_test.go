package cases

import (
	"context"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"go.yaml.in/yaml/v3"
)

const recipe = `version: 2
id: data.custom
name: 自定义
description: 写入并复查文件
category: data-consistency
run_level: regression
parameters: {filename: test.bin, version_size: 120B}
steps:
  - {id: v3, include: write-read, generation: 3}
  - {id: again, description: 再次读回, actor: client1, operation: 读回校验, generation: 3, checks: [length/v3/again, content/v3/again]}
  - {id: cleanup, description: 删除文件, actor: client1, operation: 删除并确认, checks: [deleted]}
`

const writeReadFragment = `steps:
  - id: write
    actor: client1
    operation: 写入文件
    description: 写入第 ${generation} 版
    checks:
      - {id: 'write-complete/v${generation}', expect: 完整写入}
  - id: read
    actor: client1
    operation: 读回校验
    description: 再次读回
    after: write
    checks: ['length/v${generation}', 'content/v${generation}']
`

func loadRecipe(raw, fragment string) ([]Case, error) {
	files := fstest.MapFS{
		"definitions/data/example.yaml": {Data: []byte(raw)},
		"fragments/write-read.yaml":     {Data: []byte(fragment)},
	}
	return LoadCatalog(files, nil)
}

func TestExecutableRecipeExpandsAndRunsWithoutHandler(t *testing.T) {
	cs, err := loadRecipe(recipe, writeReadFragment)
	if err != nil {
		t.Fatal(err)
	}
	c := cs[0]
	var ids []string
	for _, s := range c.Definition.Steps {
		ids = append(ids, s.ID)
	}
	if !slices.Equal(ids, []string{"write-v3", "read-v3", "again", "cleanup"}) ||
		c.Definition.Steps[1].After != "write-v3" || c.Definition.Steps[0].Description != "写入第 3 版" {
		t.Fatalf("expanded steps: %+v", c.Definition.Steps)
	}
	want := []string{"write-complete/v3", "length/v3", "content/v3", "length/v3/again", "content/v3/again", "deleted"}
	if !slices.Equal(c.Spec.Required, want) {
		t.Fatalf("required checks: %v", c.Spec.Required)
	}
	y, err := yaml.Marshal(c.Definition)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := ParseDefinition("expanded", y)
	if err != nil || !slices.Equal(restored.RequiredChecks(), want) {
		t.Fatalf("flat YAML failed: %s: %v", y, err)
	}
	ledger, err := check.New(c.Spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Run(context.Background(), &CaseContext{Client: localClient{t.TempDir()}, Checks: ledger, Seed: 5}); err != nil {
		t.Fatal(err)
	}
	result := ledger.Finish()
	if result.Status != report.Pass || result.VerifiedBytes != 240 {
		t.Fatalf("executed recipe: %+v", result)
	}
}

func TestExecutableContractHashesExpandedBehavior(t *testing.T) {
	load := func(raw, fragment string) Case {
		t.Helper()
		cs, err := loadRecipe(raw, fragment)
		if err != nil {
			t.Fatal(err)
		}
		return cs[0]
	}
	c := load(recipe, writeReadFragment)
	edited := load(recipe, strings.Replace(writeReadFragment, "完整写入", "提交长度与返回值一致", 1))
	if edited.ContractDigest == "" || edited.ContractDigest != c.ContractDigest {
		t.Fatal("fragment prose changed execution contract")
	}
	lines := strings.Split(strings.TrimSpace(recipe), "\n")
	lines[len(lines)-1], lines[len(lines)-2] = lines[len(lines)-2], lines[len(lines)-1]
	for _, raw := range []string{strings.Join(lines, "\n"), strings.Replace(recipe, "120B", "121B", 1), strings.ReplaceAll(recipe, "again", "second-read")} {
		if load(raw, writeReadFragment).ContractDigest == c.ContractDigest {
			t.Fatalf("changed behavior reused contract: %s", raw)
		}
	}
}

func TestExecutableRejectsInvalidPlan(t *testing.T) {
	for _, tc := range []struct{ name, raw, fragment string }{
		{"missing include", strings.Replace(recipe, "include: write-read", "include: unknown", 1), writeReadFragment},
		{"unsafe include", strings.Replace(recipe, "include: write-read", "include: ../other", 1), writeReadFragment},
		{"empty fragment", recipe, "steps: []"},
		{"recursive fragment", recipe, "steps: [{id: recurse, include: write-read}]"},
		{"unknown operation", recipe, strings.Replace(writeReadFragment, "写入文件", "写入目录", 1)},
		{"unknown actor", recipe, strings.Replace(writeReadFragment, "client1", "client7", 1)},
		{"wrong role", recipe, strings.Replace(writeReadFragment, "client1", "client2", 1)},
		{"duplicate expanded step", strings.Replace(recipe, "id: again", "id: read-v3", 1), writeReadFragment},
		{"duplicate check", strings.Replace(recipe, "length/v3/again", "length/v3", 1), writeReadFragment},
		{"reversed read checks", strings.Replace(recipe, "length/v3/again, content/v3/again", "content/v3/again, length/v3/again", 1), writeReadFragment},
		{"unknown check", strings.Replace(recipe, "content/v3/again", "ignored", 1), writeReadFragment},
		{"generation type", strings.Replace(recipe, "generation: 3", "generation: '3'", 1), writeReadFragment},
		{"negative generation", strings.Replace(recipe, "generation: 3", "generation: -3", 1), writeReadFragment},
		{"unsupported generation", strings.Replace(recipe, "operation: 删除并确认", "operation: 删除并确认, generation: 3", 1), writeReadFragment},
		{"unsafe filename", strings.Replace(recipe, "test.bin", "../test.bin", 1), writeReadFragment},
		{"file too large", strings.Replace(recipe, "120B", "17MiB", 1), writeReadFragment},
		{"unused parameter", strings.Replace(recipe, "filename:", "wrong: value, filename:", 1), writeReadFragment},
		{"unknown fragment field", recipe, writeReadFragment + "unknown: x\n"},
		{"include with action", strings.Replace(recipe, "include: write-read", "include: write-read, operation: 写入文件", 1), writeReadFragment},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := loadRecipe(tc.raw, tc.fragment); err == nil {
				t.Fatal("invalid recipe accepted")
			}
		})
	}
}

func TestPositionedReadRequiresEarlierPublishedWrites(t *testing.T) {
	write := "  - {id: write, description: 并发写, operation: 并发定位写, checks: [write-count]}\n"
	prepare := "  - {id: prepare, description: 准备文件, operation: 准备定位写文件, actor: client1, checks: [initial-size]}\n"
	verify := "  - {id: verify, description: 校验文件, operation: 校验定位写结果, actor: client2, checks: [final-digest, reader-converged, block-content]}\n"
	header, _, _ := strings.Cut(recipe, "steps:\n")
	header = strings.Replace(header, ", version_size: 120B", "", 1) + "steps:\n"
	for _, tc := range []struct {
		steps string
		valid bool
	}{
		{verify, false}, {write + prepare + verify, false}, {prepare + write + verify, true},
	} {
		_, err := loadRecipe(header+tc.steps, writeReadFragment)
		if (err == nil) != tc.valid {
			t.Errorf("steps %s: valid=%v, got %v", tc.steps, tc.valid, err)
		}
	}
}

func TestExecutableTraceNumbersCompletedAndUnscheduledSteps(t *testing.T) {
	cs, err := loadRecipe(recipe, writeReadFragment)
	if err != nil {
		t.Fatal(err)
	}
	c := cs[0]
	ledger, err := check.New(c.Spec)
	if err != nil {
		t.Fatal(err)
	}
	r := &steptrace.Recorder{Checks: ledger.StepChecks}
	client := &parameterRecordingClient{localClient: localClient{t.TempDir()}, corrupt: true}
	err = c.Run(steptrace.WithRecorder(context.Background(), r), &CaseContext{Client: client, Checks: ledger, Seed: 5})
	if err == nil {
		t.Fatal("corrupt read passed")
	}
	steps := r.Snapshot()
	if len(steps) != 4 {
		t.Fatalf("records: %+v", steps)
	}
	for i, want := range []string{"PASS", "FAIL", "NOT_RUN", "NOT_RUN"} {
		if steps[i].Status != want || steps[i].Index != i+1 || steps[i].Total != 4 || steps[i].ID != c.Definition.Steps[i].ID {
			t.Fatalf("step %d: %+v", i+1, steps[i])
		}
	}
}
