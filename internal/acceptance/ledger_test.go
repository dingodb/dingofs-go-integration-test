package acceptance

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

func TestSourceTreeHashTracksActiveProfiles(t *testing.T) {
	root := t.TempDir()
	hash := func() string {
		t.Helper()
		sum, err := sourceTreeHash(root)
		if err != nil {
			t.Fatal(err)
		}
		return sum
	}
	before := hash()
	for _, dir := range []string{"clients", "topologies", ".archive"} {
		path := filepath.Join(root, "configs", "profiles", dir, "sample.yaml")
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("version: 1\n"), 0600); err != nil {
			t.Fatal(err)
		}
		after := hash()
		if changed, want := before != after, dir != ".archive"; changed != want {
			t.Errorf("adding %s: source hash changed = %v, want %v", path, changed, want)
		}
		before = after
	}
}

func TestSourceTreeHashTracksReportTemplates(t *testing.T) {
	root := t.TempDir()
	before, err := sourceTreeHash(root)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "internal", "report")
	if err = os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "history.html.tmpl"), []byte("report view"), 0600); err != nil {
		t.Fatal(err)
	}
	if after, err := sourceTreeHash(root); err != nil || after == before {
		t.Fatalf("embedded report template missing from hash: %v", err)
	}
}

func TestClassifyEvidenceRequiresExactCurrentDefinition(t *testing.T) {
	current := Definition{ID: "case.one", Version: 2, SHA256: "current"}
	tests := []struct {
		name       string
		evidence   []Evidence
		wantStatus CoverageStatus
		wantReason GapReason
	}{
		{"current pass", []Evidence{{Status: "PASS", Version: 2, SHA256: "current"}}, StatusPass, GapNone},
		{"current fail beats old pass", []Evidence{{Status: "PASS", Version: 1, SHA256: "old"}, {Status: "FAIL", Version: 2, SHA256: "current"}}, StatusFail, GapNone},
		{"current inconclusive", []Evidence{{Status: "ERROR", Version: 2, SHA256: "current"}}, StatusInconclusive, GapNone},
		{"missing metadata is old", []Evidence{{Status: "PASS"}}, StatusUnexecuted, GapOldVersionOnly},
		{"old digest is old", []Evidence{{Status: "PASS", Version: 2, SHA256: "old"}}, StatusUnexecuted, GapOldVersionOnly},
		{"no evidence", nil, StatusUnexecuted, GapNeverExecuted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, reason := classify(current, tt.evidence)
			if got != tt.wantStatus || reason != tt.wantReason {
				t.Fatalf("classify = %s/%s, want %s/%s", got, reason, tt.wantStatus, tt.wantReason)
			}
		})
	}
}

func TestAnyCurrentFailurePreventsPassWithoutReliableRunOrdering(t *testing.T) {
	current := Definition{ID: "case.one", Version: 1, SHA256: "same"}
	evidence := []Evidence{
		{Status: "FAIL", Version: 1, SHA256: "same", ReportPath: "older/report.json"},
		{Status: "PASS", Version: 1, SHA256: "same", ReportPath: "newer/report.json"},
	}
	got, _ := classify(current, evidence)
	if got != StatusFail {
		t.Fatalf("classify = %s, want conservative current FAIL", got)
	}
}

func TestExecutionContractEvidenceMatching(t *testing.T) {
	current := Definition{Version: 1, SHA256: "yaml-new", ContractSHA256: "go-new"}
	for _, tt := range []struct {
		name     string
		evidence Evidence
		status   CoverageStatus
		reason   GapReason
	}{
		{"edited prose", Evidence{Version: 1, SHA256: "yaml-old", ContractSHA256: "go-new"}, StatusPass, GapNone},
		{"edited behavior", Evidence{Version: 1, SHA256: "yaml-new", ContractSHA256: "go-old"}, StatusUnexecuted, GapOldVersionOnly},
		{"legacy evidence", Evidence{Version: 1, SHA256: "yaml-new"}, StatusUnexecuted, GapOldVersionOnly},
		{"missing source digest", Evidence{Version: 1, ContractSHA256: "go-new"}, StatusUnexecuted, GapOldVersionOnly},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.evidence.Status = "PASS"
			status, reason := classify(current, []Evidence{tt.evidence})
			if status != tt.status || reason != tt.reason {
				t.Fatalf("got %s/%s, want %s/%s", status, reason, tt.status, tt.reason)
			}
		})
	}
}

