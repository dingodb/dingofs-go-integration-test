package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/fault/external"
)

func TestFaultInventoryIsNotPublic(t *testing.T) {
	t.Chdir("../..")
	const path = "configs/environments/dedicated/79-dingostore.yaml"
	code, out := runCLI("devtest", "environments", "list")
	if code != 0 || !strings.Contains(out, "16-tikv") || !strings.Contains(out, "40-dingofs") ||
		strings.Contains(out, "79-dingostore") || strings.Contains(out, "env_79_dingofs") {
		t.Fatal(out)
	}
	if _, err := publicEnvironment("dedicated/79-dingostore"); err == nil {
		t.Fatal("dedicated inventory accepted as public target")
	}
	if _, err := config.ReadDevModes(path); err == nil {
		t.Fatal("dedicated inventory accepted for developer self-tests")
	}
	if _, err := config.LoadSelectionEnvironmentFile("configs/suites/filesystem/existing-mounts.yaml", "", "integration", path); err == nil {
		t.Fatal("dedicated inventory accepted by ordinary suite")
	}
}

func TestFaultCommandsIsolated(t *testing.T) {
	var out bytes.Buffer
	if Main(t.Context(), []string{"fault", "list"}, &out, &out) != 0 {
		t.Fatal(out.String())
	}
	for _, c := range external.AllCases() {
		if _, ok := cases.Lookup(c.ID); ok || !strings.Contains(out.String(), c.ID) {
			t.Fatal(c.ID)
		}
	}
	for _, args := range []string{
		"fault run --environment missing --case TC-FAULT-EXTERNAL-CHAOS-001",
		"fault run --environment missing --allow-external-fault",
		"fault plan --environment missing --allow-external-fault",
		"fault run --environment missing --case TC-FAULT-EXTERNAL-CHAOS-001 --allow-process-fault",
		"run --special fault",
		"run --allow-external-fault",
	} {
		if code := Main(t.Context(), strings.Fields(args), io.Discard, io.Discard); code != 2 {
			t.Fatalf("%s: code %d", args, code)
		}
	}
}

func TestFaultYAMLCommands(t *testing.T) {
	code, output := runCLI("cases", "list", "--category", "fault", "--format", "json")
	var listed []caseDefinitionView
	if code != 0 || json.Unmarshal([]byte(output), &listed) != nil || len(listed) != 109 {
		t.Fatal(output)
	}
	for i, c := range external.AllCases() {
		d := listed[i]
		if c.ID != d.ID || d.Parameters["scene_name"] != c.Scene || d.Parameters["plan_file"] != c.Plan || c.HighRisk != (d.Parameters["risk_level"] == "high") || d.Execution.Clients.Mode != cases.WriterReader {
			t.Fatal(d.ID)
		}
		code, output = runCLI("cases", "show", c.ID, "--format", "yaml")
		draft, err := cases.CompileDefinition("export.yaml", []byte(output))
		if code != 0 || err != nil || draft.ContractDigest != c.ContractDigest {
			t.Fatal(c.ID, err)
		}
	}
	code, output = runCLI("cases", "validate", "--file", "../cases/definitions/fault/metadata_single_mds_sigkill_availability.yaml")
	if code != 0 || !strings.Contains(output, "8 steps, 8 checks") {
		t.Fatal(output)
	}
	code, output = runCLI("cases", "list", "--tag", "external-chaos", "--run-level", "nightly", "--format", "json")
	if code != 0 || json.Unmarshal([]byte(output), &listed) != nil || len(listed) != 58 {
		t.Fatal(output)
	}
}

func TestFaultSuiteCLI(t *testing.T) {
	suite := "../../configs/specials/fault/suites/native.yaml"
	code, out := runCLI("fault", "list", "--suite", suite, "--category", "network", "--run-level", "regression")
	if code != 0 || strings.Count(out, "TC-FAULT-") != 2 || !strings.Contains(out, "CHAOS-003") || !strings.Contains(out, "CHAOS-004") {
		t.Fatal(out)
	}
	for _, args := range []string{
		"fault list --suite " + suite + " --category network --case TC-FAULT-EXTERNAL-CHAOS-001",
		"fault precheck --environment missing --allow-external-fault",
		"fault recover --environment missing --run-id r --case TC-FAULT-EXTERNAL-CHAOS-001",
		"fault recover --environment missing --allow-external-fault --case TC-FAULT-EXTERNAL-CHAOS-001",
		"fault run --environment missing --suite " + suite,
		"fault baseline --environment missing --allow-external-fault",
		"fault status --environment missing --allow-high-risk",
	} {
		if code, _ := runCLI(strings.Fields(args)...); code != 2 {
			t.Fatalf("%s: %d", args, code)
		}
	}
}

func TestFaultOfflineEnvironment(t *testing.T) {
	t.Chdir("../..")
	for _, tc := range []struct {
		args              string
		total, applicable int
	}{
		{"matrix", 109, 105},
		{"matrix --environment configs/environments/dedicated/40-tikv-plan.yaml", 109, 4},
		{"plan --environment configs/environments/dedicated/40-tikv-plan.yaml", 4, 4},
	} {
		code, out := runCLI(strings.Fields("fault " + tc.args)...)
		var rows []external.MatrixRow
		if code != 0 || json.Unmarshal([]byte(out), &rows) != nil || len(rows) != tc.total {
			t.Fatal(tc.args, code, len(rows))
		}
		n := 0
		for _, r := range rows {
			if r.Applicable {
				n++
			}
		}
		if n != tc.applicable {
			t.Fatal(tc.args, n)
		}
	}
	const env = " --environment configs/environments/dedicated/40-tikv-plan.yaml "
	code, out := runCLI(strings.Fields("fault list" + env)...)
	if code != 0 || strings.Count(out, "TC-FAULT-TIKV-FAULT-") != 4 || strings.Count(out, "\n") != 4 {
		t.Fatal(code, out)
	}
	for _, op := range []string{"precheck", "run --allow-external-fault --allow-high-risk", "recover --allow-external-fault --allow-high-risk --run-id x"} {
		code, out := runCLI(strings.Fields("fault " + op + env + "--case TC-FAULT-TIKV-FAULT-01")...)
		if code == 0 || !strings.Contains(out, "plan-only") {
			t.Fatal(op, code, out)
		}
	}
}
