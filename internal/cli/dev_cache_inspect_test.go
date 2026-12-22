package cli

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/config"
	"dingofs-test/internal/runner"
)

func TestInspectGroupBinding(t *testing.T) {
	info := config.DevModes{IntegrationMDS: []string{"entry:123"}, DingoBinary: "/bin/dingo", CacheGroups: map[string][]string{"shared": {"a", "b"}}}
	mount := func(role, mds string) mountInspection {
		return mountInspection{Role: role, AttachedCache: runner.AttachedCache{RemoteCache: "enabled", MDS: "current:123", MDSAddresses: []string{"current:123", mds}, CacheGroup: "shared"}}
	}
	r := inspection{Mounts: []mountInspection{mount("client1", "entry:123"), mount("client2", "entry:123"), mount("client3", "other:123")}}
	calls := 0
	query := func(_ context.Context, spec cachegroup.Spec, mds string, global bool) (cachegroup.Snapshot, error) {
		calls++
		if mds != "entry:123" || global || spec.Name != "shared" {
			t.Fatal("unexpected query")
		}
		return cachegroup.Snapshot{Members: []cachegroup.Member{{Endpoint: "a", State: 1, Weight: 100}, {Endpoint: "b", State: 1, Weight: 100}}}, nil
	}
	r.inspectGroups(t.Context(), info, true, query)
	if calls != 1 || len(r.Groups) != 1 || r.Groups[0].Status != "READY" || !slices.Equal(r.Groups[0].Clients, []string{"client1", "client2"}) || r.Mounts[2].CacheNote == "" {
		t.Fatal(r)
	}
	var offline inspection
	offline.inspectGroups(t.Context(), info, false, query)
	if calls != 1 || offline.Groups[0].Status != "declared" || len(offline.Groups[0].Members) != 0 {
		t.Fatal(offline)
	}
	var failed inspection
	failed.inspectGroups(t.Context(), info, true, func(context.Context, cachegroup.Spec, string, bool) (cachegroup.Snapshot, error) {
		return cachegroup.Snapshot{}, errors.New("secret stderr")
	})
	raw, _ := json.Marshal(failed)
	if failed.Groups[0].Status != "UNKNOWN" || strings.Contains(string(raw), "secret") {
		t.Fatal(string(raw))
	}
}
func TestInspectMemberDrift(t *testing.T) {
	g := inspectedGroup{Expected: []string{"a", "b", "c"}}
	g.evaluate([]cachegroup.Member{{Endpoint: "a", State: 3}, {Endpoint: "b", State: 1, Weight: 0}, {Endpoint: "d", State: 1, Weight: 100}})
	if g.Status != "DEGRADED" || !slices.Equal(g.Missing, []string{"c"}) || g.Members[0].Status != "OFFLINE" || g.Members[1].Status != "NO_WEIGHT" || !g.Members[2].Unexpected {
		t.Fatal(g)
	}
}

func TestDevInspectOfflineCache(t *testing.T) {
	attachedWorkspace(t)
	raw := devQuery(t, "environments inspect 40-dingofs-DingoStore --offline --format json", 0)
	var r inspection
	if err := json.Unmarshal([]byte(raw), &r); err != nil || len(r.Groups) != 1 || r.Groups[0].Name != "client-gn-auto" || len(r.Groups[0].Expected) != 3 || r.Mounts[0].RemoteCache != "unknown" || len(r.Groups[0].Clients) > 0 {
		t.Fatal(raw)
	}
}

func TestInspectQueryLoginSelection(t *testing.T) {
	attachedWorkspace(t)
	raw := devQuery(t, "environments inspect 40-dingofs-DingoStore --offline --query-host node40-sunjj --format json", 0)
	var got inspection
	if err := json.Unmarshal([]byte(raw), &got); err != nil || got.QueryHost != "node40-sunjj" || strings.Contains(raw, "@") || len(got.Mounts) == 0 || got.Mounts[0].Host != "node40" {
		t.Fatalf("query login changed default mounts: %v", err)
	}
}
