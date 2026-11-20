package config

import (
	"encoding/json"
	"go.yaml.in/yaml/v3"
	"os"
	"path/filepath"
	"testing"
)

func TestSuitesHaveNoDuplicateGroupsOrSelections(t *testing.T) {
	files, _ := filepath.Glob("../../configs/suites/*/*.yaml")
	seen := map[string]string{}
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var d document
		if err = yaml.Unmarshal(b, &d); err != nil {
			t.Fatal(err)
		}
		selections := map[string]string{}
		referenced := map[string]bool{}
		for name, s := range d.Suites {
			for _, g := range s.Groups {
				referenced[g] = true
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
			if previous := seen[string(key)]; previous != "" {
				t.Errorf("duplicate group %s/%s and %s", file, name, previous)
			}
			seen[string(key)] = file + "/" + name
		}
	}
}
