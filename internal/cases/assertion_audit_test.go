package cases

import (
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"testing"
)

// Exercise the verdict plumbing for every registered key. This does not
// substitute for injecting a fault into the filesystem operation itself.
func TestCatalogRejectsEveryMissingOrFailedCheck(t *testing.T) {
	for _, tc := range Catalog() {
		for _, target := range tc.Spec.Required {
			for _, want := range []report.Status{report.Inconclusive, report.Fail} {
				ledger, err := check.New(tc.Spec)
				if err != nil {
					t.Fatal(err)
				}
				for _, k := range tc.Spec.Required {
					if k == target && want == report.Inconclusive {
						continue
					}
					if err = ledger.Bool(k, true, k != target); (err != nil) != (k == target) {
						t.Fatalf("%s %s: incorrect assertion result: %v", tc.ID, k, err)
					}
				}
				if got := ledger.Finish().Status; got != want {
					t.Fatalf("%s %s got %s want %s", tc.ID, target, got, want)
				}
			}
		}
	}
}
