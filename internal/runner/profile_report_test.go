package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
