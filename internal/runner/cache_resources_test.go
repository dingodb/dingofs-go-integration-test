package runner

import (
	"bufio"
	"context"
	"dingofs-test/internal/steptrace"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

type fakeCacheController struct {
	cachegroup.Controller
	closed   bool
	closeErr error
	waitErr  error
	ev       cachegroup.SessionEvidence
	cancel   context.CancelFunc
}

func (f *fakeCacheController) Start(context.Context, string) error {
	if f.cancel != nil {
		f.cancel()
		return context.Canceled
	}
	return nil
}
func (f *fakeCacheController) Stop(context.Context, string) error               { return nil }
func (f *fakeCacheController) Kill(context.Context, string) error               { return nil }
func (f *fakeCacheController) Leave(context.Context, string) error              { return nil }
func (f *fakeCacheController) Unlock(context.Context, string) error             { return nil }
func (f *fakeCacheController) Delete(context.Context, string) error             { return nil }
func (f *fakeCacheController) SetWeight(context.Context, string, float64) error { return nil }
func (f *fakeCacheController) Observe(context.Context, bool) (cachegroup.Snapshot, error) {
	return cachegroup.Snapshot{}, nil
}
func (f *fakeCacheController) Wait(context.Context, cachegroup.Expectation) (cachegroup.Snapshot, error) {
	return cachegroup.Snapshot{}, f.waitErr
}
func (f *fakeCacheController) Close(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	f.closed = true
	return f.closeErr
}
func (f *fakeCacheController) Evidence() cachegroup.SessionEvidence { return f.ev }

func isolatedTestGroup() environment.GroupSpec {
	return environment.GroupSpec{ID: "members", MDS: []string{"127.0.0.1:6700"}, Cases: []string{"cache_node.start_conf", "cache_node.sigkill_restart"}, CacheResources: map[string]cachegroup.Resource{"subject": {Request: cachegroup.Request{Mode: "isolated", Pool: "test", Scope: "case", Members: []string{"member1"}}, Pool: cachegroup.Pool{Name: "test", ClusterID: "test", GroupPrefix: "test", DingoBinary: "/bin/false", Nodes: []cachegroup.Node{{ID: "n1", Binary: "/bin/false", WorkRoot: "/tmp/cache-node-test", ListenIP: "127.0.0.1", ListenPort: 51020}}}}}}
}
func assertCacheStepJournal(t *testing.T, dir string, c report.CaseResult, want string) {
	t.Helper()
	if c.StepJournal == "" || c.DefinitionSnapshot == nil || len(c.StepExecutions) != len(c.DefinitionSnapshot.Steps) || len(c.StepExecutions) == 0 {
		t.Fatalf("missing case steps: %+v", c)
	}
	f, err := os.Open(filepath.Join(dir, c.StepJournal))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var final []steptrace.Record
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var row steptrace.Record
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row.InstanceID != c.InstanceID || row.CaseID != c.ID || row.SessionID != c.SessionID {
			t.Fatalf("wrong journal identity: %+v", row.Identity)
		}
		if row.Status != "START" {
			final = append(final, row)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(final) != len(c.StepExecutions) {
		t.Fatalf("journal=%+v report=%+v", final, c.StepExecutions)
	}
	for i, rec := range c.StepExecutions {
		if rec.ID != c.DefinitionSnapshot.Steps[i].ID || final[i].ID != rec.ID || final[i].Status != rec.Status || rec.Status != want {
			t.Fatalf("journal=%+v report=%+v expected %s", final[i], rec, want)
		}
	}
}
func TestCacheResourceCasesHaveIndependentSessions(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := isolatedTestGroup()
	var all []*fakeCacheController
	e := Engine{CacheFactory: func(_ context.Context, o cachegroup.SessionOptions) (cachegroup.Controller, error) {
		f := &fakeCacheController{ev: cachegroup.SessionEvidence{SessionID: ID(), GroupName: ID()}}
		all = append(all, f)
		return f, nil
	}, DriverFactory: func(environment.GroupSpec) environment.Driver {
		t.Fatal("cache-only group prepared client")
		return nil
	}}
	pending := []report.CaseResult{{ID: g.Cases[0], Status: report.Inconclusive}, {ID: g.Cases[1], Status: report.Inconclusive}}
	r := e.executeGroup(context.Background(), environment.Config{Seed: 1}, g, Options{Timeout: time.Second}, t.TempDir(), ID(), pending, environment.NewManager(), nil)
	if len(all) != 2 {
		t.Fatalf("sessions=%d report=%+v", len(all), r)
	}
	for i, f := range all {
		if !f.closed || r.Cases[i].CacheSession == nil || r.Cases[i].Status != report.Pass {
			t.Fatalf("case %d: %+v closed=%v", i, r.Cases[i], f.closed)
		}
	}
	if r.Cases[0].SessionID == r.Cases[1].SessionID {
		t.Fatal("shared case session")
	}
	if r.Groups[0].PrepareCount != 2 || r.Groups[0].CloseCount != 2 {
		t.Fatal(r.Groups)
	}
}
func TestCacheCleanupFailureBlocksRemainingCases(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := isolatedTestGroup()
	calls := 0
	e := Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
		calls++
		return &fakeCacheController{closeErr: errors.New("residual member"), ev: cachegroup.SessionEvidence{SessionID: ID()}}, nil
	}}
	dir := t.TempDir()
	r := e.executeGroup(context.Background(), environment.Config{}, g, Options{Timeout: time.Second}, dir, ID(), []report.CaseResult{{ID: g.Cases[0]}, {ID: g.Cases[1]}}, environment.NewManager(), nil)
	assertCacheStepJournal(t, dir, r.Cases[0], "PASS")
	assertCacheStepJournal(t, dir, r.Cases[1], "NOT_RUN")
	if calls != 1 || len(r.CleanupErrors) != 1 || r.Groups[0].State != "Quarantined" || r.Cases[0].Status != report.Error || r.Cases[1].Status == report.Pass {
		t.Fatalf("calls=%d result=%+v", calls, r)
	}
}
func TestCacheCancellationStillClosesSession(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := isolatedTestGroup()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f := &fakeCacheController{cancel: cancel, ev: cachegroup.SessionEvidence{SessionID: ID()}}
	e := Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) { return f, nil }}
	r := e.executeGroup(ctx, environment.Config{}, g, Options{Timeout: time.Second}, t.TempDir(), ID(), []report.CaseResult{{ID: g.Cases[0]}, {ID: g.Cases[1]}}, environment.NewManager(), nil)
	if !f.closed || r.Cases[0].Status == report.Pass {
		t.Fatalf("closed=%v report=%+v", f.closed, r)
	}
}
func TestExplicitBorrowedCacheSelectedForAttached(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := environment.GroupSpec{Mode: "attached", CacheResources: map[string]cachegroup.Resource{"shared": {Request: cachegroup.Request{Mode: "borrowed"}, Borrowed: &cachegroup.Spec{Name: "existing"}}}}
	got := selectedCacheGroups(environment.Config{}, g)
	if len(got) != 1 || got[0].Name != "existing" {
		t.Fatal(got)
	}
}

