package tests

import (
	"fmt"

	"os"
	"path/filepath"

	"strings"

	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/metascale"
	"go.yaml.in/yaml/v3"
)

// This test has no mount or environment input. Even the largest profile uses
// a bounded fixture. It cannot produce a Runner acceptance result.
func TestMetadataL6Offline(t *testing.T) {
	for _, domain := range []string{"scale", "stability"} {
		total := map[string]int{"scale": 37, "stability": 4}[domain]
		var suite struct {
			Cases []string `yaml:"cases"`
		}
		data, err := os.ReadFile("../configs/specials/" + domain + "/suites/metadata-all.yaml")
		l6Check(t, err)
		l6Check(t, yaml.Unmarshal(data, &suite))
		dir := "../internal/cases/definitions/" + domain + "/metadata/"
		files, err := filepath.Glob(dir + "*.yaml")
		l6Check(t, err)
		if len(files) != total || len(suite.Cases) != total {
			t.Fatalf("%s: definitions=%d suite=%d want=%d", domain, len(files), len(suite.Cases), total)
		}
		seen := map[string]bool{}
		for _, id := range suite.Cases {
			name, ok := strings.CutPrefix(id, domain+".metadata.")
			if !ok || filepath.Base(name) != name || seen[id] {
				t.Fatalf("invalid or repeated case %q", id)
			}
			seen[id] = true
			path := dir + name + ".yaml"
			data, err := os.ReadFile(path)
			l6Check(t, err)
			// Design-only operations are prose, outside the Runner registry.
			var d cases.CaseDefinition
			err = yaml.Unmarshal(data, &d)
			l6Check(t, err)
			if d.Version != 2 || len(d.Steps) == 0 {
				t.Fatalf("%s invalid design", path)
			}
			if d.ID != id {
				t.Fatalf("%s defines %s", path, d.ID)
			}
			t.Run(id, func(t *testing.T) {
				r, e := metascale.Run(t.Context(), id, metascale.Options{Offline: true})
				l6Check(t, e)
				if r.Status != "OFFLINE_OK" || !r.CleanupConfirmed || r.Rounds == 0 || domain == "stability" && r.Rounds != 2 {
					t.Fatalf("%+v", r)
				}
				for _, path := range r.Roots {
					if _, e = os.Lstat(path); !os.IsNotExist(e) {
						t.Fatalf("residue %s %v", path, e)
					}
				}
			})
		}
	}
}

func l6Check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func l6Name(prefix string, i int) string { return fmt.Sprintf("%s%06d", prefix, i) }
func TestMetadataL6CountBoundary(t *testing.T) {
	for _, n := range []int{65535, 65536, 65537} {
		var pages [][]string
		for i := 0; i < n; i++ {
			if i%257 == 0 {
				pages = append(pages, nil)
			}
			pages[i/257] = append(pages[i/257], l6Name("f", i))
		}
		l6Check(t, verifyScalePages(pages, n, 257))
		if verifyScalePages(pages, n+1, 257) == nil {
			t.Fatal("accepted truncated listing")
		}
	}
}
