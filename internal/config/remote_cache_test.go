package config

import "testing"

func TestRemoteCacheUsesUnifiedEnvironmentLayout(t *testing.T) {
	body := `environment:
  driver: dingofs
  remote_cache:
    bindings: {shared: existing}
    borrowed_groups:
      existing: {dingo_binary: /opt/dingo, expected_members: ['127.0.0.1:50020']}
`
	dir := t.TempDir()
	doc, _, err := readEnvironment(writeEnvFile(t, dir, "environment.yaml", body))
	if err != nil {
		t.Fatal(err)
	}
	if doc.CacheGroupBindings["shared"] != "existing" || doc.CacheGroups["existing"].Ownership != "borrowed" {
		t.Fatalf("remote cache was not adapted: %+v", doc)
	}
	if _, _, err := readEnvironment(writeEnvFile(t, dir, "unknown.yaml", "environment: {driver: dingofs, remote_cache: {unknown: true}}\n")); err == nil {
		t.Fatal("accepted unknown field")
	}
}
