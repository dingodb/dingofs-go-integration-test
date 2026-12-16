package runner

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"dingofs-test/internal/report"
)

func TestProbeMDSVersions(t *testing.T) {
	var calls atomic.Int32
	serve := func(reply string) string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			if r.Method != "GET" || r.RequestURI != "/vars/dingo_version" ||
				r.Header.Get("Accept") != "text/plain" || r.UserAgent() != "curl/8.0" {
				t.Errorf("unexpected MDS request %s %s", r.Method, r.RequestURI)
			}
			io.WriteString(w, reply)
		}))
		t.Cleanup(s.Close)
		return s.Listener.Addr().String()
	}
	a := serve("dingo_version : \"main-1c98d6ee1\"\n")
	b := serve("dingo_version: release/2.0-beta+4-dirty\n")
	in := []string{b, a, b, "private-token@" + a, "http://" + a, a + "/other"}
	got := probeMDSVersions(t.Context(), in)
	if calls.Load() != 2 || len(got) != 2 || got[0].Target >= got[1].Target {
		t.Fatalf("expected one sorted record per endpoint, got %v (%d requests)", got, calls.Load())
	}
	versions := map[string]string{a: "main-1c98d6ee1", b: "release/2.0-beta+4-dirty"}
	for _, v := range got {
		if v.Component != "mds" || v.Source != "MDS 指标" || v.Version != versions[v.Target] {
			t.Fatalf("unexpected record %+v", v)
		}
	}
	if !slices.Equal(in[:3], []string{b, a, b}) {
		t.Fatal("the probe modified the configured endpoints")
	}
}

func TestProbeMDSVersionsUnavailable(t *testing.T) {
	for _, tc := range []struct {
		name string
		code int
		body string
	}{
		{"status", 500, "dingo_version: confidential"},
		{"redirect", 302, ""},
		{"wrong-key", 200, "other_version: main"},
		{"duplicate", 200, "dingo_version: first\ndingo_version: second"},
		{"empty", 200, `dingo_version: ""`},
		{"malformed", 200, `dingo_version: "bad`},
		{"sensitive", 200, `dingo_version: https://user:token@host`},
		{"oversized", 200, "dingo_version: main" + strings.Repeat(" ", 1024)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/vars/dingo_version" {
					t.Error("redirect followed")
					return
				}
				w.Header().Set("Location", "/other")
				w.WriteHeader(tc.code)
				io.WriteString(w, tc.body)
			}))
			defer s.Close()
			address := s.Listener.Addr().String()
			got := probeMDSVersions(t.Context(), []string{address})
			want := report.VersionEvidence{Component: "mds", Target: address, Source: "MDS 指标未采集"}
			if len(got) != 1 || got[0] != want {
				t.Fatalf("expected an unavailable record, got %+v", got)
			}
		})
	}
}

func TestProbeMDSVersionsCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer s.Close()
	start := time.Now()
	got := probeMDSVersions(ctx, []string{s.Listener.Addr().String()})
	if len(got) != 1 || got[0].Version != "" || time.Since(start) >= time.Second {
		t.Fatalf("did not honor the parent deadline, got %+v", got)
	}
}

func TestValidMDSTarget(t *testing.T) {
	for _, address := range []string{"mds-1.cluster.local:26900", "[::1]:26900", "127.0.0.1:26900"} {
		if !validMDSTarget(address) {
			t.Errorf("rejected %s", address)
		}
	}
	for _, address := range []string{"", ":80", "host:-1", "host:0", "host:65536", "host:port", "host@name:80",
		"host#tag:80", "host?token:80", "[::1%name]:80", "host\n:80", "0.0.0.0:80", "999.1.1.1:80"} {
		if validMDSTarget(address) {
			t.Errorf("accepted %q", address)
		}
	}
}
