package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/envlock"
)

func TestDeploymentReferences(t *testing.T) {
	sites := map[string][]string{
		"cluster16": {"16", "16-dingofs", "16-tikv"},
		"cluster40": {"40", "40-dingofs", "40-tikv", "40-dingofs-tikv"},
		"cluster79": {"79-rocky", "79-rocky-tikv"},
		"clusterdb": {"db-dingofs", "db-dingofs-tikv"},
	}
	for site, ids := range sites {
		for _, id := range ids {
			t.Run(id, func(t *testing.T) {
				dir := filepath.Dir(shared40)
				path := filepath.Join(dir, id+".yaml")
				doc, _, err := readEnvironment(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := validateInventory(doc); err != nil {
					t.Fatal(err)
				}
				if doc.Environment.ID != id || doc.deployment == nil || doc.deployment.ClusterID != id || envlock.SiteID(id) != site {
					t.Fatal("wrong deployment or lease")
				}
				info, err := InspectInventory(path)
				if err != nil || info.MinIO == nil || info.MinIO.Endpoint != "http://10.220.32.18:9198" || info.MinIO.Bucket != "dingofs" {
					t.Fatalf("%s must use Beijing MinIO: %v", id, err)
				}
				if id == "79-rocky" && (doc.Environment.Hosts["node79"].Address != "rocky@10.220.70.79" || doc.Environment.MDS[0] != "10.225.10.248:6900") {
					t.Fatal("mixed service and SSH networks")
				}
			})
		}
	}
}

func TestDeploymentSourceAndConflicts(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "environments")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "deployments"), 0700); err != nil {
		t.Fatal(err)
	}
	const name = "79-rocky.yaml"
	catalog, err := os.ReadFile(filepath.Join(filepath.Dir(shared40), StorageFilename))
	if err != nil {
		t.Fatal(err)
	}
	writeEnvFile(t, dir, StorageFilename, string(catalog))
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(shared40), name))
	if err != nil {
		t.Fatal(err)
	}
	path := writeEnvFile(t, dir, name, string(raw))
	if _, err := ReadRoutingInventory(path); err == nil {
		t.Fatal("missing deployment accepted")
	}
	data, err := os.ReadFile("../../configs/deployments/79-rocky.yaml")
	if err != nil {
		t.Fatal(err)
	}
	writeEnvFile(t, filepath.Join(root, "deployments"), "79-rocky.yaml", string(data))
	before, err := ReadRoutingInventory(path)
	if err != nil {
		t.Fatal(err)
	}
	writeEnvFile(t, filepath.Join(root, "deployments"), "79-rocky.yaml", strings.Replace(string(data), ":6900", ":6999", 1))
	after, err := ReadRoutingInventory(path)
	if err != nil || after.Hash == before.Hash || after.MDS[0] != "10.225.10.248:6999" {
		t.Fatalf("deployment update not reflected: %v", err)
	}
	for old, replacement := range map[string]string{
		"node: 1": "node: 4", "node: 2": "node: 0",
		"integration:":                 "integration:\n    mds_entry: 4",
		"driver:":                      "id: wrong\n  driver:",
		"deployment_ref: \"79-rocky\"": "deployment_ref: ../79-rocky",
	} {
		writeEnvFile(t, dir, name, strings.Replace(string(raw), old, replacement, 1))
		if _, err := ReadRoutingInventory(path); err == nil {
			t.Errorf("accepted %s", replacement)
		}
	}
}
