package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiskMetricsUsesActualClientConfiguration(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte("dingofs_disk_cache_0_used_bytes: 42\n"))
	}))
	defer server.Close()
	host, port, _ := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	r := environment.Resource{Role: "client1", Host: "user@" + host, PID: 123, StartToken: "owned-process", MountID: 456, ConfigFile: &configfile.Snapshot{Flags: map[string]string{"cache_store": "disk", "vfs_dummy_server_port": port}}}
	g := environment.GroupSpec{RunID: "run", SessionID: "session", Clients: []environment.ClientSpec{{Role: "client1", DummyServerPort: 1}}}
	out := collectCaseDiskMetrics(context.Background(), environment.Config{}, g, []environment.Resource{r}, "case", "instance", "before")
	if hits != 1 || len(out) != 1 || out[0].Error != "" || out[0].PID != 123 || out[0].Endpoint != net.JoinHostPort(host, port) || out[0].Phase != "before" {
		t.Fatalf("hits=%d out=%+v", hits, out)
	}
	r.ConfigFile.Flags["vfs_dummy_server_port"] = ""
	out = collectCaseDiskMetrics(context.Background(), environment.Config{}, g, []environment.Resource{r}, "case", "instance", "after")
	if hits != 1 || len(out) != 1 || out[0].Error == "" {
		t.Fatal("missing runtime port silently fell back")
	}
}

func TestDiskMetricsQueriesClientGroupUsingBorrowedCLI(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte("dingofs_disk_cache_0_used_bytes: 42\n"))
	}))
	defer server.Close()
	host, port, _ := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	binary := filepath.Join(t.TempDir(), "dingo")
	raw := fmt.Sprintf(`{"error":{"code":0},"result":{"members":[{"member_id":"actual-member","ip":"%s","port":%s,"state":1,"weight":1,"group_name":"actual-group"}]}}`, host, port)
	script := "#!/bin/sh\n[ \"$7\" = actual-group ] || exit 4\nprintf '%s\\n' '" + raw + "'\n"
	if err := os.WriteFile(binary, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	cfg := environment.Config{CacheGroups: map[string]cachegroup.Spec{"actual-group": {Name: "actual-group", DingoBinary: binary}}}
	g := environment.GroupSpec{Mode: "managed", MDS: []string{"127.0.0.1:1"}, Clients: []environment.ClientSpec{{Role: "client1", Profile: "p"}}, Profiles: map[string]environment.ProfileSpec{"p": {CacheGroup: "actual-group"}}}
	r := environment.Resource{Role: "client1", Host: host, CacheGroup: "actual-group", ConfigFile: &configfile.Snapshot{Flags: map[string]string{"cache_store": "disk", "vfs_dummy_server_port": port}}}
	out := collectCaseDiskMetrics(context.Background(), cfg, g, []environment.Resource{r}, "case", "instance", "before")
	if hits != 2 || len(out) != 2 || out[1].Error != "" || out[1].MemberID != "actual-member" || out[1].GroupName != "actual-group" {
		t.Fatalf("hits=%d out=%+v", hits, out)
	}
}
