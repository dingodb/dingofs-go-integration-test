package evidence

import (
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/steptrace"
)

func readCalls(e steptrace.HelperEvent) []steptrace.FileCall {
	var calls []steptrace.FileCall
	if e.Offset == 0 {
		flags := syscall.O_DIRECT
		calls = append(calls, steptrace.FileCall{API: "Root.OpenFileDirect", FD: 8, Flags: &flags})
	}
	calls = append(calls, steptrace.FileCall{API: "File.Read", FD: 8, Returned: &e.Bytes, EOF: e.ReadFinal})
	if e.ReadFinal {
		calls = append(calls, steptrace.FileCall{API: "File.Close", FD: 8})
	}
	return calls
}

func TestCacheReadAttributionRejectsForeignEvidence(t *testing.T) {
	start := time.Now().UTC()
	end := start.Add(time.Second)
	m := measuredRead{path: "payload", actor: "client2", epoch: "reader", start: start, end: end,
		before: cachepath.ReadMeter{Valid: true, VFSBytes: 10}, after: cachepath.ReadMeter{Valid: true, VFSBytes: 8202}, size: 8192}
	stream := func() steptrace.Record {
		s := steptrace.Record{StartedAt: start, At: end}
		for i := 0; i < 3; i++ {
			e := steptrace.HelperEvent{Op: "read_direct", Actor: m.actor, Path: m.path, ReadEpoch: m.epoch, Seq: uint64(i + 7), Offset: int64(i * 4096), Started: start.Add(time.Duration(i+1) * time.Millisecond), ResponseKnown: true, ReadFinal: i == 2}
			if !e.ReadFinal {
				e.OutputBytes = 4096
				e.Bytes = 4096
			}
			e.Calls = readCalls(e)
			s.HelperEvents = append(s.HelperEvents, e)
		}
		return s
	}
	if err := m.verify(stream()); err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(*steptrace.HelperEvent){
		"foreign path":     func(e *steptrace.HelperEvent) { e.Path = "neighbour" },
		"foreign actor":    func(e *steptrace.HelperEvent) { e.Actor = "client1" },
		"previous mount":   func(e *steptrace.HelperEvent) { e.ReadEpoch = "old" },
		"unknown":          func(e *steptrace.HelperEvent) { e.ResponseKnown = false },
		"outside interval": func(e *steptrace.HelperEvent) { e.Started = end.Add(time.Second) },
		"duplicate":        func(e *steptrace.HelperEvent) { e.Seq-- },
		"overlap":          func(e *steptrace.HelperEvent) { e.Offset-- },
		"short":            func(e *steptrace.HelperEvent) { e.OutputBytes-- },
	} {
		t.Run(name, func(t *testing.T) {
			step := stream()
			edit(&step.HelperEvents[1])
			if m.verify(step) == nil {
				t.Fatal("accepted foreign or incomplete read")
			}
		})
	}
	step := stream()
	*step.HelperEvents[0].Calls[0].Flags = 0
	if m.verify(step) == nil {
		t.Fatal("accepted buffered open")
	}
	step = stream()
	step.HelperEvents[1].Calls[0].FD++
	if m.verify(step) == nil {
		t.Fatal("accepted another file descriptor")
	}
	step = stream()
	step.HelperEvents = step.HelperEvents[:2]
	if m.verify(step) == nil {
		t.Fatal("accepted read without EOF")
	}
	for _, after := range []cachepath.ReadMeter{{}, {Valid: true, VFSBytes: 1}, {Valid: true, VFSBytes: 16394}, {Valid: true, VFSBytes: 8202, ObjectBytes: 8192}} {
		w := m
		w.after = after
		if w.verify(stream()) == nil {
			t.Fatal("accepted foreign VFS or object read", after)
		}
	}
}

func TestCacheReadAttributionCatalog(t *testing.T) {
	count, checks := 0, 0
	for _, tc := range cases.Catalog() {
		found := false
		for i := range tc.Definition.Steps {
			step := steptrace.Record{Info: tc.Definition.StepInfo(i)}
			for _, key := range step.Checks {
				switch key {
				case "cold-cache-path", "cache-path", "cache-path/v1", "first-cache-path", "second-cache-path", "second-local-cache-path", "read-no-cache-path":
				default:
					if !jointReadKey(step, key) {
						continue
					}
				}
				found = true
				checks++
			}
		}
		if found {
			count++
		}
	}
	if count != 56 || checks != 193 {
		t.Fatalf("review measured read scope: cases=%d checks=%d", count, checks)
	}
}