func TestCachePlanOnlyProbesAndDescribesUnallocatedResources(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := isolatedTestGroup()
	called := 0
	e := Engine{CachePlanner: func(_ context.Context, o cachegroup.SessionOptions) error {
		called++
		if o.RunID != "PLAN-ONLY" {
			t.Fatal(o)
		}
		return errors.New("helper not ready")
	}, CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
		t.Fatal("plan started session")
		return nil, nil
	}}
	var result PlanReport
	err := e.planCacheResources(context.Background(), g, time.Second, &result)
	if err == nil || called != 1 || len(result.CacheResources) != 1 {
		t.Fatalf("called=%d err=%v plan=%+v", called, err, result)
	}
	if result.CacheResources[0].GroupName != "PLAN-ONLY-subject" || result.CacheResources[0].Allocated {
		t.Fatal(result.CacheResources)
	}
}
func TestCacheGroupClaimsIncludeSlotPortAndDirectory(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := isolatedTestGroup()
	c := groupResources(g)
	have := map[string]bool{}
	for _, k := range c.Keys {
		have[k] = true
	}
	for _, k := range []string{"cache-slot:test:n1", "port:51020", "work-root:/tmp/cache-node-test"} {
		if !have[k] {
			t.Fatalf("missing %s in %v", k, c.Keys)
		}
	}
}

