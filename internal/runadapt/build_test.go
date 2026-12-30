package runadapt

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/config"
)

const (
	runs  = "../../configs/runs/"
	tikv  = "../../configs/environments/16-tikv.yaml"
	store = "../../configs/environments/40-dingofs.yaml"
)

func TestAdapt(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		target, selected, unsupported int
	}{
		{"smoke", 16, 10, 0},
		{"regular", 104, 64, 0},
		{"full", 466, 241, 7},
		{"cache/capacity", 2, 0, 0},
		{"cache/consistency", 45, 20, 0},
		{"cache/observation", 3, 1, 0},
		{"client/baseline", 15, 13, 0},
		{"fault/diagnostics", 8, 0, 0},
		{"fault/worker-process-fault", 7, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := Build(t.Context(), runs+tc.name+".yaml", tikv, "")
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			if p.Target != tc.target || p.Selected != tc.selected || p.Unsupported != tc.unsupported || len(p.Gaps) != tc.target-tc.selected {
				t.Fatalf("target/selected/unsupported/gaps = %d/%d/%d/%d", p.Target, p.Selected, p.Unsupported, len(p.Gaps))
			}
			if (p.Selected == 0) != (p.RunFile == "") {
				t.Fatalf("unexpected projected manifest %q", p.RunFile)
			}
			if p.RunFile != "" {
				info, err := os.Stat(p.RunFile)
				if err != nil || info.Mode().Perm()&0077 != 0 {
					t.Fatalf("insecure or missing projection, %v", err)
				}
			}
			if tc.name == "full" {
				raw, err := os.ReadFile(p.RunFile)
				if err != nil || !strings.Contains(string(raw), "cto_mode: auto") {
					t.Fatal("projection lost the CTO policy", err)
				}
			}
			n := 0
			for _, x := range p.TargetTasks {
				if n < len(p.Tasks) && x == p.Tasks[n] {
					n++
				}
			}
			if n != len(p.Tasks) {
				t.Fatalf("order changed at #%d", n)
			}
			for _, g := range p.Gaps {
				if g.Case == "" || g.ScenarioID == "" || g.Reason == "" || g.Profile == "" {
					t.Fatalf("incomplete evidence: %+v", g)
				}
			}
		})
	}
}

func TestNoFallbackForReleaseOrInvalidConfiguration(t *testing.T) {
	p, err := Build(t.Context(), runs+"release.yaml", tikv, "")
	if p != nil || !errors.As(err, &config.ResourceGap{}) {
		t.Fatalf("release must fail on missing resources, got %v", err)
	}
	file := runs + "release.yaml"
	p, err = Build(t.Context(), file, store, "")
	if err != nil {
		t.Fatal(err)
	}
	if p.RunFile != file || p.Target != 451 || p.Selected != 451 || len(p.Gaps) > 0 {
		t.Fatal("unmodified release expected")
	}
	invalid := filepath.Join(t.TempDir(), "invalid.yaml")
	if err = os.WriteFile(invalid, []byte("version: 3\nroutes:\n  local:\n    worker: typo\n    resources: {clients: [client1]}\nselections:\n  - {config: missing.yaml, suites: [smoke], route: local}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if p, err := Build(t.Context(), invalid, tikv, store); p != nil || err == nil || !strings.Contains(err.Error(), "reference plan") {
		t.Fatalf("invalid worker reference accepted %v", err)
	}
}

func TestRunProfileSubsetIsExplicitAndStrict(t *testing.T) {
	file, err := filepath.Abs("../../configs/suites/consistency/visibility.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "subset.yaml")
	write := func(profiles string) {
		t.Helper()
		doc := "version: 1\nselections:\n  - config: " + file + "\n    suite: cache-smoke\n    profiles: " + profiles + "\nrun: {timeout: 3m}\n"
		if err := os.WriteFile(path, []byte(doc), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const profile = "dual.local-read.stage-off"
	write("[" + profile + "]")
	if _, err := config.LoadRunFile(path, tikv); err != nil {
		t.Fatal(err)
	}
	scope, err := config.ReadSerialInventoryScope(path)
	if err != nil || len(scope.Suites) != 1 || scope.Suites[0].Profile != profile {
		t.Fatalf("invalid scope %+v %v", scope, err)
	}
	for _, bad := range []string{"[]", "[bogus]", "[" + profile + ",bogus]", "[" + profile + "," + profile + "]"} {
		write(bad)
		if _, err := config.LoadRunFile(path, store); err == nil {
			t.Errorf("accepted invalid selection %s", bad)
		}
	}
}
