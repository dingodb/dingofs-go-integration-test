package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

func scheduleTask(id string, keys ...string) groupTask {
	return groupTask{Candidates: []groupCandidate{{Spec: environment.GroupSpec{ID: id}, Keys: keys}}}
}

func TestQuarantineWithoutFixedKeysBlocksExclusiveWindow(t *testing.T) {
	for _, failure := range []report.Report{
		{CleanupErrors: []string{"unconfirmed unmount"}},
		{Groups: []report.GroupResult{{State: "Quarantined"}}},
	} {
		tasks := []groupTask{scheduleTask("dynamic"), scheduleTask("strict"), scheduleTask("independent")}
		tasks[1].Candidates[0].Exclusive = true
		out, _ := scheduleGroups(context.Background(), 2, tasks, func(_ context.Context, g environment.GroupSpec) report.Report {
			if g.ID == "dynamic" {
				return failure
			}
			return report.Report{}
		})
		if !out[0].Started || out[1].Started || out[1].BlockReason == "" || !out[2].Started {
			t.Fatalf("unexpected dispatch after quarantine: %+v", out)
		}
	}
}

func TestDynamicRootQuarantineSurvivesPortReallocation(t *testing.T) {
	spec := func(id, root string, port int) environment.GroupSpec {
		return environment.GroupSpec{
			ID: id, Mode: "managed", WorkRoot: root, Cases: []string{"fs.smoke"},
			Clients: []environment.ClientSpec{{Role: "client1", PortRange: []int{port, port + 1}}},
		}
	}
	cfg := environment.Config{Groups: []environment.GroupSpec{
		spec("failed", "/work", 12100), spec("same-root", "/work/", 12200), spec("other", "/other", 12300),
	}}
	tasks := makeGroupTasks(cfg)
	if haveSharedKey(tasks[0].Candidates[0].Keys, tasks[1].Candidates[0].Keys) {
		t.Fatal("healthy dynamic clients should still overlap")
	}
	out, _ := scheduleGroups(context.Background(), 1, tasks, func(_ context.Context, g environment.GroupSpec) report.Report {
		if g.ID == "failed" {
			return report.Report{Groups: []report.GroupResult{{State: "Quarantined"}}}
		}
		return report.Report{}
	})
	if out[1].Started || out[1].BlockReason == "" || !out[2].Started {
		t.Fatalf("unsafe reuse or unnecessary global block: %+v", out)
	}
}
func receiveGroup(t *testing.T, ch <-chan string) string {
	t.Helper()
	select {
	case id := <-ch:
		return id
	case <-time.After(5 * time.Second):
		t.Fatal("scheduler stalled")
		return ""
	}
}
func TestScheduleGroupsOverlapCapacityReuseAndOrder(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	started := make(chan string, 4)
	releases := map[string]chan struct{}{}
	for _, id := range []string{"a", "b", "c", "d"} {
		releases[id] = make(chan struct{})
	}
	tasks := []groupTask{scheduleTask("a", "one"), scheduleTask("b", "two"), scheduleTask("c", "one"), scheduleTask("d", "three")}
	done := make(chan struct{})
	var outcomes []groupOutcome
	var peak int
	go func() {
		outcomes, peak = scheduleGroups(context.Background(), 2, tasks, func(_ context.Context, g environment.GroupSpec) report.Report {
			started <- g.ID
			<-releases[g.ID]
			return report.Report{RunID: g.ID}
		})
		close(done)
	}()
	first, second := receiveGroup(t, started), receiveGroup(t, started)
	if !((first == "a" && second == "b") || (first == "b" && second == "a")) {
		t.Fatalf("initial starts %s %s", first, second)
	}
	close(releases["b"])
	if got := receiveGroup(t, started); got != "d" {
		t.Fatalf("busy key must be skipped: %s", got)
	}
	close(releases["a"])
	if got := receiveGroup(t, started); got != "c" {
		t.Fatalf("released key not reused: %s", got)
	}
	close(releases["c"])
	close(releases["d"])
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("did not finish")
	}
	if peak != 2 {
		t.Fatalf("peak %d", peak)
	}
	for i, o := range outcomes {
		if !o.Started || o.Report.RunID != tasks[i].Candidates[0].Spec.ID {
			t.Fatalf("outcome %d: %+v", i, o)
		}
	}
}
func TestScheduleGroupsExclusiveBarrier(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	tasks := []groupTask{scheduleTask("a", "one"), scheduleTask("exclusive"), scheduleTask("b", "two")}
	tasks[1].Candidates[0].Exclusive = true
	started := make(chan string, 3)
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		scheduleGroups(context.Background(), 3, tasks, func(_ context.Context, g environment.GroupSpec) report.Report {
			started <- g.ID
			<-release
			return report.Report{}
		})
		close(done)
	}()
	for _, want := range []string{"a", "exclusive", "b"} {
		if got := receiveGroup(t, started); got != want {
			t.Fatalf("got %s want %s", got, want)
		}
		release <- struct{}{}
	}
	<-done
}
func TestScheduleGroupsQuarantine(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, kind := range []string{"state", "cleanup", "exclusive"} {
		t.Run(kind, func(t *testing.T) {
			tasks := []groupTask{scheduleTask("bad", "one"), scheduleTask("fallback", "one"), scheduleTask("blocked", "one"), scheduleTask("healthy", "three")}
			tasks[1].Candidates = append(tasks[1].Candidates, groupCandidate{Spec: environment.GroupSpec{ID: "alternative"}, Keys: []string{"two"}})
			tasks[0].Candidates[0].Exclusive = kind == "exclusive"
			out, _ := scheduleGroups(context.Background(), 1, tasks, func(_ context.Context, g environment.GroupSpec) report.Report {
				if g.ID == "bad" {
					if kind == "state" {
						return report.Report{Groups: []report.GroupResult{{State: "Quarantined"}}}
					}
					return report.Report{CleanupErrors: []string{"uncertain"}}
				}
				return report.Report{RunID: g.ID}
			})
			if out[2].Started || out[2].BlockReason == "" {
				t.Fatalf("poisoned candidate started: %+v", out)
			}
			if kind == "exclusive" {
				if out[1].Started || out[3].Started {
					t.Fatal("exclusive poison must block globally")
				}
			} else if !out[1].Started || out[1].Candidate.Spec.ID != "alternative" || !out[3].Started {
				t.Fatalf("healthy candidates blocked: %+v", out)
			}
		})
	}
}
func TestScheduleGroupsCancellationDrains(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan string, 1)
	release := make(chan struct{})
	done := make(chan struct{})
	var out []groupOutcome
	go func() {
		out, _ = scheduleGroups(ctx, 1, []groupTask{scheduleTask("a"), scheduleTask("b")}, func(_ context.Context, g environment.GroupSpec) report.Report {
			started <- g.ID
			<-release
			return report.Report{RunID: g.ID}
		})
		close(done)
	}()
	receiveGroup(t, started)
	cancel()
	select {
	case <-done:
		t.Fatal("returned before running callback drained")
	default:
	}
	close(release)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("did not drain")
	}
	if !out[0].Started || out[0].Report.RunID != "a" || out[1].Started || out[1].BlockReason == "" {
		t.Fatalf("unexpected outcomes: %+v", out)
	}
}
func TestScheduleGroupsFailureDoesNotCancelAndDefaultJobs(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	out, peak := scheduleGroups(context.Background(), 0, []groupTask{scheduleTask("a"), scheduleTask("b")}, func(_ context.Context, g environment.GroupSpec) report.Report {
		return report.Report{Errors: []string{"case failed"}}
	})
	if peak != 1 || !out[0].Started || !out[1].Started {
		t.Fatalf("outcomes %+v peak %d", out, peak)
	}
}

