package report

import (
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/executor"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownUsesSnapshotAndPreservesMissingChecks(t *testing.T) {
	r := Report{RunID: "sample", Cases: []CaseResult{{ID: "meta.rename_visibility", Status: Fail, DefinitionSnapshot: &DefinitionSnapshot{Steps: []StepSnapshot{{ID: "rename", Description: "原始改名阶段", Checks: []string{"old-absent", "new-content"}}, {ID: "cleanup", Checks: []string{"deleted"}}}}, Checks: []CheckResult{{Key: "old-absent", Passed: false, Detail: "expected=false actual=true"}, {Key: "new-content", Passed: true, Detail: "content expected=65536 actual=65536"}}, Errors: []string{"deadline"}}}}
	b, _ := json.Marshal(r)
	var restored Report
	if err := json.Unmarshal(b, &restored); err != nil {
		t.Fatal(err)
	}
	out := RenderMarkdown(restored)
	for _, want := range []string{"原始改名阶段", "old-absent", "FAIL", "expected=false actual=true", "new-content", "PASS", "deleted", "未记录", "deadline"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q: %s", want, out)
		}
	}
	if restored.Cases[0].Status != Fail || len(restored.Cases[0].Checks) != 2 {
		t.Fatal("render changed result")
	}
}

func TestMarkdownLegacyReportDoesNotInventSteps(t *testing.T) {
	out := RenderMarkdown(Report{Cases: []CaseResult{{ID: "old", Status: Pass, Checks: []CheckResult{{Key: "legacy", Passed: true, Detail: "a|b\n<c>"}}}}})
	if !strings.Contains(out, "无定义快照") || !strings.Contains(out, "legacy") || strings.Contains(out, "a|b") || strings.Contains(out, "<c>") {
		t.Fatal(out)
	}
}

func TestMarkdownRestoresExpectedConditionsAlongsideEvidence(t *testing.T) {
	const saved = `{"Cases":[{"ID":"io.example","definition_snapshot":{"steps":[
		{"id":"read","checks":["overlap","repeat","legacy"],"expectations":{
			"overlap":"摘要应匹配 | 保留 <原文>","repeat":"两次摘要应相同"
		}}
	]},"Checks":[{"Key":"overlap","Passed":false,"Detail":"size=4194304 sha256=bad"},{"Key":"legacy","Passed":true,"Detail":"matched"}]}]}`
	var restored Report
	if err := json.Unmarshal([]byte(saved), &restored); err != nil {
		t.Fatal(err)
	}
	view := RenderMarkdown(restored)
	for _, row := range []string{
		`| 摘要应匹配 \| 保留 &lt;原文&gt; | overlap | FAIL | size=4194304 sha256=bad |`,
		"| 两次摘要应相同 | repeat | 未记录 |",
		"|  | legacy | PASS | matched |",
	} {
		if !strings.Contains(view, row) {
			t.Fatalf("missing snapshot row %q in report:\n%s", row, view)
		}
	}
}

func TestMarkdownShowsRegisteredRequirementsAndHistoricalOperations(t *testing.T) {
	r := Report{Cases: []CaseResult{{ID: "cache_node.member_list", Status: Pass, DefinitionSnapshot: &DefinitionSnapshot{Operations: []string{"cache-member-query"}, Execution: &ExecutionSnapshot{Clients: ClientRequirementsSnapshot{Mode: "none"}, CacheMembers: []string{"member1", "member2"}}}}}}
	out := RenderMarkdown(r)
	for _, want := range []string{"历史操作索引（说明）：cache-member-query", "所需缓存成员：member1, member2"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q: %s", want, out)
		}
	}
}

func TestMarkdownShowsCacheLayerClassification(t *testing.T) {
	r := Report{Cases: []CaseResult{{ID: "data.visibility", Status: Pass, DefinitionSnapshot: &DefinitionSnapshot{CacheLayers: []string{"data-page", "inode-attr"}}}}}
	out := RenderMarkdown(r)
	if !strings.Contains(out, "缓存层：data-page, inode-attr") {
		t.Fatalf("cache layers missing: %s", out)
	}
}

