package config

import (
	"go.yaml.in/yaml/v3"
	"os"
	"path/filepath"
	"testing"
)

func TestFortySuitesUseRemoteRuntimeClients(t *testing.T) {

	seenGroups := map[string]bool{}
	files, err := filepath.Glob(filepath.Join("..", "..", "configs", "suites", "managed", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("suite files: %v %v", files, err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Suites map[string]any `yaml:"suites"`
		}
		if err := yaml.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		for name := range doc.Suites {
			cfg, err := loadFormalSuite(file, name)
			if err != nil {
				t.Fatal(err)
			}
			for _, group := range cfg.Groups {
				key := file + "/" + group.ID
				if seenGroups[key] {
					continue
				}
				seenGroups[key] = true
				for _, client := range group.Clients {
					if client.ID == "" || client.Host == "" || client.HostName == "" || client.DummyServerPort != 0 || len(client.PortRange) != 2 || client.PortRange[0] != 12000 || client.PortRange[1] != 12100 {
						t.Errorf("%s: expected remote runtime client with pooled port: %+v", key, client)
					}
				}
			}
		}
	}
}

func TestCheckedInSuitesSelectEveryRequiredCase(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "configs", "suites", "*", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("find suite files: %v, files=%v", err, files)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Suites map[string]any `yaml:"suites"`
		}
		if err := yaml.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		for name := range doc.Suites {
			t.Run(filepath.Base(file)+"/"+name, func(t *testing.T) {
				if _, err := loadFormalSuite(file, name); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
