package config

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestGroupResourceDefaultsEquivalent(t *testing.T) {
	start := strings.Index(isolatedCacheYAML, "    resources:")
	end := strings.Index(isolatedCacheYAML, "    cases:")
	block := isolatedCacheYAML[start:end]
	def := "group_defaults:\n" + strings.ReplaceAll(block, "\n  ", "\n")
	def = strings.Replace(def, "\n    resources:", "\n  resources:", 1)
	input := strings.Replace(isolatedCacheYAML, block, "", 1)
	input = strings.Replace(input, "groups:\n", def+"groups:\n", 1)
	want, err := Load(strings.NewReader(isolatedCacheYAML))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Load(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("defaults changed resolved config\ngot %+v\nwant %+v", got, want)
	}
}

func TestGroupResourceDefaultsReplacement(t *testing.T) {
	base := `version: 3
group_defaults:
  resources:
    cache:
      inherited: {mode: isolated, members: [member1], initial_online: [member1]}
groups:
  inherited: {}
  inherited2: {}
  empty: {resources: {}}
  replaced:
    resources:
      cache:
        explicit: {mode: borrowed, binding: other}
`
	var d document
	b, err := decodeDocument(strings.NewReader(base), &d)
	if err != nil {
		t.Fatal(err)
	}
	if err = expandGroupResourceDefaults(b, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Groups["inherited"].Resources.Cache) != 1 || len(d.Groups["empty"].Resources.Cache) != 0 || len(d.Groups["replaced"].Resources.Cache) != 1 {
		t.Fatalf("incorrect replacement: %+v", d.Groups)
	}
	d.Groups["inherited"].Resources.Cache["inherited"].Members[0] = "changed"
	if d.Groups["inherited2"].Resources.Cache["inherited"].Members[0] != "member1" {
		t.Fatal("groups share default member slices")
	}
	d.Groups["inherited"].Resources.Cache["inherited"] = cacheRequestDocument{Mode: "changed"}
	if d.Groups["inherited2"].Resources.Cache["inherited"].Mode != "isolated" {
		t.Fatal("groups share mutable default resources")
	}
	if _, ok := d.Groups["replaced"].Resources.Cache["inherited"]; ok {
		t.Fatal("deep merged resources")
	}
}

func TestGroupResourceDefaultsRejectAmbiguity(t *testing.T) {
	for _, input := range []string{
		"group_defaults: null\ngroups: {a: {}}",
		"group_defaults: {}\ngroups: {a: {}}",
		"group_defaults: {resources: {}}\ngroups: {a: {resources: null}}",
		"group_defaults: {resources: {unknown: true}}\ngroups: {a: {}}",
		"group_defaults: {clients: {}}\ngroups: {a: {}}",
	} {
		var d document
		b, err := decodeDocument(strings.NewReader("version: 3\n"+input), &d)
		if err == nil {
			err = expandGroupResourceDefaults(b, &d)
		}
		if err == nil {
			t.Fatalf("accepted %s", input)
		}
	}
}

func TestGroupResourceDefaultsMigratedSuitesEquivalent(t *testing.T) {
	for _, path := range []string{"../../configs/suites/managed/distributed-cache/integration.yaml", "../../configs/ci/client-cache-integration.yaml"} {
		suite := "full"
		if filepath.Base(path) == "integration.yaml" {
			suite = "integration"
		}
		got, err := LoadSelectionEnvironmentFile(path, "", suite, "../../configs/environments/40-dingostore.yaml")
		if err != nil {
			t.Fatal(err)
		}
		old := "testdata/resource-defaults/" + filepath.Base(path)
		if filepath.Base(path) == "integration.yaml" {
			old = "testdata/resource-defaults/cache-client-lifecycle-10.yaml"
		}
		raw, err := os.ReadFile(old)
		if err != nil {
			t.Fatal(err)
		}
		// Port allocation migrated independently of resource defaults.
		raw = regexp.MustCompile(`(?m)^\s*binding: (alpha|beta|gamma)\n`).ReplaceAll(raw, nil)
		raw = regexp.MustCompile(`binding: (alpha|beta|gamma), `).ReplaceAll(raw, nil)
		raw = regexp.MustCompile(`(?m)^(\s*)(client|writer):`).ReplaceAll(raw, []byte(`${1}client1:`))
		raw = regexp.MustCompile(`(?m)^(\s*)reader:`).ReplaceAll(raw, []byte(`${1}client2:`))
		old = writeEnvFile(t, t.TempDir(), "previous.yaml", string(raw))
		want, err := LoadSelectionEnvironmentFile(old, "", "all", "../../configs/environments/40-dingostore.yaml")
		if err != nil {
			t.Fatal(err)
		}
		alignHistoricalClientPresets(t, want, true)
		if len(got.Groups) != len(want.Groups) {
			t.Fatalf("%s group count %d, want %d", path, len(got.Groups), len(want.Groups))
		}
		for _, group := range got.Groups {
			found := false
			for _, previous := range want.Groups {
				if reflect.DeepEqual(group.Cases, previous.Cases) {
					group.ID = previous.ID
					if !reflect.DeepEqual(group, previous) {
						t.Fatalf("%s resource configuration changed: %+v != %+v", path, group, previous)
					}
					found = true
				}
			}
			if !found {
				t.Fatalf("%s unexpected cases %v", path, group.Cases)
			}
		}
	}
}
