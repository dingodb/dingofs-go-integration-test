package evidence

import (
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/report"
)

func TestRemoteFillEvidence(t *testing.T) {
	const size = 16 << 20
	makeCase := func() report.CaseResult {
		c := report.CaseResult{ID: "cache.joint_remote_expire_refill", Status: report.Pass,
			CacheSession: &cachegroup.SessionEvidence{SessionID: "s", GroupName: "g", Resources: []cachegroup.NodeResource{{Role: "member1", MemberID: "m", Node: cachegroup.Node{ListenPort: 12345}}}},
			CacheClear:   &cachepath.CacheClearEvidence{Port: 12345, BeforeBytes: size, ExpireS: 1, IntervalMS: 10, FlagsRestored: true}}
		start := time.Now()
		tick := func() time.Time { start = start.Add(time.Millisecond); return start }
		usage := func(value uint64) {
			c.CacheUsage = append(c.CacheUsage, cachegroup.DiskUsageSnapshot{SessionID: "s", MemberID: "m", StartToken: "p", GroupName: "g", Endpoint: "e", CapturedAt: tick(), Bytes: map[int]uint64{0: value}})
		}
		usage(0)
		usage(0)
		usage(size)
		a := cachepath.JointSnapshot{}
		a.Read.Version, a.Read.Epoch, a.Write.Version, a.Object.Version = "v", "client", "v", "v"
		b := a
		b.Write.RemoteCacheBytes, b.Object.PutBytes = size, size
		w := cachepath.EvaluateJointPhase(cachepath.JointFillCTO, cachepath.JointWrite, a, b)
		w.PayloadBytes, w.Path = size, "payload"
		c.JointPhases = append(c.JointPhases, w)
		counters := cachegroup.NodeReadSnapshot{SessionID: "s", MemberID: "m", StartToken: "p", Version: "v"}
		sample := func() cachegroup.NodeReadSnapshot { counters.CapturedAt = tick(); return counters }
		for _, phase := range []string{"warm", "refetch", "warm"} {
			if phase == "refetch" {
				usage(0)
			}
			q, before := sample(), sample()
			kind := cachepath.JointHitRead
			if phase == "refetch" {
				kind = cachepath.JointRead
				counters.GetBytes += size
				counters.GetRequests++
				counters.Misses++
			} else {
				counters.Hits++
			}
			c.NodeReads = append(c.NodeReads, cachegroup.EvaluateNodeRead(phase, q, before, sample(), size))
			c.JointPhases = append(c.JointPhases, cachepath.JointPhaseEvidence{Before: a, Mode: w.Mode, Phase: kind, PayloadBytes: size, Path: w.Path})
			if phase == "refetch" {
				usage(size)
			}
		}
		return c
	}
	if err := verifyCacheFill(makeCase()); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*report.CaseResult){
		func(c *report.CaseResult) { c.CacheClear = nil },
		func(c *report.CaseResult) { c.CacheClear.RestoredExpireS++ },
		func(c *report.CaseResult) { c.CacheUsage[2].Bytes[0] = 10 << 20 },
		func(c *report.CaseResult) { c.CacheUsage[2].CapturedAt = c.NodeReads[0].After.CapturedAt },
		func(c *report.CaseResult) { c.CacheUsage[3].Bytes[0] = 1 },
		func(c *report.CaseResult) { c.CacheUsage[4].StartToken = "foreign" },
		func(c *report.CaseResult) { c.CacheUsage[4].Bytes[0] = 10 << 20 },
		func(c *report.CaseResult) { c.NodeReads[0].After.GetRequests++ },
		func(c *report.CaseResult) { c.NodeReads[1].Delta.GetBytes = 0 },
		func(c *report.CaseResult) { c.NodeReads[2] = c.NodeReads[0] },
		func(c *report.CaseResult) { c.JointPhases[1].Phase = cachepath.JointRead },
	} {
		c := makeCase()
		mutate(&c)
		if verifyCacheFill(c) == nil {
			t.Fatal("accepted altered remote fill evidence")
		}
	}
}