func TestCacheReadAttributionLayeredScope(t *testing.T) {
	var remote, patch, local, mixed int
	for _, tc := range cases.Catalog() {
		for i := range tc.Definition.Steps {
			step := steptrace.Record{Info: tc.Definition.StepInfo(i)}
			for _, key := range step.Checks {
				if !jointReadKey(step, key) {
					continue
				}
				switch layeredPhase(tc.ID, key) {
				case cachepath.JointLayeredRead:
					remote++
				case cachepath.JointLayeredPatchRead:
					patch++
				case cachepath.JointLocalRead:
					local++
				case cachepath.JointPatchedRead:
					mixed++
				}
			}
		}
	}
	if remote != 17 || patch != 1 || local != 14 || mixed != 1 {
		t.Fatalf("unexpected layered checks: remote=%d patch=%d local=%d mixed=%d", remote, patch, local, mixed)
	}
}

func TestCacheReadAttributionReplaysLayeredCounters(t *testing.T) {
	start := time.Now().UTC()
	step := steptrace.Record{StartedAt: start, At: start.Add(time.Second)}
	step.ID, step.Actor = "cold", "client1"
	for i := 0; i < 2; i++ {
		ev := steptrace.HelperEvent{Op: "read_direct", Actor: step.Actor, Path: "payload", ReadEpoch: "mount", Seq: uint64(i + 1), Started: start.Add(time.Duration(i+1) * time.Millisecond), ResponseKnown: true, ReadFinal: i == 1}
		if i == 0 {
			ev.Bytes, ev.OutputBytes = 65536, 65536
		} else {
			ev.Offset = 65536
		}
		ev.Calls = readCalls(ev)
		step.HelperEvents = append(step.HelperEvents, ev)
	}
	a := cachepath.JointSnapshot{Read: cachepath.Snapshot{Version: "v", Epoch: "mount", CapturedAt: start, Meter: cachepath.ReadMeter{Valid: true, HasGetCount: true}}}
	a.Write.Version, a.Object.Version = "v", "v"
	b := a
	b.Read.CapturedAt = step.At
	b.Read.Counters = cachepath.Counters{RemoteBytes: 65536, Hits: 2}
	b.Read.Meter.VFSBytes, b.Read.Meter.ObjectBytes, b.Read.Meter.GetCount = 65536, 65536, 1
	b.Write.CacheBytes, b.Object.GetBytes = 65536, 65536
	p := cachepath.EvaluateJointPhase(cachepath.JointLayeredCTO, cachepath.JointLayeredRead, a, b)
	p.StepID, p.Path, p.PayloadBytes = step.ID, "payload", 65536
	verify := func(id, key string, q cachepath.JointPhaseEvidence) error {
		q.CheckID = key
		_, err := verifyJointRead(id, []cachepath.JointPhaseEvidence{q}, step, key, time.Time{})
		return err
	}
	const id = "cache.layered_read"
	if err := verify(id, "cold-path", p); err != nil {
		t.Fatal(err)
	}
	for _, m := range [][2]string{{id, "warm-path"}, {"meta.swap_layered", "warm/first"}, {"cache.remote_peer_handoff", "b-before/path"}, {"cache.layered_peer_handoff", "a-after/path"}} {
		if verify(m[0], m[1], p) == nil {
			t.Fatal("accepted mislabeled prefetch", m)
		}
	}
	for _, edit := range []func(*cachepath.JointPhaseEvidence){
		func(q *cachepath.JointPhaseEvidence) { q.WriteDelta.CacheBytes = 0 },
		func(q *cachepath.JointPhaseEvidence) { q.After.Write.CacheBytes = 0 },
		func(q *cachepath.JointPhaseEvidence) { q.After.Read.Meter.GetCount = 2 },
		func(q *cachepath.JointPhaseEvidence) { q.After.Read.Meter.HasGetCount = false },
		func(q *cachepath.JointPhaseEvidence) { q.After.Read.Meter.VFSBytes *= 2 },
		func(q *cachepath.JointPhaseEvidence) { q.Path = "sibling" },
		func(q *cachepath.JointPhaseEvidence) {
			q.Phase = cachepath.JointOriginRead
			q.Mode = cachepath.JointLocalCTO
		},
	} {
		q := p
		edit(&q)
		if verify(id, "cold-path", q) == nil {
			t.Fatal("accepted altered evidence", q)
		}
	}
}
