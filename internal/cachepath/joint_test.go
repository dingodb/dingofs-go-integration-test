package cachepath

import (
	"strings"
	"testing"
)

func TestJointSnapshotRequiresEveryMetric(t *testing.T) {
	raw := `dingo_version: v1
dingofs_remote_cache_cluster_range_total_bytes: 0
dingofs_remote_cache_hit_count: 0
dingofs_remote_cache_miss_count: 0
dingofs_disk_cache_group_load_total_bytes: 0
dingofs_disk_cache_group_stage_total_bytes: 0
dingofs_disk_cache_group_cache_total_bytes: 0
dingofs_remote_cache_cluster_cache_total_bytes: 0
dingofs_remote_cache_cluster_put_total_bytes: 0
dingofs_block_read_block_bps_total_count: 0
dingofs_block_write_block_bps_total_count: 0
`
	if _, err := ParseJointSnapshot([]byte(raw), "mount1"); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		if _, err := ParseJointSnapshot([]byte(strings.Replace(raw, line+"\n", "", 1)), "mount1"); err == nil {
			t.Fatalf("missing metric accepted: %s", line)
		}
	}
}

func jointBase() JointSnapshot {
	return JointSnapshot{Read: Snapshot{Epoch: "mount1", Version: "v1"}, Write: LocalWriteSnapshot{Version: "v1"}, Object: ObjectSnapshot{Version: "v1"}}
}

func TestJointVerifyReferenceMatrix(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mode   JointMode
		phase  JointPhase
		change func(*JointSnapshot)
		want   Status
	}{
		{"patch local with remote suffix", JointLayeredCTO, JointPatchedRead, func(s *JointSnapshot) { s.Read.Counters = Counters{LocalBytes: 4096, RemoteBytes: 61440, Hits: 1} }, Pass},
		{"patch all remote", JointLayeredCTO, JointPatchedRead, func(s *JointSnapshot) { s.Read.Counters = Counters{RemoteBytes: 65536, Hits: 1} }, Fail},
		{"patch short local", JointLayeredCTO, JointPatchedRead, func(s *JointSnapshot) { s.Read.Counters = Counters{LocalBytes: 4095, RemoteBytes: 61441, Hits: 1} }, Fail},
		{"patch origin", JointLayeredCTO, JointPatchedRead, func(s *JointSnapshot) { s.Read.Counters.LocalBytes = 65536; s.Object.GetBytes = 1 }, Fail},
		{"fill write", JointFillCTO, JointWrite, func(s *JointSnapshot) { s.Write.RemoteCacheBytes = 64; s.Object.PutBytes = 64 }, Pass},
		{"lazy write", JointLazyCTO, JointWrite, func(s *JointSnapshot) { s.Object.PutBytes = 64 }, Pass},
		{"stage write", JointWriteback, JointWrite, func(s *JointSnapshot) { s.Write.RemotePutBytes = 64 }, Pass},
		{"lazy read without miss", JointLazyCTO, JointRead, func(s *JointSnapshot) { s.Read.Counters.RemoteBytes = 64 }, Pass},
		{"lazy read with miss", JointLazyCTO, JointRead, func(s *JointSnapshot) { s.Read.Counters.RemoteBytes = 64; s.Read.Counters.Misses = 1 }, Pass},
		{"hit", JointFillCTO, JointHitRead, func(s *JointSnapshot) { s.Read.Counters.RemoteBytes = 64; s.Read.Counters.Hits = 1 }, Pass},
		{"false hit", JointFillCTO, JointHitRead, func(s *JointSnapshot) {
			s.Read.Counters.RemoteBytes = 64
			s.Read.Counters.Hits = 1
			s.Read.Counters.Misses = 1
		}, Fail},
		{"client object read", JointLazyCTO, JointRead, func(s *JointSnapshot) { s.Read.Counters.RemoteBytes = 64; s.Object.GetBytes = 64 }, Fail},
		{"local write", JointFillCTO, JointWrite, func(s *JointSnapshot) { s.Write.RemoteCacheBytes = 64; s.Object.PutBytes = 64; s.Write.StageBytes = 1 }, Fail},
		{"missing version", JointFillCTO, JointWrite, func(s *JointSnapshot) { s.Object.Version = "" }, Inconclusive},
		{"new mount", JointLazyCTO, JointRead, func(s *JointSnapshot) { s.Read.Epoch = "mount2" }, Inconclusive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := jointBase()
			after := before
			tc.change(&after)
			e := EvaluateJointPhase(tc.mode, tc.phase, before, after)
			if e.Status != tc.want {
				t.Fatalf("%+v want %s", e, tc.want)
			}
		})
	}
}