func TestScheduleGroupsBusyAlternativeAndOverlappingKeys(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	tasks := []groupTask{scheduleTask("a", "slot-a", "host-shared"), scheduleTask("b", "slot-b", "host-shared")}
	tasks[1].Candidates = append(tasks[1].Candidates, groupCandidate{Spec: environment.GroupSpec{ID: "alternative"}, Keys: []string{"slot-c", "host-other"}})
	started := make(chan string, 2)
	release := make(chan struct{})
	done := make(chan struct{})
	var out []groupOutcome
	go func() {
		out, _ = scheduleGroups(context.Background(), 2, tasks, func(_ context.Context, g environment.GroupSpec) report.Report {
			started <- g.ID
			<-release
			return report.Report{}
		})
		close(done)
	}()
	first, second := receiveGroup(t, started), receiveGroup(t, started)
	if !((first == "a" && second == "alternative") || (second == "a" && first == "alternative")) {
		t.Fatalf("selected conflicting candidates: %s %s", first, second)
	}
	close(release)
	<-done
	if out[1].Candidate.Spec.ID != "alternative" {
		t.Fatalf("assignment lost: %+v", out[1])
	}
}

func TestScheduleGroupsPreCancelledAndEmptyCandidates(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	out, peak := scheduleGroups(ctx, 2, []groupTask{scheduleTask("a"), {}}, func(context.Context, environment.GroupSpec) report.Report {
		t.Error("executed cancelled work")
		return report.Report{}
	})
	if peak != 0 || out[0].Started || out[1].Started || out[0].BlockReason == "" {
		t.Fatalf("unexpected outcomes: %+v", out)
	}
	out, peak = scheduleGroups(context.Background(), 2, []groupTask{{}}, func(context.Context, environment.GroupSpec) report.Report {
		t.Error("executed without candidate")
		return report.Report{}
	})
	if peak != 0 || out[0].Started || out[0].BlockReason == "" {
		t.Fatalf("unexpected empty candidate outcome: %+v", out)
	}
}
