package posix

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestClearLocalCacheViaAPIRestoresFlagsAndConfirmsZero(t *testing.T) {
	var mu sync.Mutex
	expire, interval, used := uint64(259200), uint64(1000), uint64(65536)
	mux := http.NewServeMux()
	mux.HandleFunc("/flags/cache_expire_s", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.UserAgent(), "curl/") {
			fmt.Fprint(w, "<html><style>table.gridtable { color:#333333; }</style><body>HTML flags</body></html>")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if v := r.URL.Query().Get("setvalue"); v != "" {
			n, _ := strconv.ParseUint(v, 10, 64)
			expire = n
		}
		fmt.Fprintf(w, "Name | Value | Description | Defined At\ncache_expire_s (R) | %d (default:259200) | expire time | cache_manager.cc\n", expire)
	})
	mux.HandleFunc("/flags/cache_cleanup_expire_interval_ms", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.UserAgent(), "curl/") {
			fmt.Fprint(w, "<html><body>HTML flags</body></html>")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if v := r.URL.Query().Get("setvalue"); v != "" {
			n, _ := strconv.ParseUint(v, 10, 64)
			interval = n
		}
		fmt.Fprintf(w, "Name | Value | Description | Defined At\ncache_cleanup_expire_interval_ms (R) | %d (default:1000) | interval | cache_manager.cc\n", interval)
	})
	mux.HandleFunc("/vars/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if expire == 1 && interval == 10 {
			used = 0
		}
		fmt.Fprintf(w, "dingofs_disk_cache_0_used_bytes : %d\n", used)
	})
	server := &http.Server{Handler: mux}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	go server.Serve(listener)
	port := listener.Addr().(*net.TCPAddr).Port
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	got, err := ClearLocalCacheViaAPI(ctx, port)
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if !got.Expired() || got.OriginalExpireS != 259200 || got.OriginalIntervalMS != 1000 || got.BeforeBytes != 65536 || got.AfterBytes != 0 || !got.FlagsRestored || expire != 259200 || interval != 1000 {
		t.Fatalf("result=%+v flags=%d,%d", got, expire, interval)
	}
}

func TestClearLocalCacheViaAPIRejectsMissingUsageAndRestoresFlags(t *testing.T) {
	var mu sync.Mutex
	expire, interval := uint64(259200), uint64(1000)
	mux := http.NewServeMux()
	mux.HandleFunc("/flags/cache_expire_s", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if v := r.URL.Query().Get("setvalue"); v != "" {
			expire, _ = strconv.ParseUint(v, 10, 64)
		}
		fmt.Fprintf(w, "cache_expire_s : %d", expire)
	})
	mux.HandleFunc("/flags/cache_cleanup_expire_interval_ms", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if v := r.URL.Query().Get("setvalue"); v != "" {
			interval, _ = strconv.ParseUint(v, 10, 64)
		}
		fmt.Fprintf(w, "cache_cleanup_expire_interval_ms : %d", interval)
	})
	mux.HandleFunc("/vars/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "other_metric : 0") })
	server := &http.Server{Handler: mux}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	go server.Serve(listener)
	_, err = ClearLocalCacheViaAPI(context.Background(), listener.Addr().(*net.TCPAddr).Port)
	if err == nil || !strings.Contains(err.Error(), "used_bytes") {
		t.Fatalf("missing metric accepted: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if expire != 259200 || interval != 1000 {
		t.Fatalf("flags not restored: %d,%d", expire, interval)
	}
}

func TestClearLocalCacheRestoresAfterPartialChange(t *testing.T) {
	for _, fault := range []string{"ignored", "usage", "cancel", "restore"} {
		t.Run(fault, func(t *testing.T) {
			var mu sync.Mutex
			expire, interval := "250", "900"
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				v := r.URL.Query().Get("setvalue")
				switch r.URL.Path {
				case "/flags/cache_expire_s":
					if v != "" && !(fault == "restore" && v == "250") {
						expire = v
					}
					fmt.Fprint(w, expire)
				case "/flags/cache_cleanup_expire_interval_ms":
					if v != "" && fault != "ignored" {
						interval = v
					}
					fmt.Fprint(w, interval)
				default:
					if expire == "1" {
						if fault == "cancel" {
							cancel()
						}
						if fault == "usage" {
							http.Error(w, "usage missing", 500)
							return
						}
						fmt.Fprintln(w, "dingofs_disk_cache_0_used_bytes: 0")
						return
					}
					fmt.Fprintln(w, "dingofs_disk_cache_0_used_bytes: 1024")
				}
			}))
			defer srv.Close()
			got, err := ClearLocalCacheViaAPI(ctx, srv.Listener.Addr().(*net.TCPAddr).Port)
			mu.Lock()
			defer mu.Unlock()
			if err == nil || got.Expired() || got.FlagsRestored != (fault != "restore") || interval != "900" || (fault != "restore" && expire != "250") {
				t.Fatalf("err=%v evidence=%+v actual=%s,%s", err, got, expire, interval)
			}
		})
	}
}