func TestScanReportsIncludesCluster40AndAuditsMalformedJSON(t *testing.T) {
	root := t.TempDir()
	write := func(path, body string) {
		t.Helper()
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("docs/run/results/report.json", `{"environment_source":{"path":"configs/environments/40-dingofs-DingoStore.yaml"},"Cases":[{"ID":"case.one","Status":"PASS","case_definition_version":1,"case_definition_sha256":"same","case_contract_sha256":"contract"}]}`)
	write("output/attached/16-tikv/report.json", `{"environment_source":{"path":"configs/environments/16-TiKV.yaml"},"Cases":[{"ID":"case.one","Status":"FAIL"}]}`)
	write("docs/40-misfiled/report.json", `{"environment_source":{"path":"configs/environments/16-TiKV.yaml"},"Cases":[{"ID":"case.one","Status":"FAIL"}]}`)
	write("docs/.archive/40-bundle/report.json", `{"environment_source":{"path":"/copied/bundle/environment.yaml"},"Cases":[{"ID":"case.two","Status":"PASS","case_definition_version":1,"case_definition_sha256":"same"}]}`)
	write("docs/40-broken/report.json", `{broken`)
	write("docs/run/bad-type/report.json", `{"environment_source":{"path":"configs/environments/40-dingofs-DingoStore.yaml"},"Cases":[{"ID":"case.one","Status":"PASS","case_definition_version":"bad"}]}`)

	got, issues, err := scanReports(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got["case.one"]) != 1 || got["case.one"][0].Status != "PASS" || got["case.one"][0].ContractSHA256 != "contract" {
		t.Fatalf("cluster filtering = %#v", got)
	}
	if len(got["case.two"]) != 1 {
		t.Fatalf("generic bundled cluster-40 report excluded: %#v", got)
	}
	if len(issues) != 2 || issues[0].Path != "docs/40-broken/report.json" || issues[1].Path != "docs/run/bad-type/report.json" {
		t.Fatalf("issues = %#v", issues)
	}
}

func TestGeneratedBatchPreservesFormalGroupOrder(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	ledger, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err = WriteArtifacts(root, out, ledger, 15); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(out, "batch-01.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Version          int                  `yaml:"version"`
		Profiles         map[string]yaml.Node `yaml:"environment_profiles"`
		ExternalProfiles string               `yaml:"environment_profiles_file"`
		ProfileFiles     []string             `yaml:"profile_files"`
		Groups           map[string]yaml.Node `yaml:"groups"`
	}
	if err = yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Version != 4 || len(doc.Profiles) == 0 || len(doc.Groups) != 0 || doc.ExternalProfiles != "" || len(doc.ProfileFiles) != 0 {
		t.Fatal("export is not a self-contained v4 suite")
	}
	formal, err := loadFormalGroups(root)
	if err != nil {
		t.Fatal(err)
	}
	var provenance Provenance
	manifest, err := os.ReadFile(filepath.Join(out, "provenance.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(manifest, &provenance); err != nil {
		t.Fatal(err)
	}
	resolved, err := config.LoadSelectionEnvironmentFile(filepath.Join(out, "batch-01.yaml"), "", "batch-01", filepath.Join(root, provenance.EnvironmentPath))
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved.Groups) != provenance.BatchGroupCount {
		t.Fatal("batch count differs from provenance")
	}
	order := map[string]int{}
	for _, group := range formal {
		if _, ok := doc.Profiles[group.ID]; ok && group.Source == provenance.BatchSource {
			order[group.ID] = group.Order
		}
	}
	var selected []string
	for _, group := range resolved.Groups {
		selected = append(selected, resolved.GroupSources[group.ID].EnvironmentProfile)
	}
	for i, id := range selected {
		if _, ok := order[id]; !ok {
			t.Fatalf("group %s absent from selected source %s", id, provenance.BatchSource)
		}
		if i > 0 && order[selected[i-1]] >= order[id] {
			t.Fatalf("batch groups do not preserve formal order: %v", selected)
		}
		for _, caseID := range resolved.Groups[i].Cases {
			if caseID == "data.close_only_crash_diagnostic" || caseID == "data.open_unsynced_crash_diagnostic" {
				t.Fatalf("diagnostic case entered generated batch: %s/%s", id, caseID)
			}
		}
	}
}

func TestReportEvidenceDoesNotDependOnFilesystemMtime(t *testing.T) {
	body := `{"environment_source":{"path":"configs/environments/40-dingofs-DingoStore.yaml"},"Cases":[{"ID":"case.one","Status":"PASS","case_definition_version":1,"case_definition_sha256":"same"}]}`
	results := make([]map[string][]Evidence, 0, 2)
	for i := 0; i < 2; i++ {
		root := t.TempDir()
		path := filepath.Join(root, "report.json")
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
		stamp := time.Unix(int64(100+i), 0)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		got, _, err := scanReports(root)
		if err != nil {
			t.Fatal(err)
		}
		results = append(results, got)
	}
	left, _ := json.Marshal(results[0])
	right, _ := json.Marshal(results[1])
	if string(left) != string(right) {
		t.Fatalf("mtime changed evidence:\n%s\n%s", left, right)
	}
}

func TestAcceptanceCaseUsesDiagnosticTagNotName(t *testing.T) {
	diagnostic := cases.Case{ID: "case.regular", Definition: cases.CaseDefinition{Tags: []string{"crash", "diagnostic"}}}
	misleadingName := cases.Case{ID: "case.diagnostic_but_formal", Definition: cases.CaseDefinition{Tags: []string{"regression"}}}
	if isAcceptanceCase(diagnostic) {
		t.Fatal("diagnostic-tagged case entered formal acceptance")
	}
	if !isAcceptanceCase(misleadingName) {
		t.Fatal("formal case was excluded by its name")
	}
}

func TestRepositoryLedgerAccountsForEveryFormalAcceptanceCase(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	ledger, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, c := range cases.Catalog() {
		if !slices.Contains(cases.QueryTags(c.Definition), "diagnostic") {
			want[c.ID] = true
		}
	}
	total := len(want)
	if total == 0 || ledger.Summary.Total != total || len(ledger.Cases) != total {
		t.Fatalf("summary=%d rows=%d formal catalog=%d", ledger.Summary.Total, len(ledger.Cases), total)
	}
	if got := ledger.Summary.Pass + ledger.Summary.Fail + ledger.Summary.Inconclusive + ledger.Summary.Unexecuted; got != total {
		t.Fatalf("exclusive accounting=%d, formal catalog=%d", got, total)
	}
	for _, row := range ledger.Cases {
		if !want[row.Definition.ID] {
			t.Fatalf("unexpected or duplicate formal case %s", row.Definition.ID)
		}
		delete(want, row.Definition.ID)
	}
}

func TestWriteArtifactsCreatesValidBoundedBatchAndStableProvenance(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	ledger, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	out1, out2 := t.TempDir(), t.TempDir()
	if err = WriteArtifacts(root, out1, ledger, 15); err != nil {
		t.Fatal(err)
	}
	if err = WriteArtifacts(root, out2, ledger, 15); err != nil {
		t.Fatal(err)
	}

	var provenance1, provenance2 Provenance
	for path, target := range map[string]*Provenance{filepath.Join(out1, "provenance.json"): &provenance1, filepath.Join(out2, "provenance.json"): &provenance2} {
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if err = json.Unmarshal(raw, target); err != nil {
			t.Fatal(err)
		}
	}
	if provenance1.BatchGroupCount < 10 || provenance1.BatchGroupCount > 20 {
		t.Fatalf("batch group count = %d, want 10..20", provenance1.BatchGroupCount)
	}
	if provenance1.CatalogSHA256 != provenance2.CatalogSHA256 || provenance1.ReportSetSHA256 != provenance2.ReportSetSHA256 {
		t.Fatalf("unstable input provenance: %#v != %#v", provenance1, provenance2)
	}
	batch := filepath.Join(out1, "batch-01.yaml")
	if _, err = config.LoadSelectionEnvironmentFile(batch, "", "batch-01", filepath.Join(root, provenance1.EnvironmentPath)); err != nil {
		t.Fatalf("generated batch does not validate: %v", err)
	}
}

func TestExternalBatchPreservesSharedProfileBindings(t *testing.T) {
	root := filepath.Join("..", "..")
	const source = "configs/suites/cache/read-path.yaml"
	const group = "cache-read-path--single.local-read.stage-on"
	const profile = "local-read-cache"
	env := filepath.Join(root, config.FormalSuiteEnvironment(source))
	before, err := config.LoadSelectionEnvironmentFile(filepath.Join(root, source), group, "", env)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := renderBatch(root, source, []string{group})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "batch-01.yaml")
	if err := os.WriteFile(path, batch, 0644); err != nil {
		t.Fatal(err)
	}
	after, err := config.LoadSelectionEnvironmentFile(path, "", "batch-01", env)
	if err != nil {
		t.Fatal(err)
	}
	if len(before.ProfileSources) == 0 || len(after.ProfileSources) != 0 {
		t.Fatalf("profile sources before=%v after=%v", before.ProfileSources, after.ProfileSources)
	}
	want, ok := before.Groups[0].Profiles[profile]
	got, exported := after.Groups[0].Profiles[profile]
	if !ok || !exported || !reflect.DeepEqual(got, want) {
		t.Errorf("selected profile %q after export=%+v, want %+v", group, got, want)
	}
}

