package runner

import (
	"dingofs-test/internal/executor"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbeClientCacheMetricsChecksIdentityAndCounters(t *testing.T) {
	for _, tc := range []struct {
		name, mount, source, counters, wantError string
	}{
		{"ready", "/mnt/test", "DingoFS:testfs", "dingofs_disk_cache_group_load_total_bytes : 4\n", ""},
		{"wrong mount", "/mnt/other", "DingoFS:testfs", "", "does not identify mount"},
		{"wrong filesystem", "/mnt/test", "DingoFS:other", "", "does not identify filesystem"},
		{"missing counter", "/mnt/test", "DingoFS:testfs", "", "required cache metric"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := http.NewServeMux()
			handler.HandleFunc("/ClientStatService", func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, "<br>mountpoint: /mnt/test<br><h3>FS </h3>id: 1<br>name: testfs<br>")
			})
			handler.HandleFunc("/vars", func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, "dingo_version : main\ndingofs_remote_cache_cluster_range_total_bytes : 123\ndingofs_remote_cache_hit_count : 2\ndingofs_remote_cache_miss_count : 3\n", tc.counters)
			})
			server := httptest.NewServer(handler)
			defer server.Close()
			snapshot, err := probeClientCacheMetrics(t.Context(), strings.TrimPrefix(server.URL, "http://"), tc.mount, executor.Identity{Source: tc.source, MountID: 1})
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("got %v, want %q", err, tc.wantError)
				}
				return
			}
			if err != nil || snapshot.Counters.RemoteBytes != 123 || snapshot.Counters.LocalBytes != 4 {
				t.Fatalf("got %+v, %v", snapshot, err)
			}
		})
	}
}

func TestRemoteOnlyCacheFlags(t *testing.T) {
	const flags = "cache_store (R) | none (default: disk) | description\nenable_cache | false\nenable_stage | true\nfill_group_cache | true\ncache_group | test-group (default:)\n"
	for _, tc := range []struct{ name, body, want string }{
		{"remote-only", flags, ""},
		{"local", strings.Replace(flags, "none (default: disk)", "disk", 1), "cache_store=disk"},
		{"enabled", strings.Replace(flags, "enable_cache | false", "enable_cache | true", 1), "enable_cache=true"},
		{"missing", strings.Replace(flags, "enable_cache | false\n", "", 1), "enable_cache missing"},
		{"no group", strings.Replace(flags, "test-group (default:)", "(default:)", 1), "cache_group is empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := remoteOnlyCacheFlags([]byte(tc.body))
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %s", err, tc.want)
			}
		})
	}
}
