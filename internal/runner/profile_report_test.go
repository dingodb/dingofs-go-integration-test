package runner

import (
	"context"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRecordEffectiveProfiles(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	cfg := environment.Config{Groups: []environment.GroupSpec{{ID: "one", Mode: "managed", Filesystem: "testfs", MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{"baseline": {CacheStore: "disk", EnableCache: true}}}}}
	var r report.Report
	recordEffectiveProfiles(&r, cfg)
	if len(r.EffectiveProfilesSHA256["one"]) != 64 {
		t.Fatalf("missing digest: %+v", r.EffectiveProfilesSHA256)
	}
	var profiles map[string]environment.ProfileSpec
	if err := json.Unmarshal(r.EffectiveProfiles["one"], &profiles); err != nil {
		t.Fatal(err)
	}
	if !profiles["baseline"].EnableCache {
		t.Fatal("effective parameter missing")
	}
	var group environment.GroupSpec
	if err := json.Unmarshal(r.EffectiveGroups["one"], &group); err != nil {
		t.Fatal(err)
	}
	if group.Filesystem != "testfs" || len(r.EffectiveGroupsSHA256["one"]) != 64 {
		t.Fatalf("effective group evidence: %+v", r)
	}
}

func TestAttachedClientConfigEvidenceObservedUnknownAndRedacted(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "client.conf")
	if err := os.WriteFile(configPath, []byte("--cache_store=disk\n--enable_cache=true\n--s3_secret_key=private-secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	g := environment.GroupSpec{ID: "attached", Mode: "attached", Clients: []environment.ClientSpec{{Role: "client1", ConfigFile: configPath}, {Role: "client2"}}}
	evidence := collectAttachedClientConfigs(context.Background(), "", g)
	if len(evidence) != 2 || evidence[0].Status != "observed" || evidence[0].Snapshot == nil || evidence[0].Snapshot.Flags["cache_store"] != "disk" || evidence[1].Status != "unknown" || evidence[1].Reason == "" {
		t.Fatalf("config evidence = %+v", evidence)
	}
	raw, err := json.Marshal(report.Report{ClientConfigs: evidence})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "private-secret") || !strings.Contains(string(raw), "[REDACTED]") {
		t.Fatalf("unsafe config evidence: %s", raw)
	}
}

type configReportDriver struct{ concurrencyDriver }

func (*configReportDriver) Start(_ context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	base := configfile.Snapshot{Path: g.ClientBaseConfig, SHA256: "base-digest", Kind: "file_snapshot"}
	final := configfile.Snapshot{Path: filepath.Join(g.WorkRoot, "client.conf"), SHA256: "run-digest", Kind: "generated_config"}
	return environment.Resource{Kind: "client", Owned: true, ID: g.SessionID + "-" + c.Role, Role: c.Role, BaseConfig: &base, ConfigFile: &final, ConfigOverrides: []string{"cache_dir"}}, nil
}

func (*configReportDriver) Ready(_ context.Context, r environment.Resource) (environment.Resource, error) {
	return r, errors.New("fixture readiness failure")
}

func TestRunReportsManagedClientConfigAfterReadinessFailure(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DINGOFS_ENV_LOCK_DIR", dir)
	var queries atomic.Int32
	mds := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		queries.Add(1)
		fmt.Fprintln(w, `dingo_version : "main-1c98d6e"`)
	}))
	defer mds.Close()
	endpoint := mds.Listener.Addr().String()
	dingo := filepath.Join(dir, "dingo")
	if err := os.WriteFile(dingo, []byte("#!/bin/sh\nprintf '[{\"fs_name\":\"fs\"}]'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "suite.yaml")
	doc := fmt.Sprintf(`version: 3
environment:
  id: fixture
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fs}
  dingo_binary: %q
  mds: [%q]
  clients:
    settings: {binary: /client, work_root: %q, base_config: /etc/client-base.conf}
    instances: {client1: {}}
profiles:
  local: {cache_store: none, enable_cache: false, enable_stage: false, cache_group: '', vfs_data_writeback: false}
groups:
  read: {clients: {client1: {profile: local}}, cases: [fs.smoke]}
run: {output: %q}
`, dingo, endpoint, filepath.Join(dir, "work"), filepath.Join(dir, "out"))
	if err := os.WriteFile(path, []byte(doc), 0600); err != nil {
		t.Fatal(err)
	}
	engine := Engine{DriverFactory: func(environment.GroupSpec) environment.Driver { return &configReportDriver{} }}
	r, err := engine.Run(context.Background(), Options{ConfigPath: path, GroupName: "read", HelperPath: "/bin/true"})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Groups) != 1 || !strings.Contains(strings.Join(r.Groups[0].Errors, " "), "fixture readiness failure") {
		t.Fatalf("client never reached readiness check: %+v", r.Groups)
	}
	raw, err := os.ReadFile(filepath.Join(r.Environment["output"], "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved report.Report
	if err = json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	mds.Close()
	want := report.VersionEvidence{Component: "mds", Target: endpoint, Version: "main-1c98d6e", Source: "MDS 指标"}
	if queries.Load() != 1 || len(saved.MDSVersions) != 1 || saved.MDSVersions[0] != want {
		t.Fatalf("expected a single startup measurement, got %d queries, %+v", queries.Load(), saved.MDSVersions)
	}
	if versions := saved.Summary().Versions; len(versions) != 1 || versions[0] != want {
		t.Fatalf("offline summary lost startup evidence: %+v", versions)
	}
	if len(saved.ClientConfigs) != 1 {
		t.Fatalf("expected one launch in report.json, got %d", len(saved.ClientConfigs))
	}
	c := saved.ClientConfigs[0]
	if c.Role != "client1" || c.Status != "generated" || c.SessionID != saved.Groups[0].SessionID || c.BaseConfig == nil || c.Snapshot == nil {
		t.Fatalf("incomplete launch configuration: %+v", c)
	}
	if c.BaseConfig.Path != "/etc/client-base.conf" || c.BaseConfig.SHA256 != "base-digest" || c.Snapshot.SHA256 != "run-digest" || c.Snapshot.Path != filepath.Join(dir, "work", "client.conf") || strings.Join(c.ConfigOverrides, ",") != "cache_dir" {
		t.Fatalf("configuration snapshots did not survive cleanup: %+v", c)
	}
}
