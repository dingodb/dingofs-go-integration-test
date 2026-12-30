package external

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const tikvInventory = "../../../configs/environments/dedicated/40-tikv-plan.yaml"

func TestFaultMatrix(t *testing.T) {
	s := Selection{Suite: suiteDir + "all.yaml"}
	for _, tc := range []struct {
		path                 string
		eligible, restricted int
		offline              bool
	}{
		{inventoryPath, 110, 2, false}, {tikvInventory, 4, 2, true},
	} {
		rows, err := s.Matrix(tc.path)
		if err != nil || len(rows) != 114 {
			t.Fatal(len(rows), err)
		}
		totals := map[string]int{}
		eligible, restricted := 0, 0
		for _, row := range rows {
			totals[row.Scope]++
			if row.PlanOnly != tc.offline {
				t.Fatal(row)
			}
			if row.Applicable {
				eligible++
			}
			if row.Blocked != "" {
				restricted++
				if !row.Applicable {
					t.Fatal(row)
				}
			}
		}
		if totals["common"] != 61 || totals["cluster"] != 15 || totals["dingostore"] != 34 || totals["tikv"] != 4 || eligible != tc.eligible || restricted != tc.restricted {
			t.Fatal(totals, eligible, restricted)
		}
	}
}

func TestFaultCapabilities(t *testing.T) {
	s := Selection{Suite: suiteDir + "all.yaml"}
	for _, contract := range []string{dingoStoreContract, tikvContract} {
		p := filepath.Join(t.TempDir(), "new.yaml")
		data := "id: new_cluster\ncontract: " + contract + "\nplan_only: true\ncapabilities: [client-network]\n"
		if err := os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		e, err := readEnvironment(p)
		if err != nil {
			t.Fatal(err)
		}
		_, items, err := s.selectForEnvironment(e)
		if err != nil || len(items) != 3 {
			t.Fatal(len(items), err)
		}
		for _, c := range items {
			if !strings.HasSuffix(c.ID, "-003") && !strings.HasSuffix(c.ID, "-004") && !strings.HasSuffix(c.ID, "-005") {
				t.Fatal(c.ID)
			}
		}
		if _, err := load(p); err == nil {
			t.Fatal("offline profile accepted by live driver")
		}
		e.PlanOnly = false
		for _, capability := range []string{"invalid", "client-network", "mds-alias", map[bool]string{true: "metadata-host", false: "tikv-process"}[contract == tikvContract]} {
			e.Capabilities = []string{"client-network", capability}
			if e.validateSelection() == nil {
				t.Fatal(contract, capability)
			}
		}
	}
}

func TestFaultRulesCoverEachCaseOnce(t *testing.T) {
	catalog := AllCases()
	for _, bad := range []string{
		strings.Replace(string(applicabilityYAML), catalog[0].ID, "UNKNOWN", 1),
		strings.Replace(string(applicabilityYAML), catalog[0].ID, catalog[1].ID, 1),
		strings.Replace(string(applicabilityYAML), "scope: tikv", "scope: common", 1),
	} {
		if _, err := parseRules([]byte(bad), catalog); err == nil {
			t.Fatal("accepted invalid fault classification")
		}
	}
}

func TestFaultSuitePinnedToOtherSite(t *testing.T) {
	p := filepath.Join(t.TempDir(), "pinned.yaml")
	if err := os.WriteFile(p, []byte("version: 1\nname: pinned\nenvironment: another\ncases: [TC-FAULT-EXTERNAL-CHAOS-001]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := (Selection{Suite: p}).Matrix(inventoryPath); err == nil {
		t.Fatal("ignored site pin")
	}
}
