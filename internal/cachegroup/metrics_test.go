package cachegroup

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCollectDiskMetricsPreservesIdentityAndRaw(t *testing.T) {
	raw := "dingofs_disk_cache_0_used_bytes: 42\ndingofs_disk_cache_0_cache_full: 0\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/vars/*disk_cache*" || r.Header.Get("Accept") != "text/plain" || !strings.HasPrefix(r.UserAgent(), "curl/") {
			t.Errorf("wrong request: %s", r.URL.Path)
		}
		w.Write([]byte(raw))
	}))
	defer server.Close()
	e := CollectDiskMetrics(context.Background(), MetricsEvidence{Endpoint: strings.TrimPrefix(server.URL, "http://"), MemberID: "member", GroupName: "own-group", CaseID: "case", Phase: "after", PID: 42, StartToken: "token"})
	if e.Error != "" || e.Raw != raw || e.MemberID != "member" || e.GroupName != "own-group" || e.CaseID != "case" || e.Phase != "after" || e.PID != 42 || e.StartToken != "token" || e.CapturedAt.IsZero() {
		t.Fatalf("%+v", e)
	}
}
func TestCollectDiskMetricsRejectsInvalidEvidence(t *testing.T) {
	for _, raw := range []string{"<html>metrics</html>", "", strings.Repeat("x", 65537)} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(raw)) }))
		e := CollectDiskMetrics(context.Background(), MetricsEvidence{Endpoint: strings.TrimPrefix(server.URL, "http://")})
		server.Close()
		if e.Error == "" {
			t.Fatal("invalid metrics accepted")
		}
	}
	targetHits := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { targetHits++ }))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 302) }))
	defer redirect.Close()
	e := CollectDiskMetrics(context.Background(), MetricsEvidence{Endpoint: strings.TrimPrefix(redirect.URL, "http://")})
	if e.Error == "" || targetHits != 0 {
		t.Fatal("redirect followed")
	}
}
