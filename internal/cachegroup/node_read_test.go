package cachegroup

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

const nodeBackendMetrics = `dingofs_block_read_block_bps_total_count: 65536
dingofs_block_read_block_qps_total_count: 1
dingofs_block_read_block_eps_total_count: 0
`

func TestBlockCacheNodeReadPerDisk(t *testing.T) {
	const hits = "dingofs_disk_cache_0_cache_hits: 4\ndingofs_disk_cache_1_cache_hits: 2\n"
	const misses = "dingofs_disk_cache_0_cache_misses: 1\ndingofs_disk_cache_1_cache_misses: 0\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/vars/dingofs_disk_cache_*_cache_hits":
			fmt.Fprint(w, hits)
		case "/vars/dingofs_disk_cache_*_cache_misses":
			fmt.Fprint(w, misses)
		case "/vars/*block_read_block*":
			fmt.Fprint(w, nodeBackendMetrics)
		default:
			t.Errorf("unexpected query %s", req.URL.Path)
		}
	}))
	defer srv.Close()
	host, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	n, _ := strconv.Atoi(port)
	r := NodeResource{SessionID: "s", MemberID: "m", StartToken: "t", Node: Node{ListenIP: host, ListenPort: n}}
	r.DiskLayout.Directories = make([]DiskDirectory, 2)
	s, err := readNodeSnapshot(context.Background(), r, "main-1c98d6ee1 [local]")
	if err != nil || s.Hits != 6 || s.Misses != 1 || s.GetBytes != 65536 || len(s.Disks) != 2 {
		t.Fatal(s, err)
	}
	for _, raw := range []string{hits + misses, hits + nodeBackendMetrics, nodeBackendMetrics + hits + misses + hits,
		nodeBackendMetrics + hits + misses + "dingofs_disk_cache_2_cache_hits: 0\n",
		nodeBackendMetrics + strings.Replace(hits, ": 4", ": 18446744073709551615", 1) + misses} {
		if _, err := parseNodeRead([]byte(raw), 2); err == nil {
			t.Fatalf("invalid per-disk counters accepted: %s", raw)
		}
	}
	after := s
	after.Disks = []DiskReadCounters{{Hits: 0, Misses: 1}, {Hits: 7}}
	after.Hits = 7
	if got := EvaluateNodeRead("warm", s, s, after, 65536); got.Status != "INCONCLUSIVE" {
		t.Fatalf("aggregate concealed a counter reset: %+v", got)
	}
}

func TestNodeReadBoundedQueriesAndStrictParsing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/vars/dingofs_cache_hit_count":
			fmt.Fprintln(w, "dingofs_cache_hit_count: 4")
		case "/vars/dingofs_cache_miss_count":
			fmt.Fprintln(w, "dingofs_cache_miss_count: 1")
		case "/vars/*block_read_block*":
			fmt.Fprint(w, nodeBackendMetrics)
		default:
			t.Errorf("unexpected query %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	host, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	n, _ := strconv.Atoi(port)
	r := NodeResource{SessionID: "s", MemberID: "m", StartToken: "t", Node: Node{ListenIP: host, ListenPort: n}}
	s, err := readNodeSnapshot(context.Background(), r, "v1")
	if err != nil || s.StartToken != "t" || s.Hits != 4 || s.Misses != 1 || s.GetBytes != 65536 || s.GetRequests != 1 || s.Errors != 0 {
		t.Fatal(s, err)
	}
	valid := nodeBackendMetrics + "dingofs_cache_hit_count: 4\ndingofs_cache_miss_count: 1\n"
	for _, raw := range []string{nodeBackendMetrics, valid + valid, strings.Replace(valid, "65536", "-1", 1), strings.Replace(valid, "dingofs_cache_hit_count", "dingofs_remote_cache_hit_count", 1)} {
		if _, err := parseNodeRead([]byte(raw), 0); err == nil {
			t.Fatal("invalid or client-only metric accepted")
		}
	}
}
func TestNodeReadRequiresBothMissAndOriginThenHitWithoutOrigin(t *testing.T) {
	base := NodeReadSnapshot{SessionID: "s", MemberID: "m", StartToken: "process", Version: "v1"}
	cold := base
	cold.Misses, cold.GetBytes, cold.GetRequests = 1, 65536, 1
	warm := cold
	warm.Hits++
	for _, tc := range []struct {
		kind, phase, want string
		q, a, b           NodeReadSnapshot
	}{
		{"cold", "cold", "PASS", base, base, cold},
		{"warm", "warm", "PASS", cold, cold, warm},
		{"mixed-cold", "cold", "FAIL", base, base, warm},
		{"mixed-refetch", "refetch", "PASS", base, base, warm},
		{"refetch-partial", "refetch", "FAIL", base, base, warm},
		{"refetch-no-get", "refetch", "FAIL", cold, cold, warm},
		{"refetch-no-miss", "refetch", "FAIL", base, base, warm},
		{"miss-only", "cold", "FAIL", base, base, cold},
		{"get-only", "cold", "FAIL", base, base, cold},
		{"partial", "cold", "FAIL", base, base, cold},
		{"reset", "warm", "INCONCLUSIVE", cold, cold, base},
		{"noise", "warm", "INCONCLUSIVE", base, cold, warm},
		{"identity", "warm", "INCONCLUSIVE", cold, cold, warm},
		{"error", "warm", "FAIL", cold, cold, warm},
		{"fallback", "warm", "FAIL", cold, cold, warm},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			switch tc.kind {
			case "miss-only":
				tc.b.GetRequests, tc.b.GetBytes = 0, 0
			case "get-only", "refetch-no-miss":
				tc.b.Misses = 0
			case "partial", "refetch-partial":
				tc.b.GetBytes--
			case "identity":
				tc.b.StartToken = "new"
			case "error":
				tc.b.Errors++
			case "fallback":
				tc.b.GetRequests++
			}
			got := EvaluateNodeRead(tc.phase, tc.q, tc.a, tc.b, 65536)
			if got.Status != tc.want {
				t.Fatalf("want %s got %+v", tc.want, got)
			}
		})
	}
}
