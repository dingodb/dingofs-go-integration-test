package acceptance

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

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
	write("docs/run/results/report.json", `{"environment_source":{"path":"configs/environments/40-dingostore.yaml"},"Cases":[{"ID":"case.one","Status":"PASS","case_definition_version":1,"case_definition_sha256":"same"}]}`)
	write("output/attached/16-tikv/report.json", `{"environment_source":{"path":"configs/environments/16-tikv.yaml"},"Cases":[{"ID":"case.one","Status":"FAIL"}]}`)
	write("docs/40-misfiled/report.json", `{"environment_source":{"path":"configs/environments/16-tikv.yaml"},"Cases":[{"ID":"case.one","Status":"FAIL"}]}`)
	write("docs/40-bundle/report.json", `{"environment_source":{"path":"/copied/bundle/environment.yaml"},"Cases":[{"ID":"case.two","Status":"PASS","case_definition_version":1,"case_definition_sha256":"same"}]}`)
	write("docs/40-broken/report.json", `{broken`)
	write("docs/run/bad-type/report.json", `{"environment_source":{"path":"configs/environments/40-dingostore.yaml"},"Cases":[{"ID":"case.one","Status":"PASS","case_definition_version":"bad"}]}`)

	got, issues, err := scanReports(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got["case.one"]) != 1 || got["case.one"][0].Status != "PASS" {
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
	out, err := os.MkdirTemp(filepath.Join(root, "docs"), "acceptance-order-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(out) })
	if err = WriteArtifacts(root, out, ledger, 15); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(out, "batch-01.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Groups map[string]struct {
			Cases []string `yaml:"cases"`
		} `yaml:"groups"`
		Suites map[string]struct {
			Groups []string `yaml:"groups"`
		} `yaml:"suites"`
	}
	if err = yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	selected := doc.Suites["batch-01"].Groups
	formal, err := loadFormalGroups(root)
	if err != nil {
		t.Fatal(err)
	}
	order := map[string]int{}
	for _, group := range formal {
		if _, ok := doc.Groups[group.ID]; ok {
			order[group.ID] = group.Order
		}
	}
	for i, id := range selected {
		if i > 0 && order[selected[i-1]] >= order[id] {
			t.Fatalf("batch groups do not preserve formal order: %v", selected)
		}
		for _, caseID := range doc.Groups[id].Cases {
			if caseID == "data.close_only_crash_diagnostic" || caseID == "data.open_unsynced_crash_diagnostic" {
				t.Fatalf("diagnostic case entered generated batch: %s/%s", id, caseID)
			}
		}
	}
}

func TestReportEvidenceDoesNotDependOnFilesystemMtime(t *testing.T) {
	body := `{"environment_source":{"path":"configs/environments/40-dingostore.yaml"},"Cases":[{"ID":"case.one","Status":"PASS","case_definition_version":1,"case_definition_sha256":"same"}]}`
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

func TestRepositoryLedgerAccountsForAll125FormalAcceptanceCases(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	ledger, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	if ledger.Summary.Total != 125 {
		t.Fatalf("formal total = %d, want 125", ledger.Summary.Total)
	}
	if got := ledger.Summary.Pass + ledger.Summary.Fail + ledger.Summary.Inconclusive + ledger.Summary.Unexecuted; got != 125 {
		t.Fatalf("exclusive accounting = %d, want 125: %+v", got, ledger.Summary)
	}
	if len(ledger.Cases) != 125 {
		t.Fatalf("case rows = %d, want 125", len(ledger.Cases))
	}
	for _, row := range ledger.Cases {
		if row.Definition.ID == "data.close_only_crash_diagnostic" || row.Definition.ID == "data.open_unsynced_crash_diagnostic" {
			t.Fatalf("diagnostic case entered formal ledger: %s", row.Definition.ID)
		}
	}
}

func TestWriteArtifactsCreatesValidBoundedBatchAndStableProvenance(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	ledger, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	out1, err := os.MkdirTemp(filepath.Join(root, "docs"), "acceptance-test-")
	if err != nil {
		t.Fatal(err)
	}
	out2, err := os.MkdirTemp(filepath.Join(root, "docs"), "acceptance-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(out1); _ = os.RemoveAll(out2) })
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