func TestJointCounterResetIsInconclusive(t *testing.T) {
	before := jointBase()
	before.Object.PutBytes = 100
	after := jointBase()
	if e := EvaluateJointPhase(JointLazyCTO, JointRead, before, after); e.Status != Inconclusive {
		t.Fatal(e)
	}
}

func TestCacheReadAttributionLayeredPrefetch(t *testing.T) {
	before := jointBase()
	before.Read.Meter = ReadMeter{Valid: true, HasGetCount: true, GetCount: 3}
	after := before
	after.Read.Counters = Counters{RemoteBytes: 65536, Hits: 2}
	after.Read.Meter.VFSBytes = 65536
	after.Read.Meter.GetCount++
	setFill := func(s *JointSnapshot, n uint64) {
		s.Write.CacheBytes, s.Object.GetBytes, s.Read.Meter.ObjectBytes = n, n, n
	}
	setFill(&after, 65536)
	check := func(phase JointPhase, s JointSnapshot, want Status) {
		t.Helper()
		if got := EvaluateJointPhase(JointLayeredCTO, phase, before, s); got.Status != want {
			t.Fatalf("%s want %s got %+v", phase, want, got)
		}
	}
	check(JointLayeredRead, after, Pass)
	check(JointLayeredPatchRead, after, Fail)
	check(JointHitRead, after, Fail)
	patch := after
	setFill(&patch, 4096)
	check(JointLayeredPatchRead, patch, Pass)
	check(JointLayeredRead, patch, Fail)
	if got := EvaluateJointPhase(JointFillCTO, JointLayeredRead, before, after); got.Status != Fail {
		t.Fatal(got)
	}
	for name, edit := range map[string]func(*JointSnapshot){
		"foreign VFS read":       func(s *JointSnapshot) { s.Read.Meter.VFSBytes += 65536 },
		"remote undercount":      func(s *JointSnapshot) { s.Read.Counters.RemoteBytes-- },
		"local load":             func(s *JointSnapshot) { s.Read.Counters.LocalBytes++ },
		"miss":                   func(s *JointSnapshot) { s.Read.Counters.Misses++ },
		"no hits":                func(s *JointSnapshot) { s.Read.Counters.Hits = 0 },
		"no fill":                func(s *JointSnapshot) { s.Write.CacheBytes = 0 },
		"short fill":             func(s *JointSnapshot) { s.Write.CacheBytes-- },
		"extra fill":             func(s *JointSnapshot) { s.Write.CacheBytes++ },
		"extra GET":              func(s *JointSnapshot) { s.Read.Meter.GetCount++ },
		"no GET counted":         func(s *JointSnapshot) { s.Read.Meter.GetCount-- },
		"oversized GET":          func(s *JointSnapshot) { setFill(s, 131072) },
		"partial GET":            func(s *JointSnapshot) { setFill(s, 32768) },
		"background PUT":         func(s *JointSnapshot) { s.Object.PutBytes++ },
		"background stage":       func(s *JointSnapshot) { s.Write.StageBytes++ },
		"background remote fill": func(s *JointSnapshot) { s.Write.RemoteCacheBytes++ },
	} {
		t.Run(name, func(t *testing.T) { s := after; edit(&s); check(JointLayeredRead, s, Fail) })
	}
	s := after
	s.Read.Meter.HasGetCount = false
	check(JointLayeredRead, s, Inconclusive)
	s = after
	s.Read.Meter.GetCount = 1
	check(JointLayeredRead, s, Inconclusive)
	s = after
	s.Read.Counters = Counters{LocalBytes: 65536}
	check(JointLocalRead, s, Fail)
	check(JointPatchedRead, s, Fail)
}
