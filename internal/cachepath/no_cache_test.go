package cachepath

import "testing"

func TestEvaluateNoCacheReadRequiresQuietCountersAndNoCacheTraffic(t *testing.T) {
	base := Snapshot{Epoch: "mount", Version: "main", Counters: Counters{RemoteBytes: 100, Hits: 1, Misses: 2, LocalBytes: 3}}
	if got := EvaluateNoCacheRead(base, base, base, base); got.Status != Pass {
		t.Fatalf("no cache traffic rejected: %+v", got)
	}
	for _, tc := range []struct {
		name  string
		delta Counters
		want  Status
	}{
		{"remote bytes", Counters{RemoteBytes: 1}, Fail},
		{"remote hit", Counters{Hits: 1}, Fail},
		{"local load", Counters{LocalBytes: 1}, Fail},
		{"counter reset", Counters{Misses: 1}, Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			after := base
			after.Counters.RemoteBytes += tc.delta.RemoteBytes
			after.Counters.Hits += tc.delta.Hits
			after.Counters.LocalBytes += tc.delta.LocalBytes
			after.Counters.Misses += tc.delta.Misses
			if got := EvaluateNoCacheRead(base, base, base, after); got.Status != tc.want {
				t.Fatalf("status=%s want=%s evidence=%+v", got.Status, tc.want, got)
			}
		})
	}
	noisy := base
	noisy.Counters.Hits++
	if got := EvaluateNoCacheRead(base, noisy, noisy, noisy); got.Status != Inconclusive {
		t.Fatalf("background traffic accepted: %+v", got)
	}
	changed := base
	changed.Version = "other"
	if got := EvaluateNoCacheRead(base, base, base, changed); got.Status != Inconclusive {
		t.Fatalf("changed identity accepted: %+v", got)
	}
}
