package config

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestSuitesHaveNoDuplicateGroupsOrSelections(t *testing.T) {
	files, _ := FormalSuiteFiles("../..")
	seen := map[string]string{}
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var d document
		if _, err = decodeDocumentAt(bytes.NewReader(b), &d, file); err != nil {
			t.Fatal(err)
		}
		selections := map[string]string{}
		referenced := map[string]bool{}
		owners := map[string]string{}
		for name, s := range d.Suites {
			for _, g := range s.Groups {
				referenced[g] = true
				owners[g] = name
			}
			key, _ := json.Marshal(s)
			if previous := selections[string(key)]; previous != "" {
				t.Errorf("identical suite %s/%s and %s", file, name, previous)
			}
			selections[string(key)] = name
		}
		for name := range d.Groups {
			if !referenced[name] {
				t.Errorf("group %s/%s is not selected by any suite", file, name)
			}
			cfg, err := loadFormalGroup(file, name)
			if err != nil {
				t.Fatal(err)
			}
			g := cfg.Groups[0]
			g.ID = ""
			key, _ := json.Marshal(g)
			identity := string(key)
			if d.setupNames != nil {
				// Distinct suites may deliberately request the same tasks.
				// The run-file planner retains each source and shares the batch.
				identity = file + "#" + owners[name] + "#" + identity
			}
			if previous := seen[identity]; previous != "" {
				t.Errorf("duplicate group %s/%s and %s", file, name, previous)
			}
			seen[identity] = file + "/" + name
		}
	}
}
