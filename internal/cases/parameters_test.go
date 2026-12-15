package cases

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCatalogBindsParametersWithoutMutatingCaller(t *testing.T) {
	data := strings.Replace(string(minimalDefinition("fs.a")), "parameters: {}", "parameters: {filename: custom}", 1)
	var seen string
	catalog, err := LoadCatalog(fstest.MapFS{"definitions/fs/a.yaml": {Data: []byte(data)}}, map[string]Registration{"fs.a": {Execution: ExecutionRequirements{Clients: ClientRequirements{Mode: SingleClient}}, Handler: func(_ context.Context, c *CaseContext) error {
		seen = c.paramString("filename", "fallback")
		c.parameters["filename"] = "mutated"
		return nil
	}}})
	if err != nil {
		t.Fatal(err)
	}
	caller := &CaseContext{}
	for i := 0; i < 2; i++ {
		if err := catalog[0].Run(context.Background(), caller); err != nil {
			t.Fatal(err)
		}
		if seen != "custom" {
			t.Fatalf("parameter binding=%q", seen)
		}
	}
	if caller.parameters != nil {
		t.Fatal("caller context mutated")
	}
}

func TestParseParameterSizesAndRejectUnsafeValues(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int
	}{{"64KiB", 65536}, {"1MiB+1", 1048577}, {"64MiB-1", 67108863}, {"17", 17}} {
		got, err := parseParameterSize(tc.input)
		if err != nil || got != tc.want {
			t.Fatalf("%s: %d %v", tc.input, got, err)
		}
	}
	for _, input := range []string{"", "-1", "1.5MiB", "999999999999999999999GiB", "1MiB-2MiB", "0", "5GiB"} {
		if _, err := parseParameterSize(input); err == nil {
			t.Fatalf("accepted %q", input)
		}
	}
	for _, name := range []string{"../x", "/tmp/x", "a/b", ".", "..", ".owner", "a\\b", "x\x00y"} {
		if validateParameterName(name) == nil {
			t.Fatalf("unsafe filename accepted: %q", name)
		}
	}
}

func TestParameterSchemasCoverEmbeddedCatalog(t *testing.T) {
	for _, c := range Catalog() {
		if c.Reusable() {
			// Reusable YAML is checked by operation, including for brand new IDs.
			if err := validateExecutable(c.Definition); err != nil {
				t.Errorf("%s invalid action parameters: %v", c.ID, err)
			}
			continue
		}
		handled, err := validateParameters(c.Definition)
		if !handled || err != nil {
			t.Errorf("%s missing valid parameter schema: handled=%v err=%v", c.ID, handled, err)
		}
	}
}
