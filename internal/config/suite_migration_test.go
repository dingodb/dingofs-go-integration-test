package config

import (
	"path/filepath"
	"testing"
)

func TestManagedSuitesUseRemoteRuntimeClients(t *testing.T) {

	seenGroups := map[string]bool{}
	files, err := FormalSuiteFiles("../..")
	if err != nil || len(files) == 0 {
		t.Fatalf("suite files: %v %v", files, err)
	}
	for _, file := range files {
		if filepath.Base(file) == "existing-mounts.yaml" {
			continue
		}
		portMin, portMax := 12000, 12100
		if filepath.Base(FormalSuiteEnvironment(file)) == "16-TiKV.yaml" {
			portMin, portMax = 51400, 51428
		}
		doc, err := ListFile(file)
		if err != nil || len(doc.Suites) == 0 {
			t.Fatalf("%s: no suites: %v", file, err)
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
					if client.ID == "" || client.Host == "" || client.HostName == "" || client.DummyServerPort != 0 || len(client.PortRange) != 2 || client.PortRange[0] != portMin || client.PortRange[1] != portMax {
						t.Errorf("%s: expected remote runtime client with pooled port: %+v", key, client)
					}
				}
			}
		}
	}
	if len(seenGroups) == 0 {
		t.Fatal("no managed groups validated")
	}
}

func TestCheckedInSuitesSelectEveryRequiredCase(t *testing.T) {
	files, err := FormalSuiteFiles("../..")
	if err != nil || len(files) == 0 {
		t.Fatalf("find suite files: %v, files=%v", err, files)
	}
	for _, file := range files {
		doc, err := ListFile(file)
		if err != nil || len(doc.Suites) == 0 {
			t.Fatalf("%s: no suites: %v", file, err)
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
