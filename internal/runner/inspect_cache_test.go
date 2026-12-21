package runner

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"dingofs-test/internal/executor"
)

func TestInspectAttachedCache(t *testing.T) {
	for _, tc := range []struct{ name, flags, mount, state, group string }{
		{"enabled", "cache_group | shared (default:) | description", "/m", "enabled", "shared"},
		{"disabled", "cache_group |   | description", "/m", "disabled", ""},
		{"missing", "enable_cache | false", "/m", "unknown", ""},
		{"duplicate", "cache_group | shared\ncache_group | other", "/m", "unknown", ""},
		{"untrusted", "cache_group | bad/group", "/m", "unknown", ""},
		{"unbound", "cache_group | shared", "/other", "unknown", ""},
		{"truncated", "cache_group |", "/m", "unknown", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/ClientStatService", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, "<br>mountpoint: /m<br>mds_addr: 10.1.1.1:7000<br>name: testfs<br>")
			})
			mux.HandleFunc("/flags", func(w http.ResponseWriter, r *http.Request) {
				if tc.mount != "/m" {
					t.Error("read flags for an unrelated client")
				}
				fmt.Fprintln(w, "mds_addrs (R) | 10.1.1.1:7000,10.1.1.2:7000 (default:localhost:1234) | addresses")
				fmt.Fprintln(w, "storage_secret | private-value")
				fmt.Fprintln(w, tc.flags)
			})
			s := httptest.NewServer(mux)
			defer s.Close()
			host, port, _ := net.SplitHostPort(s.Listener.Addr().String())
			n, _ := strconv.Atoi(port)
			got := inspectAttachedCache(t.Context(), "test@"+host, n, tc.mount, executor.Identity{Source: "DingoFS:testfs"})
			if got.RemoteCache != tc.state || got.CacheGroup != tc.group || strings.Contains(fmt.Sprint(got), "private-value") {
				t.Fatal(got)
			}
			if tc.state == "unknown" && got.CacheNote == "" {
				t.Fatal("missing diagnostic")
			}
			if tc.state != "unknown" && (got.MDS != "10.1.1.1:7000" || len(got.MDSAddresses) != 2) {
				t.Fatal(got)
			}
		})
	}
}
