package cases

import (
	"strings"
	"testing"
)

func TestFeatureMetadata(t *testing.T) {
	tc, ok := Lookup("cache.refresh_local_overwrite")
	if !ok || len(tc.Definition.Features) != 3 {
		t.Fatal(tc.Definition.Features)
	}
	tc.Definition.Features[0] = "bad"
	again, _ := Lookup(tc.ID)
	if again.Definition.Features[0] == "bad" {
		t.Fatal("mutable dictionary association")
	}
	d := again.Definition
	for _, fs := range [][]string{{""}, {"missing"}, {"rename", "rename"}, {"rename", "unlink", "fsync", "truncate"}, {"rename", "unlink", "fsync", "truncate", "permission"}} {
		d.Features = fs
		if err := ValidateDefinition(d); err == nil {
			t.Fatalf("accepted %v", fs)
		}
	}
	d.Features = []string{"rename", "unlink", "fsync", "truncate"}
	d.FeatureExceptionReason = "matrix"
	if err := validateFeatures(d); err != nil {
		t.Fatal(err)
	}
	d.Features = append(d.Features, "permission")
	if err := validateFeatures(d); err == nil {
		t.Fatal("reason bypassed upper bound")
	}
	if err := validateFeatureCoverage([]Case{again}); err == nil {
		t.Fatal("accepted orphan feature")
	}
	if err := validateFeatureCoverage(Catalog()); err != nil {
		t.Fatal(err)
	}
}

func TestFeatureContractDigest(t *testing.T) {
	const id = "fs.example"
	raw := string(minimalDefinition(id))
	reg := map[string]Registration{id: withBehaviorRevision(singleRegistration(noopHandler), 1)}
	load := func(data string) Case {
		d, err := ParseDefinition("example", []byte(data))
		if err != nil {
			t.Fatal(err)
		}
		c, err := compileCase(d, []byte(data), reg)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	a, b := load(raw), load(strings.TrimSpace(raw)+"\nfeatures: [rename]\n")
	if a.ContractDigest != b.ContractDigest || a.DefinitionDigest == b.DefinitionDigest {
		t.Fatal("metadata and behavior digest were not separated")
	}
}
