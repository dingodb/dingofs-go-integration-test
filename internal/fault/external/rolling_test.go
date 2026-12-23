package external

import (
	"fmt"
	"strings"
	"testing"
)

func TestFaultRolling(t *testing.T) {
	count := 0
	for _, item := range AllCases() {
		p := Plan{Case: item}
		if !p.rolling() {
			continue
		}
		count++
		if len(p.scenes()) != 1 || p.machineRestart() {
			t.Fatal(p.ID)
		}
		p.ID = "unrelated"
		if p.rolling() {
			t.Fatal("unexpected non-lifecycle case")
		}
	}
	if count != 6 {
		t.Fatal(count)
	}
	raw := "cluster name : rocky-main\n"
	for i := 1; i <= 3; i++ {
		for _, role := range []string{"coordinator", "store", "mds"} {
			raw += fmt.Sprintf("%s%d %s dingo-sunxiao-%d 1/1 container Up\n", role, i, role, i)
		}
	}
	if err := verifyMetadataRoles(raw); err != nil {
		t.Fatal(err)
	}
	for _, broken := range []string{strings.Replace(raw, "Up", "Down", 1), strings.Replace(raw, "rocky-main", "other", 1), strings.Replace(raw, "mds1", "mds2", 1), strings.Replace(raw, "sunxiao-3", "sunxiao-4", 1), raw + raw} {
		if verifyMetadataRoles(broken) == nil {
			t.Fatal("unexpected healthy status")
		}
	}
}
