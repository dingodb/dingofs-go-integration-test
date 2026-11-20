package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"slices"
	"testing"
	"time"
)

func TestSchedulingExplainsConservativeExclusivity(t *testing.T) {
	g := environment.GroupSpec{Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1"}}, Cases: []string{"future.case"}, ConsistencyContract: "close-to-open"}
	c := groupResources(g)
	for _, want := range []string{"missing-client-port:client1", "unreviewed-case:future.case", "strict-close-to-open"} {
		if !slices.Contains(c.ExclusiveReasons, want) {
			t.Fatalf("missing %s: %+v", want, c)
		}
	}
	if !c.Exclusive {
		t.Fatal("evidence must not relax exclusivity")
	}
	g = isolatedTestGroup()
	g.Clients = []environment.ClientSpec{{Role: "client1"}}
	if !slices.Contains(groupResources(g).ExclusiveReasons, "joint-cache") {
		t.Fatal("joint cache explanation missing")
	}
}

func TestPlanShowsEveryCandidateResourceClaimEvenWhenBlocked(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	p, err := Plan(context.Background(), slotPlanOptions(t))
	if err == nil {
		t.Fatal("missing fixtures must stay blocked")
	}
	if len(p.GroupResources) != 0 {
		t.Fatalf("invalid legacy topology produced resource claims: %+v", p.GroupResources)
	}
}

func TestSchedulingRecordsWaitWithoutChangingIndependentOverlap(t *testing.T) {
	tasks := []groupTask{scheduleTask("first", "pool:a"), scheduleTask("reuse", "pool:a"), scheduleTask("independent", "pool:b")}
	entered, release := make(chan string, 3), make(chan struct{})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan []groupOutcome, 1)
	go func() {
		out, _ := scheduleGroups(ctx, 2, tasks, func(ctx context.Context, g environment.GroupSpec) report.Report {
			entered <- g.ID
			select {
			case <-release:
			case <-ctx.Done():
			}
			return report.Report{}
		})
		done <- out
	}()
	first, second := receiveGroup(t, entered), receiveGroup(t, entered)
	close(release)
	if first == "reuse" || second == "reuse" {
		t.Fatal("shared pool overlapped")
	}
	out := <-done
	for _, g := range out {
		if g.ExecutionStartOffset <= 0 || g.ExecutionEndOffset <= g.ExecutionStartOffset {
			t.Fatalf("missing actual callback interval: %+v", g)
		}
	}
	if out[0].ExecutionStartOffset >= out[2].ExecutionEndOffset || out[2].ExecutionStartOffset >= out[0].ExecutionEndOffset {
		t.Fatal("gated independent callbacks must have a positive execution overlap")
	}
	if !out[1].Started || !slices.Contains(out[1].WaitReasons, "resource:pool:a") {
		t.Fatalf("actual waiting reason missing: %+v", out[1])
	}
	if len(out[0].WaitReasons) != 0 {
		t.Fatal("unblocked first group acquired false wait reasons")
	}
}

func TestSchedulingRecordsCapacityAndExclusiveBarrier(t *testing.T) {
	for _, exclusive := range []bool{false, true} {
		t.Run(map[bool]string{false: "capacity", true: "exclusive"}[exclusive], func(t *testing.T) {
			tasks := []groupTask{scheduleTask("first", "a"), scheduleTask("second", "b")}
			tasks[0].Candidates[0].Exclusive = exclusive
			out, _ := scheduleGroups(context.Background(), 1, tasks, func(context.Context, environment.GroupSpec) report.Report { return report.Report{} })
			want := "group_jobs"
			if exclusive {
				want = "exclusive-group:first"
			}
			if !slices.Contains(out[1].WaitReasons, want) {
				t.Fatalf("missing %s: %+v", want, out[1])
			}
		})
	}
}