func TestExportEveryFormalSourceAsPortableV4(t *testing.T) {
	root := "../.."
	f, err := loadFormalGroups(root)
	if err != nil {
		t.Fatal(err)
	}
	groups := map[string][]string{}
	for _, g := range f {
		if len(g.Cases) > 0 {
			groups[g.Source] = append(groups[g.Source], g.ID)
		}
	}
	for path, batch := range groups {
		raw, err := renderBatch(root, path, batch)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		exported := string(raw)
		if !strings.Contains(exported, "matrix:") || strings.Contains(exported, "coverage_rules:") || strings.Contains(exported, "run_on_profiles:") || strings.Contains(exported, "coverage:") {
			t.Errorf("%s: expected an explicit matrix", path)
		}
	}
}

func TestBatchExportPreservesDifferentCaseOrders(t *testing.T) {
	forward := []string{"fs.smoke", "data.overwrite"}
	reverse := []string{"data.overwrite", "fs.smoke"}
	var rules batchRules
	rules.add("first", forward)
	rules.add("second", forward)
	rules.add("third", reverse)
	rules.add("fourth", forward)
	want := batchRules{
		{Profiles: []string{"first", "second"}, Cases: forward},
		{Profiles: []string{"third"}, Cases: reverse},
		{Profiles: []string{"fourth"}, Cases: forward},
	}
	if !reflect.DeepEqual(rules, want) {
		t.Fatalf("got %#v, want %#v", rules, want)
	}
}

func TestModernLedgerDoesNotAcceptStatusAndDigestAlone(t *testing.T) {
	tc, _ := cases.Lookup("fs.smoke")
	root := t.TempDir()
	data, err := json.Marshal(map[string]any{
		"SchemaVersion": 3, "RunID": "unverified", "environment_source": map[string]string{"path": "configs/environments/40-dingofs-DingoStore.yaml"},
		"Cases": []map[string]any{{"ID": tc.ID, "Status": "PASS", "case_definition_version": tc.Definition.Version, "case_definition_sha256": tc.DefinitionDigest, "case_contract_sha256": tc.ContractDigest}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "report.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	got, issues, err := scanReports(root)
	if err != nil || len(issues) != 1 || len(got[tc.ID]) != 1 || got[tc.ID][0].Status != "INCONCLUSIVE" {
		t.Fatal(got, issues, err)
	}
}

func TestSourceTreeHashTracksComponentTemplates(t *testing.T) {
	root := t.TempDir()
	before, err := sourceTreeHash(root)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "configs", "environments", "templates")
	if err = os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "client.conf"), []byte("--log_v=1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if after, err := sourceTreeHash(root); err != nil || after == before {
		t.Fatalf("component templates missing from hash: %v", err)
	}
}