func TestWriteArtifactsStoresSnapshotAndView(t *testing.T) {
	dir := t.TempDir()
	r := Report{Cases: []CaseResult{{ID: "case", Status: Inconclusive, DefinitionSnapshot: &DefinitionSnapshot{Steps: []StepSnapshot{{ID: "pending", Description: "尚无结果", Checks: []string{"required"}}}}}}}
	if err := WriteArtifacts(dir, r); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved Report
	if err = json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	view, err := os.ReadFile(filepath.Join(dir, "report.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(view) != RenderMarkdown(saved) || !strings.Contains(string(view), "required") || !strings.Contains(string(view), "未记录") {
		t.Fatal("artifacts disagree")
	}
}

func TestNewReportOmitsRetiredVerificationFields(t *testing.T) {
	r := Report{Cases: []CaseResult{{ID: "sample", Status: Pass, VerifiedBytes: 4, DefinitionSnapshot: &DefinitionSnapshot{Description: "Acceptance in description"}}}}
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, retired := range []string{"min_verified_bytes", "acceptance_summary"} {
		if strings.Contains(string(raw), retired) {
			t.Fatalf("new report contains retired field %s: %s", retired, raw)
		}
	}
	view := RenderMarkdown(r)
	if strings.Contains(view, "最低验证字节") || strings.Contains(view, "验收摘要") || !strings.Contains(view, "已验证字节：4") {
		t.Fatal(view)
	}
}

func TestLegacyVerificationSnapshotStillReadable(t *testing.T) {
	raw := []byte(`{"Cases":[{"ID":"legacy","Status":"PASS","VerifiedBytes":1,"definition_snapshot":{"description":"historical description","acceptance_summary":"historical acceptance","min_verified_bytes":4096,"steps":[]}}]}`)
	var restored Report
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	if len(restored.Cases) != 1 || restored.Cases[0].Status != Pass {
		t.Fatal("legacy status changed")
	}
	view := RenderMarkdown(restored)
	if !strings.Contains(view, "historical acceptance") || !strings.Contains(view, "4096") {
		t.Fatal(view)
	}
}

func TestMarkdownShowsObservedAttachedTarget(t *testing.T) {
	r := Report{
		AttachedMounts: []AttachedMount{{GroupID: "g", Role: "client1", Mount: "/mnt/test", Filesystem: "actual|fs", ProcessIdentity: &executor.ProcessIdentity{User: "tester", UID: 1003, GID: 1004, Groups: []int{1004, 2000}}}},
		ClientConfigs: []ClientConfigEvidence{
			{GroupID: "g", Role: "client1", Status: "observed", Snapshot: &configfile.Snapshot{Path: "/etc/client.conf", SHA256: strings.Repeat("a", 64), Flags: map[string]string{"cache_store": "disk"}}},
			{GroupID: "g", Role: "client2", Status: "unknown", Reason: "config_file is not declared"},
		},
	}
	text := RenderMarkdown(r)
	for _, want := range []string{"已有挂载识别结果", "/mnt/test", `actual\|fs`, "框架不卸载客户端", "tester", "1003", "1004", "2000", "客户端配置证据", "/etc/client.conf", `cache\_store=disk`, "unknown", `config\_file is not declared`} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %s", want, text)
		}
	}
}

func TestMarkdownShowsManagedConfigSources(t *testing.T) {
	var r Report
	err := json.Unmarshal([]byte(`{"client_configs":[{"group_id":"writer-reader","role":"client1","host":"node40","status":"generated",
		"base_config":{"path":"/etc/client-base.conf","sha256":"base-digest","flags":{"log_level":"INFO","cache_dir":"/old"}},
		"snapshot":{"path":"/run/client.conf","sha256":"run-digest","flags":{"log_level":"INFO","cache_dir":"/run/cache"}},
		"config_overrides":["cache_dir"]}]}`), &r)
	if err != nil {
		t.Fatal(err)
	}
	view := RenderMarkdown(r)
	for _, want := range []string{"node40", "/etc/client-base.conf", "base-digest", "/run/client.conf", "run-digest", `log\_level=INFO`, "/old", "/run/cache"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q in client configuration report: %s", want, view)
		}
	}
}

func TestResourcePoliciesAreIntentNotObservedSuccess(t *testing.T) {
	r := Report{Groups: []GroupResult{{GroupID: "blocked", State: "Quarantined", ResourcePolicies: []ResourcePolicy{{Kind: "客户端", Name: "client1", Source: "本次创建", Target: "/tmp/a|b", Scope: "group", Cleanup: "状态不明时保留"}}}}}
	text := RenderMarkdown(r)
	for _, want := range []string{"配置意图", "不表示资源已经创建或清理成功", "状态不明时保留"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(RenderMarkdown(Report{}), "资源使用策略") {
		t.Fatal("invented policy for historical report")
	}
}
