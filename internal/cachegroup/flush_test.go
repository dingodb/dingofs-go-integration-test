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

func TestFlushHTTPQueriesAndBounds(t *testing.T) {
	for _, kind := range []string{"valid", "html", "oversized", "status", "redirect"} {
		t.Run(kind, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Accept") != "text/plain" || !strings.HasPrefix(r.UserAgent(), "curl/") {
					t.Error("text metrics negotiation missing")
				}
				switch kind {
				case "html":
					fmt.Fprint(w, "<html>vars</html>")
					return
				case "oversized":
					fmt.Fprint(w, strings.Repeat("x", 65537))
					return
				case "status":
					w.WriteHeader(503)
					return
				case "redirect":
					http.Redirect(w, r, "/other", 302)
					return
				}
				for _, line := range strings.Split(strings.TrimSpace(flushMetrics), "\n") {
					match := false
					switch r.URL.Path {
					case "/vars/dingo_version":
						match = strings.HasPrefix(line, "dingo_version:")
					case "/vars/*block_write_block*":
						match = strings.Contains(line, "block_write_block")
					case "/vars/*put*":
						match = strings.Contains(line, "put")
					case "/vars/*stage_blocks*":
						match = strings.Contains(line, "stage_blocks")
					default:
						t.Errorf("unbounded/unexpected query %s", r.URL.Path)
					}
					if match {
						fmt.Fprintln(w, line)
					}
				}
			}))
			defer server.Close()
			host, port, _ := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
			p, _ := strconv.Atoi(port)
			s, err := readFlush(context.Background(), NodeResource{SessionID: "s", MemberID: "m", StartToken: "p", Node: Node{ListenIP: host, ListenPort: p}}, "main:f018b8dc2")
			if kind != "valid" {
				if err == nil {
					t.Fatal("invalid HTTP observation accepted")
				}
				return
			}
			if err != nil || s.SessionID != "s" || s.MemberID != "m" || s.StartToken != "p" || s.CapturedAt.IsZero() || !s.Drained() {
				t.Fatalf("%+v %v", s, err)
			}
		})
	}
}

const flushMetrics = `dingo_version: main, ci/cd build-main:f018b8dc2 + relwithdebinfo
dingofs_block_write_block_bps_total_count: 0
dingofs_block_write_block_qps_total_count: 0
dingofs_block_write_block_eps_total_count: 0
block_put_async_num: 0
block_put_sync_num: 0
dingofs_storage_pending_async_put: 0
dingofs_storage_num_async_put: 0
dingofs_disk_cache_0_stage_blocks: 0
`

func TestFlushStrictMetrics(t *testing.T) {
	if _, err := parseFlush([]byte(flushMetrics), 1); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(flushMetrics), "\n") {
		for _, raw := range []string{strings.Replace(flushMetrics, line+"\n", "", 1), flushMetrics + line + "\n"} {
			if _, err := parseFlush([]byte(raw), 1); err == nil {
				t.Fatalf("invalid accepted: %s", line)
			}
		}
	}
	if _, err := parseFlush([]byte(strings.Replace(flushMetrics, "stage_blocks: 0", "stage_blocks: -1", 1)), 1); err == nil {
		t.Fatal("negative gauge accepted")
	}
}

func TestFlushReactorUsesPersistentStageCoverage(t *testing.T) {
	raw := strings.ReplaceAll(flushMetrics, "dingofs_storage_pending_async_put: 0\n", "")
	raw = strings.ReplaceAll(raw, "dingofs_storage_num_async_put: 0\n", "")
	if _, err := parseFlush([]byte(raw), 1); err == nil {
		t.Fatal("missing queue metrics accepted without engine identification")
	}
	raw += "rpc_server_51252_dingofs_pb_blockcache_cache_service_put_count: 0\n"
	s, err := parseFlush([]byte(raw), 1)
	if err != nil || s.UploadModel != "reactor-stage" || s.QueueGaugesObserved {
		t.Fatalf("reactor contract: %+v %v", s, err)
	}
	s.SessionID, s.MemberID, s.StartToken = "session", "member", "process"
	for version, want := range map[string]string{"main-1c98d6ee1 [local]": "PASS", "main-1c98d6ee1f": "INCONCLUSIVE"} {
		s.Version = version
		after := s
		after.SuccessBytes += 65536
		after.SuccessRequests++
		if got := EvaluateFlush(s, after, 65536); got.Status != want {
			t.Errorf("%s: %s (%s)", version, got.Status, got.Reason)
		}
	}
}
func TestFlushVerdict(t *testing.T) {
	before, _ := parseFlush([]byte(flushMetrics), 1)
	before.SessionID, before.MemberID, before.StartToken = "session", "member", "process"
	for _, kind := range []string{"pass", "partial", "no-success", "stage", "inflight", "errors", "reset", "identity", "busy-baseline", "unknown-version"} {
		t.Run(kind, func(t *testing.T) {
			a, b := before, before
			b.StageBlocks = map[int]uint64{0: 0}
			b.SuccessBytes = 65536
			b.SuccessRequests = 1
			want := "PASS"
			switch kind {
			case "partial":
				b.SuccessBytes = 1
				want = "WAIT"
			case "no-success":
				b.SuccessRequests = 0
				want = "WAIT"
			case "stage":
				b.StageBlocks[0] = 1
				want = "WAIT"
			case "inflight":
				b.Async = 1
				want = "WAIT"
			case "errors":
				b.Errors = 1
				want = "FAIL"
			case "reset":
				a.SuccessBytes = 70000
				want = "INCONCLUSIVE"
			case "identity":
				b.StartToken = "new"
				want = "INCONCLUSIVE"
			case "busy-baseline":
				a.Pending = 1
				want = "INCONCLUSIVE"
			case "unknown-version":
				a.Version, b.Version = "unknown", "unknown"
				want = "INCONCLUSIVE"
			}
			got := EvaluateFlush(a, b, 65536)
			if got.Status != want {
				t.Fatalf("%+v want %s", got, want)
			}
		})
	}
}
