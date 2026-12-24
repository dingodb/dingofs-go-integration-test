package cachegroup

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestClientCacheMatrix owns a single member. Never change a borrowed group's
// flags or lifecycle to force expiration or simulate an offline group.
func TestClientCacheMatrix(t *testing.T) {
	h := readBoundaryHost(t, "DINGO_MATRIX_CACHE_CONFIG")
	script := os.Getenv("DINGO_MATRIX_SCRIPT")
	if !cleanAbsolute(script) {
		t.Fatal("set DINGO_MATRIX_SCRIPT to the absolute isolated.py path")
	}
	for _, mode := range []string{"ratio", "expiry", "offline"} {
		t.Run(mode, func(t *testing.T) {
			s := h.open(t, 1, func(o *SessionOptions) {
				o.Timeout = 150 * time.Second
				o.CleanupTimeout = 4 * time.Minute
				if mode == "ratio" {
					o.DiskLayout.Directories = []DiskDirectory{{Index: 0, CapacityBytes: 10240}, {Index: 1, CapacityBytes: 20480}}
				}
				if mode == "expiry" {
					o.Pool.OverrideFlags = map[string]map[string]string{"member1": {"cache_expire_s": "5", "cache_cleanup_expire_interval_ms": "500"}}
				}
			})
			if err := s.Start(t.Context(), "member1"); err != nil {
				t.Fatal(err)
			}
			checkGroupSize(t, s, 1)
			if mode == "offline" {
				if err := s.Kill(t.Context(), "member1"); err != nil {
					t.Fatal(err)
				}
				zero, one, offline, yes := 0, 1, 3, true
				if _, err := s.Wait(t.Context(), Expectation{Count: &one, OnlineCount: &zero, Members: map[string]MemberExpectation{"member1": {State: &offline, InGroup: &yes}}}); err != nil {
					t.Fatal(err)
				}
			}
			r := s.Evidence().Resources[0]
			cmd := exec.CommandContext(t.Context(), "python3", "-B", script, mode, r.GroupName, strings.Join(h.MDS, ","), r.Directory)
			out, err := cmd.CombinedOutput()
			t.Logf("%s", out)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
