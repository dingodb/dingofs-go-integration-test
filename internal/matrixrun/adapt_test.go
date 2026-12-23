package matrixrun

import (
	"testing"

	"dingofs-test/internal/runner"
)

func TestEffectiveInventoryMatrix(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		target, baseline, extra, gaps int
	}{
		{"cache/pr", 8, 4, 0, 4},
		{"cache/daily", 46, 8, 19, 19},
		{"cache/full", 101, 34, 23, 44},
		{"cache/all", 101, 0, 57, 44},
		{"client/supplement", 15, 9, 4, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := runner.Options{RunFile: "../../configs/runs/" + tc.name + ".yaml", EnvironmentPath: "../../configs/environments/16-tikv.yaml", DryRun: true}
			c, err := ResolveForInventory(t.Context(), &o)
			if c == nil || (err != nil) != (tc.extra == 0) {
				t.Fatalf("resolve: %v", err)
			}
			if c.Covered != tc.baseline || len(c.Gaps) != tc.gaps || len(c.Targets)+len(c.Gaps) != tc.target || len(c.Targets)-c.Covered != tc.extra {
				t.Fatalf("applicable %d baseline %d gaps %d", len(c.Targets), c.Covered, len(c.Gaps))
			}
			if tc.extra == 0 {
				if o.MatrixRun != nil {
					t.Fatal("empty supplement runnable")
				}
				return
			}
			p, err := runner.Plan(t.Context(), o)
			if err != nil {
				t.Fatal(err)
			}
			expected := map[string]bool{}
			for _, v := range c.Targets {
				if !v.Covered {
					expected[v.ID] = true
				}
			}
			for _, v := range p.Items {
				if !expected[v.ScenarioID] {
					t.Fatalf("unrequested or duplicate scenario %s", v.ScenarioID)
				}
				delete(expected, v.ScenarioID)
			}
			if len(expected) != 0 {
				t.Fatal("lost scenarios", expected)
			}
		})
	}
}

func TestReleaseAndStrictMatricesStayPinned(t *testing.T) {
	for _, name := range []string{"cache/release", "cache/daily"} {
		o := runner.Options{RunFile: "../../configs/runs/" + name + ".yaml", EnvironmentPath: "../../configs/environments/16-tikv.yaml", DryRun: true, StrictCoverage: name == "cache/daily"}
		if _, err := ResolveForInventory(t.Context(), &o); err == nil || o.MatrixRun != nil {
			t.Fatalf("unexpected projection %s", name)
		}
	}
}
