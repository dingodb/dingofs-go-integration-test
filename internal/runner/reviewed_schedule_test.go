package runner

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/config"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

func loadSchedule(t *testing.T, name string) environment.Config {
	t.Helper()
	cfg, err := config.LoadRunFile("testdata/scheduling/"+name+".yaml", "../../configs/environments/40-dingofs-DingoStore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err = resolveSelection(&cfg, Options{}); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestReviewedOrdinaryMerge(t *testing.T) {
	cfg := loadSchedule(t, "ordinary")
	if len(cfg.Groups) != 2 || cfg.Jobs != 1 {
		t.Fatalf("groups=%d jobs=%d", len(cfg.Groups), cfg.Jobs)
	}
	g := cfg.Groups[0]
	if !slices.Equal(g.Cases, []string{"fs.cross_parent_lifecycle", "fs.rename_nonempty_integrity"}) || cfg.CaseSources(g.ID, g.Cases[0])[0].Suite == cfg.CaseSources(g.ID, g.Cases[1])[0].Suite {
		t.Fatal("lost source or failed merge")
	}
	tasks := makeGroupTasks(cfg)
	for _, task := range tasks {
		if task.Candidates[0].Exclusive {
			t.Fatal(task.Candidates[0].ExclusiveReasons)
		}
	}
	c, _ := findCase(g.Cases[0])
	c.ContractDigest = "changed"
	if config.OrdinaryWorkflow(g, c) {
		t.Fatal("changed contract accepted")
	}
	c, _ = findCase(g.Cases[0])
	g.Profiles[g.Clients[0].Profile] = environment.ProfileSpec{EnableStage: true}
	if config.OrdinaryWorkflow(g, c) {
		t.Fatal("stage accepted")
	}
}

func TestReviewedGlobalQueue(t *testing.T) {
	cfg := loadSchedule(t, "global")
	tasks := makeGroupTasks(cfg)
	if len(tasks) != 21 || !parallelJointBatch(cfg) {
		t.Fatal("lost tasks or dual slots", len(tasks))
	}
	for _, task := range tasks {
		if len(task.Candidates) != 2 || task.Candidates[0].Exclusive {
			t.Fatal("expected isolated slots")
		}
	}
	order := dispatchOrder(tasks, 2)
	if !slices.Equal(order[:3], []int{0, 10, 17}) {
		t.Fatal(order)
	}
	tasks[10].Candidates[0].Exclusive = true
	if got := dispatchOrder(tasks, 2); got[10] != 10 || got[9] != 9 {
		t.Fatal("crossed barrier", got)
	}
	if got := dispatchOrder(tasks, 1); got[1] != 1 {
		t.Fatal("reordered serial dispatch")
	}
}

func TestDedicatedScheduleRestrictions(t *testing.T) {
	cfg := loadSchedule(t, "dedicated")
	for _, o := range []Options{{AutoRecover: true}, {FailedFrom: "x"}, {ResumeTasks: []TaskRef{}}} {
		if validateSchedule(cfg, o) == nil {
			t.Fatal("allowed partial replay")
		}
	}
	cfg.GroupJobs = 2
	if validateSchedule(cfg, Options{}) == nil {
		t.Fatal("allowed concurrent clients")
	}
	cfg.GroupJobs = 1
	cfg.Groups[1].Cases = []string{"cache.joint_remote_fill_write_read"}
	if validateSchedule(cfg, Options{}) == nil {
		t.Fatal("allowed member usage assertion")
	}
}

func TestDedicatedQuietAndOwnership(t *testing.T) {
	ev := cachegroup.SessionEvidence{SessionID: "s", GroupName: "g", Resources: []cachegroup.NodeResource{{MemberID: "m", StartToken: "p"}}}
	a := cachegroup.DiskUsageSnapshot{SessionID: "s", GroupName: "g", Endpoint: "e", MemberID: "m", StartToken: "p", CapturedAt: time.Now(), Bytes: map[int]uint64{0: 4}}
	b := a
	b.CapturedAt = a.CapturedAt.Add(time.Second)
	if err := verifyQuietMember(ev, a, b); err != nil {
		t.Fatal(err)
	}
	b.Bytes = map[int]uint64{0: 5}
	if verifyQuietMember(ev, a, b) == nil {
		t.Fatal("ignored contamination")
	}
	ev.Resources[0].StartToken = "different"
	b.Bytes = a.Bytes
	if verifyQuietMember(ev, a, b) == nil {
		t.Fatal("ignored process change")
	}
}

func TestDedicatedCleanupOnce(t *testing.T) {
	for _, kind := range []string{"pass", "unsafe", "close-error", "cancel", "failed"} {
		t.Run(kind, func(t *testing.T) {
			events := []string{}
			c := &jointCacheFixture{events: &events}
			if kind == "close-error" {
				c.closeErr = errors.New("unverified")
			}
			g := jointTestGroup(t)
			l := &dedicatedLease{controller: c, owner: g, safe: true}
			group := report.GroupResult{GroupID: g.ID, State: "Closed", ClientLifecycle: &report.ClientLifecycleCounts{Started: 1, Released: 1, ReadyMounts: 1, ReleasedMounts: 1}}
			result := report.Report{Groups: []report.GroupResult{group}, Cases: []report.CaseResult{{Status: report.Pass}}}
			if kind == "failed" {
				result.Cases[0].Status = report.Fail
			}
			l.releaseClient(kind != "unsafe", group, result)
			if !l.reusable {
				if kind != "unsafe" && kind != "failed" {
					t.Fatal("unexpected refusal")
				}
				if _, err := l.prepare(context.Background(), Engine{}, g, Options{}, "", ""); err == nil {
					t.Fatal("allowed unsafe handoff")
				}
			} else if kind == "unsafe" || kind == "failed" {
				t.Fatal("unsafe reuse")
			}
			outcomes := []groupOutcome{{Report: result}, {}}
			if kind != "cancel" {
				outcomes[1].Report.Cases = []report.CaseResult{{Status: report.Pass}}
			}
			l.finish(Options{}, outcomes)
			action := "cache-close"
			if kind == "unsafe" {
				action = "cache-retain"
			}
			if !slices.Equal(events, []string{action}) {
				t.Fatal(events)
			}
			for _, o := range outcomes {
				for _, tc := range o.Report.Cases {
					if tc.CacheSession == nil || (tc.Status == report.Error) != (kind == "unsafe" || kind == "close-error") {
						t.Fatal("wrong cleanup evidence", tc.Status)
					}
				}
			}
		})
	}
}

func TestReviewedPlanScopes(t *testing.T) {
	for _, name := range []string{"ordinary", "dedicated", "global"} {
		p, err := Plan(context.Background(), Options{RunFile: "testdata/scheduling/" + name + ".yaml", EnvironmentPath: "../../configs/environments/40-dingofs-DingoStore.yaml", DryRun: true})
		if err != nil {
			t.Fatal(err)
		}
		want := "run-file-filter"
		if name == "global" {
			want = "run-file"
		}
		if p.SelectionScope != want {
			t.Fatalf("%s scope=%s", name, p.SelectionScope)
		}
		if name == "dedicated" {
			if len(p.Items) != 2 {
				t.Fatal("lost dedicated selection")
			}
			for _, item := range p.Items {
				if item.Isolation.Cache != "dedicated" || item.Isolation.Access != "exclusive" {
					t.Fatal(item.Isolation)
				}
			}
		}
	}
}
