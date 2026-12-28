package runner

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func TestDirectConditionsBothEndpoints(t *testing.T) {
	test, _ := cases.Lookup("data.close_to_open_overwrite_visibility")
	g := environment.GroupSpec{Mode: "managed"}
	resources := map[string]environment.Resource{}
	for _, role := range []string{"client1", "client2"} {
		g.Clients = append(g.Clients, environment.ClientSpec{Role: role, Profile: "cto-direct"})
		r := ctoReaderProof(0, 0, 0)
		for _, flag := range directRequirements {
			r.Launch.Observed[flag.name] = flag.value
		}
		resources[role] = r
	}
	check := func() error { return checkConsistencyConditions(t.Context(), Options{}, test, g, resources) }
	if err := check(); err != nil {
		t.Fatal(err)
	}
	for role, r := range resources {
		for _, flag := range directRequirements {
			r.Launch.Observed[flag.name] = "wrong"
			if err := check(); err == nil || !strings.Contains(err.Error(), role+" "+flag.name) {
				t.Errorf("unchecked %s %s: %v", role, flag.name, err)
			}
			r.Launch.Observed[flag.name] = flag.value
		}
	}
	g.Clients = g.Clients[:1]
	g.SameClientCTO = true
	resources["client1"].Launch.Token = "stale"
	if check() == nil {
		t.Fatal("accepted stale single-mount proof")
	}
}

func TestAttachedConsistencyConditions(t *testing.T) {
	test, _ := cases.Lookup("data.close_to_open_visibility")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ClientStatService" {
			fmt.Fprint(w, ">mountpoint: /mnt/test<br>>name: demo<br>")
			return
		}
		for _, flag := range directRequirements {
			fmt.Fprintf(w, "%s (R) | %s |\n", flag.name, flag.value)
		}
	}))
	defer server.Close()
	host, port, _ := net.SplitHostPort(server.Listener.Addr().String())
	n, _ := strconv.Atoi(port)
	g := environment.GroupSpec{Mode: "attached"}
	resources := map[string]environment.Resource{}
	for _, role := range []string{"client1", "client2"} {
		g.Clients = append(g.Clients, environment.ClientSpec{Role: role, Host: host, CacheMetricsPort: n})
		resources[role] = environment.Resource{Path: "/mnt/test", Identity: executor.Identity{Source: "DingoFS:demo"}}
	}
	check := func(o Options) error { return checkConsistencyConditions(t.Context(), o, test, g, resources) }
	o := Options{RequireDirectCTO: true}
	if err := check(o); err != nil {
		t.Fatal(err)
	}
	g.Clients[1].CacheMetricsPort = 0
	if err := check(o); err == nil || !strings.Contains(err.Error(), "client2") {
		t.Fatalf("missing reader: %v", err)
	}
	if err := check(Options{}); err != nil {
		t.Fatalf("ordinary strict CTO should not require direct I/O: %v", err)
	}
	test, _ = cases.Lookup("meta.rename_visibility")
	if check(Options{}) == nil {
		t.Fatal("missing TTL silently defaulted")
	}
	g.Clients[1].CacheMetricsPort = n
	resources["client2"] = environment.Resource{Path: "/wrong", Identity: executor.Identity{Source: "DingoFS:demo"}}
	if check(Options{}) == nil {
		t.Fatal("accepted unrelated mount")
	}
}

func TestConsistencyConditionDisposition(t *testing.T) {
	for _, tc := range []struct {
		o    Options
		want report.Status
	}{
		{Options{}, report.Blocked},
		{Options{AllowConditionSkip: true}, report.Skip},
		{Options{AllowConditionSkip: true, StrictCoverage: true}, report.Blocked},
	} {
		c := conditionResult(tc.o, environment.GroupSpec{}, "meta.rename_visibility", fmt.Errorf("missing TTL"))
		if c.Status != tc.want || c.Executed() || c.Status == report.Skip && c.SkipReason != "missing TTL" {
			t.Fatal(c.Status, c.SkipReason)
		}
		if c.Status == report.Skip {
			mixed := report.Report{Cases: []report.CaseResult{c, {Status: report.Pass}}}
			if mixed.ExitCode() != 3 || mixed.Summary().Verdict != "INCOMPLETE" {
				t.Fatal("skipped checks masked by passing checks")
			}
			mixed.Cases[1].Status = report.Fail
			if mixed.ExitCode() != 1 {
				t.Fatal("assertion failure lost")
			}
		}
		if (report.Report{Cases: []report.CaseResult{c}}).ExitCode() == 0 {
			t.Fatal("unrun check counted as success")
		}
	}
}
