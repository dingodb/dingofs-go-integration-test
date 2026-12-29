package evidence

import (
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

func TestIsolationRejectsStaleCacheMeasurements(t *testing.T) {
	start := time.Now().UTC()
	qb := cachepath.Snapshot{Epoch: "a", Version: "v", CapturedAt: start, Meter: cachepath.ReadMeter{Valid: true}}
	qa := qb
	qa.CapturedAt = start.Add(time.Second)
	end := qa
	end.CapturedAt = start.Add(2 * time.Second)
	end.Meter.VFSBytes = 8192
	end.Counters = cachepath.Counters{RemoteBytes: 8192, Hits: 1}
	hit := cachepath.Evaluate(qb, qa, qa, end, 8192)
	b := cachepath.LocalSnapshot{Epoch: "a", Version: "v", CapturedAt: start, Meter: cachepath.ReadMeter{Valid: true}}
	q := b
	q.CapturedAt = qa.CapturedAt
	a := q
	a.CapturedAt = end.CapturedAt
	a.Meter.VFSBytes = 8192
	a.Counters.LoadBytes = 8192
	load := cachepath.EvaluateLocalRead(b, q, q, a, 8192)
	a.Counters = cachepath.LocalCounters{CacheBytes: 8192}
	fill := cachepath.EvaluateLocal(b, q, q, a, true, 8192)
	origin := end
	origin.Counters = cachepath.Counters{}
	origin.Meter.ObjectBytes = 8192
	bypass := cachepath.EvaluateNoCacheRead(qb, qa, qa, origin)
	for _, result := range []report.CaseResult{
		{ID: "cache.no_cache_read", CachePath: &bypass},
		{ID: "cache.remote_read", CachePath: &hit},
		{ID: "cache.remote_read_fill_false", CachePathBaseline: &hit, CachePath: &hit},
		{ID: "cache.remote_writeback_read", CachePathBaseline: &hit, CachePath: &hit},
		{ID: "cache.local_disk_read", LocalCachePathBaseline: &fill, LocalCachePath: &load},
		{ID: "cache.local_disk_writeback_read", LocalCachePathBaseline: &load, LocalCachePath: &load},
		{ID: "cache.local_stage_remote_fill_false_cto_read", CachePathBaseline: &hit, CachePath: &hit},
		{ID: "cache.local_stage_remote_fill_true_cto_read", CachePathBaseline: &hit, CachePath: &hit},
		{ID: "cache.local_stage_remote_fill_false_writeback_read", LocalCachePathBaseline: &load, CachePath: &hit},
		{ID: "cache.local_stage_remote_fill_true_writeback_read", LocalCachePathBaseline: &load, LocalCachePath: &load, CachePath: &hit},
		{ID: "data.remote_cache_overwrite_visibility", CachePath: &hit},
		{ID: "data.remote_shared_cache_overwrite_visibility", CachePathBaseline: &hit, CachePath: &hit},
		{ID: "meta.remote_cache_rename_overwrite_atomicity", CachePath: &hit},
	} {
		t.Run(result.ID, func(t *testing.T) {
			tc, _ := cases.Lookup(result.ID)
			checked := 0
			for i := range tc.Definition.Steps {
				step := steptrace.Record{Info: tc.Definition.StepInfo(i), StartedAt: start, At: end.CapturedAt}
				path, actor := tc.Definition.Parameters["filename"], "client1"
				if tc.Execution.Clients.Mode == cases.WriterReader {
					actor = "client2"
				}
				if tc.ID == "meta.remote_cache_rename_overwrite_atomicity" {
					path = "target"
				}
				step.HelperEvents = []steptrace.HelperEvent{
					{Actor: actor, ReadEpoch: "a", Path: path, Seq: 1, ResponseKnown: true, Op: "read_direct", Started: qa.CapturedAt.Add(time.Millisecond), Bytes: 8192, OutputBytes: 8192},
					{Actor: actor, ReadEpoch: "a", Path: path, Seq: 2, ResponseKnown: true, Op: "read_direct", Started: qa.CapturedAt.Add(2 * time.Millisecond), Offset: 8192, ReadFinal: true},
				}
				for i, e := range step.HelperEvents {
					step.HelperEvents[i].Calls = readCalls(e)
				}
				for _, key := range step.Checks {
					step.Results = append(step.Results, steptrace.Check{Key: key, Passed: true, Expected: "8192", Actual: "8192"})
				}
				if err := verifyCacheRead(tc, result, step); err != nil {
					t.Fatal(err)
				}
				if verifyCacheRead(tc, report.CaseResult{ID: result.ID}, step) == nil {
					continue
				}
				checked++
				step.StartedAt = qa.CapturedAt
				if verifyCacheRead(tc, result, step) == nil {
					t.Fatal("previous sample accepted")
				}
				step.StartedAt = start
				for j := range step.Results {
					step.Results[j].Expected, step.Results[j].Actual = "4096", "4096"
				}
				if verifyCacheRead(tc, result, step) == nil {
					t.Fatal("foreign byte count accepted")
				}
			}
			if checked == 0 {
				t.Fatal("no cache measurements exercised")
			}
		})
	}
}

func TestCacheReadAttributionColdFirst(t *testing.T) {
	tc, _ := cases.Lookup(cases.ChunkRemoteFirst)
	start := time.Now().UTC()
	size := cases.ChunkRemoteSize
	qb := cachepath.Snapshot{Epoch: "cold", Version: "v", CapturedAt: start, Meter: cachepath.ReadMeter{Valid: true}}
	qa := qb
	qa.CapturedAt = start.Add(time.Second)
	end := qa
	end.CapturedAt = start.Add(2 * time.Second)
	end.Counters = cachepath.Counters{RemoteBytes: uint64(size), Hits: 17}
	end.Meter.VFSBytes = uint64(size)
	hit := cachepath.Evaluate(qb, qa, qa, end, int(size))
	result := report.CaseResult{ID: tc.ID, CachePath: &hit}
	event := steptrace.HelperEvent{Actor: "client3", Path: "payload", Op: "digest_first_open", ReadEpoch: "cold", ResponseKnown: true, Seq: 4, Started: qa.CapturedAt.Add(time.Millisecond), Bytes: size, Calls: []steptrace.FileCall{{API: "Root.DigestFirstOpen", Returned: &size}}}
	step := steptrace.Record{Info: tc.Definition.StepInfo(1), StartedAt: start, At: end.CapturedAt, HelperEvents: []steptrace.HelperEvent{event}}
	if err := verifyCacheRead(tc, result, step); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*steptrace.HelperEvent){
		"hot actor":       func(e *steptrace.HelperEvent) { e.Actor = "client2" },
		"previous mount":  func(e *steptrace.HelperEvent) { e.ReadEpoch = "old" },
		"previous phase":  func(e *steptrace.HelperEvent) { e.Started = start },
		"unknown":         func(e *steptrace.HelperEvent) { e.Unknown = true },
		"wrong file":      func(e *steptrace.HelperEvent) { e.Path = "other" },
		"wrong operation": func(e *steptrace.HelperEvent) { e.Op = "read_direct" },
		"short":           func(e *steptrace.HelperEvent) { e.Bytes-- },
		"missing call":    func(e *steptrace.HelperEvent) { e.Calls = nil },
	} {
		altered := event
		change(&altered)
		step.HelperEvents = []steptrace.HelperEvent{altered}
		if verifyCacheRead(tc, result, step) == nil {
			t.Errorf("accepted %s", name)
		}
	}
	step.HelperEvents = []steptrace.HelperEvent{event, event}
	if verifyCacheRead(tc, result, step) == nil {
		t.Fatal("accepted duplicate cold read")
	}
	step.HelperEvents = []steptrace.HelperEvent{event}
	result.StepExecutions = []steptrace.Record{{Info: tc.Definition.StepInfo(0), HelperEvents: []steptrace.HelperEvent{event}}}
	if verifyCacheRead(tc, result, step) == nil {
		t.Fatal("accepted prior access")
	}
	result.StepExecutions = nil
	hit.After.Meter.VFSBytes++
	if verifyCacheRead(tc, result, step) == nil {
		t.Fatal("accepted background read")
	}
}
