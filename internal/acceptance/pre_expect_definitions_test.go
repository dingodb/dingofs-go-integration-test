package acceptance

import (
	"strings"
	"testing"
	"testing/fstest"

	"dingofs-test/internal/cases"
)

func TestFrozenMigrationEvidence(t *testing.T) {
	if len(preExpectDefinitions) != 130 {
		t.Fatalf("frozen migration has %d entries, want 130", len(preExpectDefinitions))
	}
	for id, frozen := range preExpectDefinitions {
		d := Definition{ID: id, Version: 1, SHA256: "edited", ContractSHA256: frozen.contract}
		if !d.matches(Evidence{Version: 1, SHA256: frozen.source}) ||
			d.matches(Evidence{Version: 2, SHA256: frozen.source}) ||
			d.matches(Evidence{Version: 1, SHA256: "unknown"}) {
			t.Errorf("%s: legacy evidence must match the exact frozen source and version", id)
		}
	}
	c, ok := cases.Lookup("io.random_sequential_pattern_matrix")
	if !ok {
		t.Fatal("missing IO pilot")
	}
	d := Definition{ID: c.ID, Version: c.Definition.Version, SHA256: c.DefinitionDigest, ContractSHA256: c.ContractDigest}
	if d.matches(Evidence{Version: d.Version, SHA256: d.SHA256}) {
		t.Fatal("IO pilot accepted evidence without its execution contract")
	}
}

func TestMigrationEvidenceFollowsFrozenExecutionContract(t *testing.T) {
	const id = "fs.smoke"
	const oldSource = "730116206580229f0009fa81e584ac584e8998fb6d9636808126a38acca1cff9"
	const annotated = `version: 1
id: fs.smoke
name: Basic read and write
description: Verify deterministic file contents.
category: filesystem-function
run_level: smoke
parameters: {filename: payload, version_size: 64KiB}
steps:
  - id: publish
    description: Check the published file.
    checks: [{id: write-complete/v1, expect: Complete write}, length/v1, content/v1, deleted]
`
	reg := cases.Registration{
		Handler: cases.Smoke,
		Execution: cases.ExecutionRequirements{
			Clients: cases.ClientRequirements{Mode: cases.SingleClient},
		},
	}
	for _, tt := range []struct {
		name, raw string
		revision  uint
		want      bool
	}{
		{"migration", annotated, 1, true},
		{"revision", annotated, 2, false},
		{"parameters", strings.Replace(annotated, "64KiB", "128KiB", 1), 1, false},
		{"checks", strings.Replace(annotated, "deleted", "other-check", 1), 1, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reg.BehaviorRevision = tt.revision
			fsys := fstest.MapFS{"definitions/fs/smoke.yaml": {Data: []byte(tt.raw)}}
			catalog, err := cases.LoadCatalog(fsys, map[string]cases.Registration{id: reg})
			if err != nil {
				t.Fatal(err)
			}
			c := catalog[0]
			d := Definition{ID: c.ID, Version: c.Definition.Version, SHA256: c.DefinitionDigest, ContractSHA256: c.ContractDigest}
			if got := d.matches(Evidence{Version: 1, SHA256: oldSource}); got != tt.want {
				t.Fatalf("legacy match=%t, want %t for contract %s", got, tt.want, d.ContractSHA256)
			}
		})
	}
}
