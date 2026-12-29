package runner

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
)

func TestReaderRenameBoundary(t *testing.T) {
	const id = "meta.directory_tree_rename_visibility"
	zero := 0
	g := environment.GroupSpec{Mode: "managed", ConsistencyContract: "final-consistency", Profiles: map[string]environment.ProfileSpec{
		"disabled": {DentryCacheTTLS: &zero},
	}}
	for _, tc := range []struct {
		profile, override, snapshot, source string
		want                                int
	}{
		{"", "", "", "default", 11},
		{"", "6", "", "override", 7},
		{"disabled", "6", "", "profile", 1},
		{"disabled", "6", "3600", "config", 3601},
		{"", "", "0", "config", 1},
		{"", "", "-1", "", 0},
		{"", "", "3601", "", 0},
		{"", "invalid", "", "", 0},
	} {
		client := environment.ClientSpec{Profile: tc.profile}
		if tc.override != "" {
			client.OverrideFlags = map[string]string{cases.DentryTTLFlag: tc.override}
		}
		reader := environment.Resource{}
		if tc.snapshot != "" {
			reader.ConfigFile = &configfile.Snapshot{Flags: map[string]string{cases.DentryTTLFlag: tc.snapshot}}
		}
		b, err := readerCacheBoundaries(t.Context(), id, g, client, reader)
		if tc.want == 0 {
			if err == nil {
				t.Errorf("accepted invalid TTL for %+v", tc)
			}
		} else if err != nil || len(b) != 1 || b[0].WindowS != tc.want || b[0].TTLS != tc.want-1 || b[0].Source != tc.source {
			t.Errorf("%+v: boundary=%+v err=%v", tc, b, err)
		}
	}
}

func TestAttachedReaderRenameBoundary(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ClientStatService":
			fmt.Fprint(w, ">mountpoint: /reader<br>>name: demo<br>")
		case "/flags":
			fmt.Fprintln(w, cases.DentryTTLFlag+" (R) | 3 (default:10) |")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	host, port, _ := net.SplitHostPort(server.Listener.Addr().String())
	n, _ := strconv.Atoi(port)
	client := environment.ClientSpec{Host: "tester@" + host, CacheMetricsPort: n}
	reader := environment.Resource{Path: "/reader", Identity: executor.Identity{Source: "DingoFS:demo"}, ConfigFile: &configfile.Snapshot{Flags: map[string]string{cases.DentryTTLFlag: "9"}}}
	g := environment.GroupSpec{Mode: "attached", ConsistencyContract: "final-consistency"}
	const id = "meta.batch_namespace_visibility"
	b, err := readerCacheBoundaries(t.Context(), id, g, client, reader)
	if err != nil || len(b) != 1 || b[0].Source != "runtime" || b[0].WindowS != 4 {
		t.Fatalf("boundary=%+v err=%v", b, err)
	}
	reader.Path = "/wrong"
	if _, err = readerCacheBoundaries(t.Context(), id, g, client, reader); err == nil {
		t.Fatal("accepted TTL from an unrelated mount")
	}
	if b, err = readerCacheBoundaries(t.Context(), "data.close_to_open_visibility", g, client, reader); b != nil || err != nil {
		t.Fatalf("unrelated case used TTL: %+v %v", b, err)
	}
}

func TestReaderCacheBoundariesByRoleAndFlag(t *testing.T) {
	for _, seconds := range []int{0, 5, 10, 30} {
		g := environment.GroupSpec{Mode: "managed", Profiles: map[string]environment.ProfileSpec{
			"reader": {InodeAttrTTLS: &seconds, ChunkFreshTimeS: &seconds},
		}}
		for _, role := range []string{"client2", "client3"} {
			client := environment.ClientSpec{Role: role, Profile: "reader", OverrideFlags: map[string]string{
				cases.ChunkTTLFlag: "35", cases.DentryTTLFlag: "6", cases.InodeTTLFlag: "20",
			}}
			b, err := readerCacheBoundaries(t.Context(), "data.chunk_cache_matrix", g, client, environment.Resource{})
			if err != nil || len(b) != 1 || b[0] != cases.NewCacheBoundary(role, cases.ChunkTTLFlag, seconds, "profile") || b[0].WindowS != seconds+1 {
				t.Fatalf("chunk ttl=%d: %+v %v", seconds, b, err)
			}
			b, err = readerCacheBoundaries(t.Context(), "meta.remote_metadata_matrix", g, client, environment.Resource{})
			if role == "client3" {
				if err != nil || len(b) != 0 {
					t.Fatalf("unbound reader affected metadata matrix: %+v %v", b, err)
				}
				continue
			}
			if err != nil || len(b) != 4 || b[2].Flag != cases.FuseAttrFlag || b[3].Flag != cases.FuseEntryFlag || b[0].Flag != cases.InodeTTLFlag || b[0].WindowS != seconds || b[1].Flag != cases.DentryTTLFlag || b[1].WindowS != 7 {
				t.Fatalf("mixed ttl=%d: %+v %v", seconds, b, err)
			}
		}
	}
}

func TestReaderCacheInvalidSnapshot(t *testing.T) {
	for id, flag := range map[string]string{"data.chunk_cache_matrix": cases.ChunkTTLFlag, "metadata.ctime_cross_client": cases.InodeTTLFlag} {
		for _, value := range []string{"", "bad", "-1", "3601"} {
			reader := environment.Resource{ConfigFile: &configfile.Snapshot{Flags: map[string]string{flag: value}}}
			if _, err := readerCacheBoundaries(t.Context(), id, environment.GroupSpec{Mode: "attached"}, environment.ClientSpec{Role: "client2"}, reader); err == nil {
				t.Fatalf("accepted %s=%q", flag, value)
			}
		}
	}
}

func TestReaderCacheBoundaryUsesMatchingLaunch(t *testing.T) {
	g := environment.GroupSpec{Mode: "managed"}
	c := environment.ClientSpec{Role: "client3"}
	reader := environment.Resource{PID: 34, StartToken: "current", Launch: &executor.LaunchProof{PID: 34, Token: "current", Observed: map[string]string{cases.ChunkTTLFlag: "5"}},
		ConfigFile: &configfile.Snapshot{Flags: map[string]string{cases.ChunkTTLFlag: "10"}}}
	for _, tc := range []struct {
		pid           int
		token, source string
		seconds       int
	}{
		{34, "current", "launch", 6}, {34, "earlier", "config", 11}, {35, "current", "config", 11},
	} {
		reader.Launch.PID, reader.Launch.Token = tc.pid, tc.token
		b, err := readerCacheBoundaries(t.Context(), "data.chunk_cache_matrix", g, c, reader)
		if err != nil || len(b) != 1 || b[0].Source != tc.source || b[0].WindowS != tc.seconds {
			t.Fatalf("%+v: %v %v", tc, b, err)
		}
	}
}
