package cachepath

// EvaluateNoCacheRead verifies that a direct read did not use client-local or
// remote cache counters. It does not prove an object-store GET occurred.
func EvaluateNoCacheRead(qb, qa, before, after Snapshot) Evidence {
	e := Evidence{Status: Inconclusive, QuietBefore: qb, QuietAfter: qa, Before: before, After: after}
	if qb.Epoch == "" || qb.Version == "" {
		e.Reason = "missing cache metric identity"
		return e
	}
	for _, s := range []Snapshot{qa, before, after} {
		if s.Epoch != qb.Epoch || s.Version != qb.Version {
			e.Reason = "cache metric identity changed"
			return e
		}
	}
	if qa.Counters != qb.Counters || before.Counters != qa.Counters {
		e.Reason = "background cache traffic before measured read"
		return e
	}
	b, a := before.Counters, after.Counters
	if a.RemoteBytes < b.RemoteBytes || a.Hits < b.Hits || a.Misses < b.Misses || a.LocalBytes < b.LocalBytes {
		e.Reason = "cache counter reset"
		return e
	}
	e.RemoteBytes, e.Hits, e.Misses, e.LocalBytes = a.RemoteBytes-b.RemoteBytes, a.Hits-b.Hits, a.Misses-b.Misses, a.LocalBytes-b.LocalBytes
	if e.RemoteBytes != 0 || e.Hits != 0 || e.Misses != 0 || e.LocalBytes != 0 {
		e.Status = Fail
		e.Reason = "measured read used cache path"
		return e
	}
	e.Status = Pass
	e.Reason = "no client cache path observed; object-store access unverified"
	return e
}
