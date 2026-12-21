package cachegroup

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDiskUsageHTTPBoundedAndIdentified(t *testing.T) {
	for _, body := range []string{"dingofs_disk_cache_0_used_bytes: 42\n", strings.Repeat("x", 65537), "dingofs_disk_cache_1_used_bytes: 42\n"} {
		t.Run(strconv.Itoa(len(body)), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !strings.HasPrefix(r.UserAgent(), "curl/") || r.Header.Get("Accept") != "text/plain" {
					_, _ = w.Write([]byte("<html>brpc metrics UI</html>"))
					return
				}
				if r.URL.Path != "/vars/*disk_cache*" {
					t.Errorf("unexpected path %s", r.URL.Path)
				}
				_, _ = w.Write([]byte(body))
			}))
			defer server.Close()
			host, port, _ := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
			p, _ := strconv.Atoi(port)
			r := NodeResource{SessionID: "session", MemberID: "member", StartToken: "process", Node: Node{ListenIP: host, ListenPort: p}}
			s, err := readDiskUsage(context.Background(), r)
			if !strings.HasPrefix(body, "dingofs_disk_cache_0_used_bytes:") {
				if err == nil {
					t.Fatal("invalid response accepted")
				}
				return
			}
			if err != nil || s.SessionID != r.SessionID || s.MemberID != r.MemberID || s.StartToken != r.StartToken || s.CapturedAt.IsZero() || s.Bytes[0] != 42 || s.Raw != body || s.Endpoint == "" {
				t.Fatalf("snapshot=%+v err=%v", s, err)
			}
		})
	}
}

func TestDiskUsageStrictParsing(t *testing.T) {
	raw := []byte("dingofs_disk_cache_0_used_bytes: 42\ndingofs_disk_cache_1_used_bytes: 84\n")
	s, err := parseDiskUsage(raw, 2)
	if err != nil || s[0] != 42 || s[1] != 84 {
		t.Fatalf("%v %v", s, err)
	}
	for _, bad := range []string{"dingofs_disk_cache_0_used_bytes: 42", "dingofs_disk_cache_0_used_bytes: -1\ndingofs_disk_cache_1_used_bytes: 0", "dingofs_disk_cache_0_used_bytes: 18446744073709551616\ndingofs_disk_cache_1_used_bytes: 0", string(raw) + "dingofs_disk_cache_0_used_bytes: 42\n"} {
		if _, err := parseDiskUsage([]byte(bad), 2); err == nil {
			t.Fatalf("invalid metrics accepted: %s", bad)
		}
	}
}

func TestDiskUsageOwnerAndWindow(t *testing.T) {
	r := NodeResource{SessionID: "s", GroupName: "g", MemberID: "m", StartToken: "p", Node: Node{ListenIP: "127.0.0.1", ListenPort: 5001}}
	a := DiskUsageSnapshot{SessionID: "s", GroupName: "g", MemberID: "m", StartToken: "p", Endpoint: "127.0.0.1:5001", CapturedAt: time.Now(), Bytes: map[int]uint64{0: 42}}
	if err := validateUsageOwner(r, a); err != nil {
		t.Fatal(err)
	}
	b := a
	b.CapturedAt = a.CapturedAt.Add(time.Second)
	if !b.QuietSince(a) || a.Follows(a) || a.Follows(b) {
		t.Fatal("sample ordering")
	}
	for _, change := range []func(*DiskUsageSnapshot){
		func(u *DiskUsageSnapshot) { u.SessionID = "other" }, func(u *DiskUsageSnapshot) { u.GroupName = "other" },
		func(u *DiskUsageSnapshot) { u.MemberID = "other" }, func(u *DiskUsageSnapshot) { u.StartToken = "restarted" },
		func(u *DiskUsageSnapshot) { u.Endpoint = "other" }, func(u *DiskUsageSnapshot) { u.Bytes = map[int]uint64{1: 42} },
		func(u *DiskUsageSnapshot) { u.CapturedAt = time.Time{} },
	} {
		v := b
		change(&v)
		if validateUsageOwner(r, v) == nil || v.QuietSince(a) {
			t.Fatalf("accepted %+v", v)
		}
	}
}
