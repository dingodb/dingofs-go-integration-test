package cachegroup

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goodMembers = `{"error":{"code":0,"description":"success"},"result":{"members":[{"member_id":"a","group_name":"client-gn-auto","ip":"10.220.32.40","port":50020,"state":1,"weight":100,"locked":true},{"member_id":"b","group_name":"client-gn-auto","ip":"10.220.32.42","port":50022,"state":1,"weight":100}]}}`

func cacheSpec() Spec {
	return Spec{Name: "client-gn-auto", Ownership: "borrowed", DingoBinary: "/opt/dingo", ExpectedMembers: []string{"10.220.32.40:50020", "10.220.32.42:50022"}}
}

func TestMemberObservationRequiresExactOnlinePositiveWeightSet(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		ready     bool
	}{
		{"healthy locked members", goodMembers, true},
		{"missing member", strings.Replace(goodMembers, `,{"member_id":"b","group_name":"client-gn-auto","ip":"10.220.32.42","port":50022,"state":1,"weight":100}`, "", 1), false},
		{"unexpected endpoint", strings.Replace(goodMembers, `"10.220.32.42"`, `"10.220.32.41"`, 1), false},
		{"offline", strings.Replace(goodMembers, `"state":1`, `"state":0`, 1), false},
		{"zero weight", strings.Replace(goodMembers, `"weight":100`, `"weight":0`, 1), false},
		{"wrong group", strings.Replace(goodMembers, `"group_name":"client-gn-auto"`, `"group_name":"other"`, 1), false},
		{"missing weight", strings.Replace(goodMembers, `,"weight":100`, "", 1), false},
		{"missing members", `{"error":{"code":0},"result":{}}`, false},
		{"control plane error", strings.Replace(goodMembers, `"code":0`, `"code":5`, 1), false},
		{"malformed", `{`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := Evaluate(cacheSpec(), "10.220.32.42:26900", []byte(tc.raw))
			if (e.Status == Ready) != tc.ready || e.Name != "client-gn-auto" || e.CapturedAt.IsZero() || len(e.ExpectedMembers) != 2 || e.Status == Blocked && e.Reason == "" {
				t.Fatalf("unexpected observation: %+v", e)
			}
			if tc.name == "offline" && len(e.ObservedMembers) != 2 {
				t.Fatalf("blocked report lost observed members: %+v", e)
			}
		})
	}
}

func TestObserveUsesReadOnlyBoundedGroupQuery(t *testing.T) {
	var binary string
	var args []string
	e := observe(context.Background(), cacheSpec(), "10.220.32.42:26900", func(_ context.Context, b string, a []string, _ string) (string, error) {
		binary, args = b, a
		return goodMembers, nil
	})
	if e.Status != Ready || binary != "/opt/dingo" || strings.Join(args, " ") != "cache member list --mdsaddr 10.220.32.42:26900 --group client-gn-auto --format json" {
		t.Fatalf("unexpected command/evidence: %s %v %+v", binary, args, e)
	}
	blocked := observe(context.Background(), cacheSpec(), "10.220.32.42:26900", func(context.Context, string, []string, string) (string, error) {
		return "", errors.New("mds unavailable")
	})
	if blocked.Status != Blocked || !strings.Contains(blocked.Reason, "mds unavailable") {
		t.Fatalf("command error accepted: %+v", blocked)
	}
}

func TestObserveMemberConfigFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.conf")
	if err := os.WriteFile(path, []byte("--cache_store=disk\n--s3_secret_key=private-secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	command := func(context.Context, string, []string, string) (string, error) { return goodMembers, nil }
	spec := cacheSpec()
	endpoint := spec.ExpectedMembers[0]
	spec.MemberConfigs = map[string]MemberConfig{endpoint: {ConfigFile: path}}
	e := observe(context.Background(), spec, "mds", command)
	if e.Status != Ready || e.MemberConfigs[endpoint].Snapshot == nil || e.MemberConfigs[endpoint].Snapshot.Kind != "file_snapshot" {
		t.Fatalf("snapshot missing: %+v", e)
	}
	data, _ := json.Marshal(e)
	if strings.Contains(string(data), "private-secret") || e.MemberConfigs[endpoint].Snapshot.Flags["cache_store"] != "disk" {
		t.Fatalf("unsafe evidence: %s", data)
	}
	spec.MemberConfigs[endpoint] = MemberConfig{ConfigFile: path + "-missing"}
	e = observe(context.Background(), spec, "mds", command)
	if e.Status != Blocked || e.MemberConfigs[endpoint].Error == "" {
		t.Fatalf("missing file accepted: %+v", e)
	}
	if err := os.WriteFile(path, []byte("--flagfile=private-secret"), 0600); err != nil {
		t.Fatal(err)
	}
	spec.MemberConfigs[endpoint] = MemberConfig{ConfigFile: path}
	e = observe(context.Background(), spec, "mds", command)
	if e.Status != Blocked || e.MemberConfigs[endpoint].Error == "" || strings.Contains(e.Reason, "private-secret") {
		t.Fatalf("invalid file accepted: %+v", e)
	}
}

func TestObserveRejectsUnknownConfigMemberAndSkipsUnhealthyGroup(t *testing.T) {
	spec := cacheSpec()
	spec.MemberConfigs = map[string]MemberConfig{"unknown:5000": {ConfigFile: "/missing"}}
	e := observe(context.Background(), spec, "mds", func(context.Context, string, []string, string) (string, error) { return goodMembers, nil })
	if e.Status != Blocked || !strings.Contains(e.Reason, "not an expected member") {
		t.Fatalf("unknown endpoint accepted: %+v", e)
	}
	e = observe(context.Background(), spec, "mds", func(context.Context, string, []string, string) (string, error) { return "", errors.New("query failed") })
	if e.MemberConfigs != nil {
		t.Fatalf("configuration associated after failed query: %+v", e)
	}
	e = observe(context.Background(), spec, "mds", func(context.Context, string, []string, string) (string, error) {
		return strings.Replace(goodMembers, `"state":1`, `"state":0`, 1), nil
	})
	if e.MemberConfigs != nil {
		t.Fatalf("configuration associated with unhealthy group: %+v", e)
	}
}

func TestRemoteMemberQueries(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
case "$*" in
 *"sunjj@10.220.32.40 /opt/dingo cache member list --mdsaddr entry:6900 --group client-gn-auto --format json") printf '%s' "$MEMBERS" ;;
 *) exit 1;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("MEMBERS", goodMembers)
	spec := cacheSpec()
	spec.QueryEndpoint.Host = "sunjj@10.220.32.40"
	if got := Observe(t.Context(), spec, "entry:6900"); got.Status != Ready {
		t.Fatal(got.Reason)
	}
	if got, err := Query(t.Context(), spec, "entry:6900", false); err != nil || len(got.Members) != 2 {
		t.Fatal("remote member query", err)
	}
}