func TestCachePartialPreparationIsClosed(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := isolatedTestGroup()
	f := &fakeCacheController{ev: cachegroup.SessionEvidence{SessionID: ID()}}
	calls := 0
	e := Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
		calls++
		return f, errors.New("second node unavailable")
	}}
	dir := t.TempDir()
	r := e.executeGroup(context.Background(), environment.Config{}, g, Options{Timeout: time.Second}, dir, ID(), []report.CaseResult{{ID: g.Cases[0]}, {ID: g.Cases[1]}}, environment.NewManager(), nil)
	for _, c := range r.Cases {
		assertCacheStepJournal(t, dir, c, "NOT_RUN")
	}
	if !f.closed || calls != 1 || r.Cases[0].Status != report.Error || r.Cases[0].CacheSession == nil {
		t.Fatalf("closed=%v calls=%d report=%+v", f.closed, calls, r)
	}
}
func TestCacheSkippedGroupDoesNotPrepare(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := isolatedTestGroup()
	e := Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
		t.Fatal("started skipped group")
		return nil, nil
	}}
	r := e.executeGroup(context.Background(), environment.Config{}, g, Options{}, t.TempDir(), ID(), []report.CaseResult{{ID: g.Cases[0], Status: report.Skip}, {ID: g.Cases[1], Status: report.Skip}}, environment.NewManager(), nil)
	if r.Groups[0].State != "Skipped" {
		t.Fatal(r.Groups)
	}
}

func TestCacheOnlySuiteEndToEndReportsWithoutClient(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	dir := t.TempDir()
	suite := `version: 3
groups:
  members:
    resources:
      cache:
        subject:
          mode: isolated
          pool: member-tests
          scope: case
          members: [member1, member2, member3]
          initial_online: []
    cases: [cache_node.start_conf, cache_node.sigkill_restart]
suites:
  all: {groups: [members]}
run:
  output: ` + dir + `/output
`
	path := filepath.Join(dir, "suite.yaml")
	if err := os.WriteFile(path, []byte(suite), 0600); err != nil {
		t.Fatal(err)
	}
	// Keep the fake member test local even if the site uses a remote coordinator.
	env := filepath.Join(dir, "members.yaml")
	var inventory strings.Builder
	inventory.WriteString(`environment:
  id: local-members
  driver: dingofs
  mds: [127.0.0.1:6700]
  remote_cache:
    isolated_pools:
      member-tests:
        cluster_id: local-members
        dingo_binary: /opt/dingofs/dingo
        group_prefix: go-auto-cache
        nodes:
`)
	for i := 1; i <= 3; i++ {
		fmt.Fprintf(&inventory, `          slot%d:
            binary: /opt/dingofs/dingo-cache
            work_root: %q
            listen_ip: 127.0.0.1
            listen_port: %d
`, i, filepath.Join(dir, fmt.Sprintf("slot%d", i)), 51019+i)
	}
	if err := os.WriteFile(env, []byte(inventory.String()), 0600); err != nil {
		t.Fatal(err)
	}
	e := Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
		return &fakeCacheController{ev: cachegroup.SessionEvidence{SessionID: ID(), GroupName: ID()}}, nil
	}, DriverFactory: func(environment.GroupSpec) environment.Driver { t.Fatal("unexpected client"); return nil }}
	options := Options{ConfigPath: path, EnvironmentPath: env, SuiteName: "all", StrictCoverage: true}
	if _, err := e.Run(context.Background(), options); err == nil || !strings.Contains(err.Error(), "--allow-process-fault") {
		t.Fatalf("unguarded cache signal: %v", err)
	}
	options.AllowProcessFault = true
	r, err := e.Run(context.Background(), options)
	if err != nil || r.ExitCode() != 0 || !r.SuiteComplete || len(r.Cases) != 2 {
		t.Fatalf("err=%v report=%+v", err, r)
	}
	b, err := os.ReadFile(filepath.Join(r.Environment["output"], "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved report.Report
	if err = json.Unmarshal(b, &saved); err != nil || saved.Cases[0].CacheSession == nil {
		t.Fatalf("report: %v %+v", err, saved)
	}
	for _, c := range saved.Cases {
		assertCacheStepJournal(t, r.Environment["output"], c, "PASS")
	}
}

func TestCacheStateFailureDiffersFromTransportError(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, tc := range []struct {
		name string
		err  error
		want report.Status
	}{
		{"transport", errors.New("query unavailable"), report.Error},
		{"state", &cachegroup.StateAssertionError{Err: errors.New("member remains online")}, report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := isolatedTestGroup()
			g.Cases = g.Cases[:1]
			e := Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
				return &fakeCacheController{waitErr: tc.err, ev: cachegroup.SessionEvidence{SessionID: ID()}}, nil
			}}
			r := e.executeGroup(context.Background(), environment.Config{}, g, Options{Timeout: time.Second}, t.TempDir(), ID(), []report.CaseResult{{ID: g.Cases[0]}}, environment.NewManager(), nil)
			if r.Cases[0].Status != tc.want {
				t.Fatalf("got %+v", r.Cases[0])
			}
		})
	}
}
