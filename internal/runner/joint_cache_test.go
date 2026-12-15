package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"errors"
	"reflect"
	"testing"
	"time"
)

type jointCacheFixture struct {
	fakeCacheController
	events *[]string
}

func (f *jointCacheFixture) Close(ctx context.Context) error {
	*f.events = append(*f.events, "cache-close")
	return f.fakeCacheController.Close(ctx)
}
func (f *jointCacheFixture) RetainForRecovery(reason string) error {
	*f.events = append(*f.events, "cache-retain")
	return nil
}

type jointDriver struct {
	events  *[]string
	stopErr error
	root    string
	cancel  context.CancelFunc
}

func (d *jointDriver) Start(_ context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	*d.events = append(*d.events, "client-start")
	return environment.Resource{ID: "fixture", Role: c.Role, Path: d.root, Owned: true}, nil
}
func (d *jointDriver) Ready(_ context.Context, r environment.Resource) (environment.Resource, error) {
	if d.cancel != nil {
		d.cancel()
	}
	return r, nil
}
func (d *jointDriver) Stop(context.Context, environment.Resource) error {
	*d.events = append(*d.events, "client-stop")
	return d.stopErr
}

func jointTestGroup(t *testing.T) environment.GroupSpec {
	g := isolatedTestGroup()
	g.Mode = "managed"
	g.WorkRoot = t.TempDir()
	g.Filesystem = "fixture"
	g.Cases = []string{"fs.smoke"}
	g.Clients = []environment.ClientSpec{{Role: "client1", Profile: "remote", DummyServerPort: 52000}}
	g.Profiles = map[string]environment.ProfileSpec{"remote": {CacheGroup: "PLAN-ONLY-subject"}}
	r := g.CacheResources["subject"]
	r.Request.Scope = "group"
	r.Request.InitialOnline = []string{"member1"}
	g.CacheResources["subject"] = r
	return g
}
func TestJointCacheLifecycleBindingAndCleanup(t *testing.T) {
	for _, unsafe := range []bool{false, true} {
		t.Run(map[bool]string{false: "clean", true: "unsafe"}[unsafe], func(t *testing.T) {
			g := jointTestGroup(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			events := []string{}
			cache := &jointCacheFixture{fakeCacheController: fakeCacheController{ev: cachegroup.SessionEvidence{GroupName: "owned-cache", SessionID: "cache-session"}}, events: &events}
			d := &jointDriver{events: &events, root: t.TempDir(), cancel: cancel}
			if unsafe {
				d.stopErr = errors.New("uncertain client")
			}
			e := Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
				events = append(events, "cache-start")
				return cache, nil
			},
				DriverFactory: func(actual environment.GroupSpec) environment.Driver {
					if actual.Profiles["remote"].CacheGroup != "owned-cache" {
						t.Error("runtime binding missing")
					}
					return d
				}}
			r := e.executeGroup(ctx, environment.Config{Jobs: 4}, g, Options{HelperPath: "/bin/false", Timeout: time.Second}, t.TempDir(), "run", []report.CaseResult{pendingCaseResult("fs.smoke", g.ID, "")}, environment.NewManager(), nil)
			tail := "cache-close"
			if unsafe {
				tail = "cache-retain"
			}
			if !reflect.DeepEqual(events, []string{"cache-start", "client-start", "client-stop", tail}) {
				t.Fatalf("order=%v report=%+v", events, r)
			}
			if g.Profiles["remote"].CacheGroup != "PLAN-ONLY-subject" {
				t.Fatal("shared profile mutated")
			}
			if len(r.Groups) != 1 || r.Groups[0].Jobs != 1 || r.Cases[0].CacheSession == nil {
				t.Fatalf("missing joint evidence: %+v", r)
			}
			if unsafe && environmentReusable(r) {
				t.Fatal("unsafe environment released")
			}
		})
	}
}
func TestJointCachePreparationFailureNeverStartsClient(t *testing.T) {
	g := jointTestGroup(t)
	g.Cases = []string{"cache.joint_remote_fill_write_read"}
	f := &fakeCacheController{}
	e := Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
		return f, errors.New("partial cache startup")
	},
		DriverFactory: func(environment.GroupSpec) environment.Driver { t.Fatal("client started"); return nil }}
	r := e.executeGroup(context.Background(), environment.Config{}, g, Options{}, t.TempDir(), "run", []report.CaseResult{pendingCaseResult(g.Cases[0], g.ID, "")}, environment.NewManager(), nil)
	if !f.closed || len(r.Groups) != 1 || r.Groups[0].State != "Blocked" {
		t.Fatalf("%+v closed=%v", r, f.closed)
	}
	finishUnscheduledSteps(context.Background(), "run", r.Cases, "")
	c := r.Cases[0]
	if c.InstanceID != "" || c.StepJournal != "" || len(c.StepExecutions) != len(c.DefinitionSnapshot.Steps) {
		t.Fatalf("unassigned joint case: %+v", c)
	}
	for _, step := range c.StepExecutions {
		if step.Status != "NOT_RUN" {
			t.Fatalf("unexpected execution: %+v", step)
		}
	}
}
func TestJointCacheGroupIsExclusive(t *testing.T) {
	g := jointTestGroup(t)
	if !groupResources(g).Exclusive {
		t.Fatal("joint group must be exclusive")
	}
	if len(selectedCacheGroups(environment.Config{}, g)) != 0 {
		t.Fatal("placeholder observed as borrowed group")
	}
}

func TestJointCacheWaitAndCleanupFailures(t *testing.T) {
	for _, closeFails := range []bool{false, true} {
		t.Run(map[bool]string{false: "wait-fails", true: "cleanup-fails"}[closeFails], func(t *testing.T) {
			g := jointTestGroup(t)
			f := &fakeCacheController{ev: cachegroup.SessionEvidence{GroupName: "owned"}, waitErr: errors.New("cache not ready")}
			if closeFails {
				f.closeErr = errors.New("cache stop uncertain")
			}
			e := Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) { return f, nil },
				DriverFactory: func(environment.GroupSpec) environment.Driver {
					t.Fatal("client started without ready cache")
					return nil
				}}
			r := e.executeGroup(context.Background(), environment.Config{}, g, Options{}, t.TempDir(), "run", []report.CaseResult{pendingCaseResult("fs.smoke", g.ID, "")}, environment.NewManager(), nil)
			if !f.closed || r.Cases[0].CacheSession == nil {
				t.Fatal("partial session not cleaned/reported")
			}
			if closeFails && (r.Groups[0].State != "Quarantined" || environmentReusable(r) || r.Cases[0].Status != report.Error) {
				t.Fatal("unsafe cache released")
			}
			if !closeFails && r.Groups[0].State != "Blocked" {
				t.Fatal("failed readiness not blocked")
			}
		})
	}
}

func TestJointCachePlanDoesNotAllocate(t *testing.T) {
	g := jointTestGroup(t)
	called := false
	engine := Engine{CachePlanner: func(_ context.Context, o cachegroup.SessionOptions) error {
		called = true
		if o.RunID != "PLAN-ONLY" {
			t.Fatal("not a plan")
		}
		return nil
	}, CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
		t.Fatal("plan allocated cache")
		return nil, nil
	}}
	var result PlanReport
	if err := engine.planCacheResources(context.Background(), g, time.Second, &result); err != nil {
		t.Fatal(err)
	}
	if !called || len(result.CacheResources) != 1 || result.CacheResources[0].Allocated || result.CacheResources[0].GroupName != "PLAN-ONLY-subject" {
		t.Fatal(result)
	}
}
