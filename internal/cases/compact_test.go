package cases

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"go.yaml.in/yaml/v3"
)

func TestCompactDraftRunsWithoutRegistration(t *testing.T) {
	const file = "../../docs/case-authoring/repeated_read.yaml"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	draft, err := CompileDefinition(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := LoadCatalog(fstest.MapFS{"definitions/data/repeated_read.yaml": {Data: raw}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tc := catalog[0]
	if !tc.Reusable() || tc.Definition.Version != 2 || tc.Definition.Description != tc.Definition.Name ||
		tc.Definition.Category != "data-consistency" || tc.Definition.RunLevel != "regression" ||
		tc.ContractDigest == "" || tc.ContractDigest != draft.ContractDigest || len(tc.Spec.Required) != 6 {
		t.Fatalf("unexpected draft compilation: %+v", tc)
	}
	ledger, err := check.New(tc.Spec)
	if err != nil {
		t.Fatal(err)
	}
	rec := &steptrace.Recorder{Checks: ledger.StepChecks}
	dir := t.TempDir()
	ctx := steptrace.WithRecorder(t.Context(), rec)
	if err := tc.Run(ctx, &CaseContext{Client: localClient{dir}, Seed: 41, Checks: ledger}); err != nil {
		t.Fatal(err)
	}
	if r := ledger.Finish(); r.Status != report.Pass || r.VerifiedBytes != 2*32768 {
		t.Fatalf("unexpected readback: %+v", r)
	}
	want := []string{"write-v1", "read-v1", "read-v1-2", "cleanup"}
	steps := rec.Snapshot()
	if len(steps) != len(want) {
		t.Fatalf("steps: %+v", steps)
	}
	for i, s := range steps {
		if s.ID != want[i] || s.Status != "PASS" || s.StartedAt.IsZero() || s.At.Before(s.StartedAt) ||
			s.Duration <= 0 || s.Path != "read-twice.bin" || len(s.Results) == 0 || len(s.Results) != len(s.Checks) {
			t.Errorf("step %d: %+v", i+1, s)
		}
	}
	if steps[1].Results[1].Key == steps[2].Results[1].Key {
		t.Error("reads share check evidence")
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		t.Fatalf("file left after cleanup: %v (%v)", entries, err)
	}
}

func TestCompactActionsAvailableToNewIDs(t *testing.T) {
	// These are actual catalog contracts, not ID-specific handlers. A copy
	// under a fresh ID must select the same roles and ordered check keys.
	for id, n := range map[string]int{
		"fs.smoke": 3, "data.overwrite": 5, "data.overwrite_visibility": 6, "data.disjoint_pwrite": 3,
		"data.append_visibility": 3, "data.truncate_visibility": 3,
		"xattr.rename_preservation": 3, "xattr.cross_directory_move_preservation": 3, "xattr.truncate_preservation": 3,
		"data.close_to_open_extend_visibility": 3, "data.close_to_open_append_visibility": 3,
		"data.close_to_open_chunk_visibility": 3, "data.close_to_open_shrink_visibility": 3,
	} {
		t.Run(id, func(t *testing.T) {
			orig, ok := Lookup(id)
			if !ok || !orig.Reusable() || len(orig.Definition.Steps) != n {
				t.Fatal("missing reusable plan")
			}
			raw, err := definitionFiles.ReadFile(orig.Definition.SourcePath)
			if err != nil {
				t.Fatal(err)
			}
			raw = []byte(strings.Replace(string(raw), "id: "+id, "id: data.copy", 1))
			c, err := CompileDefinition("copy.yaml", raw)
			if err != nil {
				t.Fatal(err)
			}
			if c.ID != "data.copy" || !c.Reusable() || c.Execution.Clients.Mode != orig.Execution.Clients.Mode ||
				!slices.Equal(c.Execution.ConsistencyContracts, orig.Execution.ConsistencyContracts) ||
				!slices.Equal(c.Spec.Required, orig.Spec.Required) {
				t.Fatalf("different plan: %+v", c)
			}
			for _, s := range c.Definition.Steps {
				for _, key := range s.Checks {
					if s.Expectations[key] == "" {
						t.Errorf("missing outcome for %s", key)
					}
				}
			}
			expanded, err := yaml.Marshal(c.Definition)
			if err != nil {
				t.Fatal(err)
			}
			again, err := CompileDefinition("expanded.yaml", expanded)
			if err != nil || c.ContractDigest != again.ContractDigest {
				t.Fatalf("expanded plan changed: %v", err)
			}
		})
	}
}

func TestCompactRejectsInvalidStepsBeforeExecution(t *testing.T) {
	const header = "id: data.draft\nname: 文件读取\nparameters: {filename: sample, version_size: 4KiB}\nsteps:\n"
	const write = "  - {actor: client1, operation: 写入文件, generation: 1, checks: [写入成功, 写入长度正确]}\n"
	const read = "  - {actor: client1, operation: 读回校验, generation: 1, checks: [读取长度正确, 完整内容一致]}\n"
	const cleanup = "  - {actor: client1, operation: 删除并确认, checks: [删除成功, 原路径不存在]}\n"
	for name, raw := range map[string]string{
		"version":               "version: 0\n" + header + write,
		"legacy":                "version: 1\n" + header + write,
		"unknown":               header + strings.Replace(write, "写入文件", "描述成功", 1),
		"empty actor":           header + strings.Replace(write, "client1", "''", 1),
		"role":                  header + strings.Replace(write, "client1", "client2", 1),
		"unwritten":             header + read,
		"stale":                 header + write + strings.Replace(write, "generation: 1", "generation: 2", 1) + read,
		"deleted":               header + write + cleanup + read,
		"mixed format":          header + write + strings.Replace(read, "actor:", "id: inspect, actor:", 1),
		"missing checks":        header + strings.Replace(write, ", checks: [写入成功, 写入长度正确]", "", 1),
		"empty checks":          header + strings.Replace(write, "[写入成功, 写入长度正确]", "[]", 1),
		"duplicate check":       header + strings.Replace(write, "写入长度正确", "写入成功", 1),
		"ledger key":            header + strings.Replace(write, "写入长度正确", "write-complete/v1", 1),
		"unbound condition":     header + strings.Replace(write, "写入长度正确", "写入长度正确, 已持久化", 1),
		"override condition":    header + strings.Replace(write, "写入成功", "{id: 写入成功, expect: 允许任意结果}", 1),
		"missing content":       header + write + strings.Replace(read, ", 完整内容一致", "", 1),
		"wrong repeated read":   header + write + read + strings.Replace(read, "完整内容一致", "文件大小正确", 1),
		"conditional":           header + strings.Replace(write, "actor:", "if: true, actor:", 1),
		"changed file":          header + write + "  - {operation: 准备定位写文件, actor: client1, checks: [写入成功, 初始写入长度为32KiB]}\n" + read,
		"changed model":         strings.Replace(header, "4KiB", "4KiB, initial_size: 4KiB, append_size: 4KiB", 1) + write + "  - {operation: 写入并观察基线, checks: [写入成功, 写入长度正确, 10秒内可见, 文件大小正确, 读取长度正确, 完整内容一致]}\n  - {operation: 追加并观察结果, checks: [追加成功, 追加长度正确, 追加完成满10秒后检查, 文件大小等于追加前后两段长度之和, 读取长度正确, 原有内容不变, 追加内容正确, 完整内容一致]}\n" + read,
		"unsafe path":           strings.Replace(header, "sample", "../escape", 1) + write,
		"unsupported parameter": strings.Replace(header, "version_size", "initial_size", 1) + write,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := CompileDefinition("invalid.yaml", []byte(raw)); err == nil || !strings.Contains(err.Error(), "invalid.yaml") {
				t.Fatalf("accepted invalid draft or missing filename: %v", err)
			}
		})
	}
}

func TestFixedCheckKeysCannotBeRenamed(t *testing.T) {
	for _, id := range []string{"data.append_visibility", "data.truncate_visibility"} {
		c, _ := Lookup(id)
		s := &c.Definition.Steps[1]
		s.Checks[0] += "/" + s.ID
		if err := ValidateDefinition(c.Definition); err == nil {
			t.Fatalf("%s accepted a check that the action cannot emit", id)
		}
	}
}

// Removing any one public condition must invalidate the draft, including
// conditions enforced by a successful syscall rather than a ledger key.
func TestCompactEveryDeclaredCheckIsRequired(t *testing.T) {
	for _, tc := range Catalog() {
		if !tc.Reusable() {
			continue
		}
		raw, err := definitionFiles.ReadFile(tc.Definition.SourcePath)
		if err != nil {
			t.Fatal(err)
		}
		var source struct {
			Fields map[string]any `yaml:",inline"`
			Steps  []struct {
				Fields map[string]any `yaml:",inline"`
				Checks []string       `yaml:"checks"`
			} `yaml:"steps"`
		}
		var d CaseDefinition
		if err := yaml.Unmarshal(raw, &d); err != nil {
			t.Fatal(err)
		}
		if d.Steps[0].ID != "" {
			continue
		}
		if err := yaml.Unmarshal(raw, &source); err != nil {
			t.Fatal(err)
		}
		for i, s := range source.Steps {
			action := tc.Definition.Steps[i]
			count := len(action.Checks)
			if action.OperationCheck() != "" {
				count++
			}
			if len(s.Checks) != count || count == 0 {
				t.Fatalf("%s %s: %d source checks for %d conditions", tc.ID, action.ID, len(s.Checks), count)
			}
			for n, label := range s.Checks {
				source.Steps[i].Checks = slices.Delete(slices.Clone(s.Checks), n, n+1)
				data, err := yaml.Marshal(source)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = CompileDefinition(tc.ID, data); err == nil || !strings.Contains(err.Error(), "checks") || !strings.Contains(err.Error(), action.ID) || !strings.Contains(err.Error(), label) {
					t.Fatalf("%s %s: removing %q must identify the missing condition: %v", tc.ID, action.ID, label, err)
				}
			}
			source.Steps[i].Checks = s.Checks
		}
	}
}

func TestRepeatedDraftCheckErrorUsesFinalID(t *testing.T) {
	raw, err := os.ReadFile("../../docs/case-authoring/repeated_read.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	i := strings.LastIndex(s, ", 完整内容一致")
	if i < 0 {
		t.Fatal("missing example check")
	}
	_, err = CompileDefinition("invalid.yaml", []byte(s[:i]+strings.TrimPrefix(s[i:], ", 完整内容一致")))
	if err == nil || !strings.Contains(err.Error(), "step 3 (read-v1-2)") {
		t.Fatal(err)
	}
}

func TestFsyncRegistrationRequiresSameNamespaceRoot(t *testing.T) {
	c, ok := Lookup("data.fsync_visibility")
	if !ok || !c.Execution.Clients.SameNamespaceRoot {
		t.Fatal("fsync registration lost its namespace requirement")
	}
	if pairRegistration(FsyncVisibility).Execution.Clients.SameNamespaceRoot {
		t.Fatal("generic pair inherited a special requirement")
	}
}
