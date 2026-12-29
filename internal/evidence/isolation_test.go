package evidence

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/payload"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

func TestIsolationRejectsInterference(t *testing.T) {
	now := time.Now()
	makeCase := func(id string) report.CaseResult {
		return report.CaseResult{GroupID: "a", ID: id, InstanceID: id, WorkloadSeed: payload.WorkloadSeed(1, "a", id), ConcurrencyMode: "Parallel", ClientWindowStart: now, ClientWindowEnd: now.Add(time.Second)}
	}
	g := report.GroupResult{GroupID: "a", ExecutionStartOffset: 1, ExecutionEndOffset: 5, Scheduling: &report.SchedulingEvidence{SharedResourceClaims: []string{"cache-member:one"}}}
	a, b := makeCase("fs.smoke"), makeCase("data.overwrite")
	tc, _ := cases.Lookup(a.ID)
	r := report.Report{Seed: 1, Cases: []report.CaseResult{a, b}}
	check := func(want bool) {
		t.Helper()
		if err := verifyIsolation(r, g, a, tc, nil); (err == nil) != want {
			t.Fatalf("want valid=%v, got %v", want, err)
		}
	}
	check(true)
	r.Cases[1].InstanceID = a.InstanceID
	check(false)
	r.Cases[1].GroupID = "b"
	check(false) // Instance paths are unique across the entire run.
	r.Cases[1] = b
	r.Cases[1].ClientWindowStart = time.Time{}
	check(false)
	r.Cases[1] = b
	r.Cases[1].WorkloadSeed = 0
	check(false)
	r.Cases[1].WorkloadSeed = a.WorkloadSeed
	check(false)
	r.Cases[1] = makeCase("cache.remote_read")
	check(false) // A forged Parallel label cannot override the catalog.
	r.Cases[1].ClientWindowStart = a.ClientWindowEnd
	r.Cases[1].ClientWindowEnd = a.ClientWindowEnd.Add(time.Second)
	check(true)
	r.PeakGroupJobs = 2
	peer := report.GroupResult{GroupID: "b", ExecutionStartOffset: 2, ExecutionEndOffset: 7, Scheduling: &report.SchedulingEvidence{SharedResourceClaims: []string{"cache-member:one"}}}
	r.Groups = []report.GroupResult{g, peer}
	check(true)
	r.Groups[1].SessionID = "s2"
	r.Groups[1].ExecutionEndOffset = 0
	check(false)
	r.Groups[1] = peer
	peer.Scheduling.ResourceClaims = []string{"cache-member:one"}
	check(false)
	r.PeakGroupJobs = 1
	check(false) // Actual overlapping offsets take precedence over a stale peak.
	r.PeakGroupJobs = 2
	peer.Scheduling.ResourceClaims = []string{"cache-member:two"}
	check(true)
	peer.Scheduling.ExclusiveReasons = []string{"process-fault"}
	check(false)
	r.Groups[1].ExecutionStartOffset = g.ExecutionEndOffset
	check(true)
}
