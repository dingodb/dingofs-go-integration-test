package evidence

import (
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/steptrace"
)

func TestLocalHotReadEvidence(t *testing.T) {
	start := time.Now().UTC()
	step := steptrace.Record{StartedAt: start, At: start.Add(time.Second)}
	step.ID, step.Actor = "updated", "client1"
	for i := 0; i < 2; i++ {
		e := steptrace.HelperEvent{Op: "read_direct", Actor: step.Actor, Path: "payload", ReadEpoch: "mount", Seq: uint64(i + 1), Started: start.Add(time.Duration(i+1) * time.Millisecond), ResponseKnown: true, ReadFinal: i == 1}
		if i == 0 {
			e.Bytes, e.OutputBytes = 8192, 8192
		} else {
			e.Offset = 8192
		}
		e.Calls = readCalls(e)
		step.HelperEvents = append(step.HelperEvents, e)
	}
	a := cachepath.JointSnapshot{Read: cachepath.Snapshot{Version: "v", Epoch: "mount", CapturedAt: start, Meter: cachepath.ReadMeter{Valid: true}}}
	a.Write.Version, a.Object.Version = "v", "v"
	b := a
	b.Read.CapturedAt = step.At
	b.Read.Counters.LocalBytes = 4096
	b.Read.Meter.VFSBytes, b.Read.Meter.ObjectBytes, b.Object.GetBytes = 8192, 4096, 4096
	verify := func(id, key string, phase cachepath.JointPhase, snap cachepath.JointSnapshot) error {
		p := cachepath.EvaluateJointPhase(cachepath.JointLocalCTO, phase, a, snap)
		p.StepID, p.Path, p.PayloadBytes, p.CheckID = step.ID, "payload", 8192, key
		_, err := verifyJointRead(id, []cachepath.JointPhaseEvidence{p}, step, key, time.Time{})
		return err
	}
	const id = "cache.local_hot_append"
	if err := verify(id, "updated-path", cachepath.JointLocalRefreshRead, b); err != nil {
		t.Fatal(err)
	}
	if verify(id, "warm-path", cachepath.JointLocalRefreshRead, b) == nil || verify("cache.refresh_local_overwrite", "updated-path", cachepath.JointLocalRefreshRead, b) == nil {
		t.Fatal("accepted mixed origin reads outside the mutation contract")
	}
	for _, edit := range []func(*cachepath.JointSnapshot){
		func(q *cachepath.JointSnapshot) { q.Read.Counters.RemoteBytes++ },
		func(q *cachepath.JointSnapshot) { q.Read.Counters.LocalBytes-- },
		func(q *cachepath.JointSnapshot) { q.Read.Meter.VFSBytes-- },
		func(q *cachepath.JointSnapshot) { q.Read.Epoch = "another" },
	} {
		q := b
		edit(&q)
		if verify(id, "updated-path", cachepath.JointLocalRefreshRead, q) == nil {
			t.Fatal("accepted altered local counters", q)
		}
	}
}
