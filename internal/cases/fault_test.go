package cases

import (
	"os"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestExternalFaultDefinitions(t *testing.T) {
	catalog := FaultCatalog()
	if len(catalog) != 114 {
		t.Fatalf("got %d fault cases", len(catalog))
	}
	for _, c := range catalog {
		d := c.Definition
		steps := 8
		switch c.ID {
		case CrashWritebackID:
			steps = 11
		case CrashReplayID:
			steps = 17
		case CrashMDSID:
			steps = 10
		}
		if _, ok := Lookup(c.ID); ok || d.Category != FaultCategory || len(c.Spec.Required) != len(d.Steps) || d.Parameters["source"] == "" && len(c.Spec.Required) != steps || c.Execution.Clients.Mode != WriterReader {
			t.Fatal(c.ID)
		}
		if err := c.Run(t.Context(), &CaseContext{}); err == nil {
			t.Fatal("ordinary handler accepted external fault")
		}
		raw, err := os.ReadFile(d.SourcePath)
		if err != nil {
			t.Fatal(err)
		}
		draft, err := CompileDefinition(d.SourcePath, raw)
		if err != nil || draft.DefinitionDigest != c.DefinitionDigest || draft.ContractDigest != c.ContractDigest {
			t.Fatalf("source mismatch %s: %v", c.ID, err)
		}
		expanded, err := yaml.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		again, err := CompileDefinition("export.yaml", expanded)
		if err != nil || again.ContractDigest != c.ContractDigest {
			t.Fatalf("expanded contract mismatch %s: %v", c.ID, err)
		}
	}
	catalog[0].Definition.Parameters["risk_level"] = "changed"
	if FaultCatalog()[0].Definition.Parameters["risk_level"] == "changed" {
		t.Fatal("mutable embedded fault definition")
	}
}

func TestFaultDraftRejectsUnsafeEdits(t *testing.T) {
	data, err := os.ReadFile("definitions/fault/metadata_single_mds_sigkill_availability.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, edit := range [][2]string{
		{"risk_level: high", "risk_level: low"},
		{"metadata_host40_single_mds_sigkill", "metadata_host40_all_roles_sigkill"},
		{"config/plans/", "../config/plans/"},
		{"dingostore_external_chaos_v1", "tikv_external_chaos_v1"},
		{"category: fault", "category: cache"},
		{"TC-FAULT-EXTERNAL-CHAOS-014", "fs.smoke"},
		{"version: 2", "version: 1"},
		{"include: external-chaos", "include: write-read"},
	} {
		raw := strings.Replace(string(data), edit[0], edit[1], 1)
		if _, err := CompileDefinition("draft.yaml", []byte(raw)); err == nil {
			t.Errorf("accepted %q", edit[1])
		}
	}
	native, err := CompileDefinition("original.yaml", data)
	if err != nil {
		t.Fatal(err)
	}
	d := native.Definition
	d.Steps[5].Checks = []string{"optional-recovery"}
	if ValidateDefinition(d) == nil {
		t.Fatal("accepted changed recovery check")
	}
}
